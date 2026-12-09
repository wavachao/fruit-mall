package repository

import (
	"strings"
	"time"

	"fruitmall/internal/config"
	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
)

// SeedOptions configures initial store seeding behavior shared across repository backends.
type SeedOptions struct {
	Demo     bool
	BossUser string
	BossPass string
}

// NewBossMerchant creates an initial owner merchant account with explicit credentials.
func NewBossMerchant(username, password string) domain.MerchantAccount {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		username = "boss"
	}
	return domain.MerchantAccount{
		ID:           "merchant-owner",
		Username:     username,
		Name:         config.Env("MALL_CONTACT_NAME", "门店主理人"),
		Role:         "owner",
		PasswordHash: security.HashPassword(strings.TrimSpace(password)),
		Active:       true,
		CreatedAt:    time.Now(),
	}
}

// DefaultBossMerchant creates the preset owner merchant account for local demo mode only.
func DefaultBossMerchant() domain.MerchantAccount {
	username := strings.ToLower(config.Env("MALL_BOSS_USER", "boss"))
	password := config.Env("MALL_BOSS_PASSWORD", "Fruit2026!")
	return NewBossMerchant(username, password)
}

func DefaultCategories() []domain.Category {
	return []domain.Category{
		{ID: "fruit", Name: "时令水果", Image: "orange", SelfOperated: true, SortOrder: 1},
		{ID: "dry", Name: "南北干货", Image: "mushroom", SelfOperated: true, SortOrder: 2},
		{ID: "hunan", Name: "湖南特产", Image: "chili", SelfOperated: true, SortOrder: 3},
		{ID: "gift", Name: "礼品礼盒", Image: "gift", SelfOperated: true, SortOrder: 4},
		{ID: "flowers", Name: "鲜花绿植", Image: "", SelfOperated: false, SortOrder: 5},
		{ID: "grocery", Name: "食品酒水", Image: "", SelfOperated: false, SortOrder: 6},
		{ID: "pets", Name: "宠物用品", Image: "", SelfOperated: false, SortOrder: 7},
		{ID: "cleaning", Name: "日用清洁", Image: "", SelfOperated: false, SortOrder: 8},
		{ID: "home", Name: "家居百货", Image: "", SelfOperated: false, SortOrder: 9},
	}
}

func seedItem(id, group, name, origin, tag, image, desc, small, large string, first, second, origFirst, origSecond, costFirst, costSecond int, featured bool, order int) domain.Product {
	return domain.Product{
		ID: id, Category: group, Name: name, Origin: origin, Tag: tag, Image: image, Description: desc,
		SKUs: []domain.SKU{
			{ID: id + "-1", Label: small, Price: first, OriginalPrice: origFirst, CostPrice: costFirst, SafetyDays: 15, Initial: 50, Stock: 50},
			{ID: id + "-2", Label: large, Price: second, OriginalPrice: origSecond, CostPrice: costSecond, SafetyDays: 15, Initial: 24, Stock: 24},
		},
		Price: first, OriginalPrice: origFirst, OnSale: true, SelfOperated: true, Featured: featured, Views: 28 + order*7, SortOrder: order,
	}
}

