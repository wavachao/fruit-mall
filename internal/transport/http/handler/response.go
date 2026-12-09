package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/middleware"
)

// Respond writes a JSON response or maps domain.AppError to the proper HTTP status.
func Respond(c *gin.Context, result any, err error) {
	if err != nil {
		var failure domain.AppError
		if !errors.As(err, &failure) {
			log.Print(err)
			failure = domain.AppError{Status: http.StatusInternalServerError, Msg: "服务器暂时无法处理请求"}
		}
		c.JSON(failure.Status, gin.H{"error": failure.Msg})
		return
	}
	c.JSON(http.StatusOK, result)
}

// DecodeJSON strictly decodes a JSON request body (1MB cap, no unknown fields, no trailing tokens).
func DecodeJSON(c *gin.Context, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil || dec.Decode(new(any)) != io.EOF {
		return domain.ErrInvalid("请求内容无效")
	}
	return nil
}

// RunCustomerTx runs an authenticated customer handler atomically inside the repository.
func RunCustomerTx(
	c *gin.Context,
	store repository.Store,
	catalogOnly bool,
	write bool,
	fn func(u *domain.User, d *repository.StoreData) (any, error),
) {
	if catalogOnly {
		Respond(c, nil, domain.ErrForbidden("当前仅开放商品展示和咨询"))
		return
	}
	tok := middleware.Bearer(c.Request)
	res, err := store.Run(write, func(d *repository.StoreData) (any, error) {
		sess, ok := d.Sessions[tok]
		if !ok || time.Now().After(sess.Expires) || d.Users[sess.UserID] == nil {
			return nil, domain.ErrUnauthorized("请重新登录")
		}
		return fn(d.Users[sess.UserID], d)
	})
	Respond(c, res, err)
}

// DecodeUpload extracts raw image bytes from multipart/form-data or JSON base64 payload.
func DecodeUpload(c *gin.Context, media *service.MediaService) (map[string]string, error) {
	const maxSize = service.MaxUploadSize
	ct := c.GetHeader("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSize+1024*64)
		if err := c.Request.ParseMultipartForm(maxSize); err != nil {
			return nil, domain.ErrInvalid("图片大小不能超过 5MB")
		}
		defer func() {
			if c.Request.MultipartForm != nil {
				_ = c.Request.MultipartForm.RemoveAll()
			}
		}()
		file, _, err := c.Request.FormFile("file")
		if err != nil {
			return nil, domain.ErrInvalid("未收到上传的图片文件")
		}
		defer file.Close()
		raw, err := io.ReadAll(io.LimitReader(file, maxSize+1))
		if err != nil {
			return nil, domain.ErrInvalid("读取图片失败")
		}
		return media.SaveRawImage(raw)
	}
	var req struct {
		Data string `json:"data"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, maxSize*2))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil || dec.Decode(new(any)) != io.EOF {
		return nil, domain.ErrInvalid("请求内容无效")
	}
	return media.SaveBase64Image(req.Data)
}
