package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestMerchantManagementAndCampaignFlow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "merchant.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key"}).routes()

	// 1. Admin login check
	call[any](t, h, "", "POST", "/api/admin/login", map[string]string{"key": "wrong"}, 403)
	call[map[string]any](t, h, "", "POST", "/api/admin/login", map[string]string{"key": "boss-key"}, 200)

	// 2. Upload real 1x1 PNG image and verify serving
	png1x1 := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xde, 0x00, 0x00, 0x00,
		0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xdd, 0x8d, 0xb0, 0x00, 0x00, 0x00,
		0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	uploaded := call[map[string]string](t, h, "boss-key", "POST", "/api/admin/upload", map[string]string{
		"data": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png1x1),
	}, 200)
	if uploaded["url"] == "" {
		t.Fatal("missing uploaded image url")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", uploaded["url"], nil))
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), png1x1) {
		t.Fatalf("uploaded image serve failed: code=%d len=%d", w.Code, w.Body.Len())
	}

	// 3. Create custom fruit product with custom pricing & stock
	onSale := true
	selfOp := true
	created := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category:     "fruit",
		Name:         "泰国金枕榴莲",
		Origin:       "泰国直采",
		Tag:          "核小肉厚",
		Image:        uploaded["url"],
		Description:  "现剥金枕榴莲，香甜绵密。",
		OnSale:       &onSale,
		SelfOperated: &selfOp,
		SKUs: []sku{
			{Label: "净果肉 500g", Price: 12800, OriginalPrice: 15800, Stock: 15},
			{Label: "整果 2.5kg", Price: 28800, OriginalPrice: 32800, Stock: 8},
		},
	}, 200)
	if created.Price != 12800 || len(created.SKUs) != 2 {
		t.Fatalf("unexpected created product: %+v", created)
	}

	// Customer sees custom product & can order it
	buyer := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	addrs := call[[]address](t, h, buyer, "PUT", "/api/addresses/new", address{
		Name: "林女士", Phone: "13900001111", Region: "广东省 深圳市 南山区", Detail: "科技园路88号",
	}, 200)
	ord := call[order](t, h, buyer, "POST", "/api/orders", orderRequest{
		RequestID: "custom-durian-order-1",
		Kind:      "goods",
		Items:     []cartEntry{{SKU: created.SKUs[0].ID, Qty: 1}},
		AddressID: addrs[0].ID,
	}, 200)
	if ord.Subtotal != 12800 || ord.Freight != 0 || ord.Total != 12800 {
		t.Fatalf("unexpected custom product order total: %+v", ord)
	}

	// 4. Update product price & take off-shelf
	offSale := false
	created.SKUs[0].Price = 11800
	updated := call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+created.ID, productPayload{
		Category: created.Category, Name: created.Name, Origin: created.Origin, Tag: created.Tag,
		Image: created.Image, Description: created.Description, OnSale: &offSale, SelfOperated: &selfOp, SKUs: created.SKUs,
	}, 200)
	if updated.Price != 11800 || updated.OnSale {
		t.Fatalf("product update failed: %+v", updated)
	}
	publicList := call[[]product](t, h, "", "GET", "/api/products", nil, 200)
	for _, p := range publicList {
		if p.ID == created.ID {
			t.Fatal("off-shelf product leaked to public storefront")
		}
	}

	// 5. Flash sale pricing & group buy session
	camps := call[[]campaignView](t, h, "", "GET", "/api/campaigns?kind=flash", nil, 200)
	if len(camps) == 0 {
		t.Fatal("expected seeded flash campaigns")
	}
	flashQuote := call[order](t, h, buyer, "POST", "/api/quote", orderRequest{
		Kind: "goods", CampaignID: camps[0].ID, Items: []cartEntry{{SKU: camps[0].SKUID, Qty: 1}},
	}, 200)
	if flashQuote.Subtotal != camps[0].Price {
		t.Fatalf("expected flash price %d, got %d", camps[0].Price, flashQuote.Subtotal)
	}
	group := call[groupSession](t, h, buyer, "POST", "/api/groups", map[string]string{"campaignId": "group-grape"}, 200)
	if group.Status != "open" || len(group.Members) != 1 {
		t.Fatalf("unexpected group session: %+v", group)
	}

	// 6. Store customization + like + embedded admin UI check
	call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", storeProfile{
		Name: "鲜果集示范店", BossName: "林店长", BossTitle: "老板", Phone: "13800138000",
		Address: "示范市示范区示范路88号", Notice: "当日现摘，满99包邮", Description: "专注社区鲜果直采",
	}, 200)
	liked := call[map[string]int](t, h, "", "POST", "/api/store/like", nil, 200)
	if liked["likes"] <= 0 {
		t.Fatal("like counter did not increment")
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin/", nil))
	if w.Code != 200 || !bytes.Contains(w.Body.Bytes(), []byte("商家管理后台")) {
		t.Fatalf("admin UI failed to serve: code=%d", w.Code)
	}

	// 7. Persistence across store reopen
	reopened, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h2 := (&api{store: reopened, demo: true, adminKey: "boss-key"}).routes()
	st := call[storeProfile](t, h2, "", "GET", "/api/store", nil, 200)
	if st.Name != "鲜果集示范店" || st.Phone != "13800138000" {
		t.Fatalf("store profile did not persist: %+v", st)
	}
}

