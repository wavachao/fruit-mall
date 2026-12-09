package main

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"fruitmall/internal/domain"
)

func TestUpgradeFullStackAnalyticsReviewsAndEmbeddedAdminUI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "upgrade.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "ops-key", limiter: newAuthLimiter()}).routes()

	// 1. Verify modular embedded Web Admin console & ES modules serve properly
	for _, assetPath := range []string{
		"/admin/",
		"/admin/styles/base.css",
		"/admin/styles/analytics.css",
		"/admin/styles/reviews.css",
		"/admin/js/main.js",
		"/admin/js/api.js",
		"/admin/js/store.js",
		"/admin/js/utils.js",
		"/admin/js/components/charts.js",
		"/admin/js/components/uploader.js",
		"/admin/js/views/overview.js",
		"/admin/js/views/replenishment.js",
		"/admin/js/views/reviews.js",
		"/admin/js/views/products.js",
		"/admin/js/views/orders.js",
		"/admin/js/views/marketing.js",
		"/admin/js/views/store.js",
		"/admin/js/views/inquiries.js",
		"/admin/js/views/account.js",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, assetPath, nil))
		if w.Code != http.StatusOK || w.Body.Len() == 0 {
			t.Fatalf("expected 200 non-empty for %s, got code=%d len=%d", assetPath, w.Code, w.Body.Len())
		}
	}

	// 2. Customer completes a real order -> unlocks review & populates analytics
	buyer := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	addrs := call[[]address](t, h, buyer, "PUT", "/api/addresses/new", address{
		Name: "王女士", Phone: "13912345678", Region: "广东省 深圳市 南山区", Detail: "后海大道88号",
	}, 200)
	ord := call[order](t, h, buyer, "POST", "/api/orders", orderRequest{
		RequestID: "upgrade-review-ord-1",
		Kind:      "goods",
		Items:     []cartEntry{{SKU: "strawberry-1", Qty: 2}},
		AddressID: addrs[0].ID,
	}, 200)

	// Security boundary: customer token MUST NOT pass /api/admin/analytics/* or /api/admin/reviews*
	call[any](t, h, buyer, "GET", "/api/admin/analytics/overview", nil, 403)
	call[any](t, h, buyer, "GET", "/api/admin/analytics/replenishment", nil, 403)
	call[any](t, h, buyer, "GET", "/api/admin/reviews", nil, 403)

	// Cannot review before order is completed
	call[any](t, h, buyer, "POST", "/api/reviews", domain.CreateReviewRequest{
		OrderID: ord.ID, SKUID: "strawberry-1", Rating: 5, Content: "还没收货不能评价",
	}, 409)

	// Complete order lifecycle: pay -> ship -> receive
	call[order](t, h, buyer, "POST", "/api/orders/"+ord.ID+"/pay", nil, 200)
	call[order](t, h, "ops-key", "POST", "/api/admin/orders/"+ord.ID+"/ship", map[string]string{"tracking": "SF99887766"}, 200)
	call[order](t, h, buyer, "POST", "/api/orders/"+ord.ID+"/receive", nil, 200)

	// Check order review status shows CanReview=true
	statuses := call[[]domain.OrderReviewStatus](t, h, buyer, "GET", "/api/orders/"+ord.ID+"/review-status", nil, 200)
	if len(statuses) != 1 || !statuses[0].CanReview || statuses[0].CanAppend {
		t.Fatalf("unexpected pre-review statuses: %+v", statuses)
	}

	// Customer uploads a review photo via /api/uploads
	png1x1 := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d,
		0x49, 0x48, 0x44, 0x52, 0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53, 0xde, 0x00, 0x00, 0x00,
		0x0c, 0x49, 0x44, 0x41, 0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x03, 0x01, 0x01, 0x00, 0x18, 0xdd, 0x8d, 0xb0, 0x00, 0x00, 0x00,
		0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82,
	}
	up := call[map[string]string](t, h, buyer, "POST", "/api/uploads", map[string]string{
		"data": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png1x1),
	}, 200)
	if !strings.HasPrefix(up["url"], "/api/uploads/") {
		t.Fatalf("unexpected customer upload response: %+v", up)
	}

	// Submit verified review with tags, sub-ratings, image, anonymous
	rev := call[domain.Review](t, h, buyer, "POST", "/api/reviews", domain.CreateReviewRequest{
		OrderID:     ord.ID,
		SKUID:       "strawberry-1",
		Rating:      5,
		Freshness:   5,
		Taste:       5,
		Packaging:   5,
		Tags:        []string{"新鲜脆甜", "包装严实"},
		Content:     "红颜草莓非常新鲜饱满，冷链送达一颗都没碰坏！",
		Images:      []string{up["url"]},
		IsAnonymous: true,
	}, 200)
	if rev.ID == "" || rev.Rating != 5 {
		t.Fatalf("unexpected created review: %+v", rev)
	}

	// Append review once, reject second append
	rev = call[domain.Review](t, h, buyer, "POST", "/api/reviews/"+rev.ID+"/append", domain.AppendReviewRequest{
		Content: "冷藏放了两天依然很脆甜，准备回购！",
	}, 200)
	if rev.Append == nil {
		t.Fatal("append review not persisted")
	}
	call[any](t, h, buyer, "POST", "/api/reviews/"+rev.ID+"/append", domain.AppendReviewRequest{
		Content: "第二次追评应该被拦截",
	}, 409)

	// Toggle helpful vote
	vote := call[map[string]any](t, h, buyer, "POST", "/api/reviews/"+rev.ID+"/helpful", nil, 200)
	if vote["likedByMe"] != true || vote["helpfulCount"].(float64) != 1 {
		t.Fatalf("unexpected helpful response: %+v", vote)
	}

	// Public product reviews summary + ratingAvg on product detail
	revList := call[domain.ReviewListResponse](t, h, "", "GET", "/api/products/strawberry/reviews?filter=with_image", nil, 200)
	if revList.Summary.TotalCount != 1 || revList.Summary.PositiveRate != 100 || len(revList.Items) != 1 {
		t.Fatalf("unexpected public review list: %+v", revList)
	}
	if revList.Items[0].UserID != "" {
		t.Fatal("userId leaked on public product reviews")
	}
	prod := call[product](t, h, "", "GET", "/api/products/strawberry", nil, 200)
	if prod.ReviewCount != 1 || prod.RatingAvg != 5 {
		t.Fatalf("expected product ratingAvg=5 reviewCount=1, got %+v", prod)
	}

	// Merchant replies, pins featured, then tests visibility toggle
	replied := call[domain.Review](t, h, "ops-key", "POST", "/api/admin/reviews/"+rev.ID+"/reply", domain.MerchantReplyRequest{
		Content: "感谢亲的好评，丹东鲜果每日现摘直发！",
	}, 200)
	if replied.Reply == nil {
		t.Fatal("merchant reply missing")
	}
	featured := call[domain.Review](t, h, "ops-key", "PUT", "/api/admin/reviews/"+rev.ID+"/feature", domain.ReviewFeatureRequest{
		Featured: true,
	}, 200)
	if !featured.Featured {
		t.Fatal("expected featured=true")
	}

	// 3. Verify Merchant Analytics BI Overview (图 1) & Actual Profit Entry
	overview := call[domain.AnalyticsOverview](t, h, "ops-key", "GET", "/api/admin/analytics/overview", nil, 200)
	if overview.MonthlyRevenue != ord.Total || overview.MonthlyOrderCount != 1 || overview.TodayRevenue != ord.Total {
		t.Fatalf("unexpected analytics overview: %+v", overview)
	}
	if len(overview.WeeklyAvgBars) != 7 || len(overview.EightWeekTrend) != 8 {
		t.Fatalf("expected 7 weekday bars and 8 trend weeks, got %d / %d", len(overview.WeeklyAvgBars), len(overview.EightWeekTrend))
	}
	actualProfit := 520000
	call[map[string]any](t, h, "ops-key", "PUT", "/api/admin/analytics/actual-profit", domain.ActualProfitPayload{
		Month:  overview.Month,
		Amount: &actualProfit,
	}, 200)
	overview2 := call[domain.AnalyticsOverview](t, h, "ops-key", "GET", "/api/admin/analytics/overview?month="+overview.Month, nil, 200)
	if overview2.ActualNetProfit == nil || *overview2.ActualNetProfit != actualProfit {
		t.Fatalf("actual net profit did not persist: %+v", overview2.ActualNetProfit)
	}

	// 4. Verify Smart Replenishment Report (图 2) & Quick Restock
	rep := call[domain.ReplenishmentReport](t, h, "ops-key", "GET", "/api/admin/analytics/replenishment?days=15&sort=days", nil, 200)
	if len(rep.Items) == 0 {
		t.Fatal("expected replenishment items")
	}
	restocked := call[map[string]any](t, h, "ops-key", "POST", "/api/admin/analytics/restock", domain.QuickRestockPayload{
		SKUID:  "strawberry-1",
		AddQty: 20,
	}, 200)
	if int(restocked["stock"].(float64)) != 68 { // 50 initial - 2 ordered + 20 restocked = 68
		t.Fatalf("expected stock=68 after quick restock, got %+v", restocked)
	}
}
