package main

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// makeLargePNG generates a valid PNG image whose raw byte size exceeds targetMinBytes.
func makeLargePNG(targetMinBytes int) []byte {
	// Build a minimal 1x1 PNG plus a valid tEXt/zTXt or uncompressed IDAT-like padding chunk
	// Actually we can construct a valid 1x1 PNG with an ancillary tEXt chunk of raw bytes so
	// http.DetectContentType identifies it as image/png and its raw size > targetMinBytes.
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a})
	writeChunk := func(typ string, data []byte) {
		var lenBuf [4]byte
		binary.BigEndian.PutUint32(lenBuf[:], uint32(len(data)))
		buf.Write(lenBuf[:])
		buf.WriteString(typ)
		buf.Write(data)
		h := crc32.NewIEEE()
		h.Write([]byte(typ))
		h.Write(data)
		var crcBuf [4]byte
		binary.BigEndian.PutUint32(crcBuf[:], h.Sum32())
		buf.Write(crcBuf[:])
	}
	// IHDR: 1x1 RGB
	ihdr := []byte{0, 0, 0, 1, 0, 0, 0, 1, 8, 2, 0, 0, 0}
	writeChunk("IHDR", ihdr)
	// IDAT: zlib-compressed scanline (filter=0, R=255, G=0, B=0)
	var idat bytes.Buffer
	zw := zlib.NewWriter(&idat)
	_, _ = zw.Write([]byte{0, 255, 0, 0})
	_ = zw.Close()
	writeChunk("IDAT", idat.Bytes())
	// Ancillary padding chunk to exceed targetMinBytes
	pad := make([]byte, targetMinBytes)
	copy(pad, "Comment\x00")
	for i := 8; i < len(pad); i++ {
		pad[i] = 'A' + byte(i%26)
	}
	writeChunk("tEXt", pad)
	writeChunk("IEND", nil)
	return buf.Bytes()
}

func TestMultiImageGalleryAndLargeUpload(t *testing.T) {
	s, err := openStore(filepath.Join(t.TempDir(), "gallery.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	// 1. Upload >1MB raw PNG via base64 JSON (previously hit 1MB input() cap)
	largePNG := makeLargePNG(1200 * 1024) // ~1.2MB raw -> ~1.6MB base64
	uploaded := call[map[string]string](t, h, "boss-key", "POST", "/api/admin/upload", map[string]string{
		"data": "data:image/png;base64," + base64.StdEncoding.EncodeToString(largePNG),
	}, 200)
	if !strings.HasPrefix(uploaded["url"], "/api/uploads/") {
		t.Fatalf("unexpected upload response: %+v", uploaded)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", uploaded["url"], nil))
	if w.Code != 200 || !bytes.Equal(w.Body.Bytes(), largePNG) {
		t.Fatalf("large uploaded image serve mismatch: code=%d len=%d want=%d", w.Code, w.Body.Len(), len(largePNG))
	}

	// Also verify multipart upload works cleanly
	var mpBuf bytes.Buffer
	mw := multipart.NewWriter(&mpBuf)
	fw, err := mw.CreateFormFile("file", "pic.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(makeLargePNG(1024))
	_ = mw.Close()
	mpReq := httptest.NewRequest("POST", "/api/admin/upload", &mpBuf)
	mpReq.Header.Set("Authorization", "Bearer boss-key")
	mpReq.Header.Set("Content-Type", mw.FormDataContentType())
	mpRec := httptest.NewRecorder()
	h.ServeHTTP(mpRec, mpReq)
	if mpRec.Code != 200 {
		t.Fatalf("multipart upload failed: code=%d body=%s", mpRec.Code, mpRec.Body.String())
	}

	// 2. Reject unsafe image schemes, path traversal, and >9 images
	for _, bad := range []string{
		"javascript:alert(1)",
		"data:image/png;base64,iVBORw0KGgo=",
		"/api/uploads/../secret.png",
		"https://example.com/" + strings.Repeat("a", 250),
	} {
		call[any](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
			Category: "fruit", Name: "坏图商品", Image: bad,
			SKUs: []sku{{Label: "1份", Price: 1000, Stock: 5}},
		}, 400)
		call[any](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
			Category: "fruit", Name: "坏图集商品", Image: "strawberry", Images: []string{bad},
			SKUs: []sku{{Label: "1份", Price: 1000, Stock: 5}},
		}, 400)
	}
	tooMany := make([]string, 10)
	for i := range tooMany {
		tooMany[i] = "https://cdn.example.com/p" + string(rune('a'+i)) + ".jpg"
	}
	call[any](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "超长图集", Images: tooMany,
		SKUs: []sku{{Label: "1份", Price: 1000, Stock: 5}},
	}, 400)

	// 3. Deduplication, Image defaulting from Images[0], and cover prepending
	p1 := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "多图草莓",
		Images:   []string{uploaded["url"], "strawberry", uploaded["url"], "https://cdn.example.com/1.webp"},
		SKUs:     []sku{{Label: "500g", Price: 3990, Stock: 10}},
	}, 200)
	if p1.Image != uploaded["url"] || len(p1.Images) != 3 {
		t.Fatalf("expected Image=Images[0] and deduped 3 images, got image=%q images=%v", p1.Image, p1.Images)
	}

	p2 := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "封面置顶商品",
		Image:    "mango",
		Images:   []string{"strawberry", "grape"},
		SKUs:     []sku{{Label: "500g", Price: 2990, Stock: 10}},
	}, 200)
	if p2.Image != "mango" || !slices.Equal(p2.Images, []string{"mango", "strawberry", "grape"}) {
		t.Fatalf("expected cover prepended to Images, got image=%q images=%v", p2.Image, p2.Images)
	}

	p3 := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "默认图商品",
		SKUs:     []sku{{Label: "500g", Price: 1990, Stock: 10}},
	}, 200)
	if p3.Image != "gift" || len(p3.Images) != 0 {
		t.Fatalf("expected default gift image, got image=%q images=%v", p3.Image, p3.Images)
	}
}

