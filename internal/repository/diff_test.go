package repository

import (
	"slices"
	"testing"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
)

func buildFullStoreData() StoreData {
	now := time.Date(2026, 4, 10, 12, 30, 0, 0, time.UTC)
	return StoreData{
		Categories: []domain.Category{
			{ID: "fruit", Name: "时令水果", Image: "orange", SelfOperated: true, SortOrder: 1},
			{ID: "gift", Name: "礼品礼盒", Image: "gift", SelfOperated: true, SortOrder: 2},
		},
		Products: []domain.Product{
			{
				ID:            "strawberry",
				Category:      "fruit",
				Name:          "红颜草莓",
				Origin:        "辽宁丹东",
				Tag:           "热卖",
				Image:         "strawberry",
				Images:        []string{"img-1.jpg", "img-2.jpg"},
				Description:   "鲜甜多汁",
				Price:         3990,
				OriginalPrice: 4990,
				Sold:          12,
				RatingAvg:     4.9,
				ReviewCount:   3,
				OnSale:        true,
				SelfOperated:  true,
				Featured:      true,
				Views:         99,
				SortOrder:     1,
				SKUs: []domain.SKU{
					{
						ID:            "strawberry-1",
						Label:         "500g",
						Price:         3990,
						OriginalPrice: 4990,
						CostPrice:     2600,
						SafetyDays:    15,
						CostPriceSet:  true,
						SafetyDaysSet: true,
						Initial:       50,
						Stock:         45,
					},
				},
			},
		},
		Campaigns: []domain.Campaign{
			{
				ID:            "flash-1",
				Kind:          "flash",
				ProductID:     "strawberry",
				SKUID:         "strawberry-1",
				Title:         "草莓秒杀",
				Badge:         "直降",
				Price:         2990,
				OriginalPrice: 3990,
				TargetSize:    2,
				Active:        true,
				EndsAt:        "2026-12-31 23:59",
			},
		},
		Rewards: []domain.Reward{
			{
				Coupon: domain.Coupon{ID: "welcome", Title: "新人券", Amount: 500, Minimum: 5900, Used: false},
				Points: 0,
			},
			{
				Coupon: domain.Coupon{ID: "member", Title: "会员券", Amount: 1500, Minimum: 12900, Used: false},
				Points: 50,
			},
		},
		Groups: []domain.GroupSession{
			{
				ID:          "grp-1",
				CampaignID:  "flash-1",
				ProductID:   "strawberry",
				SKUID:       "strawberry-1",
				ProductName: "红颜草莓",
				Image:       "strawberry",
				Price:       2990,
				LeaderName:  "果友A",
				TargetSize:  2,
				Members:     []string{"果友A"},
				MemberIDs:   []string{"u-1"},
				Status:      "open",
				CreatedAt:   now,
			},
		},
		Store: domain.StoreProfile{
			Name:        "鲜果集",
			BossName:    "王掌柜",
			BossTitle:   "主理人",
			Contact:     "王掌柜",
			Phone:       "13800001111",
			WeChat:      "fruit_boss",
			Address:     "深圳市南山区",
			Latitude:    "22.54",
			Longitude:   "113.93",
			Notice:      "满99包邮",
			Hours:       "08:00-22:00",
			Description: "严选鲜果",
			Views:       100,
			Likes:       20,
			Customized:  true,
		},
		Merchants: []domain.MerchantAccount{
			{
				ID:           "merchant-owner",
				Username:     "boss",
				Name:         "王掌柜",
				Role:         "owner",
				PasswordHash: "pbkdf2$hash",
				BoundUserID:  "u-1",
				Active:       true,
				CreatedAt:    now,
			},
		},
		MerchantSessions: map[string]domain.MerchantSession{
			"ms-1": {MerchantID: "merchant-owner", Expires: now.Add(24 * time.Hour)},
		},
		Users: map[string]*domain.User{
			"u-1": {
				ID:       "u-1",
				Name:     "张三",
				Phone:    "13800138000",
				Avatar:   "avatar.png",
				AuthType: "phone",
				Cart:     []domain.CartEntry{{SKU: "strawberry-1", Qty: 2}},
				Addresses: []domain.Address{
					{ID: "addr-1", Name: "张三", Phone: "13800138000", Region: "广东省 深圳市 南山区", Detail: "科技园1号", Default: true},
				},
				Favorites: []string{"strawberry"},
				History:   []string{"strawberry"},
				Follow:    true,
				Points:    120,
				CheckIn:   "2026-04-10",
				Coupons:   []domain.Coupon{{ID: "c-1", Title: "满59减5", Amount: 500, Minimum: 5900, Used: false}},
				Pass: &domain.Pass{
					OrderID:   "ord-pass-1",
					Balance:   2500,
					ExpiresAt: now.AddDate(1, 0, 0),
					Records:   []string{"特权卡已开通", "订单抵扣 ¥5.00"},
				},
				Prizes: []domain.Prize{{Title: "10 积分", Day: "2026-04-10", Date: now, Slot: 1}},
			},
			"u-nil": nil,
		},
		Credentials: map[string]string{
			"u-1": "pbkdf2$userhash",
		},
		PhoneUsers: map[string]string{
			"13800138000": "u-1",
		},
		Sessions: map[string]domain.Session{
			"sess-1": {UserID: "u-1", Expires: now.Add(24 * time.Hour)},
		},
		Stock: map[string]int{
			"strawberry-1": 45,
		},
		Orders: map[string]*domain.Order{
			"ord-1": {
				ID:         "ord-1",
				UserID:     "u-1",
				RequestID:  "req-1",
				Status:     domain.OrderPaid,
				Kind:       "goods",
				CampaignID: "flash-1",
				Items: []domain.OrderLine{
					{
						CartEntry: domain.CartEntry{SKU: "strawberry-1", Qty: 1},
						ProductID: "strawberry",
						Category:  "fruit",
						Name:      "红颜草莓",
						Label:     "500g",
						Image:     "strawberry",
						Price:     2990,
						CostPrice: 2600,
					},
				},
				Address:   domain.Address{ID: "addr-1", Name: "张三", Phone: "13800138000", Region: "广东省 深圳市", Detail: "科技园1号", Default: true},
				Note:      "尽快发货",
				Subtotal:  2990,
				Freight:   800,
				CouponID:  "c-1",
				Discount:  500,
				PassUsed:  500,
				Total:     2790,
				Tracking:  "SF12345",
				CreatedAt: now,
			},
			"ord-nil": nil,
		},
		Inquiries: []domain.Inquiry{
			{ID: "inq-1", UserID: "u-1", Type: "wholesale", Product: "strawberry", Name: "张三", Phone: "13800138000", Message: "团购询价", Resolved: false, Created: now},
		},
		Reviews: []domain.Review{
			{
				ID:           "rev-1",
				ProductID:    "strawberry",
				ProductName:  "红颜草莓",
				ProductImage: "strawberry",
				SKUID:        "strawberry-1",
				SKULabel:     "500g",
				OrderID:      "ord-1",
				UserID:       "u-1",
				AuthorName:   "张三",
				Rating:       5,
				Freshness:    5,
				Taste:        5,
				Packaging:    5,
				Tags:         []string{"新鲜多汁", "包装严实"},
				Content:      "非常好吃",
				Images:       []string{"rev-1.jpg"},
				HelpfulUsers: []string{"u-2"},
				HelpfulCount: 1,
				Featured:     true,
				Status:       domain.ReviewStatusVisible,
				Append: &domain.ReviewAppend{
					Content:   "回购依然很赞",
					Images:    []string{"append-1.jpg"},
					CreatedAt: now.Add(48 * time.Hour),
					DaysAfter: 2,
				},
				Reply: &domain.ReviewReply{
					Content:      "感谢支持！",
					MerchantID:   "merchant-owner",
					MerchantName: "王掌柜",
					RepliedAt:    now.Add(24 * time.Hour),
				},
				PurchasedAt: now,
				CreatedAt:   now.Add(time.Hour),
			},
		},
		MonthlyNetProfit: map[string]int{
			"2026-04": 188000,
		},
	}
}

