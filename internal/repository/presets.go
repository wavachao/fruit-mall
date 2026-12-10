package repository

import (
	"strings"
	"time"

	"fruitmall/internal/config"
	"fruitmall/internal/domain"
)

// PresetCatalogTemplate holds a self-consistent starter catalog for an industry preset.
type PresetCatalogTemplate struct {
	Categories []domain.Category
	Products   []domain.Product
	Campaigns  []domain.Campaign
	Rewards    []domain.Reward
}

func seedPresetProduct(
	id, category, name, origin, tag, image, desc string,
	smallLabel, largeLabel string,
	firstPrice, secondPrice, origFirst, origSecond, costFirst, costSecond, safetyDays int,
	featured bool, order int,
	specs []domain.ProductSpec,
) domain.Product {
	return domain.Product{
		ID:          id,
		Category:    category,
		Name:        name,
		Origin:      origin,
		Tag:         tag,
		Image:       image,
		Specs:       specs,
		Description: desc,
		SKUs: []domain.SKU{
			{ID: id + "-1", Label: smallLabel, Price: firstPrice, OriginalPrice: origFirst, CostPrice: costFirst, SafetyDays: safetyDays, Initial: 60, Stock: 60},
			{ID: id + "-2", Label: largeLabel, Price: secondPrice, OriginalPrice: origSecond, CostPrice: costSecond, SafetyDays: safetyDays, Initial: 30, Stock: 30},
		},
		Price:         firstPrice,
		OriginalPrice: origFirst,
		OnSale:        true,
		SelfOperated:  true,
		Featured:      featured,
		Views:         32 + order*9,
		SortOrder:     order,
	}
}