func DefaultCatalog() []domain.Product {
	return []domain.Product{
		seedItem("strawberry", "fruit", "红颜草莓", "辽宁丹东", "当季热卖", "strawberry", "果香浓郁，果肉细嫩多汁，单果饱满。收到后建议冷藏保存，食用前用清水轻轻冲洗即可。", "500g", "1kg", 3990, 7290, 4990, 8990, 2600, 4800, true, 1),
		seedItem("grape", "fruit", "阳光玫瑰青提", "云南宾川", "清甜脆口", "grape", "颗颗饱满无籽，自带淡淡玫瑰花香，冰镇后脆甜爽口。", "500g", "1kg", 2990, 5590, 3990, 6990, 1950, 3650, true, 2),
		seedItem("orange", "fruit", "赣南脐橙", "江西赣州", "产地直发", "orange", "皮薄肉厚、汁水充盈，酸甜黄金配比，鲜食榨汁皆宜。", "1kg", "2.5kg", 2390, 4990, 2990, 5990, 1450, 3100, true, 3),
		seedItem("blueberry", "fruit", "大果蓝莓", "云南红河", "果粉自然", "blueberry", "18mm+ 脆甜大果，表面覆天然果粉，花青素丰富，收到请冷藏。", "125g × 2 盒", "125g × 4 盒", 3590, 6590, 4590, 7990, 2350, 4300, true, 4),
		seedItem("apple", "fruit", "红富士苹果", "陕西洛川", "冰糖心脆甜", "apple", "海拔高日照足，果肉紧致爽脆，清甜多汁，日常鲜食优选。", "1kg", "2.5kg", 2690, 5990, 3490, 7290, 1650, 3700, false, 5),
		seedItem("mango", "fruit", "金煌芒果", "海南三亚", "皮薄核小", "mango", "果肉金黄厚实无纤维，香甜软糯。常温放至微软轻捏有弹性时口感最佳。", "1kg", "2.5kg", 3290, 6990, 4290, 8590, 2100, 4450, true, 6),
		seedItem("mushroom", "dry", "山野干香菇", "福建古田", "干货精选", "mushroom", "肉厚伞圆、菌香醇厚。温水泡发 30 分钟后炖汤、红烧皆香。", "150g", "300g", 2590, 4790, 3290, 5890, 1550, 2900, false, 7),
		seedItem("date", "dry", "若羌红枣", "新疆若羌", "树上自然干", "date", "皮薄肉厚核小，甘甜不腻，开袋即食，也适合煲汤泡茶。", "500g", "1kg", 2690, 4890, 3590, 6290, 1600, 2950, false, 8),
		seedItem("chili", "hunan", "湖南手工剁椒", "湖南长沙", "鲜辣下饭", "chili", "农家鲜椒手工剁碎坛子腌制，鲜辣醇香，蒸鱼拌面绝配，开封请冷藏。", "220g × 1 瓶", "220g × 2 瓶", 1890, 3390, 2490, 4290, 1050, 1950, false, 9),
		seedItem("bacon", "hunan", "湘味烟熏腊肉", "湖南湘西", "传统柴火熏", "bacon", "农家土猪柴火慢熏，肥而不腻、瘦而不柴。烹煮前温水洗净充分加热。", "250g", "500g", 3590, 6490, 4590, 7990, 2300, 4200, false, 10),
		seedItem("gift", "gift", "四季鲜果礼盒", "产地精选", "节礼推荐", "gift", "严选当季 6 款精品鲜果搭配手提礼盒，支持企业定制贺卡，走亲访友及单位团购首选。", "标准礼盒", "尊享双份礼盒", 12900, 23900, 15900, 28900, 8400, 15800, true, 11),
	}
}

func DefaultCampaigns() []domain.Campaign {
	ends := time.Now().In(domain.CSTZone).Add(72 * time.Hour).Format("2006-01-02 15:04")
	return []domain.Campaign{
		{ID: "flash-strawberry", Kind: "flash", ProductID: "strawberry", SKUID: "strawberry-1", Title: "丹东红颜草莓 500g 限时秒杀", Badge: "立省 ¥10", Price: 2990, OriginalPrice: 3990, Active: true, EndsAt: ends},
		{ID: "flash-blueberry", Kind: "flash", ProductID: "blueberry", SKUID: "blueberry-1", Title: "云南大果蓝莓 2 盒装特惠", Badge: "立省 ¥7", Price: 2890, OriginalPrice: 3590, Active: true, EndsAt: ends},
		{ID: "group-grape", Kind: "group", ProductID: "grape", SKUID: "grape-2", Title: "阳光玫瑰青提 1kg 2人拼团", Badge: "2人成团省¥10", Price: 4590, OriginalPrice: 5590, TargetSize: 2, Active: true, EndsAt: ends},
		{ID: "group-gift", Kind: "group", ProductID: "gift", SKUID: "gift-1", Title: "四季鲜果礼盒 3人团购价", Badge: "3人团立减¥20", Price: 10900, OriginalPrice: 12900, TargetSize: 3, Active: true, EndsAt: ends},
	}
}