func assertOnlyGroupChanged(t *testing.T, diff StoreDiff, expected string) {
	t.Helper()
	if !diff.HasChanges() {
		t.Fatalf("expected HasChanges()==true for group %q", expected)
	}

	checks := map[string]bool{
		"store_profile":      diff.StoreProfileChanged,
		"categories":         len(diff.UpsertCategories) > 0 || len(diff.DeleteCategories) > 0,
		"products":           len(diff.UpsertProducts) > 0 || len(diff.DeleteProducts) > 0,
		"stock":              len(diff.UpsertStock) > 0 || len(diff.DeleteStock) > 0,
		"campaigns":          len(diff.UpsertCampaigns) > 0 || len(diff.DeleteCampaigns) > 0,
		"rewards":            len(diff.UpsertRewards) > 0 || len(diff.DeleteRewards) > 0,
		"groups":             len(diff.UpsertGroups) > 0 || len(diff.DeleteGroups) > 0,
		"merchants":          len(diff.UpsertMerchants) > 0 || len(diff.DeleteMerchants) > 0,
		"merchant_sessions":  len(diff.UpsertMerchantSessions) > 0 || len(diff.DeleteMerchantSessions) > 0,
		"users":              len(diff.UpsertUsers) > 0 || len(diff.DeleteUsers) > 0,
		"customer_sessions":  len(diff.UpsertCustomerSessions) > 0 || len(diff.DeleteCustomerSessions) > 0,
		"orders":             len(diff.UpsertOrders) > 0 || len(diff.DeleteOrders) > 0,
		"inquiries":          len(diff.UpsertInquiries) > 0 || len(diff.DeleteInquiries) > 0,
		"reviews":            len(diff.UpsertReviews) > 0 || len(diff.DeleteReviews) > 0,
		"monthly_net_profit": len(diff.UpsertMonthlyNetProfit) > 0 || len(diff.DeleteMonthlyNetProfit) > 0,
	}

	if _, ok := checks[expected]; !ok {
		t.Fatalf("unknown expected group %q", expected)
	}
	for name, changed := range checks {
		if name == expected && !changed {
			t.Errorf("expected group %q to be changed, but diff had no changes in it", name)
		}
		if name != expected && changed {
			t.Errorf("unexpected diff in unrelated group %q when only %q changed", name, expected)
		}
	}
}

func TestDiffStoreDataNilAndFull(t *testing.T) {
	if (*StoreDiff)(nil).HasChanges() {
		t.Fatal("nil StoreDiff must report HasChanges()==false")
	}

	emptyDiff := DiffStoreData(nil, nil)
	if emptyDiff.HasChanges() {
		t.Fatal("DiffStoreData(nil, nil) must have no changes")
	}

	if got := CountSummary(nil); got != (StoreSummary{}) {
		t.Fatalf("CountSummary(nil) = %+v, want zero", got)
	}

	full := buildFullStoreData()
	summary := CountSummary(&full)
	wantSummary := StoreSummary{
		Categories:       2,
		Products:         1,
		Stock:            1,
		Campaigns:        1,
		Rewards:          2,
		Groups:           1,
		Merchants:        1,
		MerchantSessions: 1,
		Users:            1,
		Credentials:      1,
		CustomerSessions: 1,
		Orders:           1,
		Inquiries:        1,
		Reviews:          1,
		MonthlyNetProfit: 1,
	}
	if summary != wantSummary {
		t.Fatalf("CountSummary(full) = %+v, want %+v", summary, wantSummary)
	}

	// nil -> full must upsert every populated entity across all 15 groups and emit zero deletes.
	ins := DiffStoreData(nil, &full)
	if !ins.HasChanges() {
		t.Fatal("DiffStoreData(nil, full) must have changes")
	}
	if !ins.StoreProfileChanged || !storeProfileEqual(ins.StoreProfile, full.Store) {
		t.Fatalf("expected StoreProfile upsert, got changed=%v profile=%+v", ins.StoreProfileChanged, ins.StoreProfile)
	}
	if len(ins.UpsertCategories) != 2 || len(ins.DeleteCategories) != 0 {
		t.Fatalf("categories: upserts=%d deletes=%d", len(ins.UpsertCategories), len(ins.DeleteCategories))
	}
	if len(ins.UpsertProducts) != 1 || len(ins.DeleteProducts) != 0 {
		t.Fatalf("products: upserts=%d deletes=%d", len(ins.UpsertProducts), len(ins.DeleteProducts))
	}
	if len(ins.UpsertStock) != 1 || ins.UpsertStock["strawberry-1"] != 45 || len(ins.DeleteStock) != 0 {
		t.Fatalf("stock: upserts=%v deletes=%v", ins.UpsertStock, ins.DeleteStock)
	}
	if len(ins.UpsertCampaigns) != 1 || len(ins.DeleteCampaigns) != 0 {
		t.Fatalf("campaigns: upserts=%d deletes=%d", len(ins.UpsertCampaigns), len(ins.DeleteCampaigns))
	}
	if len(ins.UpsertRewards) != 2 || len(ins.DeleteRewards) != 0 {
		t.Fatalf("rewards: upserts=%d deletes=%d", len(ins.UpsertRewards), len(ins.DeleteRewards))
	}
	// UpsertRewards is sorted by ID: "member" (SortPos 1), "welcome" (SortPos 0)
	if ins.UpsertRewards[0].Reward.ID != "member" || ins.UpsertRewards[0].SortPos != 1 ||
		ins.UpsertRewards[1].Reward.ID != "welcome" || ins.UpsertRewards[1].SortPos != 0 {
		t.Fatalf("unexpected UpsertRewards ordering/SortPos: %+v", ins.UpsertRewards)
	}
	if len(ins.UpsertGroups) != 1 || len(ins.DeleteGroups) != 0 {
		t.Fatalf("groups: upserts=%d deletes=%d", len(ins.UpsertGroups), len(ins.DeleteGroups))
	}
	if len(ins.UpsertMerchants) != 1 || len(ins.DeleteMerchants) != 0 {
		t.Fatalf("merchants: upserts=%d deletes=%d", len(ins.UpsertMerchants), len(ins.DeleteMerchants))
	}
	if len(ins.UpsertMerchantSessions) != 1 || len(ins.DeleteMerchantSessions) != 0 {
		t.Fatalf("merchant sessions: upserts=%d deletes=%d", len(ins.UpsertMerchantSessions), len(ins.DeleteMerchantSessions))
	}
	if len(ins.UpsertUsers) != 1 || ins.UpsertUsers[0].User.ID != "u-1" || ins.UpsertUsers[0].PasswordHash != "pbkdf2$userhash" || len(ins.DeleteUsers) != 0 {
		t.Fatalf("users: upserts=%+v deletes=%v", ins.UpsertUsers, ins.DeleteUsers)
	}
	if len(ins.UpsertCustomerSessions) != 1 || len(ins.DeleteCustomerSessions) != 0 {
		t.Fatalf("customer sessions: upserts=%d deletes=%d", len(ins.UpsertCustomerSessions), len(ins.DeleteCustomerSessions))
	}
	if len(ins.UpsertOrders) != 1 || ins.UpsertOrders[0].ID != "ord-1" || len(ins.DeleteOrders) != 0 {
		t.Fatalf("orders: upserts=%d deletes=%d", len(ins.UpsertOrders), len(ins.DeleteOrders))
	}
	if len(ins.UpsertInquiries) != 1 || len(ins.DeleteInquiries) != 0 {
		t.Fatalf("inquiries: upserts=%d deletes=%d", len(ins.UpsertInquiries), len(ins.DeleteInquiries))
	}
	if len(ins.UpsertReviews) != 1 || len(ins.DeleteReviews) != 0 {
		t.Fatalf("reviews: upserts=%d deletes=%d", len(ins.UpsertReviews), len(ins.DeleteReviews))
	}
	if len(ins.UpsertMonthlyNetProfit) != 1 || ins.UpsertMonthlyNetProfit["2026-04"] != 188000 || len(ins.DeleteMonthlyNetProfit) != 0 {
		t.Fatalf("monthly net profit: upserts=%v deletes=%v", ins.UpsertMonthlyNetProfit, ins.DeleteMonthlyNetProfit)
	}

	// full -> nil must delete every populated entity and reset StoreProfile.
	del := DiffStoreData(&full, nil)
	if !del.HasChanges() {
		t.Fatal("DiffStoreData(full, nil) must have changes")
	}
	if !del.StoreProfileChanged || !storeProfileEqual(del.StoreProfile, domain.StoreProfile{}) {
		t.Fatalf("expected StoreProfile reset, got changed=%v profile=%+v", del.StoreProfileChanged, del.StoreProfile)
	}
	if !slices.Equal(del.DeleteCategories, []string{"fruit", "gift"}) ||
		!slices.Equal(del.DeleteProducts, []string{"strawberry"}) ||
		!slices.Equal(del.DeleteStock, []string{"strawberry-1"}) ||
		!slices.Equal(del.DeleteCampaigns, []string{"flash-1"}) ||
		!slices.Equal(del.DeleteRewards, []string{"member", "welcome"}) ||
		!slices.Equal(del.DeleteGroups, []string{"grp-1"}) ||
		!slices.Equal(del.DeleteMerchants, []string{"merchant-owner"}) ||
		!slices.Equal(del.DeleteMerchantSessions, []string{"ms-1"}) ||
		!slices.Equal(del.DeleteUsers, []string{"u-1"}) ||
		!slices.Equal(del.DeleteCustomerSessions, []string{"sess-1"}) ||
		!slices.Equal(del.DeleteOrders, []string{"ord-1"}) ||
		!slices.Equal(del.DeleteInquiries, []string{"inq-1"}) ||
		!slices.Equal(del.DeleteReviews, []string{"rev-1"}) ||
		!slices.Equal(del.DeleteMonthlyNetProfit, []string{"2026-04"}) {
		t.Fatalf("full -> nil deletes mismatch: %+v", del)
	}
}

