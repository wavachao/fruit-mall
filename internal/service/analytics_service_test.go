package service

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/jsonstore"
)

func newTestAnalyticsStore(t *testing.T, seedFn func(*repository.StoreData)) *jsonstore.JSONStore {
	t.Helper()
	st, err := jsonstore.Open(filepath.Join(t.TempDir(), "mall.json"))
	if err != nil {
		t.Fatalf("open test store: %v", err)
	}
	if seedFn != nil {
		if _, err := st.Run(true, func(d *repository.StoreData) (any, error) {
			seedFn(d)
			return nil, nil
		}); err != nil {
			t.Fatalf("seed test store: %v", err)
		}
	}
	return st
}

func TestAnalyticsOverviewAggregationAndCharts(t *testing.T) {
	// Fixed CST reference: Wednesday 2026-04-15 14:30:00 +0800
	fixedNow := time.Date(2026, 4, 15, 14, 30, 0, 0, domain.CSTZone)

	st := newTestAnalyticsStore(t, func(d *repository.StoreData) {
		d.Users["u1"] = &domain.User{ID: "u1", Name: "Alice"}
		d.Users["u2"] = &domain.User{ID: "u2", Name: "Bob"}

		// Clear CostPrice on orange-1 to trigger ProfitEstimatedByMargin fallback
		for i := range d.Products {
			if d.Products[i].ID == "orange" {
				for j := range d.Products[i].SKUs {
					if d.Products[i].SKUs[j].ID == "orange-1" {
						d.Products[i].SKUs[j].CostPrice = 0
					}
				}
			}
		}

		// 1) Today (Wed 2026-04-15) standard paid order: strawberry-1 (cost 2600, price 3990) x 2 = 7980 + 800 freight = 8780
		d.Orders["ord-today-1"] = &domain.Order{
			ID:        "ord-today-1",
			UserID:    "u1",
			Status:    domain.OrderPaid,
			Kind:      "goods",
			Subtotal:  7980,
			Freight:   800,
			Total:     8780,
			CreatedAt: time.Date(2026, 4, 15, 10, 0, 0, 0, domain.CSTZone),
			Items: []domain.OrderLine{
				{
					CartEntry: domain.CartEntry{SKU: "strawberry-1", Qty: 2},
					ProductID: "strawberry",
					Category:  "fruit",
					Name:      "红颜草莓",
					Label:     "500g",
					Image:     "strawberry",
					Price:     3990,
					CostPrice: 2600,
				},
			},
		}

		// 2) This week Monday (2026-04-13) campaign order: orange-1 (no cost -> 72% fallback = 1721) x 2 = 4780, freight 0
		d.Orders["ord-thisweek-mon"] = &domain.Order{
			ID:         "ord-thisweek-mon",
			UserID:     "u2",
			Status:     domain.OrderCompleted,
			Kind:       "goods",
			CampaignID: "flash-orange",
			Subtotal:   4780,
			Freight:    0,
			Total:      4780,
			CreatedAt:  time.Date(2026, 4, 13, 9, 15, 0, 0, domain.CSTZone),
			Items: []domain.OrderLine{
				{
					CartEntry: domain.CartEntry{SKU: "orange-1", Qty: 2},
					ProductID: "orange",
					Category:  "fruit",
					Name:      "赣南脐橙",
					Label:     "1kg",
					Image:     "orange",
					Price:     2390,
				},
			},
		}

		// 3) Last week Tuesday (2026-04-07) dry goods order: mushroom-1 (cost 1550, price 2590) x 4 = 10360
		d.Orders["ord-lastweek-tue"] = &domain.Order{
			ID:        "ord-lastweek-tue",
			UserID:    "u1",
			Status:    domain.OrderShipped,
			Kind:      "goods",
			Subtotal:  10360,
			Freight:   0,
			Total:     10360,
			CreatedAt: time.Date(2026, 4, 7, 16, 0, 0, 0, domain.CSTZone),
			Items: []domain.OrderLine{
				{
					CartEntry: domain.CartEntry{SKU: "mushroom-1", Qty: 4},
					ProductID: "mushroom",
					Category:  "dry",
					Name:      "山野干香菇",
					Label:     "150g",
					Image:     "mushroom",
					Price:     2590,
					CostPrice: 1550,
				},
			},
		}

		// 4) April Privilege Pass order (2026-04-02 Thursday): 3000 fen (30% profit = 900)
		d.Orders["ord-pass"] = &domain.Order{
			ID:        "ord-pass",
			UserID:    "u2",
			Status:    domain.OrderCompleted,
			Kind:      "pass",
			Subtotal:  3000,
			Total:     3000,
			CreatedAt: time.Date(2026, 4, 2, 11, 0, 0, 0, domain.CSTZone),
		}

		// 5) April refunded order: 5000 fen
		d.Orders["ord-refunded"] = &domain.Order{
			ID:        "ord-refunded",
			UserID:    "u1",
			Status:    domain.OrderRefunded,
			Kind:      "goods",
			Total:     5000,
			CreatedAt: time.Date(2026, 4, 5, 12, 0, 0, 0, domain.CSTZone),
		}

		// 6) April refunding order (counts in RefundCount, not paid revenue)
		d.Orders["ord-refunding"] = &domain.Order{
			ID:        "ord-refunding",
			UserID:    "u2",
			Status:    domain.OrderRefunding,
			Kind:      "goods",
			Total:     4000,
			CreatedAt: time.Date(2026, 4, 14, 18, 0, 0, 0, domain.CSTZone),
		}

		// 7) Older month order (2025-11) to verify AvailableMonths includes historical order months
		d.Orders["ord-old"] = &domain.Order{
			ID:        "ord-old",
			UserID:    "u1",
			Status:    domain.OrderCompleted,
			Kind:      "goods",
			Total:     9900,
			CreatedAt: time.Date(2025, 11, 20, 12, 0, 0, 0, domain.CSTZone),
		}

		// Inquiries & Reviews
		d.Inquiries = []domain.Inquiry{
			{ID: "i1", Resolved: false},
			{ID: "i2", Resolved: true},
		}
		d.Reviews = []domain.Review{
			{ID: "r1", ProductID: "strawberry", Rating: 5, Status: domain.ReviewStatusVisible, Reply: nil},
			{ID: "r2", ProductID: "strawberry", Rating: 4, Status: domain.ReviewStatusVisible, Reply: &domain.ReviewReply{Content: "谢谢"}},
			{ID: "r3", ProductID: "mushroom", Rating: 2, Status: domain.ReviewStatusVisible, Reply: nil},
			{ID: "r4", ProductID: "mushroom", Rating: 1, Status: domain.ReviewStatusHidden, Reply: nil},
		}
	})

	svc := NewAnalyticsService(st)
	svc.nowFn = func() time.Time { return fixedNow }

	ov, err := svc.Overview("")
	if err != nil {
		t.Fatalf("Overview failed: %v", err)
	}

	if ov.Month != "2026-04" {
		t.Fatalf("expected month 2026-04, got %s", ov.Month)
	}
	// Paid orders in 2026-04: 8780 + 4780 + 10360 + 3000 = 26920
	if ov.MonthlyRevenue != 26920 {
		t.Errorf("expected MonthlyRevenue=26920, got %d", ov.MonthlyRevenue)
	}
	if ov.MonthlyOrderCount != 4 {
		t.Errorf("expected MonthlyOrderCount=4, got %d", ov.MonthlyOrderCount)
	}
	if ov.MonthlyAvgOrderValue != 6730 {
		t.Errorf("expected MonthlyAvgOrderValue=6730, got %d", ov.MonthlyAvgOrderValue)
	}
	if ov.MonthlyRefundAmount != 5000 {
		t.Errorf("expected MonthlyRefundAmount=5000, got %d", ov.MonthlyRefundAmount)
	}
	// Refund rate: 1 / (4 + 1) * 100 = 20.0
	if ov.MonthlyRefundRate != 20.0 {
		t.Errorf("expected MonthlyRefundRate=20.0, got %v", ov.MonthlyRefundRate)
	}
	if ov.Channel.StandardRevenue != 8780+10360 {
		t.Errorf("expected StandardRevenue=19140, got %d", ov.Channel.StandardRevenue)
	}
	if ov.Channel.CampaignRevenue != 4780 {
		t.Errorf("expected CampaignRevenue=4780, got %d", ov.Channel.CampaignRevenue)
	}
	if ov.Channel.PassRevenue != 3000 {
		t.Errorf("expected PassRevenue=3000, got %d", ov.Channel.PassRevenue)
	}
	if !ov.ProfitEstimatedByMargin {
		t.Errorf("expected ProfitEstimatedByMargin=true due to orange-1 zero cost")
	}
	// Profit:
	// ord-today-1: 7980 - 2*2600 = 2780
	// ord-thisweek-mon: 4780 - 2*round(2390*0.72)=4780-2*1721=1338
	// ord-lastweek-tue: 10360 - 4*1550 = 4160
	// ord-pass: 3000 * 0.30 = 900
	// total = 9178
	if ov.EstimatedNetProfit != 9178 {
		t.Errorf("expected EstimatedNetProfit=9178, got %d", ov.EstimatedNetProfit)
	}
	if ov.ActualNetProfit != nil {
		t.Errorf("expected ActualNetProfit=nil initially, got %v", *ov.ActualNetProfit)
	}

	// Category shares: fruit = 7980 + 4780 = 12760, dry = 10360 (total = 23120)
	if ov.TopCategoryName != "时令水果" || ov.TopCategoryRevenue != 12760 {
		t.Errorf("unexpected top category: %s (%d)", ov.TopCategoryName, ov.TopCategoryRevenue)
	}
	if ov.TopCategorySharePct != 55.2 {
		t.Errorf("expected TopCategorySharePct=55.2, got %v", ov.TopCategorySharePct)
	}

	// Today metrics: ord-today-1 only
	if ov.TodayRevenue != 8780 || ov.TodayOrders != 1 || ov.TodayEstimatedProfit != 2780 {
		t.Errorf("unexpected today metrics: rev=%d orders=%d profit=%d", ov.TodayRevenue, ov.TodayOrders, ov.TodayEstimatedProfit)
	}
	if ov.TodayTopCategoryRevenue != 7980 || ov.TodayTopCategoryShare != 100.0 {
		t.Errorf("unexpected today top category: rev=%d share=%v", ov.TodayTopCategoryRevenue, ov.TodayTopCategoryShare)
	}

	// Week-over-Week: this week (Mon 4/13..Sun 4/19) = 8780 + 4780 = 13560; last week (Mon 4/6..Sun 4/12) = 10360
	if ov.ThisWeekRevenue != 13560 || ov.LastWeekRevenue != 10360 {
		t.Errorf("unexpected WoW revenues: this=%d last=%d", ov.ThisWeekRevenue, ov.LastWeekRevenue)
	}
	// (13560 - 10360) / 10360 * 100 = 30.89%
	if ov.WeekOverWeekPct != 30.89 {
		t.Errorf("expected WeekOverWeekPct=30.89, got %v", ov.WeekOverWeekPct)
	}

	// WeeklyAvgBars: Mon=4780/4=1195, Tue=10360/4=2590 (peak), Wed=8780/4=2195, Thu=3000/4=750 (trough among active)
	if len(ov.WeeklyAvgBars) != 7 {
		t.Fatalf("expected 7 weekday bars, got %d", len(ov.WeeklyAvgBars))
	}
	if !ov.WeeklyAvgBars[1].IsPeak || ov.WeeklyAvgBars[1].AvgRevenue != 2590 {
		t.Errorf("expected Tuesday peak 2590, got %+v", ov.WeeklyAvgBars[1])
	}
	if !ov.WeeklyAvgBars[3].IsTrough || ov.TroughDayLabel != "周四" || ov.TroughDayAvg != 750 {
		t.Errorf("expected Thursday trough 750, got label=%s avg=%d bar=%+v", ov.TroughDayLabel, ov.TroughDayAvg, ov.WeeklyAvgBars[3])
	}

	// EightWeekTrend: 8 buckets, last two buckets match last week & this week
	if len(ov.EightWeekTrend) != 8 {
		t.Fatalf("expected 8 trend points, got %d", len(ov.EightWeekTrend))
	}
	if ov.EightWeekTrend[7].Revenue != 13560 || ov.EightWeekTrend[6].Revenue != 10360 {
		t.Errorf("unexpected 8-week tail: prev=%+v cur=%+v", ov.EightWeekTrend[6], ov.EightWeekTrend[7])
	}

	// Operational counters
	if ov.PendingShip != 1 || ov.RefundCount != 1 || ov.UnreadInquiries != 1 || ov.PendingReplyReviews != 2 || ov.UserCount != 2 {
		t.Errorf("unexpected op counters: ship=%d ref=%d inq=%d rev=%d users=%d",
			ov.PendingShip, ov.RefundCount, ov.UnreadInquiries, ov.PendingReplyReviews, ov.UserCount)
	}
	// Positive review rate: 2 of 3 visible reviews >= 4 stars = 66.7%
	if ov.PositiveReviewRate != 66.7 {
		t.Errorf("expected PositiveReviewRate=66.7, got %v", ov.PositiveReviewRate)
	}

	// AvailableMonths contains 2025-11 and is sorted descending
	foundOld := false
	for i, m := range ov.AvailableMonths {
		if m == "2025-11" {
			foundOld = true
		}
		if i > 0 && ov.AvailableMonths[i-1] <= m {
			t.Errorf("AvailableMonths not strictly descending: %v", ov.AvailableMonths)
		}
	}
	if !foundOld {
		t.Errorf("expected 2025-11 in AvailableMonths: %v", ov.AvailableMonths)
	}

	// TopProducts includes strawberry with 4.5 avg rating
	if len(ov.TopProducts) == 0 || ov.TopProducts[0].ProductID != "mushroom" {
		t.Errorf("expected mushroom #1 by revenue (10360), got %+v", ov.TopProducts)
	}
	foundStrawberry := false
	for _, tp := range ov.TopProducts {
		if tp.ProductID == "strawberry" {
			foundStrawberry = true
			if tp.RatingAvg != 4.5 {
				t.Errorf("expected strawberry RatingAvg=4.5, got %v", tp.RatingAvg)
			}
		}
	}
	if !foundStrawberry {
		t.Errorf("expected strawberry in TopProducts")
	}
}

