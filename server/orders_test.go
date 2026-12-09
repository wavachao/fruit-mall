package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func callRaw(t *testing.T, h http.Handler, token, method, path string, body any, status int) []byte {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, bytes.NewReader(payload))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	h.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: expected %d, got %d (%s)", method, path, status, w.Code, w.Body)
	}
	return w.Body.Bytes()
}

func call[T any](t *testing.T, h http.Handler, token, method, path string, body any, status int) T {
	t.Helper()
	raw := callRaw(t, h, token, method, path, body, status)
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return result
}

func TestCommerceFlow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mall.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test"}).routes()
	owner := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	other := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]

	const sku = "strawberry-1"
	const cartPath = "/api/cart/" + sku
	addresses := call[[]address](t, h, owner, "PUT", "/api/addresses/new", address{
		Name: "测试收货人", Phone: "13800000000", Region: "广东省 深圳市 龙岗区", Detail: "测试路1号",
	}, 200)
	checked := call[user](t, h, owner, "POST", "/api/check-in", nil, 200)
	rechecked := call[user](t, h, owner, "POST", "/api/check-in", nil, 200)
	if checked.Points != 10 || rechecked.Points != checked.Points {
		t.Fatal("check-in granted a duplicate reward")
	}
	draw1 := call[drawResult](t, h, owner, "POST", "/api/draw", nil, 200)
	draw2 := call[drawResult](t, h, owner, "POST", "/api/draw", nil, 200)
	if draw1.AlreadyDrawn || !draw2.AlreadyDrawn || draw1.Title == "" || draw2.Title != draw1.Title {
		t.Fatalf("unexpected draw responses: first=%+v second=%+v", draw1, draw2)
	}
	afterDraw := call[user](t, h, owner, "GET", "/api/me", nil, 200)
	expectedPoints := afterDraw.Points
	call[user](t, h, owner, "POST", "/api/coupons", map[string]string{"id": "welcome"}, 200)

	req := orderRequest{RequestID: "test-order-1", Kind: "goods", FromCart: true,
		Items: []cartEntry{{SKU: sku, Qty: 2}}, AddressID: addresses[0].ID, CouponID: "welcome"}
	call[any](t, h, owner, "POST", "/api/orders", req, 409)
	call[[]cartLine](t, h, owner, "PUT", cartPath, map[string]int{"delta": 2}, 200)
	quote := call[order](t, h, owner, "POST", "/api/quote", req, 200)
	if quote.Subtotal != 7980 || quote.Discount != 500 || quote.Freight != 800 || quote.Total != 8280 {
		t.Fatalf("incorrect amount: %+v", quote)
	}
	o := call[order](t, h, owner, "POST", "/api/orders", req, 200)
	retry := call[order](t, h, owner, "POST", "/api/orders", req, 200)
	if o.ID != retry.ID || o.Total != quote.Total {
		t.Fatal("order was duplicated or its price changed")
	}
	if cart := call[[]cartLine](t, h, owner, "GET", "/api/cart", nil, 200); len(cart) != 0 {
		t.Fatal("submitted items remain in the shopping cart")
	}
	one := "/api/orders/" + o.ID
	admin := "/api/admin/orders/" + o.ID
	call[any](t, h, other, "GET", one, nil, 404)
	call[any](t, h, other, "POST", admin+"/ship", nil, 403)
	call[any](t, h, owner, "POST", one+"/receive", nil, 409)
	call[order](t, h, owner, "POST", one+"/pay", nil, 200)
	call[order](t, h, "staff-test", "POST", admin+"/ship", map[string]string{"tracking": "DELIVERY-1"}, 200)
	call[order](t, h, owner, "POST", one+"/receive", nil, 200)
	call[order](t, h, owner, "POST", one+"/refund", map[string]string{"reason": "测试售后"}, 200)
	call[order](t, h, "staff-test", "POST", admin+"/approve-refund", nil, 200)
	call[order](t, h, "staff-test", "POST", admin+"/approve-refund", nil, 200)

	reopened, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h = (&api{store: reopened, demo: true, adminKey: "staff-test"}).routes()
	current := call[order](t, h, owner, "GET", one, nil, 200)
	profile := call[user](t, h, owner, "GET", "/api/me", nil, 200)
	product := call[product](t, h, "", "GET", "/api/products/strawberry", nil, 200)
	welcomeIdx := slices.IndexFunc(profile.Coupons, func(c coupon) bool { return c.ID == "welcome" })
	if current.Status != refunded || current.Tracking != "DELIVERY-1" ||
		welcomeIdx < 0 || profile.Coupons[welcomeIdx].Used || profile.Points != expectedPoints || product.SKUs[0].Stock != 50 {
		t.Fatalf("refund state failed after restart: order=%+v user=%+v product=%+v", current, profile, product)
	}

	passOrder := call[order](t, h, owner, "POST", "/api/orders", orderRequest{RequestID: "test-pass-1", Kind: "pass"}, 200)
	call[order](t, h, owner, "POST", "/api/orders/"+passOrder.ID+"/pay", nil, 200)
	req.RequestID, req.FromCart, req.UsePass = "test-discount-1", false, true
	o = call[order](t, h, owner, "POST", "/api/orders", req, 200)
	if o.Total != 5280 || o.PassUsed != 3000 {
		t.Fatalf("incorrect card discount: %+v", o)
	}
	call[order](t, h, owner, "POST", "/api/orders/"+o.ID+"/cancel", nil, 200)
	profile = call[user](t, h, owner, "GET", "/api/me", nil, 200)
	welcomeIdx = slices.IndexFunc(profile.Coupons, func(c coupon) bool { return c.ID == "welcome" })
	if profile.Pass.Balance != 3000 || welcomeIdx < 0 || profile.Coupons[welcomeIdx].Used || len(profile.Pass.Records) != 3 {
		t.Fatal("cancel failed to release benefit reservation")
	}
}