func TestDiffStoreDataIdenticalCloneAndTimezoneEqual(t *testing.T) {
	full := buildFullStoreData()
	clone := full.Clone()

	if diff := DiffStoreData(&full, &clone); diff.HasChanges() {
		t.Fatalf("DiffStoreData(full, clone) must have no changes, got %+v", diff)
	}

	// Convert every timestamp to a different timezone representing the exact same instant.
	cst := time.FixedZone("CST", 8*3600)
	clone.Groups[0].CreatedAt = clone.Groups[0].CreatedAt.In(cst)
	clone.Merchants[0].CreatedAt = clone.Merchants[0].CreatedAt.In(cst)
	ms := clone.MerchantSessions["ms-1"]
	ms.Expires = ms.Expires.In(cst)
	clone.MerchantSessions["ms-1"] = ms
	clone.Users["u-1"].Pass.ExpiresAt = clone.Users["u-1"].Pass.ExpiresAt.In(cst)
	clone.Users["u-1"].Prizes[0].Date = clone.Users["u-1"].Prizes[0].Date.In(cst)
	cs := clone.Sessions["sess-1"]
	cs.Expires = cs.Expires.In(cst)
	clone.Sessions["sess-1"] = cs
	clone.Orders["ord-1"].CreatedAt = clone.Orders["ord-1"].CreatedAt.In(cst)
	clone.Inquiries[0].Created = clone.Inquiries[0].Created.In(cst)
	clone.Reviews[0].PurchasedAt = clone.Reviews[0].PurchasedAt.In(cst)
	clone.Reviews[0].CreatedAt = clone.Reviews[0].CreatedAt.In(cst)
	clone.Reviews[0].Append.CreatedAt = clone.Reviews[0].Append.CreatedAt.In(cst)
	clone.Reviews[0].Reply.RepliedAt = clone.Reviews[0].Reply.RepliedAt.In(cst)

	if diff := DiffStoreData(&full, &clone); diff.HasChanges() {
		t.Fatalf("equivalent instants in different timezones must not trigger diff: %+v", diff)
	}
}

