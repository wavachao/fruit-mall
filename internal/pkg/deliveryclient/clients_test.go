package deliveryclient

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fruitmall/internal/domain"
)

func TestTencentLBSMatrixGeocodeAndFallback(t *testing.T) {
	var seenMatrixSig, seenGeoSig string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ws/distance/v1/matrix":
			seenMatrixSig = r.URL.Query().Get("sig")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": 0,
				"result": map[string]any{
					"rows": []any{
						map[string]any{"elements": []any{map[string]any{"distance": 3650}}},
					},
				},
			})
		case "/ws/geocoder/v1/":
			seenGeoSig = r.URL.Query().Get("sig")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"status": 0,
				"result": map[string]any{
					"location": map[string]any{"lat": 28.235, "lng": 112.945},
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewTencentLBSClient(srv.URL, "TEST-KEY", "TEST-SK", srv.Client())
	dist, src := client.DistanceMeters(context.Background(), 28.228, 112.938, 28.250, 112.960)
	if src != "tencent_lbs" || dist != 3650 {
		t.Fatalf("DistanceMeters = (%d, %q), want (3650, tencent_lbs)", dist, src)
	}
	if len(seenMatrixSig) != 32 {
		t.Fatalf("expected 32-char md5 sig on matrix request, got %q", seenMatrixSig)
	}

	lat, lng, err := client.Geocode(context.Background(), "湖南省长沙市岳麓区梅溪湖路1号")
	if err != nil {
		t.Fatalf("Geocode error = %v", err)
	}
	if lat != 28.235 || lng != 112.945 {
		t.Fatalf("Geocode = (%v, %v), want (28.235, 112.945)", lat, lng)
	}
	if len(seenGeoSig) != 32 {
		t.Fatalf("expected 32-char md5 sig on geocode request, got %q", seenGeoSig)
	}

	// Unconfigured client falls back to Haversine
	fallbackClient := NewTencentLBSClient("", "", "", nil)
	hDist, hSrc := fallbackClient.DistanceMeters(context.Background(), 28.228, 112.938, 28.250, 112.960)
	if hSrc != "haversine" || hDist < 2000 || hDist > 4000 {
		t.Fatalf("Haversine fallback = (%d, %q), want ~3250m haversine", hDist, hSrc)
	}
}

func TestKuaidi100QuerySignatureAndParsing(t *testing.T) {
	const key = "KD100KEY"
	const customer = "CUST9988"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/poll/query.do" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Fatalf("ParseForm: %v", err)
		}
		param := r.FormValue("param")
		gotSign := r.FormValue("sign")
		sum := md5.Sum([]byte(param + key + customer))
		wantSign := strings.ToUpper(hex.EncodeToString(sum[:]))
		if gotSign != wantSign {
			t.Fatalf("kuaidi100 sign mismatch: got %q want %q", gotSign, wantSign)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": "ok",
			"status":  "200",
			"state":   "3",
			"data": []map[string]any{
				{"ftime": "2026-12-09 14:20:00", "status": "签收", "context": "已签收，签收人凭取货码签收", "areaName": "湖南长沙"},
				{"ftime": "2026-12-09 09:05:00", "status": "派件", "context": "顺丰派件员正在派送", "areaName": "湖南长沙"},
			},
		})
	}))
	defer srv.Close()

	client := NewKuaidi100Client(srv.URL, key, customer, srv.Client())
	res, err := client.Query(context.Background(), "shunfeng", "SF1234567890", "13800138000", true)
	if err != nil {
		t.Fatalf("Kuaidi100 Query error = %v", err)
	}
	if res.Status != domain.DeliveryStatusDelivered {
		t.Fatalf("mapped status = %q, want %q", res.Status, domain.DeliveryStatusDelivered)
	}
	if len(res.Traces) != 2 || res.Traces[0].Title != "签收" {
		t.Fatalf("unexpected traces: %+v", res.Traces)
	}
}

