package main

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository/jsonstore"
)

func TestStorefrontDefaultFreshFruitBoot(t *testing.T) {
	t.Setenv("MALL_PRESET", "")
	t.Setenv("MALL_STORE_NAME", "")

	path := filepath.Join(t.TempDir(), "fresh-default.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key"}).routes()

	health := call[map[string]any](t, h, "", "GET", "/api/health", nil, 200)
	if health["preset"] != domain.PresetFreshFruit {
		t.Fatalf("GET /api/health preset = %v, want %q", health["preset"], domain.PresetFreshFruit)
	}

	st := call[storeProfile](t, h, "", "GET", "/api/store", nil, 200)
	if st.Name != "鲜果集" {
		t.Fatalf("default store name = %q, want 鲜果集", st.Name)
	}
	sf := st.Storefront
	if sf.PresetID != domain.PresetFreshFruit {
		t.Fatalf("storefront.presetId = %q, want %q", sf.PresetID, domain.PresetFreshFruit)
	}
	if sf.Theme.Primary != "#2D7A46" || sf.Theme.Accent != "#FF5D22" || sf.Theme.BrandBadgeText != "鲜" {
		t.Fatalf("unexpected fresh_fruit theme: %+v", sf.Theme)
	}
	if !slices.Equal(sf.Terminology.ReviewDimensions, []string{"新鲜度", "口感甜度", "包装物流"}) {
		t.Fatalf("unexpected fresh_fruit reviewDimensions: %v", sf.Terminology.ReviewDimensions)
	}
	if !sf.Modules.EnableFlashSale || !sf.Modules.EnableLuckyDraw || !sf.Modules.EnableReviews {
		t.Fatalf("expected all fresh_fruit modules enabled by default: %+v", sf.Modules)
	}
	if sf.Privilege.ID != "fruit-pass" || sf.Privilege.Price != 3000 {
		t.Fatalf("unexpected fresh_fruit privilege: %+v", sf.Privilege)
	}
	if sf.AnalyticsDefaults != (domain.AnalyticsDefaults{DefaultMarginPct: 28, DefaultSafetyDays: 15, LowStockThreshold: 10}) {
		t.Fatalf("unexpected fresh_fruit analyticsDefaults: %+v", sf.AnalyticsDefaults)
	}
}

func TestStorefrontSupermarketPresetBoot(t *testing.T) {
	t.Setenv("MALL_PRESET", "supermarket")
	t.Setenv("MALL_STORE_NAME", "")

	path := filepath.Join(t.TempDir(), "supermarket.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key"}).routes()

	health := call[map[string]any](t, h, "", "GET", "/api/health", nil, 200)
	if health["preset"] != domain.PresetSupermarket {
		t.Fatalf("GET /api/health preset = %v, want %q", health["preset"], domain.PresetSupermarket)
	}

	st := call[storeProfile](t, h, "", "GET", "/api/store", nil, 200)
	if st.Name != "优鲜生活超市" {
		t.Fatalf("supermarket store name = %q, want 优鲜生活超市", st.Name)
	}
	if st.Storefront.PresetID != domain.PresetSupermarket ||
		st.Storefront.Theme.Primary != "#1668DC" ||
		st.Storefront.Theme.Accent != "#FF5A1F" ||
		st.Storefront.Theme.BrandBadgeText != "超" {
		t.Fatalf("unexpected supermarket storefront theme: %+v", st.Storefront.Theme)
	}
	if st.DeliveryConfig.LocalFreeThreshold != 5900 || st.DeliveryConfig.ExpressFreeThreshold != 8800 {
		t.Fatalf("unexpected supermarket deliveryConfig: %+v", st.DeliveryConfig)
	}
	if st.Storefront.AnalyticsDefaults != (domain.AnalyticsDefaults{DefaultMarginPct: 22, DefaultSafetyDays: 14, LowStockThreshold: 15}) {
		t.Fatalf("unexpected supermarket analyticsDefaults: %+v", st.Storefront.AnalyticsDefaults)
	}

	// Verify 8 supermarket categories
	cats := call[[]category](t, h, "", "GET", "/api/categories", nil, 200)
	if len(cats) != 8 {
		t.Fatalf("expected 8 supermarket categories, got %d", len(cats))
	}
	wantCatIDs := []string{"dairy", "beverage", "grain", "snacks", "daily", "fresh", "care", "cleaning"}
	gotCatIDs := make([]string, len(cats))
	for i, c := range cats {
		gotCatIDs[i] = c.ID
	}
	if !slices.Equal(gotCatIDs, wantCatIDs) {
		t.Fatalf("supermarket category IDs = %v, want %v", gotCatIDs, wantCatIDs)
	}

	// Verify 12 supermarket products with realistic Specs and 2 SKUs each
	prods := call[[]product](t, h, "", "GET", "/api/products", nil, 200)
	if len(prods) != 12 {
		t.Fatalf("expected 12 supermarket products, got %d", len(prods))
	}
	for _, p := range prods {
		if len(p.SKUs) != 2 {
			t.Fatalf("product %s expected 2 SKUs, got %d", p.ID, len(p.SKUs))
		}
		if len(p.Specs) == 0 {
			t.Fatalf("product %s expected non-empty specs", p.ID)
		}
	}

	// Verify 4 campaigns & supermarket-pass benefit
	camps := call[[]campaignView](t, h, "", "GET", "/api/campaigns", nil, 200)
	if len(camps) != 4 {
		t.Fatalf("expected 4 supermarket campaigns, got %d", len(camps))
	}
	benefit := call[domain.Benefit](t, h, "", "GET", "/api/benefit", nil, 200)
	if benefit.ID != "supermarket-pass" || benefit.Title != "超市省钱卡" || benefit.Price != 1990 || benefit.Value != 3000 {
		t.Fatalf("unexpected supermarket benefit: %+v", benefit)
	}

	// Verify default registration nickname uses supermarket memberTerm ("会员")
	reg := call[struct {
		Token string          `json:"token"`
		User  userProfileView `json:"user"`
	}](t, h, "", "POST", "/api/auth/register", map[string]string{
		"phone":    "13811112222",
		"password": "Password123",
	}, 200)
	if reg.User.Name != "会员2222" {
		t.Fatalf("supermarket default nickname = %q, want 会员2222", reg.User.Name)
	}
}