func TestUpdateProductPreservesOrClearsSKUCostAndSafetyDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sku-preserve.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key"}).routes()

	onSale := true
	selfOp := true
	created := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category:     "fruit",
		Name:         "烟台红富士",
		Origin:       "山东烟台",
		Tag:          "脆甜多汁",
		Image:        "apple",
		Description:  "产地直发红富士。",
		OnSale:       &onSale,
		SelfOperated: &selfOp,
		SKUs: []sku{
			{Label: "5斤礼盒装", Price: 1990, CostPrice: 750, SafetyDays: 12, Stock: 40},
		},
	}, 200)
	if len(created.SKUs) != 1 || created.SKUs[0].CostPrice != 750 || created.SKUs[0].SafetyDays != 12 {
		t.Fatalf("expected created SKU costPrice=750 safetyDays=12, got %+v", created.SKUs)
	}
	skuID := created.SKUs[0].ID

	// a) Raw JSON PUT that omits costPrice and safetyDays must preserve both values.
	omitPayload := fmt.Sprintf(`{
		"category": "fruit",
		"name": "烟台红富士",
		"origin": "山东栖霞",
		"tag": "脆甜多汁",
		"image": "apple",
		"description": "产地直发红富士。",
		"skus": [
			{"id": %q, "label": "5斤礼盒装", "price": 1990, "stock": 40}
		]
	}`, skuID)
	preserved := call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+created.ID, json.RawMessage(omitPayload), 200)
	if preserved.Origin != "山东栖霞" {
		t.Fatalf("expected updated origin 山东栖霞, got %q", preserved.Origin)
	}
	if len(preserved.SKUs) != 1 || preserved.SKUs[0].CostPrice != 750 || preserved.SKUs[0].SafetyDays != 12 {
		t.Fatalf("expected costPrice=750 and safetyDays=12 to be preserved, got %+v", preserved.SKUs)
	}

	// b) Explicitly sending "costPrice": 0 clears costPrice while still preserving omitted safetyDays.
	clearCostPayload := fmt.Sprintf(`{
		"category": "fruit",
		"name": "烟台红富士",
		"origin": "山东栖霞",
		"tag": "脆甜多汁",
		"image": "apple",
		"description": "产地直发红富士。",
		"skus": [
			{"id": %q, "label": "5斤礼盒装", "price": 1990, "costPrice": 0, "stock": 40}
		]
	}`, skuID)
	cleared := call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+created.ID, json.RawMessage(clearCostPayload), 200)
	if len(cleared.SKUs) != 1 || cleared.SKUs[0].CostPrice != 0 || cleared.SKUs[0].SafetyDays != 12 {
		t.Fatalf("expected costPrice=0 and safetyDays=12, got %+v", cleared.SKUs)
	}
}