func TestAnalyticsSaveActualProfit(t *testing.T) {
	st := newTestAnalyticsStore(t, nil)
	svc := NewAnalyticsService(st)
	svc.nowFn = func() time.Time { return time.Date(2026, 4, 15, 10, 0, 0, 0, domain.CSTZone) }

	// Invalid month rejected
	val := 50000
	if _, err := svc.SaveActualProfit(domain.ActualProfitPayload{Month: "2026-13", Amount: &val}); err == nil {
		t.Fatalf("expected invalid month error")
	}

	// Out of range rejected
	huge := 2000000000
	if _, err := svc.SaveActualProfit(domain.ActualProfitPayload{Month: "2026-04", Amount: &huge}); err == nil {
		t.Fatalf("expected out-of-range error")
	}

	// Save positive profit
	if _, err := svc.SaveActualProfit(domain.ActualProfitPayload{Month: "2026-04", Amount: &val}); err != nil {
		t.Fatalf("save positive profit failed: %v", err)
	}
	ov, err := svc.Overview("2026-04")
	if err != nil {
		t.Fatalf("Overview failed: %v", err)
	}
	if ov.ActualNetProfit == nil || *ov.ActualNetProfit != 50000 {
		t.Fatalf("expected ActualNetProfit=50000, got %v", ov.ActualNetProfit)
	}

	// Save negative loss month
	loss := -12500
	if _, err := svc.SaveActualProfit(domain.ActualProfitPayload{Month: "2026-04", Amount: &loss}); err != nil {
		t.Fatalf("save negative profit failed: %v", err)
	}
	ov, _ = svc.Overview("2026-04")
	if ov.ActualNetProfit == nil || *ov.ActualNetProfit != -12500 {
		t.Fatalf("expected ActualNetProfit=-12500, got %v", ov.ActualNetProfit)
	}

	// Clear with nil
	if _, err := svc.SaveActualProfit(domain.ActualProfitPayload{Month: "2026-04", Amount: nil}); err != nil {
		t.Fatalf("clear actual profit failed: %v", err)
	}
	ov, _ = svc.Overview("2026-04")
	if ov.ActualNetProfit != nil {
		t.Fatalf("expected ActualNetProfit=nil after clear, got %v", *ov.ActualNetProfit)
	}
}