func TestAdminPresetsListAndApplyAtomicity(t *testing.T) {
	path := filepath.Join(t.TempDir(), "presets.json")
	s, err := openDemoStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key"}).routes()

	// Customer token must be rejected from admin preset endpoints
	buyer := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	call[any](t, h, "", "GET", "/api/admin/presets", nil, 403)
	call[any](t, h, buyer, "GET", "/api/admin/presets", nil, 403)
	call[any](t, h, buyer, "POST", "/api/admin/presets/apply", domain.ApplyPresetRequest{PresetID: "supermarket"}, 403)

	// Merchant lists all 3 presets
	presets := call[[]domain.IndustryPresetSummary](t, h, "boss-key", "GET", "/api/admin/presets", nil, 200)
	if len(presets) != 3 {
		t.Fatalf("expected 3 presets, got %d", len(presets))
	}
	presetIDs := []string{presets[0].ID, presets[1].ID, presets[2].ID}
	if !slices.Equal(presetIDs, []string{domain.PresetSupermarket, domain.PresetFreshFruit, domain.PresetGeneralRetail}) {
		t.Fatalf("unexpected preset order/IDs: %v", presetIDs)
	}

	// Place a real customer order before switching preset to verify orders/users are preserved
	addrs := call[[]address](t, h, buyer, "PUT", "/api/addresses/new", address{
		Name: "李女士", Phone: "13900001111", Region: "湖南省 长沙市 岳麓区", Detail: "梅溪湖路1号",
	}, 200)
	ord := call[order](t, h, buyer, "POST", "/api/orders", orderRequest{
		RequestID: "pre-preset-switch-order-1",
		Kind:      "goods",
		Items:     []cartEntry{{SKU: "strawberry-1", Qty: 1}},
		AddressID: addrs[0].ID,
	}, 200)

	// 1. Apply supermarket preset with replaceCatalog: false -> branding switches, original 11 fruit products remain
	appliedNoReplace := call[domain.ApplyPresetResult](t, h, "boss-key", "POST", "/api/admin/presets/apply", domain.ApplyPresetRequest{
		PresetID:       domain.PresetSupermarket,
		ReplaceCatalog: false,
	}, 200)
	if appliedNoReplace.PresetID != domain.PresetSupermarket || appliedNoReplace.CatalogReplaced {
		t.Fatalf("unexpected apply result: %+v", appliedNoReplace)
	}
	if appliedNoReplace.Store.Storefront.Theme.Primary != "#1668DC" || appliedNoReplace.Store.Name != "优鲜生活超市" {
		t.Fatalf("branding did not switch to supermarket: %+v", appliedNoReplace.Store)
	}
	prodsBeforeReplace := call[[]product](t, h, "", "GET", "/api/products", nil, 200)
	if len(prodsBeforeReplace) != 11 || prodsBeforeReplace[0].ID != "strawberry" {
		t.Fatalf("replaceCatalog:false unexpectedly mutated products: len=%d first=%s", len(prodsBeforeReplace), prodsBeforeReplace[0].ID)
	}

	// 2. Apply supermarket preset with replaceCatalog: true -> atomically replaces catalog while preserving orders & users
	appliedReplace := call[domain.ApplyPresetResult](t, h, "boss-key", "POST", "/api/admin/presets/apply", domain.ApplyPresetRequest{
		PresetID:       domain.PresetSupermarket,
		ReplaceCatalog: true,
	}, 200)
	if !appliedReplace.CatalogReplaced || appliedReplace.CategoryCount != 8 || appliedReplace.ProductCount != 12 || appliedReplace.CampaignCount != 4 || appliedReplace.RewardCount != 3 {
		t.Fatalf("unexpected replaceCatalog result: %+v", appliedReplace)
	}
	prodsAfterReplace := call[[]product](t, h, "", "GET", "/api/products", nil, 200)
	if len(prodsAfterReplace) != 12 || !strings.HasPrefix(prodsAfterReplace[0].ID, "sm-") {
		t.Fatalf("expected 12 supermarket products after replaceCatalog:true, got len=%d first=%s", len(prodsAfterReplace), prodsAfterReplace[0].ID)
	}
	// Existing customer order & merchant accounts must remain intact
	fetchedOrd := call[order](t, h, buyer, "GET", "/api/orders/"+ord.ID, nil, 200)
	if fetchedOrd.ID != ord.ID {
		t.Fatalf("existing order lost after ReplaceCatalog")
	}
	staff := call[[]merchantPublic](t, h, "boss-key", "GET", "/api/admin/staff", nil, 200)
	if len(staff) == 0 {
		t.Fatalf("existing merchants lost after ReplaceCatalog")
	}

	// Reject unknown preset
	call[any](t, h, "boss-key", "POST", "/api/admin/presets/apply", domain.ApplyPresetRequest{PresetID: "unknown_vertical"}, 400)
}

