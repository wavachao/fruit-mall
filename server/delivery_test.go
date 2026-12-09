package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"fruitmall/internal/app"
	"fruitmall/internal/config"
	"fruitmall/internal/domain"
)

func req(t *testing.T, h http.Handler, method, path, token string, body any) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	r := httptest.NewRequest(method, path, &buf)
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec.Code, rec.Body.Bytes()
}

func decode[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode %T from %s: %v", out, string(raw), err)
	}
	return out
}

func TestDeliveryAllThreeModesAndRealIntegrations(t *testing.T) {
	// Mock external endpoints (Tencent LBS + Kuaidi100 + WeChat Instant Delivery & Shipping Upload)
	var wechatUploadCalls int
	extSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/sns/jscode2session":
			_ = json.NewEncoder(w).Encode(map[string]any{"openid": "openid-delivery-1"})
		case "/ws/geocoder/v1/":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": 0,
				"result": map[string]any{
					"location": map[string]any{"lat": 22.5431, "lng": 114.0579},
				},
			})
		case "/ws/distance/v1/matrix":
			to := r.URL.Query().Get("to")
			dist := 4200 // 4.2 km (within 5km max, > 3km base -> +2km extra fee)
			if to == "28.350000,113.100000" {
				dist = 9500 // 9.5 km (out of 5km radius)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": 0,
				"result": map[string]any{
					"rows": []any{map[string]any{"elements": []any{map[string]any{"distance": dist}}}},
				},
			})
		case "/poll/query.do":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"message": "ok",
				"status":  "200",
				"state":   "5",
				"data": []map[string]any{
					{"ftime": "2026-12-09 15:00:00", "status": "派件", "context": "顺丰小哥正在为您派送", "areaName": "湖南长沙"},
				},
			})
		case "/cgi-bin/stable_token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "wx-tok-live", "expires_in": 7200})
		case "/cgi-bin/express/local/business/order/pre_add":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"resultcode": 0, "fee": 9.0, "distance": 4200, "dispatch_duration": 38, "delivery_token": "dtok-live",
			})
		case "/cgi-bin/express/local/business/order/add":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"resultcode": 0, "fee": 9.0, "waybill_id": "WB-SFTC-888", "distance": 4200, "dispatch_duration": 38,
			})
		case "/cgi-bin/express/local/business/order/get":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"resultcode": 0, "order_status": 301, "rider_name": "刘骑手", "rider_phone": "13911112222",
			})
		case "/cgi-bin/express/local/business/order/cancel":
			_ = json.NewEncoder(w).Encode(map[string]any{"resultcode": 0})
		case "/wxa/sec/order/upload_shipping_info":
			wechatUploadCalls++
			_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 0, "errmsg": "ok"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer extSrv.Close()

	cfg := config.Config{
		DataPath:                   filepath.Join(t.TempDir(), "store.json"),
		Demo:                       true,
		AdminKey:                   "test-admin-key",
		BossUser:                   "boss",
		BossPass:                   "BossPass123!",
		WeChatAppID:                "wx-appid-1",
		WeChatSecret:               "wx-secret-1",
		WeChatAPIBase:              extSrv.URL,
		WeChatInstantShopID:        "shop-001",
		WeChatInstantAppSecret:     "instant-sec-001",
		WeChatInstantDeliveryID:    "SFTC",
		WeChatInstantProviders:     []string{"SFTC", "DADA"},
		WeChatInstantCallbackToken: "cb-tok-001",
		WeChatUploadShipping:       true,
		Kuaidi100Key:               "kd-key",
		Kuaidi100Customer:          "kd-cust",
		Kuaidi100APIBase:           extSrv.URL,
		TencentMapKey:              "lbs-key",
		TencentMapAPIBase:          extSrv.URL,
	}
	extURL, _ := url.Parse(extSrv.URL)
	rewriteClient := &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			cp := r.Clone(r.Context())
			cp.URL.Scheme = extURL.Scheme
			cp.URL.Host = extURL.Host
			return extSrv.Client().Transport.RoundTrip(cp)
		}),
	}
	application, err := app.New(cfg, nil, rewriteClient)
	if err != nil {
		t.Fatalf("app.New error = %v", err)
	}
	h := application.Handler

	// 1. Login admin & configure store coordinates + delivery rules
	status, adminLogin := req(t, h, http.MethodPost, "/api/admin/auth/login", "", map[string]any{
		"username": "boss", "password": "BossPass123!",
	})
	if status != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", status, adminLogin)
	}
	adminTok := decode[struct{ Token string `json:"token"` }](t, adminLogin).Token

	status, capBody := req(t, h, http.MethodGet, "/api/admin/delivery/capabilities", adminTok, nil)
	if status != http.StatusOK {
		t.Fatalf("capabilities failed: %d %s", status, capBody)
	}
	caps := decode[domain.DeliveryCapabilities](t, capBody)
	if !caps.WeChatInstantReady || !caps.Kuaidi100Ready || !caps.TencentLBSReady || !caps.WeChatShippingUploadReady {
		t.Fatalf("expected all integrations ready, got %+v", caps)
	}

	status, _ = req(t, h, http.MethodPut, "/api/admin/store", adminTok, map[string]any{
		"name":      "鲜果集旗舰店",
		"phone":     "13800009999",
		"address":   "湖南省长沙市岳麓区梅溪湖步步高",
		"latitude":  "28.228209",
		"longitude": "112.938814",
		"deliveryConfig": map[string]any{
			"configured":           true,
			"localEnabled":         true,
			"localMinOrder":        2900,
			"localBaseFee":         500,
			"localFreeThreshold":   9900,
			"localMaxRadiusKm":     5.0,
			"localBaseDistanceKm":  3.0,
			"localExtraFeePerKm":   200,
			"pickupEnabled":        true,
			"pickupNote":           "凭 6 位码到前台取货",
			"expressEnabled":       true,
			"expressBaseFee":       800,
			"expressFreeThreshold": 9900,
			"timeSlots":            []string{"尽快送达", "明日 16:00-18:00"},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("update store failed: %d", status)
	}

	// 2. Customer session & addresses (near 4.2km & far 9.5km)
	status, sessBody := req(t, h, http.MethodPost, "/api/session", "", map[string]any{"code": "demo-delivery-user"})
	if status != http.StatusOK {
		t.Fatalf("customer session failed: %d", status)
	}
	custTok := decode[struct{ Token string `json:"token"` }](t, sessBody).Token

	status, addr1Body := req(t, h, http.MethodPut, "/api/addresses/new", custTok, map[string]any{
		"name": "陈小姐", "phone": "13800138001", "region": "湖南省 长沙市 岳麓区", "detail": "梅溪湖金茂府 3 栋",
		"latitude": 28.245, "longitude": 112.960, "default": true,
	})
	if status != http.StatusOK {
		t.Fatalf("save near address failed: %d %s", status, addr1Body)
	}
	addrs := decode[[]domain.Address](t, addr1Body)
	nearAddrID := addrs[0].ID

	status, addr2Body := req(t, h, http.MethodPut, "/api/addresses/new", custTok, map[string]any{
		"name": "陈小姐", "phone": "13800138001", "region": "湖南省 长沙市 星沙", "detail": "远处小区 9 栋",
		"latitude": 28.350, "longitude": 113.100,
	})
	if status != http.StatusOK {
		t.Fatalf("save far address failed: %d", status)
	}
	addrs = decode[[]domain.Address](t, addr2Body)
	farAddrID := addrs[1].ID

	// --- MODE 1: PICKUP (到店自提) ---
	status, pickupOrderBody := req(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"requestId":      "req-pickup-001",
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"deliveryMethod": "pickup",
		"deliverySlot":   "明日 16:00-18:00",
		"pickupPhone":    "13800138001",
	})
	if status != http.StatusOK {
		t.Fatalf("create pickup order failed: %d %s", status, pickupOrderBody)
	}
	pickupOrder := decode[domain.Order](t, pickupOrderBody)
	if pickupOrder.Freight != 0 || pickupOrder.Delivery == nil || pickupOrder.Delivery.Method != domain.DeliveryPickup {
		t.Fatalf("unexpected pickup order: %+v", pickupOrder)
	}

	status, paidPickupBody := req(t, h, http.MethodPost, "/api/orders/"+pickupOrder.ID+"/pay", custTok, map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("pay pickup order failed: %d", status)
	}
	paidPickup := decode[domain.Order](t, paidPickupBody)
	if len(paidPickup.Delivery.PickupCode) != 6 {
		t.Fatalf("expected 6-digit pickup code on pay, got %q", paidPickup.Delivery.PickupCode)
	}
	// Wrong code rejected
	status, _ = req(t, h, http.MethodPost, "/api/admin/orders/"+pickupOrder.ID+"/verify-pickup", adminTok, map[string]any{"pickupCode": "000000"})
	if status != http.StatusBadRequest {
		t.Fatalf("wrong pickup code should return 400, got %d", status)
	}
	// Correct code completes order
	status, verifiedBody := req(t, h, http.MethodPost, "/api/admin/orders/"+pickupOrder.ID+"/verify-pickup", adminTok, map[string]any{"pickupCode": paidPickup.Delivery.PickupCode})
	if status != http.StatusOK {
		t.Fatalf("verify pickup failed: %d %s", status, verifiedBody)
	}
	verified := decode[domain.Order](t, verifiedBody)
	if verified.Status != domain.OrderCompleted || verified.Delivery.Status != domain.DeliveryStatusDelivered {
		t.Fatalf("unexpected verified pickup order: %+v", verified)
	}

	// --- MODE 2: LOCAL DELIVERY (同城配送 + 腾讯算距 + 微信即时配送 + 回调 + 门店自配) ---
	// 2a. Out-of-radius rejected
	status, farQuoteBody := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"addressId":      farAddrID,
		"deliveryMethod": "local",
	})
	if status != http.StatusConflict {
		t.Fatalf("out-of-radius quote should return 409, got %d %s", status, farQuoteBody)
	}

	// 2b. Near 4.2km -> base ¥5 + ceil(4.2-3.0)=2km * ¥2 = ¥9 (900 fen)
	status, localOrderBody := req(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"requestId":      "req-local-001",
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}}, // ¥39.90 >= ¥29 min
		"addressId":      nearAddrID,
		"deliveryMethod": "local",
		"deliverySlot":   "尽快送达",
	})
	if status != http.StatusOK {
		t.Fatalf("create local order failed: %d %s", status, localOrderBody)
	}
	localOrder := decode[domain.Order](t, localOrderBody)
	if localOrder.Freight != 900 || localOrder.Delivery.DistanceM != 4200 || localOrder.Delivery.DistanceSource != "tencent_lbs" {
		t.Fatalf("expected 900 fen freight at 4200m via tencent_lbs, got freight=%d del=%+v", localOrder.Freight, localOrder.Delivery)
	}
	status, _ = req(t, h, http.MethodPost, "/api/orders/"+localOrder.ID+"/pay", custTok, map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("pay local order failed: %d", status)
	}

	// 2c. Pre-quote WeChat Instant Delivery
	status, preQuoteBody := req(t, h, http.MethodPost, "/api/admin/orders/"+localOrder.ID+"/delivery/quote", adminTok, map[string]any{"deliveryId": "SFTC"})
	if status != http.StatusOK {
		t.Fatalf("instant pre-quote failed: %d %s", status, preQuoteBody)
	}
	est := decode[domain.DeliveryQuoteEstimate](t, preQuoteBody)
	if est.Fee != 900 || est.DeliveryID != "SFTC" {
		t.Fatalf("unexpected pre-quote: %+v", est)
	}

	// 2d. Dispatch via WeChat Instant Delivery
	status, dispatchedBody := req(t, h, http.MethodPost, "/api/admin/orders/"+localOrder.ID+"/ship", adminTok, map[string]any{
		"method": "local", "provider": "wechat_instant", "deliveryId": "SFTC", "cargoWeightG": 1200,
	})
	if status != http.StatusOK {
		t.Fatalf("wechat instant ship failed: %d %s", status, dispatchedBody)
	}
	dispatched := decode[domain.Order](t, dispatchedBody)
	if dispatched.Status != domain.OrderShipped || dispatched.Delivery.ExternalOrderID != "WB-SFTC-888" {
		t.Fatalf("unexpected instant dispatched order: %+v", dispatched)
	}

	// 2e. Signed WeChat Instant Delivery webhook callback (order_status=302 delivered)
	signSum := sha1.Sum([]byte("shop-001" + localOrder.ID + "instant-sec-001"))
	status, cbBody := req(t, h, http.MethodPost, "/api/webhooks/wechat/instant-delivery", "", map[string]any{
		"shopid":        "shop-001",
		"shop_order_id": localOrder.ID,
		"waybill_id":    "WB-SFTC-888",
		"order_status":  302,
		"action_msg":    "已安全送达",
		"delivery_sign": hex.EncodeToString(signSum[:]),
		"agent":         map[string]any{"name": "刘骑手", "phone": "13911112222"},
	})
	if status != http.StatusOK {
		t.Fatalf("webhook callback failed: %d %s", status, cbBody)
	}
	status, afterCbBody := req(t, h, http.MethodGet, "/api/orders/"+localOrder.ID, custTok, nil)
	if status != http.StatusOK {
		t.Fatalf("get local order after callback failed: %d", status)
	}
	afterCb := decode[domain.Order](t, afterCbBody)
	if afterCb.Delivery.Status != domain.DeliveryStatusDelivered || afterCb.Delivery.RiderName != "刘骑手" {
		t.Fatalf("expected callback to update rider & delivered status, got %+v", afterCb.Delivery)
	}

	// --- MODE 3: EXPRESS (全国快递 + 快递100 实时轨迹) ---
	status, expOrderBody := req(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"requestId":      "req-express-001",
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"addressId":      farAddrID, // Express has no distance radius limit
		"deliveryMethod": "express",
	})
	if status != http.StatusOK {
		t.Fatalf("create express order failed: %d %s", status, expOrderBody)
	}
	expOrder := decode[domain.Order](t, expOrderBody)
	if expOrder.Freight != 800 {
		t.Fatalf("expected express freight 800, got %d", expOrder.Freight)
	}
	status, _ = req(t, h, http.MethodPost, "/api/orders/"+expOrder.ID+"/pay", custTok, map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("pay express order failed: %d", status)
	}
	status, shippedExpBody := req(t, h, http.MethodPost, "/api/admin/orders/"+expOrder.ID+"/ship", adminTok, map[string]any{
		"method": "express", "carrierCode": "shunfeng", "carrierName": "顺丰速运", "trackingNo": "SF999888777",
	})
	if status != http.StatusOK {
		t.Fatalf("ship express order failed: %d %s", status, shippedExpBody)
	}
	shippedExp := decode[domain.Order](t, shippedExpBody)
	if shippedExp.Delivery.CarrierCode != "shunfeng" || shippedExp.Delivery.TrackingNo != "SF999888777" {
		t.Fatalf("unexpected express delivery info: %+v", shippedExp.Delivery)
	}

	// Customer queries real Kuaidi100 tracking
	status, trackBody := req(t, h, http.MethodGet, "/api/orders/"+expOrder.ID+"/delivery?refresh=1", custTok, nil)
	if status != http.StatusOK {
		t.Fatalf("customer track query failed: %d %s", status, trackBody)
	}
	track := decode[domain.DeliveryTrackView](t, trackBody)
	if track.Source != "kuaidi100" || len(track.LiveTraces) != 1 || track.LiveTraces[0].Title != "派件" {
		t.Fatalf("unexpected kuaidi100 track view: %+v", track)
	}
	if wechatUploadCalls < 2 {
		t.Fatalf("expected WeChat upload_shipping_info to be invoked on shipments, calls=%d", wechatUploadCalls)
	}

	// FM-01 with LBS configured: editing text on a geocoded address re-geocodes to new coordinates.
	status, reGeoBody := req(t, h, http.MethodPut, "/api/addresses/"+nearAddrID, custTok, map[string]any{
		"name": "陈小姐", "phone": "13800138001", "region": "广东省 深圳市 南山区", "detail": "科技园 1 号",
		"latitude": 28.245, "longitude": 112.960, "default": true,
	})
	if status != http.StatusOK {
		t.Fatalf("re-geocode address edit failed: %d %s", status, reGeoBody)
	}
	reGeoAddrs := decode[[]domain.Address](t, reGeoBody)
	if reGeoAddrs[0].Latitude != 22.5431 || reGeoAddrs[0].Longitude != 114.0579 {
		t.Fatalf("expected LBS re-geocoded coords (22.5431, 114.0579), got (%v, %v)", reGeoAddrs[0].Latitude, reGeoAddrs[0].Longitude)
	}
}

