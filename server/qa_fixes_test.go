package main

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/jsonstore"
)

func TestStrictModePaymentAndLuckyDrawTransparency(t *testing.T) {
	path := filepath.Join(t.TempDir(), "strict-qa.json")
	s, err := openStoreWithOptions(path, jsonstore.OpenOptions{
		Demo:     false,
		PresetID: domain.PresetSupermarket,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: false, adminKey: "strict-admin", limiter: newAuthLimiter()}).routes()

	// 1. GET /api/health reports paymentAvailable=false and luckyDrawAvailable=false in strict mode.
	health := call[map[string]any](t, h, "", "GET", "/api/health", nil, 200)
	if health["demo"] != false || health["paymentAvailable"] != false || health["luckyDrawAvailable"] != false {
		t.Fatalf("unexpected strict /api/health flags: %+v", health)
	}

	// 2. GET /api/store reports runtime availability flags and effective enableLuckyDraw=false,
	//    while GET /api/admin/store preserves the stored merchant toggle (true).
	pubStore := call[domain.StorePublicView](t, h, "", "GET", "/api/store", nil, 200)
	if pubStore.DemoMode || pubStore.PaymentAvailable || pubStore.LuckyDrawAvailable {
		t.Fatalf("expected strict mode flags all false, got %+v", pubStore)
	}
	if pubStore.PaymentNotice == "" || pubStore.LuckyDrawNotice == "" {
		t.Fatalf("expected non-empty paymentNotice and luckyDrawNotice, got payment=%q draw=%q", pubStore.PaymentNotice, pubStore.LuckyDrawNotice)
	}
	if pubStore.Storefront.Modules.EnableLuckyDraw {
		t.Fatalf("expected public storefront.modules.enableLuckyDraw=false in strict mode")
	}
	adminStore := call[storeProfile](t, h, "strict-admin", "GET", "/api/admin/store", nil, 200)
	if !adminStore.Storefront.Modules.EnableLuckyDraw {
		t.Fatalf("GET /api/store mutated persisted admin storefront.modules.enableLuckyDraw")
	}

	// 3. Register customer in strict mode (phone auth works without WeChat credentials).
	reg := call[struct {
		Token string `json:"token"`
		User  user   `json:"user"`
	}](t, h, "", "POST", "/api/auth/register", map[string]string{
		"phone": "13800138999", "password": "StrictUser123", "name": "严审顾客",
	}, 200)
	custTok := reg.Token

	// 4. POST /api/draw returns 409 in strict mode.
	drawErr := call[map[string]string](t, h, custTok, "POST", "/api/draw", nil, 409)
	if !strings.Contains(drawErr["error"], "抽奖") {
		t.Fatalf("unexpected strict draw error: %+v", drawErr)
	}

	// 5. Paid order (total > 0) returns 503 upfront without creating an orphaned unpaid order or deducting stock.
	addrs := call[[]address](t, h, custTok, "PUT", "/api/addresses/new", address{
		Name: "严审顾客", Phone: "13800138999", Region: "湖南省 长沙市 岳麓区", Detail: "测试路88号",
	}, 200)
	prodBefore := call[product](t, h, "", "GET", "/api/products/sm-milk", nil, 200)
	stockBefore := prodBefore.SKUs[0].Stock

	orderErr := call[map[string]string](t, h, custTok, "POST", "/api/orders", orderRequest{
		RequestID:      "strict-paid-order-1",
		Kind:           "goods",
		Items:          []cartEntry{{SKU: "sm-milk-1", Qty: 1}},
		AddressID:      addrs[0].ID,
		DeliveryMethod: domain.DeliveryExpress,
	}, 503)
	if !strings.Contains(orderErr["error"], "微信支付尚未开通") {
		t.Fatalf("unexpected strict order error: %+v", orderErr)
	}
	// Privilege pass order (total > 0) is also blocked with 503.
	call[any](t, h, custTok, "POST", "/api/orders", orderRequest{
		RequestID: "strict-pass-order-1",
		Kind:      "pass",
	}, 503)

	// Verify zero orphaned orders and untouched stock.
	ordersAfter := call[[]order](t, h, custTok, "GET", "/api/orders", nil, 200)
	if len(ordersAfter) != 0 {
		t.Fatalf("expected 0 orders after strict 503 rejection, got %d", len(ordersAfter))
	}
	prodAfter := call[product](t, h, "", "GET", "/api/products/sm-milk", nil, 200)
	if prodAfter.SKUs[0].Stock != stockBefore {
		t.Fatalf("stock mutated on rejected strict order: before=%d after=%d", stockBefore, prodAfter.SKUs[0].Stock)
	}

	// 6. Zero-yuan order (fully covered by coupon + pickup) remains allowed and payable in strict mode.
	_, _ = s.run(true, func(d *data) (any, error) {
		u := d.Users[reg.User.ID]
		u.Coupons = append(u.Coupons, coupon{ID: "free-milk-coupon", Title: "免单券", Amount: 1990, Minimum: 1990})
		return nil, nil
	})
	freeOrder := call[order](t, h, custTok, "POST", "/api/orders", orderRequest{
		RequestID:      "strict-free-order-1",
		Kind:           "goods",
		Items:          []cartEntry{{SKU: "sm-milk-1", Qty: 1}},
		DeliveryMethod: domain.DeliveryPickup,
		CouponID:       "free-milk-coupon",
	}, 200)
	if freeOrder.Total != 0 {
		t.Fatalf("expected 0-yuan order, got total=%d", freeOrder.Total)
	}
	paidFree := call[order](t, h, custTok, "POST", "/api/orders/"+freeOrder.ID+"/pay", nil, 200)
	if paidFree.Status != paid {
		t.Fatalf("expected 0-yuan order to pay cleanly in strict mode, got status=%s", paidFree.Status)
	}

	// 7. Defense-in-depth: pre-existing unpaid order with total > 0 still returns 503 on /pay.
	_, _ = s.run(true, func(d *data) (any, error) {
		d.Orders["legacy-unpaid-1"] = &order{
			ID: "legacy-unpaid-1", UserID: reg.User.ID, Kind: "goods", Status: unpaid, Total: 1990,
		}
		return nil, nil
	})
	payErr := call[map[string]string](t, h, custTok, "POST", "/api/orders/legacy-unpaid-1/pay", nil, 503)
	if !strings.Contains(payErr["error"], "微信支付尚未接入") {
		t.Fatalf("unexpected defense-in-depth pay error: %+v", payErr)
	}
}

