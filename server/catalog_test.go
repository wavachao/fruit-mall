package main

import (
	"fmt"
	"path/filepath"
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