func supermarketCatalogTemplate() PresetCatalogTemplate {
	ends := time.Now().In(domain.CSTZone).Add(72 * time.Hour).Format("2006-01-02 15:04")
	categories := []domain.Category{
		{ID: "dairy", Name: "乳品烘焙", Image: "dairy", SelfOperated: true, SortOrder: 1},
		{ID: "beverage", Name: "酒水饮料", Image: "beverage", SelfOperated: true, SortOrder: 2},
		{ID: "grain", Name: "米面粮油", Image: "grain-oil", SelfOperated: true, SortOrder: 3},
		{ID: "snacks", Name: "休闲零食", Image: "snacks", SelfOperated: true, SortOrder: 4},
		{ID: "daily", Name: "日用百货", Image: "daily", SelfOperated: true, SortOrder: 5},
		{ID: "fresh", Name: "生鲜果蔬", Image: "orange", SelfOperated: true, SortOrder: 6},
		{ID: "care", Name: "个人护理", Image: "care", SelfOperated: true, SortOrder: 7},
		{ID: "cleaning", Name: "家居清洁", Image: "cleaning", SelfOperated: true, SortOrder: 8},
	}

	products := []domain.Product{
		seedPresetProduct(
			"sm-milk", "dairy", "每日鲜语鲜牛奶", "GAP一级牧场", "冷链直供", "dairy",
			"优质生牛乳低温巴氏杀菌，每 100ml 含 3.6g 原生高钙乳蛋白，口感醇厚鲜甜，早餐与烘焙皆宜。",
			"720ml × 1瓶", "720ml × 2瓶", 1990, 3690, 2490, 4690, 1450, 2750, 14, true, 1,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "15天"},
				{Label: "储存方式", Value: "2–6℃冷藏"},
				{Label: "净含量", Value: "720ml/瓶"},
			},
		),
		seedPresetProduct(
			"sm-bread", "dairy", "醇香手撕吐司面包", "每日现烤", "早餐优选", "dairy",
			"选用进口黄油与阳光小麦粉低温发酵，麦香浓郁、松软拉丝，搭配牛奶咖啡轻松搞定元气早餐。",
			"400g/袋", "400g × 2袋", 1490, 2790, 1890, 3590, 980, 1850, 14, false, 2,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "7天"},
				{Label: "储存方式", Value: "阴凉干燥处"},
				{Label: "净含量", Value: "400g/袋"},
			},
		),
		seedPresetProduct(
			"sm-water", "beverage", "天然饮用矿泉水", "千岛湖水源", "整箱囤货", "beverage",
			"天然弱碱性矿泉水源地直灌，含钾、钠、钙、镁等天然矿物质，口感清冽甘甜，居家办公常备。",
			"550ml × 12瓶", "550ml × 24瓶整箱", 1890, 3490, 2400, 4500, 1350, 2550, 14, true, 3,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "24个月"},
				{Label: "储存方式", Value: "常温避光"},
				{Label: "净含量", Value: "550ml/瓶"},
			},
		),
		seedPresetProduct(
			"sm-tea", "beverage", "东方无糖乌龙茶", "福建安溪", "0糖0脂", "beverage",
			"原叶冷萃工艺保留乌龙兰花清香，0 糖 0 脂 0 卡，清爽解腻，冰镇饮用风味更佳。",
			"500ml × 6瓶", "500ml × 15瓶整箱", 2590, 5990, 3000, 7200, 1880, 4450, 14, false, 4,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "12个月"},
				{Label: "储存方式", Value: "阴凉避光保存"},
				{Label: "净含量", Value: "500ml/瓶"},
			},
		),
		seedPresetProduct(
			"sm-rice", "grain", "五常稻花香大米", "黑龙江五常", "当季新米", "grain-oil",
			"核心产区当季稻花香 2 号新米，米粒晶莹饱满、油亮清香，蒸煮软糯回甘、冷饭不回生。",
			"5kg 家庭装", "10kg 实惠装", 4990, 9290, 5990, 11500, 3750, 7100, 14, true, 5,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "12个月"},
				{Label: "储存方式", Value: "阴凉干燥密封"},
				{Label: "执行标准", Value: "GB/T 19266"},
			},
		),
		seedPresetProduct(
			"sm-oil", "grain", "物理压榨一级花生油", "山东青岛", "浓香压榨", "grain-oil",
			"精选当季大颗粒红衣花生纯物理压榨，色泽金黄透亮、炒菜浓香四溢，无化学溶剂残留。",
			"1.8L/桶", "5L 家庭桶", 5690, 13900, 6800, 16800, 4350, 10800, 14, false, 6,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "18个月"},
				{Label: "储存方式", Value: "常温避光"},
				{Label: "质量等级", Value: "压榨一级"},
			},
		),
		seedPresetProduct(
			"sm-nuts", "snacks", "每日混合坚果大礼包", "全球直采", "轻焙锁鲜", "snacks",
			"科学配比核桃仁、巴旦木、腰果、榛子、蔓越莓干与蓝莓干，低温轻焙保留酥脆本味，独立小袋防潮便携。",
			"25g × 15袋", "25g × 30袋礼盒", 3990, 7490, 4990, 9600, 2850, 5400, 14, true, 7,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "9个月"},
				{Label: "储存方式", Value: "密封阴凉处"},
				{Label: "净含量", Value: "375g / 750g"},
			},
		),
		seedPresetProduct(
			"sm-chips", "snacks", "海盐烘焙脆片分享装", "休闲零嘴", "非油炸更脆", "snacks",
			"精选马铃薯慢火烘焙搭配轻海盐调味，薄脆不油腻，追剧聚会办公室下午茶常备零食。",
			"110g × 3袋", "110g × 6袋", 1990, 3690, 2590, 4990, 1380, 2580, 14, false, 8,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "9个月"},
				{Label: "储存方式", Value: "常温防潮"},
				{Label: "净含量", Value: "110g/袋"},
			},
		),
		seedPresetProduct(
			"sm-tissue", "daily", "4层加厚柔韧抽纸", "原生木浆", "居家必囤", "daily",
			"100% 进口原生木浆四层加厚压花，湿水不易破、不含荧光增白剂，母婴家庭放心使用。",
			"100抽 × 8包", "100抽 × 24包整箱", 1990, 5290, 2690, 6990, 1420, 3880, 14, true, 9,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "36个月"},
				{Label: "规格参数", Value: "4层 × 100抽/包"},
				{Label: "主要原料", Value: "100%原生木浆"},
			},
		),
		seedPresetProduct(
			"sm-orange", "fresh", "精选赣南甜橙", "江西赣州", "生鲜直采", "orange",
			"商超每日直采精选果径，皮薄肉厚汁水丰盈，酸甜黄金比例，鲜食榨汁全家都爱。",
			"1.5kg 家庭装", "3kg 实惠箱", 2490, 4690, 3190, 5890, 1750, 3350, 14, true, 10,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "7–10天"},
				{Label: "储存方式", Value: "阴凉通风或冷藏"},
				{Label: "净含量", Value: "1.5kg / 3kg"},
			},
		),
		seedPresetProduct(
			"sm-shampoo", "care", "氨基酸控油蓬松洗发露", "日化精选", "温和净爽", "care",
			"三重氨基酸表活搭配植萃控油精华，绵密泡沫温和净澈头皮，洗后发丝轻盈蓬松不干涩。",
			"500ml 单瓶", "500ml × 2瓶套装", 4290, 7990, 5490, 10500, 2980, 5650, 14, false, 11,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "36个月"},
				{Label: "储存方式", Value: "常温避光"},
				{Label: "净含量", Value: "500ml/瓶"},
			},
		),
		seedPresetProduct(
			"sm-detergent", "cleaning", "酵素深层洁净洗衣液", "居家清洁", "持久留香", "cleaning",
			"活性蛋白酵素配方深入纤维瓦解油渍汗渍，低泡易漂不伤手，自然清新花香留香 48 小时。",
			"2kg 瓶装", "2kg 瓶装 + 2kg 补充装", 2990, 5290, 3990, 6990, 2050, 3680, 14, false, 12,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "36个月"},
				{Label: "储存方式", Value: "阴凉干燥处"},
				{Label: "净含量", Value: "2kg / 4kg"},
			},
		),
	}

	campaigns := []domain.Campaign{
		{ID: "sm-flash-milk", Kind: "flash", ProductID: "sm-milk", SKUID: "sm-milk-1", Title: "每日鲜语鲜牛奶 720ml 限时秒杀", Badge: "立省 ¥5", Price: 1490, OriginalPrice: 1990, Active: true, EndsAt: ends},
		{ID: "sm-flash-tissue", Kind: "flash", ProductID: "sm-tissue", SKUID: "sm-tissue-2", Title: "4层加厚抽纸 24包整箱直降", Badge: "直降 ¥10", Price: 4290, OriginalPrice: 5290, Active: true, EndsAt: ends},
		{ID: "sm-group-rice", Kind: "group", ProductID: "sm-rice", SKUID: "sm-rice-1", Title: "五常稻花香大米 5kg 2人拼团", Badge: "2人成团省¥8", Price: 4190, OriginalPrice: 4990, TargetSize: 2, Active: true, EndsAt: ends},
		{ID: "sm-group-nuts", Kind: "group", ProductID: "sm-nuts", SKUID: "sm-nuts-2", Title: "每日混合坚果 30袋礼盒 3人拼团", Badge: "3人团立减¥15", Price: 5990, OriginalPrice: 7490, TargetSize: 3, Active: true, EndsAt: ends},
	}

	rewards := []domain.Reward{
		{Coupon: domain.Coupon{ID: "sm-welcome", Title: "新人超市券", Amount: 500, Minimum: 3900}, Points: 0},
		{Coupon: domain.Coupon{ID: "sm-points", Title: "满减生活券", Amount: 1000, Minimum: 7900}, Points: 30},
		{Coupon: domain.Coupon{ID: "sm-member", Title: "家庭囤货券", Amount: 2000, Minimum: 14900}, Points: 60},
	}

	return PresetCatalogTemplate{
		Categories: categories,
		Products:   products,
		Campaigns:  campaigns,
		Rewards:    rewards,
	}
}