func TestDemoModeLuckyDrawModuleToggleEnforcement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "demo-draw-toggle.json")
	s, err := openStoreWithOptions(path, jsonstore.OpenOptions{
		Demo:     true,
		PresetID: domain.PresetSupermarket,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	// Initially enabled in demo mode.
	healthBefore := call[map[string]any](t, h, "", "GET", "/api/health", nil, 200)
	if healthBefore["paymentAvailable"] != true || healthBefore["luckyDrawAvailable"] != true {
		t.Fatalf("expected demo health paymentAvailable=true luckyDrawAvailable=true, got %+v", healthBefore)
	}
	storeBefore := call[domain.StorePublicView](t, h, "", "GET", "/api/store", nil, 200)
	if !storeBefore.DemoMode || !storeBefore.PaymentAvailable || !storeBefore.LuckyDrawAvailable || storeBefore.PaymentNotice != "" || storeBefore.LuckyDrawNotice != "" {
		t.Fatalf("unexpected initial demo public store flags: %+v", storeBefore)
	}

	// Admin disables lucky draw module.
	disablePayload := json.RawMessage(`{
		"name": "优鲜生活超市",
		"storefront": {
			"presetId": "supermarket",
			"modules": {
				"enableFlashSale": true,
				"enableGroupBuy": true,
				"enablePointsCheckIn": true,
				"enableLuckyDraw": false,
				"enablePrivilegePass": true,
				"enableReviews": true,
				"enableBusinessCard": true,
				"enableOfficialSite": true,
				"enableInquiries": true
			}
		}
	}`)
	call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", disablePayload, 200)

	healthAfter := call[map[string]any](t, h, "", "GET", "/api/health", nil, 200)
	if healthAfter["paymentAvailable"] != true || healthAfter["luckyDrawAvailable"] != false {
		t.Fatalf("expected health luckyDrawAvailable=false after toggle, got %+v", healthAfter)
	}
	storeAfter := call[domain.StorePublicView](t, h, "", "GET", "/api/store", nil, 200)
	if storeAfter.LuckyDrawAvailable || storeAfter.Storefront.Modules.EnableLuckyDraw || storeAfter.LuckyDrawNotice == "" {
		t.Fatalf("expected public store luckyDrawAvailable=false after toggle, got %+v", storeAfter)
	}

	buyer := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	call[any](t, h, buyer, "POST", "/api/draw", nil, 409)
}

func TestDeliveryTrackSanitizesCustomerNoticeVsAdminDiagnostics(t *testing.T) {
	path := filepath.Join(t.TempDir(), "track-notice.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	// No Kuaidi100 credentials configured.
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	buyer := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	addrs := call[[]address](t, h, buyer, "PUT", "/api/addresses/new", address{
		Name: "物流测试", Phone: "13800138000", Region: "湖南省 长沙市 岳麓区", Detail: "岳麓大道1号",
	}, 200)
	ord := call[order](t, h, buyer, "POST", "/api/orders", orderRequest{
		RequestID:      "track-notice-ord-1",
		Kind:           "goods",
		Items:          []cartEntry{{SKU: "strawberry-1", Qty: 1}},
		AddressID:      addrs[0].ID,
		DeliveryMethod: domain.DeliveryExpress,
	}, 200)
	call[order](t, h, buyer, "POST", "/api/orders/"+ord.ID+"/pay", nil, 200)
	call[order](t, h, "boss-key", "POST", "/api/admin/orders/"+ord.ID+"/ship", map[string]any{
		"method": "express", "carrierCode": "shunfeng", "carrierName": "顺丰速运", "trackingNo": "SF100200300",
	}, 200)

	custTrack := call[domain.DeliveryTrackView](t, h, buyer, "GET", "/api/orders/"+ord.ID+"/delivery", nil, 200)
	if custTrack.Notice != "实时物流暂不可用，以下为门店发货记录" {
		t.Fatalf("unexpected customer track notice: %q", custTrack.Notice)
	}
	if strings.Contains(custTrack.Notice, "KUAIDI100") {
		t.Fatalf("customer track notice leaked env var names: %q", custTrack.Notice)
	}

	adminTrack := call[domain.DeliveryTrackView](t, h, "boss-key", "GET", "/api/admin/orders/"+ord.ID+"/delivery", nil, 200)
	if !strings.Contains(adminTrack.Notice, "KUAIDI100_KEY") || !strings.Contains(adminTrack.Notice, "KUAIDI100_CUSTOMER") {
		t.Fatalf("expected admin track notice to keep operator env var diagnostics, got %q", adminTrack.Notice)
	}
}

func TestPresetCopyDynamicDeliveryThresholdsAndTumblerImage(t *testing.T) {
	// 1. F07: general_retail preset gr-tumbler uses "tumbler" image.
	grTpl := repository.CatalogTemplateForPreset(domain.PresetGeneralRetail)
	foundTumbler := false
	for _, p := range grTpl.Products {
		if p.ID == "gr-tumbler" {
			foundTumbler = true
			if p.Image != "tumbler" {
				t.Fatalf("gr-tumbler image = %q, want %q", p.Image, "tumbler")
			}
		}
	}
	if !foundTumbler {
		t.Fatal("gr-tumbler product not found in general_retail template")
	}

	// 2. F06 & C03: Supermarket & General Retail preset specs/configs contain no hardcoded thresholds or unconditioned 30-min promises.
	smSpec := domain.GetPresetSpec(domain.PresetSupermarket)
	for label, text := range map[string]string{
		"supermarket.DefaultNotice":       smSpec.DefaultNotice,
		"supermarket.Description":         smSpec.Description,
		"supermarket.HeroBadge":           smSpec.Storefront.Theme.HeroBadge,
		"supermarket.HeroSubtitle":        smSpec.Storefront.Theme.HeroSubtitle,
		"supermarket.EmptyShippingTip":    smSpec.Storefront.Terminology.EmptyShippingTip,
		"supermarket.Promise[1].Desc":     smSpec.Storefront.Theme.Promises[1].Desc,
		"general_retail.DefaultNotice":    domain.GetPresetSpec(domain.PresetGeneralRetail).DefaultNotice,
		"general_retail.HeroSubtitle":     domain.GetPresetSpec(domain.PresetGeneralRetail).Storefront.Theme.HeroSubtitle,
		"general_retail.EmptyShippingTip": domain.GetPresetSpec(domain.PresetGeneralRetail).Storefront.Terminology.EmptyShippingTip,
	} {
		for _, forbidden := range []string{"30 分钟极速达", "30分钟达", "同城 30 分钟", "满 ¥59", "满 ¥88", "满 ¥99"} {
			if strings.Contains(text, forbidden) {
				t.Fatalf("%s contains forbidden hardcoded copy %q: %q", label, forbidden, text)
			}
		}
	}

	// 3. Updating DeliveryConfig thresholds dynamically reflects in public store DeliverySummary & EmptyShippingTip,
	//    while Notice/HeroSubtitle never advertise stale ¥59.
	path := filepath.Join(t.TempDir(), "dynamic-thresholds.json")
	s, err := openStoreWithOptions(path, jsonstore.OpenOptions{
		Demo:     true,
		PresetID: domain.PresetSupermarket,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key", limiter: newAuthLimiter()}).routes()

	call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", map[string]any{
		"name":   "优鲜生活超市",
		"notice": smSpec.DefaultNotice,
		"deliveryConfig": map[string]any{
			"configured":           true,
			"localEnabled":         true,
			"localMinOrder":        2900,
			"localBaseFee":         500,
			"localFreeThreshold":   7900,
			"localMaxRadiusKm":     5,
			"localBaseDistanceKm":  3,
			"localExtraFeePerKm":   200,
			"pickupEnabled":        true,
			"expressEnabled":       true,
			"expressBaseFee":       800,
			"expressFreeThreshold": 11900,
		},
	}, 200)

	pub := call[domain.StorePublicView](t, h, "", "GET", "/api/store", nil, 200)
	if strings.Contains(pub.Notice, "¥59") || strings.Contains(pub.Storefront.Theme.HeroSubtitle, "¥59") {
		t.Fatalf("stale ¥59 leaked in notice=%q or heroSubtitle=%q", pub.Notice, pub.Storefront.Theme.HeroSubtitle)
	}
	if !strings.Contains(pub.DeliverySummary, "¥79") || !strings.Contains(pub.DeliverySummary, "¥119") {
		t.Fatalf("deliverySummary did not reflect updated thresholds: %q", pub.DeliverySummary)
	}
	if !strings.Contains(pub.Storefront.Terminology.EmptyShippingTip, "¥79") || !strings.Contains(pub.Storefront.Terminology.EmptyShippingTip, "¥119") {
		t.Fatalf("emptyShippingTip did not track updated thresholds: %q", pub.Storefront.Terminology.EmptyShippingTip)
	}

	// 4. Legacy persisted hardcoded default notice/heroSubtitle is transparently upgraded without overwriting custom merchant copy.
	_, _ = s.run(true, func(d *data) (any, error) {
		d.Store.Notice = "同城满 ¥59 免配送费 · 30 分钟极速达 · 正品保障破损包赔"
		d.Store.Storefront.Theme.HeroSubtitle = "乳品烘焙、酒水饮料、米面粮油与日用百货，同城满 ¥59 免配送费"
		return nil, nil
	})
	migrated := call[domain.StorePublicView](t, h, "", "GET", "/api/store", nil, 200)
	if strings.Contains(migrated.Notice, "¥59") || strings.Contains(migrated.Notice, "30 分钟极速达") {
		t.Fatalf("legacy default notice was not upgraded: %q", migrated.Notice)
	}
	if strings.Contains(migrated.Storefront.Theme.HeroSubtitle, "¥59") {
		t.Fatalf("legacy default heroSubtitle was not upgraded: %q", migrated.Storefront.Theme.HeroSubtitle)
	}

	// Custom merchant notice is preserved untouched.
	customSaved := call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", map[string]any{
		"name":   "优鲜生活超市",
		"notice": "周三会员日满49减10",
	}, 200)
	if customSaved.Notice != "周三会员日满49减10" {
		t.Fatalf("custom merchant notice was overwritten: %q", customSaved.Notice)
	}
}
