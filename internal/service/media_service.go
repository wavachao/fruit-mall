package service

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

const MaxUploadSize = 5 << 20

// MediaService handles safe image validation, storage, and path resolution
// for both merchant product uploads and customer review photo uploads.
type MediaService struct {
	store repository.Store
}

func NewMediaService(store repository.Store) *MediaService {
	return &MediaService{store: store}
}

func (s *MediaService) SaveRawImage(raw []byte) (map[string]string, error) {
	if len(raw) == 0 || len(raw) > MaxUploadSize {
		return nil, domain.ErrInvalid("图片为空或超过 5MB 限制")
	}
	mimeType := http.DetectContentType(raw)
	var ext string
	switch mimeType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		return nil, domain.ErrInvalid("仅支持 JPG、PNG 或 WebP 格式图片")
	}
	dir := s.store.UploadsDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	name := "img-" + domain.RandomID()[:16] + ext
	if err := os.WriteFile(filepath.Join(dir, name), raw, 0644); err != nil {
		return nil, err
	}
	return map[string]string{"url": "/api/uploads/" + name, "name": name}, nil
}

func (s *MediaService) SaveBase64Image(encoded string) (map[string]string, error) {
	if idx := strings.Index(encoded, ","); idx >= 0 {
		encoded = encoded[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, domain.ErrInvalid("图片编码无效")
	}
	return s.SaveRawImage(raw)
}

func (s *MediaService) ResolveUploadPath(name string) (string, bool) {
	if !domain.SafeFilenameRegex.MatchString(name) {
		return "", false
	}
	return filepath.Join(s.store.UploadsDir(), name), true
}