func generalRetailCatalogTemplate() PresetCatalogTemplate {
	ends := time.Now().In(domain.CSTZone).Add(72 * time.Hour).Format("2006-01-02 15:04")
	categories := []domain.Category{
		{ID: "home", Name: "家居日用", Image: "daily", SelfOperated: true, SortOrder: 1},
		{ID: "food", Name: "精选食品", Image: "snacks", SelfOperated: true, SortOrder: 2},
		{ID: "care", Name: "个护香氛", Image: "care", SelfOperated: true, SortOrder: 3},
		{ID: "gifts", Name: "精选礼盒", Image: "gift", SelfOperated: true, SortOrder: 4},
	}

	products := []domain.Product{
		seedPresetProduct(
			"gr-tumbler", "home", "316不锈钢轻羽保温杯", "品质严选", "长效锁温", "tumbler",
			"食品级 316 不锈钢内胆搭配真空隔热层，12 小时保温保冷，轻量杯身通勤出行随手携带。",
			"480ml 奶白色", "480ml 雾霾蓝", 7900, 7900, 10900, 10900, 4800, 4800, 21, true, 1,
			[]domain.ProductSpec{
				{Label: "材质", Value: "316不锈钢"},
				{Label: "容量", Value: "480ml"},
				{Label: "保温时长", Value: "12小时"},
			},
		),
		seedPresetProduct(
			"gr-storage", "home", "可折叠防尘收纳箱", "居家整理", "承重耐用", "daily",
			"加厚环保 PP 材质，顶部与前侧双开取物，闲置可快速折叠不占空间，衣物书籍收纳利器。",
			"大号 56L 单只", "大号 56L × 2只", 4900, 8900, 6900, 12900, 2900, 5400, 21, false, 2,
			[]domain.ProductSpec{
				{Label: "材质", Value: "环保加厚PP"},
				{Label: "容量", Value: "56L"},
				{Label: "尺寸", Value: "51 × 36 × 30 cm"},
			},
		),
		seedPresetProduct(
			"gr-coffee", "food", "精品手冲挂耳咖啡盒", "云南保山", "现烘鲜磨", "beverage",
			"精选高海拔阿拉比卡咖啡豆中深烘焙，带有坚果与黑巧风味，充氮锁鲜独立挂耳包随冲随享。",
			"10g × 12包", "10g × 24包", 4990, 8990, 6500, 11800, 3100, 5600, 21, true, 3,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "12个月"},
				{Label: "烘焙度", Value: "中深烘焙"},
				{Label: "净含量", Value: "120g / 240g"},
			},
		),
		seedPresetProduct(
			"gr-nuts", "food", "轻盐烘焙混合坚果罐", "精选产区", "健康轻食", "snacks",
			"大颗粒开心果、碧根果、夏威夷果与巴旦木组合，罐装密封锁脆，办公茶歇与居家分享皆宜。",
			"500g 单罐", "500g × 2罐", 5990, 10900, 7600, 14200, 3800, 7000, 21, false, 4,
			[]domain.ProductSpec{
				{Label: "保质期", Value: "8个月"},
				{Label: "储存方式", Value: "阴凉干燥密封"},
				{Label: "净含量", Value: "500g/罐"},
			},
		),
		seedPresetProduct(
			"gr-aroma", "care", "雪松白茶无火香薰", "天然植物精油", "质感家居", "care",
			"天然植物挥发精油调制清冷白茶雪松木质香调，持久扩香 60–90 天，提升客厅卧室氛围感。",
			"150ml 标准装", "150ml + 200ml 补充液", 6900, 10900, 8900, 13900, 4100, 6600, 21, true, 5,
			[]domain.ProductSpec{
				{Label: "香调", Value: "雪松白茶木质调"},
				{Label: "净含量", Value: "150ml"},
				{Label: "适用空间", Value: "卧室/客厅/书房"},
			},
		),
		seedPresetProduct(
			"gr-giftbox", "gifts", "生活美学精选伴手礼盒", "门店定制", "送礼优选", "gift",
			"内含轻羽保温杯、雪松白茶香薰与挂耳咖啡组合，配定制手提礼袋与祝福贺卡，适合商务与节庆赠礼。",
			"雅致标准礼盒", "尊享定制双礼盒", 16800, 31800, 21800, 39800, 10800, 20600, 21, true, 6,
			[]domain.ProductSpec{
				{Label: "礼盒规格", Value: "含手提袋与定制贺卡"},
				{Label: "定制服务", Value: "支持企业Logo定制"},
			},
		),
	}

	campaigns := []domain.Campaign{
		{ID: "gr-flash-coffee", Kind: "flash", ProductID: "gr-coffee", SKUID: "gr-coffee-1", Title: "云南手冲挂耳咖啡 12包 限时特惠", Badge: "立省 ¥10", Price: 3990, OriginalPrice: 4990, Active: true, EndsAt: ends},
		{ID: "gr-group-gift", Kind: "group", ProductID: "gr-giftbox", SKUID: "gr-giftbox-1", Title: "生活美学精选礼盒 2人拼团价", Badge: "2人团立减¥20", Price: 14800, OriginalPrice: 16800, TargetSize: 2, Active: true, EndsAt: ends},
	}

	rewards := []domain.Reward{
		{Coupon: domain.Coupon{ID: "gr-welcome", Title: "新人立减券", Amount: 500, Minimum: 5900}, Points: 0},
		{Coupon: domain.Coupon{ID: "gr-points", Title: "积分换购券", Amount: 1000, Minimum: 9900}, Points: 30},
		{Coupon: domain.Coupon{ID: "gr-member", Title: "会员尊享券", Amount: 2000, Minimum: 16900}, Points: 60},
	}

	return PresetCatalogTemplate{
		Categories: categories,
		Products:   products,
		Campaigns:  campaigns,
		Rewards:    rewards,
	}
}

