package config

import (
	"path/filepath"
	"strings"
	"testing"
)

func clearMallEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"MALL_LISTEN",
		"MALL_DATA",
		"MALL_DATABASE_URL",
		"DATABASE_URL",
		"MALL_UPLOADS_DIR",
		"MALL_DB_MAX_CONNS",
		"MALL_DB_MIN_CONNS",
		"MALL_DEMO",
		"MALL_CATALOG_ONLY",
		"WECHAT_APP_ID",
		"WECHAT_APP_SECRET",
		"MALL_ADMIN_KEY",
		"MALL_PRESET",
		"MALL_STORE_NAME",
		"MALL_BOSS_USER",
		"MALL_BOSS_PASSWORD",
	}
	for _, key := range keys {
		t.Setenv(key, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearMallEnv(t)

	cfg := Load()
	if cfg.ListenAddr != "127.0.0.1:8787" {
		t.Fatalf("ListenAddr = %q, want %q", cfg.ListenAddr, "127.0.0.1:8787")
	}
	if cfg.DataPath != "data/store.json" {
		t.Fatalf("DataPath = %q, want %q", cfg.DataPath, "data/store.json")
	}
	if cfg.DatabaseURL != "" {
		t.Fatalf("DatabaseURL = %q, want empty", cfg.DatabaseURL)
	}
	if cfg.StorageBackend() != "json" {
		t.Fatalf("StorageBackend() = %q, want %q", cfg.StorageBackend(), "json")
	}
	if cfg.DBMaxConns != 20 {
		t.Fatalf("DBMaxConns = %d, want 20", cfg.DBMaxConns)
	}
	if cfg.DBMinConns != 2 {
		t.Fatalf("DBMinConns = %d, want 2", cfg.DBMinConns)
	}
	if cfg.PresetID != "fresh_fruit" {
		t.Fatalf("PresetID = %q, want %q", cfg.PresetID, "fresh_fruit")
	}
	if cfg.StoreName != "鲜果集" {
		t.Fatalf("StoreName = %q, want %q", cfg.StoreName, "鲜果集")
	}
	wantUploads := filepath.Join("data", "uploads")
	if got := cfg.ResolvedUploadsDir(); got != wantUploads {
		t.Fatalf("ResolvedUploadsDir() = %q, want %q", got, wantUploads)
	}

	t.Setenv("MALL_PRESET", "supermarket")
	smCfg := Load()
	if smCfg.PresetID != "supermarket" || smCfg.StoreName != "优鲜生活超市" {
		t.Fatalf("supermarket preset config = (%q, %q), want (supermarket, 优鲜生活超市)", smCfg.PresetID, smCfg.StoreName)
	}
}

func TestLoadDatabaseURLPrecedence(t *testing.T) {
	t.Run("DATABASE_URL fallback", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/fallback_db?sslmode=disable")

		cfg := Load()
		if cfg.DatabaseURL != "postgres://user:pass@127.0.0.1:5432/fallback_db?sslmode=disable" {
			t.Fatalf("DatabaseURL = %q, want fallback DATABASE_URL", cfg.DatabaseURL)
		}
		if cfg.StorageBackend() != "postgres" {
			t.Fatalf("StorageBackend() = %q, want %q", cfg.StorageBackend(), "postgres")
		}
	})

	t.Run("MALL_DATABASE_URL takes precedence over DATABASE_URL", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/fallback_db")
		t.Setenv("MALL_DATABASE_URL", "  postgresql://mall:secret@127.0.0.1:5432/fruit_mall  ")

		cfg := Load()
		if cfg.DatabaseURL != "postgresql://mall:secret@127.0.0.1:5432/fruit_mall" {
			t.Fatalf("DatabaseURL = %q, want trimmed MALL_DATABASE_URL", cfg.DatabaseURL)
		}
		if cfg.StorageBackend() != "postgres" {
			t.Fatalf("StorageBackend() = %q, want %q", cfg.StorageBackend(), "postgres")
		}
	})
}