func TestStoreLikeFreshBootRateLimitAndCoordinates(t *testing.T) {
	s, err := openStore(filepath.Join(t.TempDir(), "store.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	// Fresh boot: GET /api/store must reflect likes incremented by POST /api/store/like
	before := call[storeProfile](t, h, "", "GET", "/api/store", nil, 200)
	liked := call[map[string]int](t, h, "", "POST", "/api/store/like", nil, 200)
	if liked["likes"] != before.Likes+1 {
		t.Fatalf("expected likes=%d, got %d", before.Likes+1, liked["likes"])
	}
	after := call[storeProfile](t, h, "", "GET", "/api/store", nil, 200)
	if after.Likes != before.Likes+1 {
		t.Fatalf("fresh-boot GET /api/store hid like: got %d want %d", after.Likes, before.Likes+1)
	}

	// Rate limit store likes (already did 1, next 19 succeed, 21st returns 429)
	for i := 0; i < 19; i++ {
		call[map[string]int](t, h, "", "POST", "/api/store/like", nil, 200)
	}
	call[any](t, h, "", "POST", "/api/store/like", nil, 429)

	// Coordinate preservation on staffUpdateStore when omitted
	saved := call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", storeProfile{
		Name: "鲜果旗舰店", Latitude: "22.5431", Longitude: "114.0579", Address: "深圳市福田区",
	}, 200)
	if saved.Latitude != "22.5431" || saved.Longitude != "114.0579" {
		t.Fatalf("failed to save coordinates: %+v", saved)
	}
	updated := call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", storeProfile{
		Name: "鲜果旗舰店2", Address: "深圳市南山区",
	}, 200)
	if updated.Latitude != "22.5431" || updated.Longitude != "114.0579" {
		t.Fatalf("coordinates were wiped on update without lat/lng: %+v", updated)
	}

	// Oversized store text field rejected
	call[any](t, h, "boss-key", "PUT", "/api/admin/store", storeProfile{
		Name: "测试店", Notice: strings.Repeat("公", 301),
	}, 400)
}