// CatalogTemplateForPreset returns the starter categories, products, campaigns, and rewards for presetID.
func CatalogTemplateForPreset(presetID string) PresetCatalogTemplate {
	switch domain.NormalizePresetID(presetID) {
	case domain.PresetSupermarket:
		return supermarketCatalogTemplate()
	case domain.PresetGeneralRetail:
		return generalRetailCatalogTemplate()
	default:
		return PresetCatalogTemplate{
			Categories: DefaultCategories(),
			Products:   DefaultCatalog(),
			Campaigns:  DefaultCampaigns(),
			Rewards:    DefaultRewards(),
		}
	}
}

// DefaultStoreProfileForPreset builds the default StoreProfile for presetID, honoring
// storeNameOverride or MALL_STORE_NAME when set.
func DefaultStoreProfileForPreset(presetID, storeNameOverride string) domain.StoreProfile {
	spec := domain.GetPresetSpec(presetID)
	name := strings.TrimSpace(storeNameOverride)
	if name == "" {
		name = config.Env("MALL_STORE_NAME", spec.DefaultStoreName)
	}
	return domain.StoreProfile{
		Name:           name,
		BossName:       config.Env("MALL_CONTACT_NAME", "门店主理人"),
		BossTitle:      "店长",
		Contact:        config.Env("MALL_CONTACT_NAME", "门店客服"),
		Phone:          config.Env("MALL_CONTACT_PHONE", ""),
		WeChat:         config.Env("MALL_CONTACT_WECHAT", ""),
		Address:        config.Env("MALL_CONTACT_ADDRESS", ""),
		Latitude:       config.Env("MALL_CONTACT_LATITUDE", ""),
		Longitude:      config.Env("MALL_CONTACT_LONGITUDE", ""),
		Notice:         spec.DefaultNotice,
		Hours:          spec.DefaultHours,
		Description:    name + spec.DefaultDescription,
		DeliveryConfig: spec.DeliveryConfig,
		Storefront:     spec.Storefront,
		Views:          411,
		Likes:          86,
	}
}

// ListIndustryPresetSummaries returns summary cards for all built-in presets.
func ListIndustryPresetSummaries() []domain.IndustryPresetSummary {
	ids := domain.ListPresetIDs()
	out := make([]domain.IndustryPresetSummary, 0, len(ids))
	for _, id := range ids {
		spec := domain.GetPresetSpec(id)
		tpl := CatalogTemplateForPreset(id)
		catNames := make([]string, 0, len(tpl.Categories))
		for _, c := range tpl.Categories {
			catNames = append(catNames, c.Name)
		}
		out = append(out, domain.IndustryPresetSummary{
			ID:                 spec.ID,
			Name:               spec.Name,
			Subtitle:           spec.Subtitle,
			Description:        spec.Description,
			DefaultStoreName:   spec.DefaultStoreName,
			SampleCategories:   catNames,
			SampleProductCount: len(tpl.Products),
			Storefront:         spec.Storefront,
			DeliveryConfig:     spec.DeliveryConfig,
		})
	}
	return out
}
