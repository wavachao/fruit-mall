package config

import (
	"os"
	"strings"
)

// Config holds typed runtime settings loaded from environment variables.
type Config struct {
	ListenAddr  string
	DataPath    string
	Demo        bool
	CatalogOnly bool
	WeChatAppID string
	WeChatSecret string
	AdminKey    string
	StoreName   string
	BossUser    string
	BossPass    string
}

// Load reads environment variables into a Config with safe defaults.
func Load() Config {
	demo := os.Getenv("MALL_DEMO") == "1"
	adminKey := strings.TrimSpace(os.Getenv("MALL_ADMIN_KEY"))
	if adminKey == "" && demo {
		adminKey = "admin123"
	}
	return Config{
		ListenAddr:   Env("MALL_LISTEN", "127.0.0.1:8787"),
		DataPath:     Env("MALL_DATA", "data/store.json"),
		Demo:         demo,
		CatalogOnly:  os.Getenv("MALL_CATALOG_ONLY") == "1",
		WeChatAppID:  strings.TrimSpace(os.Getenv("WECHAT_APP_ID")),
		WeChatSecret: strings.TrimSpace(os.Getenv("WECHAT_APP_SECRET")),
		AdminKey:     adminKey,
		StoreName:    Env("MALL_STORE_NAME", "鲜果集"),
		BossUser:     strings.ToLower(Env("MALL_BOSS_USER", "boss")),
		BossPass:     Env("MALL_BOSS_PASSWORD", "Fruit2026!"),
	}
}

// Env returns the trimmed environment variable or fallback if empty.
func Env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