func TestSecuritySubpathAndSessionHardening(t *testing.T) {
	s, err := openDemoStore(filepath.Join(t.TempDir(), "sec.json"))
	if err != nil {
		t.Fatal(err)
	}
	limiter := newAuthLimiter()
	a := &api{store: s, demo: true, adminKey: "super-secret", limiter: limiter}
	h := a.routes()

	// 1. Subpath-friendly relative redirect on GET /admin
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/admin", nil))
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "admin/" {
		t.Fatalf("expected 302 Location=admin/, got code=%d location=%q", rec.Code, rec.Header().Get("Location"))
	}

	// 2. clientKey hardening: ignore spoofed XFF from non-loopback, use rightmost XFF from loopback
	rDirect := httptest.NewRequest("POST", "/api/admin/login", nil)
	rDirect.RemoteAddr = "203.0.113.42:54321"
	rDirect.Header.Set("X-Forwarded-For", "1.2.3.4, 5.6.7.8")
	if got := clientKey(rDirect, "merchant"); got != "merchant:203.0.113.42" {
		t.Fatalf("expected non-loopback RemoteAddr, got %q", got)
	}

	rProxy := httptest.NewRequest("POST", "/api/admin/login", nil)
	rProxy.RemoteAddr = "127.0.0.1:43210"
	rProxy.Header.Set("X-Forwarded-For", "9.9.9.9, 198.51.100.7 ")
	if got := clientKey(rProxy, "merchant"); got != "merchant:198.51.100.7" {
		t.Fatalf("expected rightmost XFF for loopback proxy, got %q", got)
	}

	rProxyV6 := httptest.NewRequest("POST", "/api/admin/login", nil)
	rProxyV6.RemoteAddr = "[::1]:43210"
	rProxyV6.Header.Set("X-Forwarded-For", "10.0.0.1, 198.51.100.8")
	if got := clientKey(rProxyV6, "merchant"); got != "merchant:198.51.100.8" {
		t.Fatalf("expected rightmost XFF for IPv6 loopback proxy, got %q", got)
	}

	// 3. Legacy POST /api/admin/login rate limiting
	for i := 0; i < 10; i++ {
		call[any](t, h, "", "POST", "/api/admin/login", map[string]string{"key": "wrong-key"}, 403)
	}
	// 11th attempt must be rate-limited even with the correct key
	call[any](t, h, "", "POST", "/api/admin/login", map[string]string{"key": "super-secret"}, 429)

	// Reset limiter for next checks
	limiter.Reset("merchant:192.0.2.1")

	// 4. Rate limit on POST /api/admin/auth/password
	bossLogin := call[struct {
		Token string `json:"token"`
	}](t, h, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "Fruit2026!",
	}, 200)
	for i := 0; i < 10; i++ {
		call[any](t, h, bossLogin.Token, "POST", "/api/admin/auth/password", map[string]string{
			"oldPassword": "WrongOldPassword", "newPassword": "NewPassword123",
		}, 403)
	}
	call[any](t, h, bossLogin.Token, "POST", "/api/admin/auth/password", map[string]string{
		"oldPassword": "Fruit2026!", "newPassword": "NewPassword123",
	}, 429)

	// 5. customerRegister & customerLogin return userProfileView with isMerchant and prune expired sessions
	_, _ = s.run(true, func(d *data) (any, error) {
		d.Sessions["expired-cust-tok"] = session{UserID: "u-old", Expires: time.Now().Add(-time.Hour)}
		d.MerchantSessions["expired-merch-tok"] = merchantSession{MerchantID: "merchant-owner", Expires: time.Now().Add(-time.Hour)}
		return nil, nil
	})
	reg := call[map[string]any](t, h, "", "POST", "/api/auth/register", map[string]string{
		"phone": "13900112233", "password": "Password123", "name": "绑定老板",
	}, 200)
	regUser := reg["user"].(map[string]any)
	if regUser["isMerchant"] != false {
		t.Fatalf("expected isMerchant=false on register, got %+v", regUser)
	}
	// Bind registered customer to merchant-owner
	call[merchantPublic](t, h, bossLogin.Token, "POST", "/api/admin/auth/bind-user", map[string]string{
		"customerToken": reg["token"].(string),
	}, 200)
	loginResp := call[map[string]any](t, h, "", "POST", "/api/auth/login", map[string]string{
		"phone": "13900112233", "password": "Password123",
	}, 200)
	loginUser := loginResp["user"].(map[string]any)
	if loginUser["isMerchant"] != true || loginUser["merchantRole"] != "owner" {
		t.Fatalf("expected isMerchant=true on bound customer login, got %+v", loginUser)
	}
	// Trigger merchantSSO to prune expired merchant sessions
	call[map[string]any](t, h, loginResp["token"].(string), "POST", "/api/auth/merchant-sso", nil, 200)

	_, _ = s.run(false, func(d *data) (any, error) {
		if _, ok := d.Sessions["expired-cust-tok"]; ok {
			t.Fatal("expired customer session was not pruned")
		}
		if _, ok := d.MerchantSessions["expired-merch-tok"]; ok {
			t.Fatal("expired merchant session was not pruned")
		}
		return nil, nil
	})
}