func TestDiffStoreDataSingleEntityMutations(t *testing.T) {
	base := buildFullStoreData()
	now := time.Date(2026, 4, 11, 9, 0, 0, 0, time.UTC)

	// 1. StoreProfile
	t.Run("StoreProfile", func(t *testing.T) {
		next := base.Clone()
		next.Store.Notice = "新公告：满99顺丰冷链包邮"
		diff := DiffStoreData(&base, &next)
		assertOnlyGroupChanged(t, diff, "store_profile")
		if diff.StoreProfile.Notice != next.Store.Notice {
			t.Fatalf("StoreProfile.Notice = %q, want %q", diff.StoreProfile.Notice, next.Store.Notice)
		}

		next2 := base.Clone()
		next2.Store.Customized = false
		diff2 := DiffStoreData(&base, &next2)
		assertOnlyGroupChanged(t, diff2, "store_profile")
	})

	// 2. Categories
	t.Run("Categories", func(t *testing.T) {
		// Insert
		ins := base.Clone()
		ins.Categories = append(ins.Categories, domain.Category{ID: "dry", Name: "南北干货", SortOrder: 3})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "categories")
		if len(dIns.UpsertCategories) != 1 || dIns.UpsertCategories[0].ID != "dry" || len(dIns.DeleteCategories) != 0 {
			t.Fatalf("insert category diff: %+v", dIns)
		}
		// Update
		upd := base.Clone()
		upd.Categories[0].Name = "精选鲜果"
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "categories")
		if len(dUpd.UpsertCategories) != 1 || dUpd.UpsertCategories[0].ID != "fruit" || len(dUpd.DeleteCategories) != 0 {
			t.Fatalf("update category diff: %+v", dUpd)
		}
		// Delete
		del := base.Clone()
		del.Categories = del.Categories[:1]
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "categories")
		if len(dDel.UpsertCategories) != 0 || !slices.Equal(dDel.DeleteCategories, []string{"gift"}) {
			t.Fatalf("delete category diff: %+v", dDel)
		}
	})

	// 3. Products
	t.Run("Products", func(t *testing.T) {
		// Insert
		ins := base.Clone()
		ins.Products = append(ins.Products, domain.Product{ID: "mango", Category: "fruit", Name: "金煌芒果", Price: 3290})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "products")
		if len(dIns.UpsertProducts) != 1 || dIns.UpsertProducts[0].ID != "mango" || len(dIns.DeleteProducts) != 0 {
			t.Fatalf("insert product diff: %+v", dIns)
		}
		// Update nested Images
		updImg := base.Clone()
		updImg.Products[0].Images = append(updImg.Products[0].Images, "img-3.jpg")
		dUpdImg := DiffStoreData(&base, &updImg)
		assertOnlyGroupChanged(t, dUpdImg, "products")
		if len(dUpdImg.UpsertProducts) != 1 || dUpdImg.UpsertProducts[0].ID != "strawberry" {
			t.Fatalf("update product images diff: %+v", dUpdImg)
		}
		// Update nested SKU field
		updSKU := base.Clone()
		updSKU.Products[0].SKUs[0].CostPrice = 2750
		dUpdSKU := DiffStoreData(&base, &updSKU)
		assertOnlyGroupChanged(t, dUpdSKU, "products")
		if len(dUpdSKU.UpsertProducts) != 1 || dUpdSKU.UpsertProducts[0].SKUs[0].CostPrice != 2750 {
			t.Fatalf("update product SKU diff: %+v", dUpdSKU)
		}
		// Delete
		del := base.Clone()
		del.Products = nil
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "products")
		if len(dDel.UpsertProducts) != 0 || !slices.Equal(dDel.DeleteProducts, []string{"strawberry"}) {
			t.Fatalf("delete product diff: %+v", dDel)
		}
	})

	// 4. Stock
	t.Run("Stock", func(t *testing.T) {
		// Insert (including zero value)
		ins := base.Clone()
		ins.Stock["mango-1"] = 0
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "stock")
		if v, ok := dIns.UpsertStock["mango-1"]; !ok || v != 0 || len(dIns.UpsertStock) != 1 || len(dIns.DeleteStock) != 0 {
			t.Fatalf("insert stock diff: upserts=%v deletes=%v", dIns.UpsertStock, dIns.DeleteStock)
		}
		// Update
		upd := base.Clone()
		upd.Stock["strawberry-1"] = 44
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "stock")
		if dUpd.UpsertStock["strawberry-1"] != 44 || len(dUpd.UpsertStock) != 1 || len(dUpd.DeleteStock) != 0 {
			t.Fatalf("update stock diff: upserts=%v deletes=%v", dUpd.UpsertStock, dUpd.DeleteStock)
		}
		// Delete
		del := base.Clone()
		delete(del.Stock, "strawberry-1")
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "stock")
		if len(dDel.UpsertStock) != 0 || !slices.Equal(dDel.DeleteStock, []string{"strawberry-1"}) {
			t.Fatalf("delete stock diff: upserts=%v deletes=%v", dDel.UpsertStock, dDel.DeleteStock)
		}
	})

	// 5. Campaigns
	t.Run("Campaigns", func(t *testing.T) {
		ins := base.Clone()
		ins.Campaigns = append(ins.Campaigns, domain.Campaign{ID: "group-1", Kind: "group", Title: "拼团", Active: true})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "campaigns")
		if len(dIns.UpsertCampaigns) != 1 || dIns.UpsertCampaigns[0].ID != "group-1" {
			t.Fatalf("insert campaign diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.Campaigns[0].Active = false
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "campaigns")
		if len(dUpd.UpsertCampaigns) != 1 || dUpd.UpsertCampaigns[0].Active {
			t.Fatalf("update campaign diff: %+v", dUpd)
		}

		del := base.Clone()
		del.Campaigns = nil
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "campaigns")
		if len(dDel.UpsertCampaigns) != 0 || !slices.Equal(dDel.DeleteCampaigns, []string{"flash-1"}) {
			t.Fatalf("delete campaign diff: %+v", dDel)
		}
	})

	// 6. Rewards (with SortPos)
	t.Run("Rewards", func(t *testing.T) {
		// Insert at index 2
		ins := base.Clone()
		ins.Rewards = append(ins.Rewards, domain.Reward{Coupon: domain.Coupon{ID: "vip", Title: "尊享券", Amount: 2000}, Points: 100})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "rewards")
		if len(dIns.UpsertRewards) != 1 || dIns.UpsertRewards[0].Reward.ID != "vip" || dIns.UpsertRewards[0].SortPos != 2 {
			t.Fatalf("insert reward diff: %+v", dIns.UpsertRewards)
		}
		// Update scalar field
		upd := base.Clone()
		upd.Rewards[1].Points = 60
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "rewards")
		if len(dUpd.UpsertRewards) != 1 || dUpd.UpsertRewards[0].Reward.ID != "member" || dUpd.UpsertRewards[0].SortPos != 1 {
			t.Fatalf("update reward diff: %+v", dUpd.UpsertRewards)
		}
		// Reorder (swap positions -> both rewards get updated SortPos)
		swap := base.Clone()
		swap.Rewards[0], swap.Rewards[1] = swap.Rewards[1], swap.Rewards[0]
		dSwap := DiffStoreData(&base, &swap)
		assertOnlyGroupChanged(t, dSwap, "rewards")
		if len(dSwap.UpsertRewards) != 2 ||
			dSwap.UpsertRewards[0].Reward.ID != "member" || dSwap.UpsertRewards[0].SortPos != 0 ||
			dSwap.UpsertRewards[1].Reward.ID != "welcome" || dSwap.UpsertRewards[1].SortPos != 1 {
			t.Fatalf("reorder reward diff: %+v", dSwap.UpsertRewards)
		}
		// Delete first element -> deletes "welcome" and updates "member" SortPos from 1 to 0
		del := base.Clone()
		del.Rewards = del.Rewards[1:]
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "rewards")
		if !slices.Equal(dDel.DeleteRewards, []string{"welcome"}) ||
			len(dDel.UpsertRewards) != 1 || dDel.UpsertRewards[0].Reward.ID != "member" || dDel.UpsertRewards[0].SortPos != 0 {
			t.Fatalf("delete reward diff: upserts=%+v deletes=%v", dDel.UpsertRewards, dDel.DeleteRewards)
		}
	})

	// 7. Groups
	t.Run("Groups", func(t *testing.T) {
		ins := base.Clone()
		ins.Groups = append(ins.Groups, domain.GroupSession{ID: "grp-2", Status: "open", CreatedAt: now})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "groups")
		if len(dIns.UpsertGroups) != 1 || dIns.UpsertGroups[0].ID != "grp-2" {
			t.Fatalf("insert group diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.Groups[0].Members = append(upd.Groups[0].Members, "果友B")
		upd.Groups[0].MemberIDs = append(upd.Groups[0].MemberIDs, "u-2")
		upd.Groups[0].Status = "completed"
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "groups")
		if len(dUpd.UpsertGroups) != 1 || dUpd.UpsertGroups[0].Status != "completed" {
			t.Fatalf("update group diff: %+v", dUpd)
		}

		del := base.Clone()
		del.Groups = nil
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "groups")
		if len(dDel.UpsertGroups) != 0 || !slices.Equal(dDel.DeleteGroups, []string{"grp-1"}) {
			t.Fatalf("delete group diff: %+v", dDel)
		}
	})

	// 8. Merchants
	t.Run("Merchants", func(t *testing.T) {
		ins := base.Clone()
		ins.Merchants = append(ins.Merchants, domain.MerchantAccount{ID: "merchant-staff-1", Username: "staff1", Role: "staff", Active: true, CreatedAt: now})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "merchants")
		if len(dIns.UpsertMerchants) != 1 || dIns.UpsertMerchants[0].ID != "merchant-staff-1" {
			t.Fatalf("insert merchant diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.Merchants[0].BoundUserID = "u-2"
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "merchants")
		if len(dUpd.UpsertMerchants) != 1 || dUpd.UpsertMerchants[0].BoundUserID != "u-2" {
			t.Fatalf("update merchant diff: %+v", dUpd)
		}

		del := base.Clone()
		del.Merchants = nil
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "merchants")
		if len(dDel.UpsertMerchants) != 0 || !slices.Equal(dDel.DeleteMerchants, []string{"merchant-owner"}) {
			t.Fatalf("delete merchant diff: %+v", dDel)
		}
	})

	// 9. MerchantSessions
	t.Run("MerchantSessions", func(t *testing.T) {
		ins := base.Clone()
		ins.MerchantSessions["ms-2"] = domain.MerchantSession{MerchantID: "merchant-owner", Expires: now}
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "merchant_sessions")
		if len(dIns.UpsertMerchantSessions) != 1 || dIns.UpsertMerchantSessions["ms-2"].MerchantID != "merchant-owner" {
			t.Fatalf("insert merchant session diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.MerchantSessions["ms-1"] = domain.MerchantSession{MerchantID: "merchant-owner", Expires: now.Add(48 * time.Hour)}
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "merchant_sessions")
		if len(dUpd.UpsertMerchantSessions) != 1 || !dUpd.UpsertMerchantSessions["ms-1"].Expires.Equal(now.Add(48*time.Hour)) {
			t.Fatalf("update merchant session diff: %+v", dUpd)
		}

		del := base.Clone()
		delete(del.MerchantSessions, "ms-1")
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "merchant_sessions")
		if len(dDel.UpsertMerchantSessions) != 0 || !slices.Equal(dDel.DeleteMerchantSessions, []string{"ms-1"}) {
			t.Fatalf("delete merchant session diff: %+v", dDel)
		}
	})

	// 10. Users + Credentials
	t.Run("UsersAndCredentials", func(t *testing.T) {
		// Insert user + credential
		ins := base.Clone()
		ins.Users["u-2"] = &domain.User{ID: "u-2", Name: "李四", Phone: "13900139000"}
		ins.Credentials["u-2"] = "pbkdf2$u2"
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "users")
		if len(dIns.UpsertUsers) != 1 || dIns.UpsertUsers[0].User.ID != "u-2" || dIns.UpsertUsers[0].PasswordHash != "pbkdf2$u2" {
			t.Fatalf("insert user diff: %+v", dIns.UpsertUsers)
		}

		// Update nested user fields (Pass balance & Cart)
		upd := base.Clone()
		upd.Users["u-1"].Pass.Balance = 1900
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "users")
		if len(dUpd.UpsertUsers) != 1 || dUpd.UpsertUsers[0].User.Pass.Balance != 1900 {
			t.Fatalf("update user pass diff: %+v", dUpd.UpsertUsers)
		}

		// Update ONLY Credentials[uid]
		updCred := base.Clone()
		updCred.Credentials["u-1"] = "pbkdf2$rotated"
		dUpdCred := DiffStoreData(&base, &updCred)
		assertOnlyGroupChanged(t, dUpdCred, "users")
		if len(dUpdCred.UpsertUsers) != 1 || dUpdCred.UpsertUsers[0].User.ID != "u-1" || dUpdCred.UpsertUsers[0].PasswordHash != "pbkdf2$rotated" {
			t.Fatalf("update credential-only diff: %+v", dUpdCred.UpsertUsers)
		}

		// Delete user
		del := base.Clone()
		delete(del.Users, "u-1")
		delete(del.Credentials, "u-1")
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "users")
		if len(dDel.UpsertUsers) != 0 || !slices.Equal(dDel.DeleteUsers, []string{"u-1"}) {
			t.Fatalf("delete user diff: upserts=%+v deletes=%v", dDel.UpsertUsers, dDel.DeleteUsers)
		}

		// Setting user pointer to nil also deletes user
		nilOut := base.Clone()
		nilOut.Users["u-1"] = nil
		dNil := DiffStoreData(&base, &nilOut)
		assertOnlyGroupChanged(t, dNil, "users")
		if !slices.Equal(dNil.DeleteUsers, []string{"u-1"}) {
			t.Fatalf("nil-out user diff: %+v", dNil)
		}
	})

	// 11. CustomerSessions
	t.Run("CustomerSessions", func(t *testing.T) {
		ins := base.Clone()
		ins.Sessions["sess-2"] = domain.Session{UserID: "u-1", Expires: now}
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "customer_sessions")
		if len(dIns.UpsertCustomerSessions) != 1 || dIns.UpsertCustomerSessions["sess-2"].UserID != "u-1" {
			t.Fatalf("insert customer session diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.Sessions["sess-1"] = domain.Session{UserID: "u-1", Expires: now.Add(72 * time.Hour)}
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "customer_sessions")
		if len(dUpd.UpsertCustomerSessions) != 1 {
			t.Fatalf("update customer session diff: %+v", dUpd)
		}

		del := base.Clone()
		delete(del.Sessions, "sess-1")
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "customer_sessions")
		if len(dDel.UpsertCustomerSessions) != 0 || !slices.Equal(dDel.DeleteCustomerSessions, []string{"sess-1"}) {
			t.Fatalf("delete customer session diff: %+v", dDel)
		}
	})

	// 12. Orders
	t.Run("Orders", func(t *testing.T) {
		ins := base.Clone()
		ins.Orders["ord-2"] = &domain.Order{ID: "ord-2", UserID: "u-1", Status: domain.OrderUnpaid, CreatedAt: now}
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "orders")
		if len(dIns.UpsertOrders) != 1 || dIns.UpsertOrders[0].ID != "ord-2" {
			t.Fatalf("insert order diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.Orders["ord-1"].Status = domain.OrderShipped
		upd.Orders["ord-1"].Tracking = "SF99999"
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "orders")
		if len(dUpd.UpsertOrders) != 1 || dUpd.UpsertOrders[0].Status != domain.OrderShipped {
			t.Fatalf("update order diff: %+v", dUpd)
		}

		del := base.Clone()
		delete(del.Orders, "ord-1")
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "orders")
		if len(dDel.UpsertOrders) != 0 || !slices.Equal(dDel.DeleteOrders, []string{"ord-1"}) {
			t.Fatalf("delete order diff: %+v", dDel)
		}

		nilOut := base.Clone()
		nilOut.Orders["ord-1"] = nil
		dNil := DiffStoreData(&base, &nilOut)
		assertOnlyGroupChanged(t, dNil, "orders")
		if !slices.Equal(dNil.DeleteOrders, []string{"ord-1"}) {
			t.Fatalf("nil-out order diff: %+v", dNil)
		}
	})

	// 13. Inquiries
	t.Run("Inquiries", func(t *testing.T) {
		ins := base.Clone()
		ins.Inquiries = append(ins.Inquiries, domain.Inquiry{ID: "inq-2", UserID: "u-1", Message: "定制礼盒", Created: now})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "inquiries")
		if len(dIns.UpsertInquiries) != 1 || dIns.UpsertInquiries[0].ID != "inq-2" {
			t.Fatalf("insert inquiry diff: %+v", dIns)
		}

		upd := base.Clone()
		upd.Inquiries[0].Resolved = true
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "inquiries")
		if len(dUpd.UpsertInquiries) != 1 || !dUpd.UpsertInquiries[0].Resolved {
			t.Fatalf("update inquiry diff: %+v", dUpd)
		}

		del := base.Clone()
		del.Inquiries = nil
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "inquiries")
		if len(dDel.UpsertInquiries) != 0 || !slices.Equal(dDel.DeleteInquiries, []string{"inq-1"}) {
			t.Fatalf("delete inquiry diff: %+v", dDel)
		}
	})

	// 14. Reviews
	t.Run("Reviews", func(t *testing.T) {
		ins := base.Clone()
		ins.Reviews = append(ins.Reviews, domain.Review{ID: "rev-2", ProductID: "strawberry", Rating: 5, Content: "很甜", Status: domain.ReviewStatusVisible, CreatedAt: now})
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "reviews")
		if len(dIns.UpsertReviews) != 1 || dIns.UpsertReviews[0].ID != "rev-2" {
			t.Fatalf("insert review diff: %+v", dIns)
		}

		// Update nested Append & Reply pointers
		updAppend := base.Clone()
		updAppend.Reviews[0].Append.Images = append(updAppend.Reviews[0].Append.Images, "append-2.jpg")
		dUpdAppend := DiffStoreData(&base, &updAppend)
		assertOnlyGroupChanged(t, dUpdAppend, "reviews")

		updReplyNil := base.Clone()
		updReplyNil.Reviews[0].Reply = nil
		dUpdReply := DiffStoreData(&base, &updReplyNil)
		assertOnlyGroupChanged(t, dUpdReply, "reviews")

		del := base.Clone()
		del.Reviews = nil
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "reviews")
		if len(dDel.UpsertReviews) != 0 || !slices.Equal(dDel.DeleteReviews, []string{"rev-1"}) {
			t.Fatalf("delete review diff: %+v", dDel)
		}
	})

	// 15. MonthlyNetProfit
	t.Run("MonthlyNetProfit", func(t *testing.T) {
		// Insert (including zero value)
		ins := base.Clone()
		ins.MonthlyNetProfit["2026-05"] = 0
		dIns := DiffStoreData(&base, &ins)
		assertOnlyGroupChanged(t, dIns, "monthly_net_profit")
		if v, ok := dIns.UpsertMonthlyNetProfit["2026-05"]; !ok || v != 0 || len(dIns.UpsertMonthlyNetProfit) != 1 {
			t.Fatalf("insert monthly net profit diff: %+v", dIns.UpsertMonthlyNetProfit)
		}

		upd := base.Clone()
		upd.MonthlyNetProfit["2026-04"] = 215000
		dUpd := DiffStoreData(&base, &upd)
		assertOnlyGroupChanged(t, dUpd, "monthly_net_profit")
		if dUpd.UpsertMonthlyNetProfit["2026-04"] != 215000 || len(dUpd.UpsertMonthlyNetProfit) != 1 {
			t.Fatalf("update monthly net profit diff: %+v", dUpd.UpsertMonthlyNetProfit)
		}

		del := base.Clone()
		delete(del.MonthlyNetProfit, "2026-04")
		dDel := DiffStoreData(&base, &del)
		assertOnlyGroupChanged(t, dDel, "monthly_net_profit")
		if len(dDel.UpsertMonthlyNetProfit) != 0 || !slices.Equal(dDel.DeleteMonthlyNetProfit, []string{"2026-04"}) {
			t.Fatalf("delete monthly net profit diff: %+v", dDel)
		}
	})
}