func TestWeChatDeliveryFullProtocol(t *testing.T) {
	var uploadedShipping bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cgi-bin/stable_token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok-stable-1", "expires_in": 7200})
		case "/cgi-bin/express/local/business/order/pre_add":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"resultcode":        0,
				"fee":               8.5,
				"distance":          2450,
				"dispatch_duration": 35,
				"delivery_token":    "dtok-abc",
			})
		case "/cgi-bin/express/local/business/order/add":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["delivery_token"] != "dtok-abc" {
				t.Fatalf("expected delivery_token dtok-abc, got %v", body["delivery_token"])
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"resultcode":        0,
				"fee":               8.5,
				"waybill_id":        "SFTC-WB-001",
				"distance":          2450,
				"dispatch_duration": 35,
			})
		case "/cgi-bin/express/local/business/order/get":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"resultcode":   0,
				"order_status": 301,
				"rider_name":   "张骑手",
				"rider_phone":  "13900001111",
			})
		case "/cgi-bin/express/local/business/order/cancel":
			_ = json.NewEncoder(w).Encode(map[string]any{"resultcode": 0})
		case "/wxa/sec/order/upload_shipping_info":
			uploadedShipping = true
			_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 0, "errmsg": "ok"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := NewWeChatDeliveryClient(WeChatDeliveryOptions{
		APIBase:        srv.URL,
		AppID:          "wx-test",
		AppSecret:      "wx-secret",
		ShopID:         "shop-100",
		InstantSecret:  "instant-secret",
		DefaultID:      "SFTC",
		Providers:      []string{"SFTC", "DADA"},
		CallbackToken:  "cb-token",
		UploadShipping: true,
		HTTPClient:     srv.Client(),
	})

	params := InstantOrderParams{
		ShopOrderID:    "ord-1001",
		DeliveryID:     "SFTC",
		OpenID:         "openid-1",
		Sender:         InstantContact{Name: "鲜果集", City: "长沙市", Address: "岳麓区", Phone: "13800000001", Lat: 28.228, Lng: 112.938},
		Receiver:       InstantContact{Name: "李女士", City: "长沙市", Address: "岳麓区", Detail: "1栋", Phone: "13800000002", Lat: 28.240, Lng: 112.950},
		GoodsValueYuan: 58.0,
		GoodsWeightKG:  1.5,
		GoodsCount:     2,
		GoodsName:      "红颜草莓",
	}

	pre, err := client.PreAddOrder(context.Background(), params)
	if err != nil || pre.FeeFen != 850 || pre.DeliveryToken != "dtok-abc" {
		t.Fatalf("PreAddOrder = (%+v, %v)", pre, err)
	}
	params.DeliveryToken = pre.DeliveryToken

	addRes, err := client.AddOrder(context.Background(), params)
	if err != nil || addRes.WaybillID != "SFTC-WB-001" {
		t.Fatalf("AddOrder = (%+v, %v)", addRes, err)
	}

	getRes, err := client.GetOrder(context.Background(), "ord-1001")
	if err != nil || getRes.OrderStatus != 301 || getRes.RiderName != "张骑手" {
		t.Fatalf("GetOrder = (%+v, %v)", getRes, err)
	}

	if err := client.CancelOrder(context.Background(), "ord-1001", "SFTC-WB-001", "SFTC", "测试取消"); err != nil {
		t.Fatalf("CancelOrder error = %v", err)
	}

	if !client.VerifyDeliverySign("ord-1001", client.DeliverySign("ord-1001")) {
		t.Fatal("VerifyDeliverySign should pass for matching signature")
	}

	ord := &domain.Order{
		ID:       "ord-1001",
		Items:    []domain.OrderLine{{Name: "红颜草莓"}},
		Address:  domain.Address{Phone: "13800138000"},
		Delivery: &domain.DeliveryInfo{Method: domain.DeliveryExpress, CarrierCode: "shunfeng", TrackingNo: "SF123"},
	}
	if err := client.UploadShippingInfo(context.Background(), ord, "openid-1"); err != nil || !uploadedShipping {
		t.Fatalf("UploadShippingInfo err=%v uploaded=%v", err, uploadedShipping)
	}
}