func TestCommerceCatalogAndGroupLogicFixes(t *testing.T) {
	s, err := openStore(filepath.Join(t.TempDir(), "logic.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	// 1. Empty JSON arrays instead of null for /api/groups and /api/admin/inquiries
	for _, ep := range []struct {
		path  string
		token string
	}{
		{"/api/groups", ""},
		{"/api/admin/inquiries", "boss-key"},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest("GET", ep.path, nil)
		if ep.token != "" {
			req.Header.Set("Authorization", "Bearer "+ep.token)
		}
		h.ServeHTTP(rec, req)
		if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Fatalf("%s: expected [], got code=%d body=%q", ep.path, rec.Code, rec.Body.String())
		}
	}

	// 2. Group buy dedup by user ID (two "微信用户" can complete; one user renaming cannot self-complete)
	u1 := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	u2 := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	g := call[groupSession](t, h, u1, "POST", "/api/groups", map[string]string{"campaignId": "group-grape"}, 200)
	if g.Status != "open" || len(g.Members) != 1 || len(g.MemberIDs) != 1 {
		t.Fatalf("unexpected created group: %+v", g)
	}
	// u1 renames and tries to join own group -> must stay open with 1 member
	call[user](t, h, u1, "PUT", "/api/me", map[string]string{"name": "改名马甲"}, 200)
	gSelf := call[groupSession](t, h, u1, "POST", "/api/groups", map[string]string{"groupId": g.ID}, 200)
	if gSelf.Status != "open" || len(gSelf.Members) != 1 || len(gSelf.MemberIDs) != 1 {
		t.Fatalf("same user self-completed group after rename: %+v", gSelf)
	}
	// u2 (also named "微信用户" initially) joins -> completes group!
	gDone := call[groupSession](t, h, u2, "POST", "/api/groups", map[string]string{"groupId": g.ID}, 200)
	if gDone.Status != "completed" || len(gDone.Members) != 2 || len(gDone.MemberIDs) != 2 {
		t.Fatalf("second user failed to complete group: %+v", gDone)
	}

	// 3. Product update preserves nil pointer fields, off-shelf hidden on GET /api/products/{id},
	//    cross-product SKU collision rejected, delete cleans up stock & campaigns
	offSale := false
	selfOp := false
	featured := true
	prod := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "限量车厘子", Image: "strawberry",
		OnSale: &offSale, SelfOperated: &selfOp, Featured: &featured,
		SKUs: []sku{{ID: "cherry-1", Label: "500g", Price: 8800, Stock: 12}},
	}, 200)
	// Off-shelf product must return 404 on public detail endpoint
	call[any](t, h, "", "GET", "/api/products/"+prod.ID, nil, 404)

	// Partial update omitting OnSale, SelfOperated, Featured must preserve them
	updated := call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+prod.ID, productPayload{
		Category: "fruit", Name: "限量车厘子升级", Image: "strawberry",
		SKUs: []sku{{ID: "cherry-1", Label: "500g", Price: 8600, Stock: 12}},
	}, 200)
	if updated.OnSale != false || updated.SelfOperated != false || updated.Featured != true {
		t.Fatalf("pointer fields not preserved on update: %+v", updated)
	}

	// SKU ID collision with another product ("strawberry-1") must fail with 409 and preserve strawberry stock
	call[any](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "冲突规格商品", Image: "strawberry",
		SKUs: []sku{{ID: "strawberry-1", Label: "盗用SKU", Price: 100, Stock: 1}},
	}, 409)
	straw := call[product](t, h, "", "GET", "/api/products/strawberry", nil, 200)
	if straw.SKUs[0].Stock != 50 {
		t.Fatalf("strawberry-1 stock was overwritten: got %d", straw.SKUs[0].Stock)
	}

	// Create campaign for cherry-1 then delete product -> stock and campaign both cleaned up
	call[[]campaign](t, h, "boss-key", "POST", "/api/admin/campaigns", campaign{
		ID: "flash-cherry", Kind: "flash", SKUID: "cherry-1", Title: "车厘子秒杀", Price: 7800, Active: true,
	}, 200)
	call[map[string]bool](t, h, "boss-key", "DELETE", "/api/admin/products/"+prod.ID, nil, 200)
	_, _ = s.run(false, func(d *data) (any, error) {
		if _, exists := d.Stock["cherry-1"]; exists {
			t.Fatal("deleted product SKU remained in d.Stock")
		}
		if _, ok := d.FindCampaign("flash-cherry"); ok {
			t.Fatal("dangling campaign for deleted product was not removed")
		}
		return nil, nil
	})

	// 4. Cart decrement under low stock
	call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"qty": 5}, 200)
	// Drop stock below cart qty
	_, _ = s.run(true, func(d *data) (any, error) {
		d.Stock["strawberry-1"] = 2
		return nil, nil
	})
	// Decrementing must succeed even though 4 > 2
	lines := call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"delta": -1}, 200)
	if len(lines) != 1 || lines[0].Qty != 4 {
		t.Fatalf("cart decrement under low stock failed: %+v", lines)
	}
	// Incrementing when over stock must still fail with 409
	call[any](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"delta": 1}, 409)
	// Reducing to 0 removes cleanly
	lines = call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"qty": 0}, 200)
	if len(lines) != 0 {
		t.Fatalf("expected empty cart after setting qty=0: %+v", lines)
	}

	// 5. Address save allows unsetting Default
	addrs := call[[]address](t, h, u1, "PUT", "/api/addresses/new", address{
		Name: "收件人", Phone: "13800001111", Region: "广东省 深圳市 南山区", Detail: "科技园1号", Default: true,
	}, 200)
	if !addrs[0].Default {
		t.Fatal("expected initial address to be default")
	}
	addrs = call[[]address](t, h, u1, "PUT", "/api/addresses/"+addrs[0].ID, address{
		Name: "收件人", Phone: "13800001111", Region: "广东省 深圳市 南山区", Detail: "科技园1号", Default: false,
	}, 200)
	if addrs[0].Default {
		t.Fatal("failed to unset Default flag on address")
	}

	// 6. Campaign expiry enforcement & non-date display string compatibility
	call[[]campaign](t, h, "boss-key", "POST", "/api/admin/campaigns", campaign{
		ID: "flash-expired", Kind: "flash", SKUID: "orange-1", Title: "已过期活动", Price: 1990, Active: true,
		EndsAt: "2020-01-01 12:00",
	}, 200)
	call[[]campaign](t, h, "boss-key", "POST", "/api/admin/campaigns", campaign{
		ID: "flash-text", Kind: "flash", SKUID: "orange-1", Title: "文字倒计时活动", Price: 1990, Active: true,
		EndsAt: "今晚 22:00 结束",
	}, 200)
	pubCamps := call[[]campaignView](t, h, "", "GET", "/api/campaigns?kind=flash", nil, 200)
	if slices.ContainsFunc(pubCamps, func(c campaignView) bool { return c.ID == "flash-expired" }) {
		t.Fatal("expired campaign leaked into public list")
	}
	if !slices.ContainsFunc(pubCamps, func(c campaignView) bool { return c.ID == "flash-text" }) {
		t.Fatal("non-date display string campaign was wrongly filtered out")
	}
	call[any](t, h, u1, "POST", "/api/quote", orderRequest{
		Kind: "goods", CampaignID: "flash-expired", Items: []cartEntry{{SKU: "orange-1", Qty: 1}},
	}, 409)
	qText := call[order](t, h, u1, "POST", "/api/quote", orderRequest{
		Kind: "goods", CampaignID: "flash-text", Items: []cartEntry{{SKU: "orange-1", Qty: 1}},
	}, 200)
	if qText.Subtotal != 1990 {
		t.Fatalf("non-date campaign quote failed: %+v", qText)
	}

	// 7. Validation bounds on coupon, category, campaign
	// Coupon forces Used=false & validates bounds
	savedCoupons := call[[]reward](t, h, "boss-key", "POST", "/api/admin/coupons", reward{
		Coupon: coupon{ID: "cpn-clean", Title: "清凉券", Amount: 500, Minimum: 2000, Used: true},
		Points: 10,
	}, 200)
	cIdx := slices.IndexFunc(savedCoupons, func(r reward) bool { return r.ID == "cpn-clean" })
	if cIdx < 0 || savedCoupons[cIdx].Used {
		t.Fatalf("coupon Used was not forced to false: %+v", savedCoupons)
	}
	call[any](t, h, "boss-key", "POST", "/api/admin/coupons", reward{
		Coupon: coupon{Title: "超额券", Amount: 200000, Minimum: 300000},
	}, 400)
	call[any](t, h, "boss-key", "POST", "/api/admin/categories", category{
		ID: "bad cat!", Name: "非法分类", Image: "javascript:alert(1)",
	}, 400)
	call[any](t, h, "boss-key", "POST", "/api/admin/campaigns", campaign{
		Kind: "flash", SKUID: "orange-1", Title: "高价秒杀", Price: 99999, Active: true,
	}, 400)
	call[any](t, h, "boss-key", "POST", "/api/admin/campaigns", campaign{
		Kind: "group", SKUID: "orange-1", Title: "超大团", Price: 1990, TargetSize: 25, Active: true,
	}, 400)

	// 8. reject-refund fallback when PreviousState is empty
	_, _ = s.run(true, func(d *data) (any, error) {
		d.Orders["legacy-paid"] = &order{ID: "legacy-paid", UserID: "u", Status: refunding, Kind: "goods"}
		d.Orders["legacy-shipped"] = &order{ID: "legacy-shipped", UserID: "u", Status: refunding, Kind: "goods", Tracking: "SF-999"}
		return nil, nil
	})
	oPaid := call[order](t, h, "boss-key", "POST", "/api/admin/orders/legacy-paid/reject-refund", nil, 200)
	if oPaid.Status != paid {
		t.Fatalf("expected fallback to paid, got %q", oPaid.Status)
	}
	oShipped := call[order](t, h, "boss-key", "POST", "/api/admin/orders/legacy-shipped/reject-refund", nil, 200)
	if oShipped.Status != shipped {
		t.Fatalf("expected fallback to shipped, got %q", oShipped.Status)
	}

	// Verify campaignExpired helper on RFC3339 and date-only strings
	now := time.Now()
	if !campaignExpired(now.Add(-time.Minute).Format(time.RFC3339), now) {
		t.Fatal("past RFC3339 should be expired")
	}
	if campaignExpired(now.Add(time.Hour).Format(time.RFC3339), now) {
		t.Fatal("future RFC3339 should not be expired")
	}
	if !campaignExpired("2020-01-01", now) {
		t.Fatal("past date-only string should be expired")
	}
	if campaignExpired(today(), now) {
		t.Fatal("today date-only string should remain valid all day")
	}

	// Verify store.run initializes all maps defensively
	s2, err := openStore(filepath.Join(t.TempDir(), "nilmaps.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.run(true, func(d *data) (any, error) {
		d.Users["u1"] = &user{ID: "u1"}
		d.Sessions["t1"] = session{UserID: "u1"}
		d.Orders["o1"] = &order{ID: "o1"}
		d.Stock["sku1"] = 1
		d.MerchantSessions["mt1"] = merchantSession{MerchantID: "m1"}
		d.Credentials["u1"] = "hash"
		d.PhoneUsers["13800000000"] = "u1"
		return nil, nil
	}); err != nil {
		t.Fatalf("store.run failed on nil maps: %v", err)
	}
}