func TestLoadUploadsDirAndPoolBounds(t *testing.T) {
	t.Run("custom uploads dir and valid pool sizes", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("MALL_UPLOADS_DIR", "/var/lib/fruit-mall/custom-uploads")
		t.Setenv("MALL_DB_MAX_CONNS", "50")
		t.Setenv("MALL_DB_MIN_CONNS", "5")

		cfg := Load()
		if cfg.UploadsDir != "/var/lib/fruit-mall/custom-uploads" {
			t.Fatalf("UploadsDir = %q, want custom path", cfg.UploadsDir)
		}
		if got := cfg.ResolvedUploadsDir(); got != "/var/lib/fruit-mall/custom-uploads" {
			t.Fatalf("ResolvedUploadsDir() = %q, want custom path", got)
		}
		if cfg.DBMaxConns != 50 {
			t.Fatalf("DBMaxConns = %d, want 50", cfg.DBMaxConns)
		}
		if cfg.DBMinConns != 5 {
			t.Fatalf("DBMinConns = %d, want 5", cfg.DBMinConns)
		}
	})

	t.Run("upper and lower bounds clamping", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("MALL_DB_MAX_CONNS", "999")
		t.Setenv("MALL_DB_MIN_CONNS", "500")

		cfg := Load()
		if cfg.DBMaxConns != 200 {
			t.Fatalf("DBMaxConns = %d, want clamped 200", cfg.DBMaxConns)
		}
		if cfg.DBMinConns != 200 {
			t.Fatalf("DBMinConns = %d, want clamped 200", cfg.DBMinConns)
		}

		t.Setenv("MALL_DB_MAX_CONNS", "0")
		t.Setenv("MALL_DB_MIN_CONNS", "-3")

		cfg = Load()
		if cfg.DBMaxConns != 1 {
			t.Fatalf("DBMaxConns = %d, want clamped 1", cfg.DBMaxConns)
		}
		if cfg.DBMinConns != 0 {
			t.Fatalf("DBMinConns = %d, want clamped 0", cfg.DBMinConns)
		}
	})

	t.Run("default min conns clamps to max conns when max is 1", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("MALL_DB_MAX_CONNS", "1")

		cfg := Load()
		if cfg.DBMaxConns != 1 {
			t.Fatalf("DBMaxConns = %d, want 1", cfg.DBMaxConns)
		}
		if cfg.DBMinConns != 1 {
			t.Fatalf("DBMinConns = %d, want clamped 1", cfg.DBMinConns)
		}
	})

	t.Run("invalid numeric inputs fall back safely", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("MALL_DB_MAX_CONNS", "not-a-number")
		t.Setenv("MALL_DB_MIN_CONNS", "3.14")

		cfg := Load()
		if cfg.DBMaxConns != 20 {
			t.Fatalf("DBMaxConns = %d, want fallback 20", cfg.DBMaxConns)
		}
		if cfg.DBMinConns != 2 {
			t.Fatalf("DBMinConns = %d, want fallback 2", cfg.DBMinConns)
		}
	})

	t.Run("derived uploads dir follows custom MALL_DATA", func(t *testing.T) {
		clearMallEnv(t)
		t.Setenv("MALL_DATA", "/var/lib/fruit-mall/store.json")

		cfg := Load()
		want := filepath.Join(filepath.Dir("/var/lib/fruit-mall/store.json"), "uploads")
		if got := cfg.ResolvedUploadsDir(); got != want {
			t.Fatalf("ResolvedUploadsDir() = %q, want %q", got, want)
		}
	})
}

func TestEnvInt(t *testing.T) {
	t.Setenv("TEST_ENV_INT", "")
	if got := EnvInt("TEST_ENV_INT", 10, 1, 20); got != 10 {
		t.Fatalf("empty EnvInt = %d, want 10", got)
	}

	t.Setenv("TEST_ENV_INT", " 15 ")
	if got := EnvInt("TEST_ENV_INT", 10, 1, 20); got != 15 {
		t.Fatalf("valid EnvInt = %d, want 15", got)
	}

	t.Setenv("TEST_ENV_INT", "invalid")
	if got := EnvInt("TEST_ENV_INT", 10, 1, 20); got != 10 {
		t.Fatalf("invalid EnvInt = %d, want 10", got)
	}

	t.Setenv("TEST_ENV_INT", "-5")
	if got := EnvInt("TEST_ENV_INT", 10, 1, 20); got != 1 {
		t.Fatalf("below min EnvInt = %d, want 1", got)
	}

	t.Setenv("TEST_ENV_INT", "99")
	if got := EnvInt("TEST_ENV_INT", 10, 1, 20); got != 20 {
		t.Fatalf("above max EnvInt = %d, want 20", got)
	}
}

func TestRedactDSN(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		want       string
		mustNotHas string
	}{
		{
			name:  "empty",
			input: "",
			want:  "",
		},
		{
			name:       "postgres URL with password",
			input:      "postgres://fruitmall:superSecret123@127.0.0.1:5432/fruit_mall?sslmode=disable",
			want:       "postgres://fruitmall:REDACTED@127.0.0.1:5432/fruit_mall?sslmode=disable",
			mustNotHas: "superSecret123",
		},
		{
			name:       "postgresql URL with encoded password",
			input:      "postgresql://admin:p%40ss%2Fword@db.internal:5432/mall",
			want:       "postgresql://admin:REDACTED@db.internal:5432/mall",
			mustNotHas: "p%40ss%2Fword",
		},
		{
			name:  "postgres URL without password stays intact",
			input: "postgres://fruitmall@127.0.0.1:5432/fruit_mall?sslmode=disable",
			want:  "postgres://fruitmall@127.0.0.1:5432/fruit_mall?sslmode=disable",
		},
		{
			name:  "postgresql URL without userinfo stays intact",
			input: "postgresql://127.0.0.1:5432/fruit_mall",
			want:  "postgresql://127.0.0.1:5432/fruit_mall",
		},
		{
			name:       "postgres URL with password query parameter",
			input:      "postgres://127.0.0.1:5432/fruit_mall?user=fruitmall&password=querySecret&sslmode=disable",
			want:       "postgres://127.0.0.1:5432/fruit_mall?password=REDACTED&sslmode=disable&user=fruitmall",
			mustNotHas: "querySecret",
		},
		{
			name:       "libpq key-value DSN",
			input:      "host=127.0.0.1 port=5432 user=fruitmall password=kvSecret dbname=fruit_mall",
			want:       "host=127.0.0.1 port=5432 user=fruitmall password=REDACTED dbname=fruit_mall",
			mustNotHas: "kvSecret",
		},
		{
			name:       "malformed URI with unescaped chars in password",
			input:      "postgres://fruitmall:p@ss#123@127.0.0.1:5432/fruit_mall",
			want:       "postgres://fruitmall:REDACTED@127.0.0.1:5432/fruit_mall",
			mustNotHas: "p@ss#123",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := RedactDSN(tc.input)
			if got != tc.want {
				t.Fatalf("RedactDSN(%q) = %q, want %q", tc.input, got, tc.want)
			}
			if tc.mustNotHas != "" && strings.Contains(got, tc.mustNotHas) {
				t.Fatalf("RedactDSN(%q) leaked secret %q in %q", tc.input, tc.mustNotHas, got)
			}
		})
	}
}