func TestDiffStoreDataDeterministicSorting(t *testing.T) {
	unsorted := &StoreData{
		Categories: []domain.Category{{ID: "c-z"}, {ID: "c-a"}, {ID: "c-m"}},
		Products:   []domain.Product{{ID: "p-z"}, {ID: "p-a"}, {ID: "p-m"}},
		Stock:      map[string]int{"s-z": 1, "s-a": 2, "s-m": 3},
		Campaigns:  []domain.Campaign{{ID: "cm-z"}, {ID: "cm-a"}, {ID: "cm-m"}},
		Rewards: []domain.Reward{
			{Coupon: domain.Coupon{ID: "r-z"}},
			{Coupon: domain.Coupon{ID: "r-a"}},
			{Coupon: domain.Coupon{ID: "r-m"}},
		},
		Groups:           []domain.GroupSession{{ID: "g-z"}, {ID: "g-a"}, {ID: "g-m"}},
		Merchants:        []domain.MerchantAccount{{ID: "m-z"}, {ID: "m-a"}, {ID: "m-m"}},
		MerchantSessions: map[string]domain.MerchantSession{"ms-z": {}, "ms-a": {}, "ms-m": {}},
		Users: map[string]*domain.User{
			"u-z": {ID: "u-z"},
			"u-a": {ID: "u-a"},
			"u-m": {ID: "u-m"},
		},
		Sessions: map[string]domain.Session{"cs-z": {}, "cs-a": {}, "cs-m": {}},
		Orders: map[string]*domain.Order{
			"o-z": {ID: "o-z"},
			"o-a": {ID: "o-a"},
			"o-m": {ID: "o-m"},
		},
		Inquiries:        []domain.Inquiry{{ID: "i-z"}, {ID: "i-a"}, {ID: "i-m"}},
		Reviews:          []domain.Review{{ID: "rv-z"}, {ID: "rv-a"}, {ID: "rv-m"}},
		MonthlyNetProfit: map[string]int{"2026-09": 1, "2026-01": 2, "2026-05": 3},
	}

	ins := DiffStoreData(nil, unsorted)
	if !slices.Equal([]string{ins.UpsertCategories[0].ID, ins.UpsertCategories[1].ID, ins.UpsertCategories[2].ID}, []string{"c-a", "c-m", "c-z"}) {
		t.Fatalf("UpsertCategories not sorted: %+v", ins.UpsertCategories)
	}
	if !slices.Equal([]string{ins.UpsertProducts[0].ID, ins.UpsertProducts[1].ID, ins.UpsertProducts[2].ID}, []string{"p-a", "p-m", "p-z"}) {
		t.Fatalf("UpsertProducts not sorted: %+v", ins.UpsertProducts)
	}
	if !slices.Equal([]string{ins.UpsertCampaigns[0].ID, ins.UpsertCampaigns[1].ID, ins.UpsertCampaigns[2].ID}, []string{"cm-a", "cm-m", "cm-z"}) {
		t.Fatalf("UpsertCampaigns not sorted: %+v", ins.UpsertCampaigns)
	}
	if !slices.Equal([]string{ins.UpsertRewards[0].Reward.ID, ins.UpsertRewards[1].Reward.ID, ins.UpsertRewards[2].Reward.ID}, []string{"r-a", "r-m", "r-z"}) {
		t.Fatalf("UpsertRewards not sorted: %+v", ins.UpsertRewards)
	}
	if ins.UpsertRewards[0].SortPos != 1 || ins.UpsertRewards[1].SortPos != 2 || ins.UpsertRewards[2].SortPos != 0 {
		t.Fatalf("UpsertRewards SortPos mismatch: %+v", ins.UpsertRewards)
	}
	if !slices.Equal([]string{ins.UpsertGroups[0].ID, ins.UpsertGroups[1].ID, ins.UpsertGroups[2].ID}, []string{"g-a", "g-m", "g-z"}) {
		t.Fatalf("UpsertGroups not sorted: %+v", ins.UpsertGroups)
	}
	if !slices.Equal([]string{ins.UpsertMerchants[0].ID, ins.UpsertMerchants[1].ID, ins.UpsertMerchants[2].ID}, []string{"m-a", "m-m", "m-z"}) {
		t.Fatalf("UpsertMerchants not sorted: %+v", ins.UpsertMerchants)
	}
	if !slices.Equal([]string{ins.UpsertUsers[0].User.ID, ins.UpsertUsers[1].User.ID, ins.UpsertUsers[2].User.ID}, []string{"u-a", "u-m", "u-z"}) {
		t.Fatalf("UpsertUsers not sorted: %+v", ins.UpsertUsers)
	}
	if !slices.Equal([]string{ins.UpsertOrders[0].ID, ins.UpsertOrders[1].ID, ins.UpsertOrders[2].ID}, []string{"o-a", "o-m", "o-z"}) {
		t.Fatalf("UpsertOrders not sorted: %+v", ins.UpsertOrders)
	}
	if !slices.Equal([]string{ins.UpsertInquiries[0].ID, ins.UpsertInquiries[1].ID, ins.UpsertInquiries[2].ID}, []string{"i-a", "i-m", "i-z"}) {
		t.Fatalf("UpsertInquiries not sorted: %+v", ins.UpsertInquiries)
	}
	if !slices.Equal([]string{ins.UpsertReviews[0].ID, ins.UpsertReviews[1].ID, ins.UpsertReviews[2].ID}, []string{"rv-a", "rv-m", "rv-z"}) {
		t.Fatalf("UpsertReviews not sorted: %+v", ins.UpsertReviews)
	}

	del := DiffStoreData(unsorted, nil)
	if !slices.Equal(del.DeleteCategories, []string{"c-a", "c-m", "c-z"}) ||
		!slices.Equal(del.DeleteProducts, []string{"p-a", "p-m", "p-z"}) ||
		!slices.Equal(del.DeleteStock, []string{"s-a", "s-m", "s-z"}) ||
		!slices.Equal(del.DeleteCampaigns, []string{"cm-a", "cm-m", "cm-z"}) ||
		!slices.Equal(del.DeleteRewards, []string{"r-a", "r-m", "r-z"}) ||
		!slices.Equal(del.DeleteGroups, []string{"g-a", "g-m", "g-z"}) ||
		!slices.Equal(del.DeleteMerchants, []string{"m-a", "m-m", "m-z"}) ||
		!slices.Equal(del.DeleteMerchantSessions, []string{"ms-a", "ms-m", "ms-z"}) ||
		!slices.Equal(del.DeleteUsers, []string{"u-a", "u-m", "u-z"}) ||
		!slices.Equal(del.DeleteCustomerSessions, []string{"cs-a", "cs-m", "cs-z"}) ||
		!slices.Equal(del.DeleteOrders, []string{"o-a", "o-m", "o-z"}) ||
		!slices.Equal(del.DeleteInquiries, []string{"i-a", "i-m", "i-z"}) ||
		!slices.Equal(del.DeleteReviews, []string{"rv-a", "rv-m", "rv-z"}) ||
		!slices.Equal(del.DeleteMonthlyNetProfit, []string{"2026-01", "2026-05", "2026-09"}) {
		t.Fatalf("Delete slices not sorted deterministically: %+v", del)
	}
}

