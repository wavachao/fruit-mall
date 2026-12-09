package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"testing"
)

func call[T any](t *testing.T, h http.Handler, token, method, path string, body any, status int) T {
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
	var result T
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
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