func TestStorefrontCustomSaveModulesBenefitAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "custom-storefront.json")
	s, err := openStoreWithOptions(path, jsonstore.OpenOptions{Demo: true, PresetID: domain.PresetSupermarket})
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "boss-key"}).routes()

	// Save custom colors, review dimensions, disabled lucky draw, custom privilege pass, and analytics defaults
	customPayload := json.RawMessage(`{
		"name": "星辰精品超市",
		"bossName": "陈店长",
		"bossTitle": "主理人",
		"phone": "13800009999",
		"address": "长沙市岳麓区洋湖路88号",
		"notice": "满49免配",
		"hours": "07:00 - 23:00",
		"description": "社区精品便民超市",
		"storefront": {
			"presetId": "supermarket",
			"theme": {
				"primary": "#0B57D0",
				"primaryDark": "#0842A0",
				"accent": "#E8590C",
				"headerBgLight": "#DCEBFF",
				"headerBgDark": "#0C1E35",
				"meHeaderLight": "#FF6B35",
				"meHeaderDark": "#2F1910",
				"brandBadgeText": "星",
				"heroImage": "market-hero",
				"heroBadge": "精选直供",
				"heroTitle": "星辰严选好物",
				"heroSubtitle": "每日新鲜补货",
				"siteHeroImage": "market-hero",
				"siteTagline": "社区精选超市"
			},
			"terminology": {
				"memberTerm": "邻友",
				"anonymousAuthor": "匿名邻友",
				"reviewDimensions": ["货品成色", "保质新鲜", "配送速度"]
			},
			"modules": {
				"enableFlashSale": true,
				"enableGroupBuy": true,
				"enablePointsCheckIn": true,
				"enableLuckyDraw": false,
				"enablePrivilegePass": true,
				"enableReviews": true,
				"enableBusinessCard": true,
				"enableOfficialSite": true,
				"enableInquiries": false
			},
			"privilege": {
				"id": "star-vip-card",
				"title": "星辰省钱卡",
				"price": 2500,
				"value": 3500,
				"days": 180,
				"rules": "180天内全场常规商品通用抵扣"
			},
			"analyticsDefaults": {
				"defaultMarginPct": 25,
				"defaultSafetyDays": 12,
				"lowStockThreshold": 18
			}
		}
	}`)
	saved := call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", customPayload, 200)
	if saved.Storefront.Theme.Primary != "#0B57D0" ||
		!slices.Equal(saved.Storefront.Terminology.ReviewDimensions, []string{"货品成色", "保质新鲜", "配送速度"}) ||
		saved.Storefront.Modules.EnableLuckyDraw ||
		saved.Storefront.Modules.EnableInquiries ||
		!saved.Storefront.Modules.EnableFlashSale ||
		saved.Storefront.Privilege.ID != "star-vip-card" ||
		saved.Storefront.AnalyticsDefaults.DefaultMarginPct != 25 ||
		saved.Storefront.AnalyticsDefaults.DefaultSafetyDays != 12 ||
		saved.Storefront.AnalyticsDefaults.LowStockThreshold != 18 {
		t.Fatalf("custom storefront did not save cleanly: %+v", saved.Storefront)
	}

	// GET /api/benefit reflects updated privilege pass
	benefit := call[domain.Benefit](t, h, "", "GET", "/api/benefit", nil, 200)
	if benefit.ID != "star-vip-card" || benefit.Title != "星辰省钱卡" || benefit.Price != 2500 || benefit.Value != 3500 || benefit.Days != 180 {
		t.Fatalf("GET /api/benefit did not reflect custom privilege: %+v", benefit)
	}

	// Buying a privilege pass order uses the custom pass price & activates with custom value
	buyer := call[map[string]string](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"]
	passOrd := call[order](t, h, buyer, "POST", "/api/orders", orderRequest{
		RequestID: "buy-star-vip-card-1",
		Kind:      "pass",
	}, 200)
	if passOrd.Total != 2500 || len(passOrd.Items) != 1 || passOrd.Items[0].SKU != "star-vip-card" {
		t.Fatalf("pass order did not use custom privilege: %+v", passOrd)
	}
	call[order](t, h, buyer, "POST", "/api/orders/"+passOrd.ID+"/pay", nil, 200)
	me := call[userProfileView](t, h, buyer, "GET", "/api/me", nil, 200)
	if me.Pass == nil || me.Pass.Balance != 3500 {
		t.Fatalf("activated pass did not receive custom value 3500: %+v", me.Pass)
	}

	// Verify saving all-false modules is preserved across PUT and store reopen
	allFalsePayload := json.RawMessage(`{
		"name": "星辰精品超市",
		"storefront": {
			"presetId": "supermarket",
			"modules": {
				"enableFlashSale": false,
				"enableGroupBuy": false,
				"enablePointsCheckIn": false,
				"enableLuckyDraw": false,
				"enablePrivilegePass": false,
				"enableReviews": false,
				"enableBusinessCard": false,
				"enableOfficialSite": false,
				"enableInquiries": false
			}
		}
	}`)
	allFalseSaved := call[storeProfile](t, h, "boss-key", "PUT", "/api/admin/store", allFalsePayload, 200)
	if allFalseSaved.Storefront.Modules.EnableFlashSale || allFalseSaved.Storefront.Modules.EnableReviews || allFalseSaved.Storefront.Modules.EnableLuckyDraw {
		t.Fatalf("all-false modules were incorrectly hydrated to true: %+v", allFalseSaved.Storefront.Modules)
	}
	// Verify previously saved custom theme & privilege were preserved during partial storefront update
	if allFalseSaved.Storefront.Theme.Primary != "#0B57D0" || allFalseSaved.Storefront.Privilege.ID != "star-vip-card" {
		t.Fatalf("partial storefront update overwrote saved theme/privilege: %+v", allFalseSaved.Storefront)
	}

	// Verify Product Specs CRUD
	createdProd := call[product](t, h, "boss-key", "POST", "/api/admin/products", productPayload{
		Category:    "dairy",
		Name:        "有机燕麦奶",
		Origin:      "北欧原料",
		Tag:         "植物基",
		Image:       "dairy",
		Description: "丝滑浓郁燕麦奶，咖啡伴侣优选。",
		Specs: []domain.ProductSpec{
			{Label: "保质期", Value: "12个月"},
			{Label: "净含量", Value: "1L/盒"},
		},
		SKUs: []sku{
			{Label: "1L 单盒", Price: 2490, CostPrice: 1700, Stock: 30},
		},
	}, 200)
	if len(createdProd.Specs) != 2 || createdProd.Specs[0].Label != "保质期" || createdProd.Specs[1].Value != "1L/盒" {
		t.Fatalf("product specs did not save: %+v", createdProd.Specs)
	}

	// Reopen store from disk and verify full persistence
	reopened, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h2 := (&api{store: reopened, demo: true, adminKey: "boss-key"}).routes()
	persisted := call[storeProfile](t, h2, "", "GET", "/api/store", nil, 200)
	if persisted.Storefront.Theme.Primary != "#0B57D0" ||
		persisted.Storefront.Modules.EnableFlashSale ||
		persisted.Storefront.Modules.EnableLuckyDraw ||
		persisted.Storefront.Privilege.ID != "star-vip-card" ||
		persisted.Storefront.AnalyticsDefaults.DefaultSafetyDays != 12 {
		t.Fatalf("storefront did not persist across reopen: %+v", persisted.Storefront)
	}
	// Verify Replenishment uses custom DefaultSafetyDays (12) when targetDays omitted
	rep := call[domain.ReplenishmentReport](t, h2, "boss-key", "GET", "/api/admin/analytics/replenishment", nil, 200)
	if rep.TargetDays != 12 {
		t.Fatalf("replenishment TargetDays = %d, want custom DefaultSafetyDays 12", rep.TargetDays)
	}
}