func TestSeedDefaults(t *testing.T) {
	if SeedDefaults(nil, SeedOptions{Demo: true}) {
		t.Fatal("SeedDefaults(nil, ...) must return false")
	}

	t.Run("StrictModeWithoutPassword", func(t *testing.T) {
		d := &StoreData{}
		if !SeedDefaults(d, SeedOptions{Demo: false, BossPass: ""}) {
			t.Fatal("expected first SeedDefaults on empty StoreData to return true")
		}
		if len(d.Merchants) != 0 {
			t.Fatalf("strict mode without BossPass must seed 0 merchants, got %d", len(d.Merchants))
		}
		if len(d.Categories) == 0 || len(d.Products) == 0 || len(d.Campaigns) == 0 || len(d.Rewards) == 0 {
			t.Fatal("expected default categories/products/campaigns/rewards to be seeded")
		}
		if d.Store.Name == "" {
			t.Fatal("expected default store profile to be seeded")
		}
		if len(d.Stock) == 0 {
			t.Fatal("expected default SKU stock entries to be initialized")
		}

		// Idempotent re-run must return false.
		if SeedDefaults(d, SeedOptions{Demo: false, BossPass: ""}) {
			t.Fatal("expected second SeedDefaults call to return false")
		}
		if len(d.Merchants) != 0 {
			t.Fatalf("idempotent re-run must keep 0 merchants, got %d", len(d.Merchants))
		}
	})

	t.Run("StrictModeWithExplicitCredentials", func(t *testing.T) {
		d := &StoreData{}
		if !SeedDefaults(d, SeedOptions{Demo: false, BossUser: "  AdminBoss ", BossPass: "S3cretPass!"}) {
			t.Fatal("expected SeedDefaults to return true")
		}
		if len(d.Merchants) != 1 {
			t.Fatalf("expected 1 boss merchant, got %d", len(d.Merchants))
		}
		m := d.Merchants[0]
		if m.ID != "merchant-owner" || m.Username != "adminboss" || m.Role != "owner" || !m.Active {
			t.Fatalf("unexpected boss merchant: %+v", m)
		}
		if !security.VerifyPassword("S3cretPass!", m.PasswordHash) {
			t.Fatal("boss merchant password hash failed verification")
		}
		if SeedDefaults(d, SeedOptions{Demo: false, BossUser: "adminboss", BossPass: "S3cretPass!"}) {
			t.Fatal("expected second SeedDefaults call to return false")
		}
		if len(d.Merchants) != 1 {
			t.Fatalf("idempotent re-run duplicated merchants: got %d", len(d.Merchants))
		}
	})

	t.Run("DemoMode", func(t *testing.T) {
		d := &StoreData{}
		if !SeedDefaults(d, SeedOptions{Demo: true}) {
			t.Fatal("expected SeedDefaults(Demo:true) to return true")
		}
		if len(d.Merchants) != 1 {
			t.Fatalf("demo mode must seed 1 boss merchant, got %d", len(d.Merchants))
		}
		m := d.Merchants[0]
		if m.Username != "boss" || m.Role != "owner" || !m.Active {
			t.Fatalf("unexpected demo boss merchant: %+v", m)
		}
		if !security.VerifyPassword("Fruit2026!", m.PasswordHash) {
			t.Fatal("demo boss password hash failed verification against Fruit2026!")
		}

		// Idempotent re-run must return false.
		if SeedDefaults(d, SeedOptions{Demo: true}) {
			t.Fatal("expected second SeedDefaults(Demo:true) call to return false")
		}
		if len(d.Merchants) != 1 {
			t.Fatalf("idempotent demo re-run must keep 1 merchant, got %d", len(d.Merchants))
		}
	})

	t.Run("NormalizeProductAndStockInit", func(t *testing.T) {
		d := &StoreData{
			Categories: DefaultCategories(),
			Campaigns:  DefaultCampaigns(),
			Rewards:    DefaultRewards(),
			Store:      DefaultStoreProfile(),
			Products: []domain.Product{
				{
					ID:            "custom-pear",
					Category:      "fruit",
					Name:          "库尔勒香梨",
					Price:         9999, // intentionally stale
					OriginalPrice: 9999,
					SKUs: []domain.SKU{
						{ID: "pear-1", Label: "1kg", Price: 2990, OriginalPrice: 3990, Stock: 0, Initial: 30},
						{ID: "pear-2", Label: "2kg", Price: 5290, OriginalPrice: 6590, Stock: 12, Initial: 20},
						{ID: "pear-3", Label: "礼盒", Price: 8800, OriginalPrice: 9800, Stock: 5, Initial: 10},
					},
				},
			},
			Stock: map[string]int{
				"pear-3": 0, // explicit zero stock must NOT be overwritten
			},
		}

		if !SeedDefaults(d, SeedOptions{Demo: false}) {
			t.Fatal("expected SeedDefaults to mutate stale product price and missing stock")
		}
		if d.Products[0].Price != 2990 || d.Products[0].OriginalPrice != 3990 {
			t.Fatalf("NormalizeProduct did not update price/originalPrice: got %d/%d", d.Products[0].Price, d.Products[0].OriginalPrice)
		}
		if d.Stock["pear-1"] != 30 {
			t.Fatalf("expected pear-1 stock fallback to Initial=30, got %d", d.Stock["pear-1"])
		}
		if d.Stock["pear-2"] != 12 {
			t.Fatalf("expected pear-2 stock=12, got %d", d.Stock["pear-2"])
		}
		if d.Stock["pear-3"] != 0 {
			t.Fatalf("expected existing pear-3 stock=0 to remain 0, got %d", d.Stock["pear-3"])
		}
		if !d.Store.Customized {
			t.Fatal("expected pre-populated Store.Name to set Store.Customized=true")
		}

		// Re-run must be a no-op returning false.
		if SeedDefaults(d, SeedOptions{Demo: false}) {
			t.Fatal("expected second SeedDefaults call to return false")
		}
	})
}

