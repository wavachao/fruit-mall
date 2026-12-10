package config

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Config holds typed runtime settings loaded from environment variables.
type Config struct {
	ListenAddr                 string
	DataPath                   string
	DatabaseURL                string
	UploadsDir                 string
	DBMaxConns                 int32
	DBMinConns                 int32
	Demo                       bool
	CatalogOnly                bool
	WeChatAppID                string
	WeChatSecret               string
	WeChatAPIBase              string
	WeChatInstantShopID        string
	WeChatInstantAppSecret     string
	WeChatInstantDeliveryID    string
	WeChatInstantProviders     []string
	WeChatInstantCallbackToken string
	WeChatUploadShipping       bool
	Kuaidi100Key               string
	Kuaidi100Customer          string
	Kuaidi100APIBase           string
	TencentMapKey              string
	TencentMapSK               string
	TencentMapAPIBase          string
	AdminKey                   string
	PresetID                   string
	StoreName                  string
	BossUser                   string
	BossPass                   string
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
	databaseURL := strings.TrimSpace(os.Getenv("MALL_DATABASE_URL"))
	if databaseURL == "" {
		databaseURL = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	dbMaxConns := int32(EnvInt("MALL_DB_MAX_CONNS", 20, 1, 200))
	dbMinConns := int32(EnvInt("MALL_DB_MIN_CONNS", 2, 0, int(dbMaxConns)))
	instantDeliveryID := strings.ToUpper(strings.TrimSpace(os.Getenv("WECHAT_INSTANT_DELIVERY_ID")))
	var instantProviders []string
	if raw := strings.TrimSpace(os.Getenv("WECHAT_INSTANT_PROVIDERS")); raw != "" {
		for _, item := range strings.Split(raw, ",") {
			if v := strings.ToUpper(strings.TrimSpace(item)); v != "" {
				instantProviders = append(instantProviders, v)
			}
		}
	}
	if len(instantProviders) == 0 && instantDeliveryID != "" {
		instantProviders = []string{instantDeliveryID}
	}
	if instantDeliveryID == "" && len(instantProviders) > 0 {
		instantDeliveryID = instantProviders[0]
	}
	presetID := strings.ToLower(strings.TrimSpace(os.Getenv("MALL_PRESET")))
	switch presetID {
	case "supermarket", "fresh_fruit", "general_retail":
	default:
		presetID = "fresh_fruit"
	}
	defaultStoreName := "鲜果集"
	switch presetID {
	case "supermarket":
		defaultStoreName = "优鲜生活超市"
	case "general_retail":
		defaultStoreName = "精选生活馆"
	}
	return Config{
		ListenAddr:                 Env("MALL_LISTEN", "127.0.0.1:8787"),
		DataPath:                   Env("MALL_DATA", "data/store.json"),
		DatabaseURL:                databaseURL,
		UploadsDir:                 strings.TrimSpace(os.Getenv("MALL_UPLOADS_DIR")),
		DBMaxConns:                 dbMaxConns,
		DBMinConns:                 dbMinConns,
		Demo:                       demo,
		CatalogOnly:                os.Getenv("MALL_CATALOG_ONLY") == "1",
		WeChatAppID:                strings.TrimSpace(os.Getenv("WECHAT_APP_ID")),
		WeChatSecret:               strings.TrimSpace(os.Getenv("WECHAT_APP_SECRET")),
		WeChatAPIBase:              strings.TrimRight(Env("WECHAT_API_BASE", "https://api.weixin.qq.com"), "/"),
		WeChatInstantShopID:        strings.TrimSpace(os.Getenv("WECHAT_INSTANT_SHOP_ID")),
		WeChatInstantAppSecret:     strings.TrimSpace(os.Getenv("WECHAT_INSTANT_APP_SECRET")),
		WeChatInstantDeliveryID:    instantDeliveryID,
		WeChatInstantProviders:     instantProviders,
		WeChatInstantCallbackToken: strings.TrimSpace(os.Getenv("WECHAT_INSTANT_CALLBACK_TOKEN")),
		WeChatUploadShipping:       os.Getenv("WECHAT_UPLOAD_SHIPPING") == "1",
		Kuaidi100Key:               strings.TrimSpace(os.Getenv("KUAIDI100_KEY")),
		Kuaidi100Customer:          strings.TrimSpace(os.Getenv("KUAIDI100_CUSTOMER")),
		Kuaidi100APIBase:           strings.TrimRight(Env("KUAIDI100_API_BASE", "https://poll.kuaidi100.com"), "/"),
		TencentMapKey:              strings.TrimSpace(os.Getenv("TENCENT_MAP_KEY")),
		TencentMapSK:               strings.TrimSpace(os.Getenv("TENCENT_MAP_SK")),
		TencentMapAPIBase:          strings.TrimRight(Env("TENCENT_MAP_API_BASE", "https://apis.map.qq.com"), "/"),
		AdminKey:                   adminKey,
		PresetID:                   presetID,
		StoreName:                  Env("MALL_STORE_NAME", defaultStoreName),
		BossUser:                   bossUser,
		BossPass:                   bossPass,
	}
}

// ResolvedUploadsDir returns the configured uploads directory or defaults to a
// sibling "uploads" folder next to DataPath.
func (c Config) ResolvedUploadsDir() string {
	if dir := strings.TrimSpace(c.UploadsDir); dir != "" {
		return dir
	}
	return filepath.Join(filepath.Dir(c.DataPath), "uploads")
}

// StorageBackend returns "postgres" when DatabaseURL is configured, otherwise "json".
func (c Config) StorageBackend() string {
	if strings.TrimSpace(c.DatabaseURL) != "" {
		return "postgres"
	}
	return "json"
}

// Env returns the trimmed environment variable or fallback if empty.
func Env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// EnvInt parses an integer environment variable, falling back on empty or
// invalid values and clamping the result to [minVal, maxVal].
func EnvInt(key string, fallback, minVal, maxVal int) int {
	val := fallback
	if raw := strings.TrimSpace(os.Getenv(key)); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			val = parsed
		}
	}
	if val < minVal {
		return minVal
	}
	if val > maxVal {
		return maxVal
	}
	return val
}