func TestReplenishmentClassificationFilterSortAndQuickRestock(t *testing.T) {
	fixedNow := time.Date(2026, 4, 15, 14, 0, 0, 0, domain.CSTZone)

	st := newTestAnalyticsStore(t, func(d *repository.StoreData) {
		// Replace catalog with 5 controlled SKUs (1 off-sale)
		d.Products = []domain.Product{
			{
				ID: "p-out", Category: "fruit", Name: "缺货草莓", OnSale: true,
				SKUs: []domain.SKU{{ID: "sku-out", Label: "500g", Price: 4000, CostPrice: 2500, SafetyDays: 15, Stock: 0}},
			},
			{
				ID: "p-urgent", Category: "fruit", Name: "紧急蓝莓", OnSale: true,
				SKUs: []domain.SKU{{ID: "sku-urgent", Label: "2盒", Price: 3600, CostPrice: 0, SafetyDays: 15, Stock: 10}},
			},
			{
				ID: "p-low", Category: "dry", Name: "库存不足红枣", OnSale: true,
				SKUs: []domain.SKU{{ID: "sku-low", Label: "1kg", Price: 5000, CostPrice: 3000, SafetyDays: 15, Stock: 8}},
			},
			{
				ID: "p-healthy", Category: "hunan", Name: "充足剁椒", OnSale: true,
				SKUs: []domain.SKU{{ID: "sku-healthy", Label: "1瓶", Price: 2000, CostPrice: 1000, SafetyDays: 15, Stock: 80}},
			},
			{
				ID: "p-offsale", Category: "gift", Name: "下架礼盒", OnSale: false,
				SKUs: []domain.SKU{{ID: "sku-off", Label: "礼盒", Price: 12000, CostPrice: 8000, Stock: 0}},
			},
		}
		d.Stock = map[string]int{
			"sku-out":     0,
			"sku-urgent":  10, // 60 units in last 30d => 2/day => 5 days until stockout => urgent
			"sku-low":     8,  // 0 recent sales, stock <= 10 => low, baseline halfNeed=7, suggested=10
			"sku-healthy": 80, // 30 units in last 30d => 1/day => 80 days => healthy
			"sku-off":     0,
		}

		d.Orders["o1"] = &domain.Order{
			ID: "o1", Status: domain.OrderCompleted, Kind: "goods",
			CreatedAt: fixedNow.AddDate(0, 0, -5),
			Items: []domain.OrderLine{
				{CartEntry: domain.CartEntry{SKU: "sku-out", Qty: 30}, Price: 4000},     // 1/day
				{CartEntry: domain.CartEntry{SKU: "sku-urgent", Qty: 60}, Price: 3600},  // 2/day
				{CartEntry: domain.CartEntry{SKU: "sku-healthy", Qty: 30}, Price: 2000}, // 1/day
			},
		}
	})

	svc := NewAnalyticsService(st)
	svc.nowFn = func() time.Time { return fixedNow }

	// All items, default sort (days)
	rep, err := svc.Replenishment("all", "days", 15)
	if err != nil {
		t.Fatalf("Replenishment failed: %v", err)
	}
	if rep.OutOfStockCount != 1 || rep.UrgentCount != 1 || rep.LowCount != 1 || rep.HealthyCount != 1 {
		t.Fatalf("unexpected alert counts: out=%d urgent=%d low=%d healthy=%d",
			rep.OutOfStockCount, rep.UrgentCount, rep.LowCount, rep.HealthyCount)
	}
	if len(rep.Items) != 4 {
		t.Fatalf("expected 4 on-sale SKUs, got %d", len(rep.Items))
	}
	// Default order: out -> urgent -> low -> healthy
	expectedOrder := []string{"sku-out", "sku-urgent", "sku-low", "sku-healthy"}
	for i, want := range expectedOrder {
		if rep.Items[i].SKUID != want {
			t.Errorf("pos %d: expected %s, got %s", i, want, rep.Items[i].SKUID)
		}
	}

	// Verify sku-urgent cost fallback (65% of 3600 = 2340) & daysUntilStockout = 5
	urgent := rep.Items[1]
	if !urgent.CostEstimated || urgent.CostPrice != 2340 {
		t.Errorf("expected urgent estimated cost 2340, got cost=%d est=%v", urgent.CostPrice, urgent.CostEstimated)
	}
	if urgent.DaysUntilStockout != 5 {
		t.Errorf("expected urgent DaysUntilStockout=5, got %d", urgent.DaysUntilStockout)
	}
	// halfNeed = ceil(2*15) - 10 = 20; suggested = ceil(2*15*1.2) - 10 = 26
	if urgent.HalfMonthNeedQty != 20 || urgent.SuggestedRestock != 26 {
		t.Errorf("expected urgent half=20 suggested=26, got half=%d suggested=%d", urgent.HalfMonthNeedQty, urgent.SuggestedRestock)
	}

	// Verify actionable filter preserves full summary counters
	actRep, err := svc.Replenishment("actionable", "sales", 15)
	if err != nil {
		t.Fatalf("actionable replenishment failed: %v", err)
	}
	if len(actRep.Items) != 3 {
		t.Fatalf("expected 3 actionable items, got %d", len(actRep.Items))
	}
	if actRep.HealthyCount != 1 {
		t.Errorf("summary counts should include healthy before filtering, got %d", actRep.HealthyCount)
	}
	if actRep.Items[0].SKUID != "sku-urgent" {
		t.Errorf("sort=sales should place sku-urgent (60/mo) first, got %s", actRep.Items[0].SKUID)
	}

	// Sort by cost desc
	costRep, _ := svc.Replenishment("all", "cost", 15)
	if costRep.Items[0].SKUID != "sku-urgent" {
		t.Errorf("sort=cost should place sku-urgent (26*2340=60840) first, got %s (%d)", costRep.Items[0].SKUID, costRep.Items[0].RestockCost)
	}

	// QuickRestock updates stock + cost atomically
	newCost := 2400
	res, err := svc.QuickRestock(domain.QuickRestockPayload{
		SKUID:     "sku-urgent",
		AddQty:    30,
		CostPrice: &newCost,
	})
	if err != nil {
		t.Fatalf("QuickRestock failed: %v", err)
	}
	if res["stock"].(int) != 40 || res["costPrice"].(int) != 2400 {
		t.Fatalf("unexpected QuickRestock result: %+v", res)
	}

	// Concurrent QuickRestock race safety test
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.QuickRestock(domain.QuickRestockPayload{SKUID: "sku-out", AddQty: 5}); err != nil {
				t.Errorf("concurrent QuickRestock error: %v", err)
			}
		}()
	}
	wg.Wait()

	afterRep, _ := svc.Replenishment("all", "days", 15)
	for _, it := range afterRep.Items {
		if it.SKUID == "sku-out" && it.CurrentStock != 40 {
			t.Fatalf("expected sku-out stock=40 after 8x5 concurrent restocks, got %d", it.CurrentStock)
		}
	}

	// Validation errors
	if _, err := svc.QuickRestock(domain.QuickRestockPayload{SKUID: "nonexistent", AddQty: 5}); err == nil {
		t.Errorf("expected not found error for nonexistent sku")
	}
	if _, err := svc.QuickRestock(domain.QuickRestockPayload{SKUID: "sku-out", AddQty: 0}); err == nil {
		t.Errorf("expected invalid qty error")
	}
}