func TestStorefrontAndProductSpecsCloneAndDiff(t *testing.T) {
	base := buildFullStoreData()
	base.Store.Storefront = domain.DefaultStorefrontConfig(domain.PresetSupermarket)
	base.Products[0].Specs = []domain.ProductSpec{
		{Label: "保质期", Value: "15天"},
		{Label: "储存方式", Value: "2–6℃冷藏"},
	}

	cloned := base.Clone()
	if diff := DiffStoreData(&base, &cloned); diff.HasChanges() {
		t.Fatalf("identical clone with Storefront and Specs must have no diff: %+v", diff)
	}

	// Mutate every slice inside cloned Storefront & Product.Specs and confirm base is untouched
	cloned.Store.Storefront.Theme.Promises[0].Title = "修改保障"
	cloned.Store.Storefront.Terminology.HotKeywords[0] = "修改热词"
	cloned.Store.Storefront.Terminology.ReviewDimensions[0] = "修改维度"
	cloned.Store.Storefront.Terminology.ReviewQuickTags[0] = "修改标签"
	cloned.Store.Storefront.Terminology.MerchantQuickReplies[0] = "修改回复"
	cloned.Store.Storefront.Terminology.SKUUnitTemplates[0] = "修改单位"
	cloned.Products[0].Specs[0].Value = "30天"

	if base.Store.Storefront.Theme.Promises[0].Title == "修改保障" ||
		base.Store.Storefront.Terminology.HotKeywords[0] == "修改热词" ||
		base.Store.Storefront.Terminology.ReviewDimensions[0] == "修改维度" ||
		base.Store.Storefront.Terminology.ReviewQuickTags[0] == "修改标签" ||
		base.Store.Storefront.Terminology.MerchantQuickReplies[0] == "修改回复" ||
		base.Store.Storefront.Terminology.SKUUnitTemplates[0] == "修改单位" ||
		base.Products[0].Specs[0].Value == "30天" {
		t.Fatal("Clone() leaked shared slice memory for Storefront or Product.Specs")
	}

	// Verify Storefront-only mutation triggers only store_profile diff
	sfNext := base.Clone()
	sfNext.Store.Storefront.Theme.Primary = "#0055FF"
	sfDiff := DiffStoreData(&base, &sfNext)
	assertOnlyGroupChanged(t, sfDiff, "store_profile")

	sfModNext := base.Clone()
	sfModNext.Store.Storefront.Modules.EnableLuckyDraw = false
	sfModDiff := DiffStoreData(&base, &sfModNext)
	assertOnlyGroupChanged(t, sfModDiff, "store_profile")

	// Verify Product.Specs-only mutation triggers only products diff
	specNext := base.Clone()
	specNext.Products[0].Specs[0].Value = "7天"
	specDiff := DiffStoreData(&base, &specNext)
	assertOnlyGroupChanged(t, specDiff, "products")
	if len(specDiff.UpsertProducts) != 1 || specDiff.UpsertProducts[0].Specs[0].Value != "7天" {
		t.Fatalf("unexpected specs diff: %+v", specDiff.UpsertProducts)
	}
}