var kvPasswordRe = regexp.MustCompile(`(?i)(\bpassword\s*=\s*)('(?:\\.|[^'])*'|\S+)`)

// RedactDSN masks credentials in PostgreSQL connection strings so startup logs
// never leak database passwords.
func RedactDSN(dsn string) string {
	trimmed := strings.TrimSpace(dsn)
	if trimmed == "" {
		return ""
	}
	if u, err := url.Parse(trimmed); err == nil && u.Scheme != "" && !strings.Contains(u.Fragment, "@") {
		redacted := false
		if u.User != nil {
			if pwd, hasPassword := u.User.Password(); hasPassword && pwd != "" {
				u.User = url.UserPassword(u.User.Username(), "REDACTED")
				redacted = true
			}
		}
		if q := u.Query(); q.Has("password") && q.Get("password") != "" {
			q.Set("password", "REDACTED")
			u.RawQuery = q.Encode()
			redacted = true
		}
		if redacted {
			return u.String()
		}
		return trimmed
	}
	// Fallback for malformed URI-style DSNs (e.g. unescaped #, @ in password).
	if schemeIdx := strings.Index(trimmed, "://"); schemeIdx >= 0 {
		rest := trimmed[schemeIdx+3:]
		scope := rest
		if slashIdx := strings.Index(rest, "/"); slashIdx >= 0 {
			scope = rest[:slashIdx]
		}
		atIdx := strings.LastIndex(scope, "@")
		if atIdx < 0 {
			atIdx = strings.LastIndex(rest, "@")
		}
		if atIdx >= 0 {
			userInfo := rest[:atIdx]
			if colonIdx := strings.Index(userInfo, ":"); colonIdx >= 0 {
				return trimmed[:schemeIdx+3] + userInfo[:colonIdx+1] + "REDACTED" + rest[atIdx:]
			}
		}
	}
	// Fallback for libpq key=value DSNs (e.g. "host=... user=... password=...").
	if kvPasswordRe.MatchString(trimmed) {
		return kvPasswordRe.ReplaceAllString(trimmed, "${1}REDACTED")
	}
	return trimmed
}