func TestCartProfileViewAndStaffStatsEnhancements(t *testing.T) {
	s, err := openDemoStore(filepath.Join(t.TempDir(), "enhancements.json"))
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	type meResp struct {
		user
		IsMerchant   bool        `json:"isMerchant"`
		MerchantRole string      `json:"merchantRole,omitempty"`
		MerchantName string      `json:"merchantName,omitempty"`
		OrderCounts  orderCounts `json:"orderCounts"`
		CartCount    int         `json:"cartCount"`
		CartItems    []cartLine  `json:"cartItems"`
	}

	u1 := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	u2 := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]

	// 1. Empty cart returns [] and GET /api/me returns non-nil cartItems [] & zero counts
	emptyCartRec := httptest.NewRecorder()
	emptyCartReq := httptest.NewRequest("GET", "/api/cart", nil)
	emptyCartReq.Header.Set("Authorization", "Bearer "+u1)
	h.ServeHTTP(emptyCartRec, emptyCartReq)
	if emptyCartRec.Code != 200 || strings.TrimSpace(emptyCartRec.Body.String()) != "[]" {
		t.Fatalf("expected empty cart [], got code=%d body=%q", emptyCartRec.Code, emptyCartRec.Body.String())
	}
	initialMe := call[meResp](t, h, u1, "GET", "/api/me", nil, 200)
	if initialMe.CartCount != 0 || initialMe.CartItems == nil || len(initialMe.CartItems) != 0 || initialMe.OrderCounts.Total != 0 {
		t.Fatalf("unexpected initial userProfileView: %+v", initialMe)
	}

	// 2. cartLine.productId and cartLine.category populated on PUT /api/cart/{id} and GET /api/cart
	putLines := call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"qty": 2}, 200)
	if len(putLines) != 1 || putLines[0].ProductID != "strawberry" || putLines[0].Category != "fruit" || putLines[0].Qty != 2 {
		t.Fatalf("PUT /api/cart missing productId/category: %+v", putLines)
	}
	getLines := call[[]cartLine](t, h, u1, "GET", "/api/cart", nil, 200)
	if len(getLines) != 1 || getLines[0].ProductID != "strawberry" || getLines[0].Category != "fruit" {
		t.Fatalf("GET /api/cart missing productId/category: %+v", getLines)
	}

	// 3. editCart negative delta clamp to 0 (no 409 on double-tap '-') and off-shelf SKU removal
	// Decrementing past 0 when qty=2 via delta=-5 clamps to 0 and deletes cleanly
	clamped := call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"delta": -5}, 200)
	if len(clamped) != 0 {
		t.Fatalf("expected cart entry removed when delta brings qty <= 0: %+v", clamped)
	}
	// Double-tap '-' when item is already absent (existing=0, delta=-1) must succeed (200), never 409
	doubleTap := call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"delta": -1}, 200)
	if len(doubleTap) != 0 {
		t.Fatalf("expected empty cart on double-tap '-', got %+v", doubleTap)
	}
	// Setting qty <= 0 on absent SKU also succeeds cleanly
	call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"qty": -2}, 200)

	// Create an on-sale product, add to cart, then take it off-shelf
	onSaleTrue := true
	tempProd := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category: "fruit", Name: "临期测试果", Image: "mango", OnSale: &onSaleTrue,
		SKUs: []sku{{ID: "temp-off-sku", Label: "1盒", Price: 2900, Stock: 5}},
	}, 200)
	call[[]cartLine](t, h, u1, "PUT", "/api/cart/temp-off-sku", map[string]int{"qty": 2}, 200)
	call[[]cartLine](t, h, u1, "PUT", "/api/cart/strawberry-1", map[string]int{"qty": 3}, 200)

	// Take tempProd off-shelf
	onSaleFalse := false
	call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+tempProd.ID, productPayload{
		Category: "fruit", Name: "临期测试果", Image: "mango", OnSale: &onSaleFalse,
		SKUs: []sku{{ID: "temp-off-sku", Label: "1盒", Price: 2900, Stock: 5}},
	}, 200)

	// Incrementing or setting qty > 0 on off-shelf SKU must still return 404
	call[any](t, h, u1, "PUT", "/api/cart/temp-off-sku", map[string]int{"delta": 1}, 404)
	call[any](t, h, u1, "PUT", "/api/cart/temp-off-sku", map[string]int{"qty": 1}, 404)

	// GET /api/me cartCount and cartItems only count active on-sale lines (strawberry-1 qty=3)
	meBeforeClean := call[meResp](t, h, u1, "GET", "/api/me", nil, 200)
	if meBeforeClean.CartCount != 3 || len(meBeforeClean.CartItems) != 1 || meBeforeClean.CartItems[0].SKU != "strawberry-1" {
		t.Fatalf("GET /api/me cartCount/cartItems mismatch with off-shelf item: %+v", meBeforeClean)
	}

	// Removing off-shelf SKU via qty=0 or negative delta <= 0 cleans u.Cart cleanly
	afterRemoveOffShelf := call[[]cartLine](t, h, u1, "PUT", "/api/cart/temp-off-sku", map[string]int{"qty": 0}, 200)
	if len(afterRemoveOffShelf) != 1 || afterRemoveOffShelf[0].SKU != "strawberry-1" {
		t.Fatalf("expected only strawberry-1 remaining after removing off-shelf SKU: %+v", afterRemoveOffShelf)
	}
	meAfterClean := call[meResp](t, h, u1, "GET", "/api/me", nil, 200)
	if slices.ContainsFunc(meAfterClean.Cart, func(e cartEntry) bool { return e.SKU == "temp-off-sku" }) {
		t.Fatalf("off-shelf SKU was not removed from u.Cart: %+v", meAfterClean.Cart)
	}

	// Removing a deleted/nonexistent SKU via negative delta also succeeds cleanly
	call[[]cartLine](t, h, u1, "PUT", "/api/cart/nonexistent-sku", map[string]int{"delta": -1}, 200)

	// 4. GET /api/me orderCounts accuracy & profile mutation endpoints returning buildUserView
	u1Profile := call[meResp](t, h, u1, "GET", "/api/me", nil, 200)
	u2Profile := call[meResp](t, h, u2, "GET", "/api/me", nil, 200)
	_, _ = s.run(true, func(d *data) (any, error) {
		d.Orders["ord-unpaid-1"] = &order{ID: "ord-unpaid-1", UserID: u1Profile.ID, Status: unpaid, Kind: "goods"}
		d.Orders["ord-paid-1"] = &order{ID: "ord-paid-1", UserID: u1Profile.ID, Status: paid, Kind: "goods"}
		d.Orders["ord-paid-2"] = &order{ID: "ord-paid-2", UserID: u1Profile.ID, Status: paid, Kind: "goods"}
		d.Orders["ord-shipped-1"] = &order{ID: "ord-shipped-1", UserID: u1Profile.ID, Status: shipped, Kind: "goods"}
		d.Orders["ord-refunding-1"] = &order{ID: "ord-refunding-1", UserID: u1Profile.ID, Status: refunding, Kind: "goods"}
		d.Orders["ord-completed-1"] = &order{ID: "ord-completed-1", UserID: u1Profile.ID, Status: completed, Kind: "goods"}
		d.Orders["ord-other-user"] = &order{ID: "ord-other-user", UserID: u2Profile.ID, Status: unpaid, Kind: "goods"}
		return nil, nil
	})
	meOrders := call[meResp](t, h, u1, "GET", "/api/me", nil, 200)
	wantCounts := orderCounts{Unpaid: 1, Paid: 2, Shipped: 1, Refunding: 1, Total: 6}
	if meOrders.OrderCounts != wantCounts {
		t.Fatalf("orderCounts mismatch: got %+v want %+v", meOrders.OrderCounts, wantCounts)
	}
	if meOrders.CartCount != 3 || len(meOrders.CartItems) != 1 || meOrders.CartItems[0].ProductID != "strawberry" {
		t.Fatalf("cartCount/cartItems mismatch on GET /api/me: %+v", meOrders)
	}

	// Bind u1 to merchant owner so we verify isMerchant stays true across profile mutations
	bossLogin := call[struct {
		Token string `json:"token"`
	}](t, h, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "Fruit2026!",
	}, 200)
	call[merchantPublic](t, h, bossLogin.Token, "POST", "/api/admin/auth/bind-user", map[string]string{
		"customerToken": u1,
	}, 200)

	// Verify PUT /api/me, POST /api/check-in, POST /api/coupons, POST /api/auth/bind-phone return userProfileView
	putMe := call[meResp](t, h, u1, "PUT", "/api/me", map[string]string{"name": "鲜果店主"}, 200)
	if !putMe.IsMerchant || putMe.OrderCounts != wantCounts || putMe.CartCount != 3 || len(putMe.CartItems) != 1 {
		t.Fatalf("PUT /api/me did not return full userProfileView: %+v", putMe)
	}
	checkedIn := call[meResp](t, h, u1, "POST", "/api/check-in", nil, 200)
	if !checkedIn.IsMerchant || checkedIn.OrderCounts != wantCounts || checkedIn.CartCount != 3 || checkedIn.Points != 10 {
		t.Fatalf("POST /api/check-in did not return full userProfileView: %+v", checkedIn)
	}
	claimed := call[meResp](t, h, u1, "POST", "/api/coupons", map[string]string{"id": "welcome"}, 200)
	if !claimed.IsMerchant || claimed.OrderCounts != wantCounts || claimed.CartCount != 3 {
		t.Fatalf("POST /api/coupons did not return full userProfileView: %+v", claimed)
	}
	claimedDup := call[meResp](t, h, u1, "POST", "/api/coupons", map[string]string{"id": "welcome"}, 200)
	if !claimedDup.IsMerchant || claimedDup.OrderCounts != wantCounts || claimedDup.CartCount != 3 {
		t.Fatalf("duplicate POST /api/coupons did not return full userProfileView: %+v", claimedDup)
	}
	boundPhone := call[meResp](t, h, u1, "POST", "/api/auth/bind-phone", map[string]string{
		"phone": "13700112233", "password": "BindPassword1",
	}, 200)
	if !boundPhone.IsMerchant || boundPhone.OrderCounts != wantCounts || boundPhone.CartCount != 3 || boundPhone.Phone != "13700112233" {
		t.Fatalf("POST /api/auth/bind-phone did not return full userProfileView: %+v", boundPhone)
	}

	// 5. staffStats ignores off-shelf products when computing lowStockCount
	statsBefore := call[map[string]int](t, h, "boss-key", "GET", "/api/admin/stats", nil, 200)
	// tempProd is currently off-shelf with stock=5 (<=10). Put it back on-sale -> lowStockCount must increase by 1.
	call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+tempProd.ID, productPayload{
		Category: "fruit", Name: "临期测试果", Image: "mango", OnSale: &onSaleTrue,
		SKUs: []sku{{ID: "temp-off-sku", Label: "1盒", Price: 2900, Stock: 5}},
	}, 200)
	statsOnSale := call[map[string]int](t, h, "boss-key", "GET", "/api/admin/stats", nil, 200)
	if statsOnSale["lowStockCount"] != statsBefore["lowStockCount"]+1 || statsOnSale["onSaleCount"] != statsBefore["onSaleCount"]+1 {
		t.Fatalf("expected lowStockCount +1 when low-stock product goes on-sale: before=%+v after=%+v", statsBefore, statsOnSale)
	}
	// Take it off-shelf again -> lowStockCount returns to baseline
	call[product](t, h, "boss-key", "PUT", "/api/admin/products/"+tempProd.ID, productPayload{
		Category: "fruit", Name: "临期测试果", Image: "mango", OnSale: &onSaleFalse,
		SKUs: []sku{{ID: "temp-off-sku", Label: "1盒", Price: 2900, Stock: 5}},
	}, 200)
	statsOffAgain := call[map[string]int](t, h, "boss-key", "GET", "/api/admin/stats", nil, 200)
	if statsOffAgain["lowStockCount"] != statsBefore["lowStockCount"] {
		t.Fatalf("off-shelf product still counted in lowStockCount: before=%+v after=%+v", statsBefore, statsOffAgain)
	}
}
