package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestPublicCatalogAcceptsInquiryWithoutCheckout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, catalogOnly: true, adminKey: "catalog-test"}).routes()
	call[[]product](t, h, "", "GET", "/api/products", nil, 200)
	call[any](t, h, "", "POST", "/api/orders", nil, 403)
	call[any](t, h, "", "POST", "/api/session", nil, 403)
	req := map[string]string{
		"type": "customer", "name": "测试人", "phone": "13800000000",
		"message": "请问商品几斤起订", "product": "strawberry",
	}
	first := call[map[string]string](t, h, "", "POST", "/api/inquiries", req, 200)
	retry := call[map[string]string](t, h, "", "POST", "/api/inquiries", req, 200)
	if first["id"] == "" || first["id"] != retry["id"] {
		t.Fatal("same inquiry was recorded twice")
	}
	for i := range 4 {
		req["message"] = fmt.Sprintf("其他商品咨询 %d", i)
		call[map[string]string](t, h, "", "POST", "/api/inquiries", req, 200)
	}
	req["message"] = "超过当小时的咨询限额"
	call[any](t, h, "", "POST", "/api/inquiries", req, 429)
	call[any](t, h, "", "GET", "/api/admin/inquiries", nil, 403)
	records := call[[]inquiry](t, h, "catalog-test", "GET", "/api/admin/inquiries", nil, 200)
	if len(records) != 5 || records[0].UserID != "" || records[0].Product != "strawberry" {
		t.Fatalf("unexpected persisted inquiries: %+v", records)
	}
}

func TestPublicProductEndpointsStripCostPriceAndSafetyDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog-privacy.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "catalog-admin"}).routes()

	listRaw := string(callRaw(t, h, "", "GET", "/api/products", nil, 200))
	for _, forbidden := range []string{`"costPrice"`, `"safetyDays"`} {
		if strings.Contains(listRaw, forbidden) {
			t.Fatalf("GET /api/products leaked %s: %s", forbidden, listRaw)
		}
	}

	detailRaw := string(callRaw(t, h, "", "GET", "/api/products/strawberry", nil, 200))
	for _, forbidden := range []string{`"costPrice"`, `"safetyDays"`} {
		if strings.Contains(detailRaw, forbidden) {
			t.Fatalf("GET /api/products/strawberry leaked %s: %s", forbidden, detailRaw)
		}
	}

	adminRaw := callRaw(t, h, "catalog-admin", "GET", "/api/admin/products", nil, 200)
	if !strings.Contains(string(adminRaw), `"costPrice"`) {
		t.Fatalf("GET /api/admin/products should still include costPrice: %s", string(adminRaw))
	}
	var adminProducts []product
	if err := json.Unmarshal(adminRaw, &adminProducts); err != nil {
		t.Fatalf("decode admin products: %v", err)
	}
	foundStrawberry := false
	for _, p := range adminProducts {
		if p.ID == "strawberry" && len(p.SKUs) > 0 && p.SKUs[0].CostPrice > 0 {
			foundStrawberry = true
			break
		}
	}
	if !foundStrawberry {
		t.Fatalf("expected admin strawberry SKU to preserve non-zero costPrice")
	}
}
