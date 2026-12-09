package domain

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	CSTZone              = time.FixedZone("CST", 8*60*60)
	MobileRegex          = regexp.MustCompile(`^1[0-9]{10}$`)
	SafeFilenameRegex    = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(jpg|jpeg|png|webp)$`)
	SafePresetImageRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

func RandomID() string {
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(raw[:])
}

func Bounded(value string, minLen, maxLen int) bool {
	length := utf8.RuneCountInString(value)
	return length >= minLen && length <= maxLen
}

func Trim(values ...*string) {
	for _, value := range values {
		if value != nil {
			*value = strings.TrimSpace(*value)
		}
	}
}

func TodayCST() string {
	return time.Now().In(CSTZone).Format("2006-01-02")
}

func FormatYuan(amount int) string {
	neg := ""
	if amount < 0 {
		neg = "-"
		amount = -amount
	}
	return fmt.Sprintf("%s%d.%02d", neg, amount/100, amount%100)
}

func ValidImageURL(raw string) bool {
	if raw == "" || len(raw) > 256 {
		return false
	}
	if strings.ContainsAny(raw, " \t\r\n<>\"'") {
		return false
	}
	if SafePresetImageRegex.MatchString(raw) {
		return true
	}
	if name, ok := strings.CutPrefix(raw, "/api/uploads/"); ok {
		return SafeFilenameRegex.MatchString(name)
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		u, err := url.Parse(raw)
		return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
	}
	return false
}

func CampaignExpired(endsAt string, now time.Time) bool {
	s := strings.TrimSpace(endsAt)
	if s == "" {
		return false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return now.After(t)
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", s, CSTZone); err == nil {
		return now.After(t)
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04", s, CSTZone); err == nil {
		return now.After(t)
	}
	if t, err := time.ParseInLocation("2006-01-02", s, CSTZone); err == nil {
		return !now.Before(t.Add(24 * time.Hour))
	}
	return false
}