func TestDeliveryGuardsFM01ToFM04(t *testing.T) {
	// Run WITHOUT Tencent LBS configured to exercise FM-01 stale-coord clearing and FM-02 unknown-distance blocking.
	cfg := config.Config{
		DataPath: filepath.Join(t.TempDir(), "store-guards.json"),
		Demo:     true,
		AdminKey: "test-admin-key",
		BossUser: "boss",
		BossPass: "BossPass123!",
	}
	application, err := app.New(cfg, nil, nil)
	if err != nil {
		t.Fatalf("app.New error = %v", err)
	}
	h := application.Handler

	// Login merchant & configure store coords + 5km local radius + test timeSlots.
	status, adminLogin := req(t, h, http.MethodPost, "/api/admin/auth/login", "", map[string]any{
		"username": "boss", "password": "BossPass123!",
	})
	if status != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", status, adminLogin)
	}
	adminTok := decode[struct{ Token string `json:"token"` }](t, adminLogin).Token

	status, body := req(t, h, http.MethodPut, "/api/admin/store", adminTok, map[string]any{
		"name":      "鲜果集旗舰店",
		"phone":     "13800009999",
		"address":   "湖南省长沙市岳麓区梅溪湖步步高",
		"latitude":  "28.228209",
		"longitude": "112.938814",
		"deliveryConfig": map[string]any{
			"configured":           true,
			"localEnabled":         true,
			"localMinOrder":        2900,
			"localBaseFee":         500,
			"localFreeThreshold":   9900,
			"localMaxRadiusKm":     5.0,
			"localBaseDistanceKm":  3.0,
			"localExtraFeePerKm":   200,
			"pickupEnabled":        true,
			"pickupNote":           "到店后请向店员出示订单中的 6 位自提核销码",
			"expressEnabled":       true,
			"expressBaseFee":       800,
			"expressFreeThreshold": 9900,
			"timeSlots":            []string{"尽快送达", "今日上午 00:00–00:01", "明日 16:00-18:00"},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("update store failed: %d %s", status, body)
	}

	status, sessBody := req(t, h, http.MethodPost, "/api/session", "", map[string]any{"code": "local-demo"})
	if status != http.StatusOK {
		t.Fatalf("customer session failed: %d %s", status, sessBody)
	}
	custTok := decode[struct{ Token string `json:"token"` }](t, sessBody).Token

	// --- FM-01: Save Changsha address with coords -> toggle default preserves coords -> edit to Shenzhen clears stale coords ---
	status, addrBody := req(t, h, http.MethodPut, "/api/addresses/new", custTok, map[string]any{
		"name": "测试员", "phone": "13800138001", "region": "湖南省 长沙市 岳麓区", "detail": "梅溪湖金茂府 3 栋",
		"latitude": 28.245, "longitude": 112.960, "default": false,
	})
	if status != http.StatusOK {
		t.Fatalf("create Changsha address failed: %d %s", status, addrBody)
	}
	addrs := decode[[]domain.Address](t, addrBody)
	addrID := addrs[0].ID

	// Toggling default without changing region/detail preserves existing coordinates (even if lat/lng omitted).
	status, toggleBody := req(t, h, http.MethodPut, "/api/addresses/"+addrID, custTok, map[string]any{
		"name": "测试员", "phone": "13800138001", "region": "湖南省 长沙市 岳麓区", "detail": "梅溪湖金茂府 3 栋",
		"latitude": 28.245, "longitude": 112.960, "default": true,
	})
	if status != http.StatusOK {
		t.Fatalf("toggle default failed: %d %s", status, toggleBody)
	}
	addrs = decode[[]domain.Address](t, toggleBody)
	if addrs[0].Latitude != 28.245 || addrs[0].Longitude != 112.960 {
		t.Fatalf("expected coords preserved on default toggle, got (%v, %v)", addrs[0].Latitude, addrs[0].Longitude)
	}
	status, toggleOmitBody := req(t, h, http.MethodPut, "/api/addresses/"+addrID, custTok, map[string]any{
		"name": "测试员", "phone": "13800138001", "region": "湖南省 长沙市 岳麓区", "detail": "梅溪湖金茂府 3 栋",
		"default": false,
	})
	if status != http.StatusOK {
		t.Fatalf("toggle default (omitting coords) failed: %d %s", status, toggleOmitBody)
	}
	addrs = decode[[]domain.Address](t, toggleOmitBody)
	if addrs[0].Latitude != 28.245 || addrs[0].Longitude != 112.960 {
		t.Fatalf("expected coords preserved when toggling default with omitted lat/lng, got (%v, %v)", addrs[0].Latitude, addrs[0].Longitude)
	}

	// Edit region/detail to Shenzhen while still submitting stale Changsha coords (without LBS).
	status, editedBody := req(t, h, http.MethodPut, "/api/addresses/"+addrID, custTok, map[string]any{
		"name": "测试员", "phone": "13800138001", "region": "广东省 深圳市 南山区", "detail": "科技园南区 8 号",
		"latitude": 28.245, "longitude": 112.960, "default": true,
	})
	if status != http.StatusOK {
		t.Fatalf("edit address to Shenzhen failed: %d %s", status, editedBody)
	}
	addrs = decode[[]domain.Address](t, editedBody)
	if addrs[0].Latitude != 0 || addrs[0].Longitude != 0 {
		t.Fatalf("FM-01 failed: expected stale coords cleared to (0, 0), got (%v, %v)", addrs[0].Latitude, addrs[0].Longitude)
	}

	// --- FM-02: Local quote & order with uncomputable distance (0,0) must return 409 when 5km radius is set ---
	status, quoteBody := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"addressId":      addrID,
		"deliveryMethod": "local",
	})
	if status != http.StatusConflict {
		t.Fatalf("FM-02 quote expected 409 for uncomputable distance, got %d %s", status, quoteBody)
	}
	status, orderBody := req(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"requestId":      "req-fm02-local-001",
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"addressId":      addrID,
		"deliveryMethod": "local",
	})
	if status != http.StatusConflict {
		t.Fatalf("FM-02 order expected 409 for uncomputable distance, got %d %s", status, orderBody)
	}

	// Quote without addressId should NOT block checkout initial subtotal rendering.
	status, noAddrQuote := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"deliveryMethod": "local",
	})
	if status != http.StatusOK {
		t.Fatalf("FM-02 quote without addressId expected 200, got %d %s", status, noAddrQuote)
	}

	// Manual Shenzhen address created without coords is also rejected for local delivery.
	status, szBody := req(t, h, http.MethodPut, "/api/addresses/new", custTok, map[string]any{
		"name": "深圳顾客", "phone": "13800138002", "region": "广东省 深圳市 龙岗区", "detail": "示范街道示范路28号",
	})
	if status != http.StatusOK {
		t.Fatalf("create manual Shenzhen address failed: %d %s", status, szBody)
	}
	addrs = decode[[]domain.Address](t, szBody)
	szAddrID := addrs[1].ID
	status, szQuote := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"addressId":      szAddrID,
		"deliveryMethod": "local",
	})
	if status != http.StatusConflict {
		t.Fatalf("FM-02 manual Shenzhen address expected 409, got %d %s", status, szQuote)
	}

	// --- FM-04: Unconfigured slot (400) & expired same-day slot (409) on both local and pickup ---
	// Save a valid nearby Changsha address for local slot testing.
	status, nearBody := req(t, h, http.MethodPut, "/api/addresses/new", custTok, map[string]any{
		"name": "本地顾客", "phone": "13800138003", "region": "湖南省 长沙市 岳麓区", "detail": "梅溪湖步步高旁",
		"latitude": 28.229, "longitude": 112.939,
	})
	if status != http.StatusOK {
		t.Fatalf("create near address failed: %d %s", status, nearBody)
	}
	addrs = decode[[]domain.Address](t, nearBody)
	nearAddrID := addrs[2].ID

	for _, tc := range []struct {
		method    string
		addressID string
	}{
		{method: "local", addressID: nearAddrID},
		{method: "pickup", addressID: ""},
	} {
		// Unconfigured slot -> 400
		status, badSlotBody := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
			"kind":           "goods",
			"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
			"addressId":      tc.addressID,
			"deliveryMethod": tc.method,
			"deliverySlot":   "任意未配置时段",
		})
		if status != http.StatusBadRequest {
			t.Fatalf("FM-04 %s unconfigured slot expected 400, got %d %s", tc.method, status, badSlotBody)
		}

		// Expired same-day slot ("今日上午 00:00–00:01") -> 409
		status, expSlotBody := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
			"kind":           "goods",
			"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
			"addressId":      tc.addressID,
			"deliveryMethod": tc.method,
			"deliverySlot":   "今日上午 00:00–00:01",
		})
		if status != http.StatusConflict {
			t.Fatalf("FM-04 %s expired slot expected 409, got %d %s", tc.method, status, expSlotBody)
		}
	}

	// Express ignores deliverySlot and clears it.
	status, expQuoteBody := req(t, h, http.MethodPost, "/api/quote", custTok, map[string]any{
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"addressId":      szAddrID,
		"deliveryMethod": "express",
		"deliverySlot":   "任意未配置时段",
	})
	if status != http.StatusOK {
		t.Fatalf("express quote with slot should succeed, got %d %s", status, expQuoteBody)
	}
	expQuote := decode[domain.Order](t, expQuoteBody)
	if expQuote.Delivery == nil || expQuote.Delivery.Slot != "" {
		t.Fatalf("expected express delivery slot cleared, got %+v", expQuote.Delivery)
	}

	// --- FM-03: Shipping a paid pickup order as express/local returns 409 and preserves pickup state ---
	status, pickupOrderBody := req(t, h, http.MethodPost, "/api/orders", custTok, map[string]any{
		"requestId":      "req-fm03-pickup-001",
		"kind":           "goods",
		"items":          []map[string]any{{"sku": "strawberry-1", "qty": 1}},
		"deliveryMethod": "pickup",
		"deliverySlot":   "明日 16:00-18:00",
		"pickupPhone":    "13800138001",
	})
	if status != http.StatusOK {
		t.Fatalf("create pickup order failed: %d %s", status, pickupOrderBody)
	}
	pickupOrder := decode[domain.Order](t, pickupOrderBody)

	status, payBody := req(t, h, http.MethodPost, "/api/orders/"+pickupOrder.ID+"/pay", custTok, map[string]any{})
	if status != http.StatusOK {
		t.Fatalf("pay pickup order failed: %d %s", status, payBody)
	}

	status, switchExpBody := req(t, h, http.MethodPost, "/api/admin/orders/"+pickupOrder.ID+"/ship", adminTok, map[string]any{
		"method": "express", "carrierCode": "shunfeng", "trackingNo": "SF123456789",
	})
	if status != http.StatusConflict {
		t.Fatalf("FM-03 expected 409 when shipping pickup order as express, got %d %s", status, switchExpBody)
	}
	if !strings.Contains(string(switchExpBody), "到店自提") || !strings.Contains(string(switchExpBody), "全国快递") {
		t.Fatalf("FM-03 unexpected error message: %s", switchExpBody)
	}

	status, switchLocalBody := req(t, h, http.MethodPost, "/api/admin/orders/"+pickupOrder.ID+"/ship", adminTok, map[string]any{
		"method": "local", "provider": "self", "riderName": "张师傅",
	})
	if status != http.StatusConflict {
		t.Fatalf("FM-03 expected 409 when shipping pickup order as local, got %d %s", status, switchLocalBody)
	}

	// Verify order remains paid & pickup (unshipped).
	status, checkOrderBody := req(t, h, http.MethodGet, "/api/orders/"+pickupOrder.ID, custTok, nil)
	if status != http.StatusOK {
		t.Fatalf("get pickup order failed: %d %s", status, checkOrderBody)
	}
	checked := decode[domain.Order](t, checkOrderBody)
	if checked.Status != domain.OrderPaid || checked.Delivery == nil || checked.Delivery.Method != domain.DeliveryPickup || checked.Tracking != "" {
		t.Fatalf("FM-03 expected order unchanged as paid pickup, got status=%s tracking=%q del=%+v", checked.Status, checked.Tracking, checked.Delivery)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