func TestCustomerEndpointsStripCostPriceAndAnalyticsPreservesSnapshot(t *testing.T) {
	path := filepath.Join(t.TempDir(), "mall-privacy.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "staff-test"}).routes()
	owner := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]

	const skuID = "strawberry-1"
	assertNoCostLeak := func(label string, raw []byte) {
		t.Helper()
		body := string(raw)
		for _, forbidden := range []string{`"costPrice"`, `"safetyDays"`} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("%s leaked %s: %s", label, forbidden, body)
			}
		}
	}

	assertNoCostLeak("GET /api/products", callRaw(t, h, "", "GET", "/api/products", nil, 200))
	assertNoCostLeak("GET /api/products/strawberry", callRaw(t, h, "", "GET", "/api/products/strawberry", nil, 200))

	addresses := call[[]address](t, h, owner, "PUT", "/api/addresses/new", address{
		Name: "隐私测试收货人", Phone: "13800000000", Region: "广东省 深圳市 南山区", Detail: "科技园路1号",
	}, 200)
	call[user](t, h, owner, "POST", "/api/coupons", map[string]string{"id": "welcome"}, 200)

	// Cart & /api/me must not leak costPrice or safetyDays.
	assertNoCostLeak("PUT /api/cart/"+skuID, callRaw(t, h, owner, "PUT", "/api/cart/"+skuID, map[string]int{"delta": 2}, 200))
	assertNoCostLeak("GET /api/cart", callRaw(t, h, owner, "GET", "/api/cart", nil, 200))
	assertNoCostLeak("GET /api/me", callRaw(t, h, owner, "GET", "/api/me", nil, 200))

	req := orderRequest{
		RequestID: "privacy-order-1",
		Kind:      "goods",
		FromCart:  true,
		Items:     []cartEntry{{SKU: skuID, Qty: 2}},
		AddressID: addresses[0].ID,
		CouponID:  "welcome",
	}

	// Quote, create (and idempotent retry), list, detail, pay (and idempotent retry) must not leak costPrice.
	assertNoCostLeak("POST /api/quote", callRaw(t, h, owner, "POST", "/api/quote", req, 200))

	createRaw := callRaw(t, h, owner, "POST", "/api/orders", req, 200)
	assertNoCostLeak("POST /api/orders", createRaw)
	var created order
	if err := json.Unmarshal(createRaw, &created); err != nil {
		t.Fatalf("decode created order: %v", err)
	}
	assertNoCostLeak("POST /api/orders (retry)", callRaw(t, h, owner, "POST", "/api/orders", req, 200))
	assertNoCostLeak("GET /api/orders", callRaw(t, h, owner, "GET", "/api/orders", nil, 200))
	assertNoCostLeak("GET /api/orders/:id", callRaw(t, h, owner, "GET", "/api/orders/"+created.ID, nil, 200))
	assertNoCostLeak("POST /api/orders/:id/pay", callRaw(t, h, owner, "POST", "/api/orders/"+created.ID+"/pay", nil, 200))
	assertNoCostLeak("POST /api/orders/:id/pay (repeat)", callRaw(t, h, owner, "POST", "/api/orders/"+created.ID+"/pay", nil, 200))

	// Merchant admin endpoints must still receive costPrice.
	adminProductsRaw := string(callRaw(t, h, "staff-test", "GET", "/api/admin/products", nil, 200))
	if !strings.Contains(adminProductsRaw, `"costPrice":2600`) {
		t.Fatalf("GET /api/admin/products missing expected costPrice snapshot: %s", adminProductsRaw)
	}
	adminOrdersRaw := string(callRaw(t, h, "staff-test", "GET", "/api/admin/orders", nil, 200))
	if !strings.Contains(adminOrdersRaw, `"costPrice":2600`) {
		t.Fatalf("GET /api/admin/orders missing expected costPrice snapshot: %s", adminOrdersRaw)
	}

	// Analytics overview must accurately calculate estimated net profit using persisted order CostPrice snapshot.
	// strawberry-1: Price 3990 * 2 = 7980, Discount 500, Freight 800, Total 8280.
	// Net goods revenue = 8280 - 800 = 7480; COGS = 2600 * 2 = 5200; Profit = 2280 (exact, not fallback).
	var overview struct {
		MonthlyRevenue          int  `json:"monthlyRevenue"`
		EstimatedNetProfit      int  `json:"estimatedNetProfit"`
		ProfitEstimatedByMargin bool `json:"profitEstimatedByMargin"`
	}
	overviewRaw := callRaw(t, h, "staff-test", "GET", "/api/admin/analytics/overview", nil, 200)
	if err := json.Unmarshal(overviewRaw, &overview); err != nil {
		t.Fatalf("decode analytics overview: %v", err)
	}
	if overview.MonthlyRevenue != 8280 || overview.EstimatedNetProfit != 2280 || overview.ProfitEstimatedByMargin {
		t.Fatalf("analytics overview profit mismatch: got %+v (raw=%s)", overview, string(overviewRaw))
	}
}
