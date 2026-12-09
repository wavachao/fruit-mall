package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

func TestMigrateCLIDryRunJSONFixture(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	fixture := repository.StoreData{
		Store: domain.StoreProfile{Name: "鲜果集"},
		Categories: []domain.Category{
			{ID: "fruit", Name: "时令水果", SortOrder: 1},
			{ID: "gift", Name: "礼品礼盒", SortOrder: 2},
		},
		Products: []domain.Product{
			{
				ID: "strawberry", Category: "fruit", Name: "红颜草莓", Price: 3990, OnSale: true,
				SKUs: []domain.SKU{{ID: "strawberry-1", Label: "500g", Price: 3990, Stock: 25}},
			},
		},
		Stock: map[string]int{"strawberry-1": 25},
		Campaigns: []domain.Campaign{
			{ID: "flash-1", Kind: "flash", ProductID: "strawberry", SKUID: "strawberry-1", Price: 2990, Active: true},
		},
		Rewards: []domain.Reward{
			{Coupon: domain.Coupon{ID: "welcome", Title: "新人券", Amount: 500, Minimum: 5900}, Points: 0},
		},
		Merchants: []domain.MerchantAccount{
			{ID: "m1", Username: "boss", Name: "店主", Role: "owner", PasswordHash: "hash", Active: true, CreatedAt: now},
		},
		Users: map[string]*domain.User{
			"u1": {ID: "u1", Name: "张三", Phone: "13800138000", Points: 40},
		},
		Credentials: map[string]string{"u1": "pw-hash"},
		PhoneUsers:  map[string]string{"13800138000": "u1"},
		Sessions: map[string]domain.Session{
			"tok-1": {UserID: "u1", Expires: now.Add(time.Hour)},
		},
		Orders: map[string]*domain.Order{
			"ord-1": {ID: "ord-1", UserID: "u1", Status: domain.OrderPaid, Kind: "normal", Total: 3990, CreatedAt: now},
		},
		Reviews: []domain.Review{
			{ID: "rev-1", ProductID: "strawberry", UserID: "u1", Rating: 5, Content: "很甜", Status: domain.ReviewStatusVisible, PurchasedAt: now, CreatedAt: now},
		},
		MonthlyNetProfit: map[string]int{"2026-04": 120000},
	}

	raw, err := json.Marshal(fixture)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	jsonPath := filepath.Join(t.TempDir(), "store.json")
	if err := os.WriteFile(jsonPath, raw, 0600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	var stdout, stderr bytes.Buffer
	if err := run([]string{"-dry-run", "-from", jsonPath}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-dry-run) error = %v (stderr=%s)", err, stderr.String())
	}

	out := stdout.String()
	for _, want := range []string{
		"[dry-run]",
		"鲜果集",
		"categories:        2",
		"products:          1",
		"sku_stock:         1",
		"campaigns:         1",
		"rewards:           1",
		"merchants:         1",
		"users:             1",
		"credentials:       1",
		"customer_sessions: 1",
		"orders:            1",
		"reviews:           1",
		"monthly_profit:    1",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("stdout missing %q\nfull output:\n%s", want, out)
		}
	}
}

func TestMigrateCLIDryRunSchemaOnly(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if err := run([]string{"-dry-run", "-schema-only"}, &stdout, &stderr); err != nil {
		t.Fatalf("run(-dry-run -schema-only) error = %v", err)
	}
	if !strings.Contains(stdout.String(), "001_init.sql") {
		t.Errorf("expected 001_init.sql in output, got:\n%s", stdout.String())
	}
}

func TestMigrateCLIMissingDSN(t *testing.T) {
	t.Setenv("MALL_DATABASE_URL", "")
	t.Setenv("DATABASE_URL", "")

	var stdout, stderr bytes.Buffer
	err := run([]string{"-schema-only"}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error when -dsn and env vars are empty")
	}
	if !strings.Contains(err.Error(), "DSN") {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestMigrateCLIMissingFile(t *testing.T) {
	missingPath := filepath.Join(t.TempDir(), "does-not-exist.json")

	var stdout, stderr bytes.Buffer
	err := run([]string{"-dry-run", "-from", missingPath}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing JSON file in dry-run")
	}
	if !strings.Contains(err.Error(), "read JSON store") {
		t.Errorf("unexpected error: %v", err)
	}

	// Non-dry-run should also fail fast before connecting to Postgres.
	err = run([]string{"-dsn", "postgres://user:pass@127.0.0.1:1/db", "-from", missingPath}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected error for missing JSON file in non-dry-run")
	}
	if !strings.Contains(err.Error(), "read JSON store") {
		t.Errorf("expected file read error before PG connect, got: %v", err)
	}
}

func TestMigrateCLIInvalidJSON(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "corrupt.json")
	if err := os.WriteFile(badPath, []byte("{not-json"), 0600); err != nil {
		t.Fatalf("write corrupt fixture: %v", err)
	}

	var stdout, stderr bytes.Buffer
	err := run([]string{"-dry-run", "-from", badPath}, &stdout, &stderr)
	if err == nil {
		t.Fatal("expected JSON parse error")
	}
	if !strings.Contains(err.Error(), "parse JSON store") {
		t.Errorf("unexpected error: %v", err)
	}
}