func DefaultRewards() []domain.Reward {
	return []domain.Reward{
		{Coupon: domain.Coupon{ID: "welcome", Title: "新人礼券", Amount: 500, Minimum: 5900}, Points: 0},
		{Coupon: domain.Coupon{ID: "points", Title: "积分兑换券", Amount: 1000, Minimum: 9900}, Points: 30},
		{Coupon: domain.Coupon{ID: "member", Title: "会员礼券", Amount: 1500, Minimum: 12900}, Points: 50},
	}
}

func DefaultStoreProfile() domain.StoreProfile {
	name := config.Env("MALL_STORE_NAME", "鲜果集")
	return domain.StoreProfile{
		Name:        name,
		BossName:    config.Env("MALL_CONTACT_NAME", "门店主理人"),
		BossTitle:   "店长",
		Contact:     config.Env("MALL_CONTACT_NAME", "门店客服"),
		Phone:       config.Env("MALL_CONTACT_PHONE", ""),
		WeChat:      config.Env("MALL_CONTACT_WECHAT", ""),
		Address:     config.Env("MALL_CONTACT_ADDRESS", ""),
		Latitude:    config.Env("MALL_CONTACT_LATITUDE", ""),
		Longitude:   config.Env("MALL_CONTACT_LONGITUDE", ""),
		Notice:      "承接单位团购、企业采购、批发合作 · 每日现摘直发 · 坏果包赔",
		Hours:          "每日 08:30 – 21:30",
		Description:    name + "深耕社区、链接产地，精选时令水果、南北干货、湖南特产与精品礼盒，支持在线下单、社区团购及企业定制采购。",
		DeliveryConfig: domain.DefaultDeliveryConfig(),
		Views:          411,
		Likes:          86,
	}
}

// SeedDefaults populates missing default collections, normalizes product prices, and initializes
// SKU stock entries. It returns true if any persisted domain data was seeded or mutated.
func SeedDefaults(d *StoreData, opts SeedOptions) bool {
	if d == nil {
		return false
	}
	EnsureMaps(d)

	changed := false

	if len(d.Merchants) == 0 {
		bossUser := strings.ToLower(strings.TrimSpace(opts.BossUser))
		bossPass := strings.TrimSpace(opts.BossPass)
		if bossPass == "" && opts.Demo {
			bossPass = "Fruit2026!"
		}
		if bossPass != "" {
			if bossUser == "" {
				bossUser = "boss"
			}
			d.Merchants = append(d.Merchants, NewBossMerchant(bossUser, bossPass))
			changed = true
		}
	}

	if len(d.Categories) == 0 {
		d.Categories = DefaultCategories()
		changed = true
	}
	if len(d.Products) == 0 {
		d.Products = DefaultCatalog()
		changed = true
	}
	if len(d.Campaigns) == 0 {
		d.Campaigns = DefaultCampaigns()
		changed = true
	}
	if len(d.Rewards) == 0 {
		d.Rewards = DefaultRewards()
		changed = true
	}

	if d.Store.Name == "" {
		d.Store = DefaultStoreProfile()
		changed = true
	} else {
		d.Store.Customized = true
		normCfg := domain.NormalizeDeliveryConfig(d.Store.DeliveryConfig)
		if !d.Store.DeliveryConfig.Configured || d.Store.DeliveryConfig.PickupNote != normCfg.PickupNote {
			d.Store.DeliveryConfig = normCfg
			changed = true
		}
	}

	for i := range d.Products {
		norm := NormalizeProduct(d.Products[i])
		if norm.Price != d.Products[i].Price || norm.OriginalPrice != d.Products[i].OriginalPrice {
			d.Products[i] = norm
			changed = true
		}
		for _, sku := range d.Products[i].SKUs {
			if _, exists := d.Stock[sku.ID]; !exists {
				stock := sku.Stock
				if stock <= 0 && sku.Initial > 0 {
					stock = sku.Initial
				}
				d.Stock[sku.ID] = stock
				changed = true
			}
		}
	}

	return changed
}
