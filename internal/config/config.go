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
	bossUser := strings.ToLower(strings.TrimSpace(os.Getenv("MALL_BOSS_USER")))
	bossPass := strings.TrimSpace(os.Getenv("MALL_BOSS_PASSWORD"))
	if demo {
		if bossUser == "" {
			bossUser = "boss"
		}
		if bossPass == "" {
			bossPass = "Fruit2026!"
		}
	} else if bossPass != "" && bossUser == "" {
		bossUser = "boss"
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
		BossUser:     bossUser,
		BossPass:     bossPass,
	}
}

// Env returns the trimmed environment variable or fallback if empty.
func Env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
