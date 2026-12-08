package main

import (
	"slices"
	"strings"
	"time"
)

type category struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Image        string `json:"image"`
	SelfOperated bool   `json:"selfOperated"`
	SortOrder    int    `json:"sortOrder"`
}

type sku struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Price         int    `json:"price"`
	OriginalPrice int    `json:"originalPrice,omitempty"`
	Initial       int    `json:"-"`
	Stock         int    `json:"stock"`
}

type product struct {
	ID            string   `json:"id"`
	Category      string   `json:"category"`
	Name          string   `json:"name"`
	Origin        string   `json:"origin"`
	Tag           string   `json:"tag"`
	Image         string   `json:"image"`
	Images        []string `json:"images,omitempty"`
	Description   string   `json:"description"`
	SKUs          []sku    `json:"skus"`
	Price         int      `json:"price"`
	OriginalPrice int      `json:"originalPrice,omitempty"`
	Sold          int      `json:"sold"`
	OnSale        bool     `json:"onSale"`
	SelfOperated  bool     `json:"selfOperated"`
	Featured      bool     `json:"featured"`
	Views         int      `json:"views"`
	SortOrder     int      `json:"sortOrder"`
}

type campaign struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"` // "flash" or "group"
	ProductID     string `json:"productId"`
	SKUID         string `json:"skuId"`
	Title         string `json:"title"`
	Badge         string `json:"badge"`
	Price         int    `json:"price"`
	OriginalPrice int    `json:"originalPrice"`
	TargetSize    int    `json:"targetSize,omitempty"`
	Active        bool   `json:"active"`
	EndsAt        string `json:"endsAt,omitempty"`
}

type groupSession struct {
	ID          string    `json:"id"`
	CampaignID  string    `json:"campaignId"`
	ProductID   string    `json:"productId"`
	SKUID       string    `json:"skuId"`
	ProductName string    `json:"productName"`
	Image       string    `json:"image"`
	Price       int       `json:"price"`
	LeaderName  string    `json:"leaderName"`
	TargetSize  int       `json:"targetSize"`
	Members     []string  `json:"members"`
	MemberIDs   []string  `json:"memberIds,omitempty"`
	Status      string    `json:"status"` // "open" or "completed"
	CreatedAt   time.Time `json:"createdAt"`
}

type storeProfile struct {
	Name        string `json:"name"`
	BossName    string `json:"bossName"`
	BossTitle   string `json:"bossTitle"`
	Contact     string `json:"contact"`
	Phone       string `json:"phone"`
	WeChat      string `json:"wechat"`
	Address     string `json:"address"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
	Notice      string `json:"notice"`
	Hours       string `json:"hours"`
	Description string `json:"description"`
	Views       int    `json:"views"`
	Likes       int    `json:"likes"`
	Customized  bool   `json:"-"`
}

func defaultCategories() []category {
	return []category{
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

func item(id, group, name, origin, tag, image, desc, small, large string, first, second, origFirst, origSecond int, featured bool, order int) product {
	return product{
		ID: id, Category: group, Name: name, Origin: origin, Tag: tag, Image: image, Description: desc,
		SKUs: []sku{
			{ID: id + "-1", Label: small, Price: first, OriginalPrice: origFirst, Initial: 50, Stock: 50},
			{ID: id + "-2", Label: large, Price: second, OriginalPrice: origSecond, Initial: 24, Stock: 24},
		},
		Price: first, OriginalPrice: origFirst, OnSale: true, SelfOperated: true, Featured: featured, Views: 28 + order*7, SortOrder: order,
	}
}

func defaultCatalog() []product {
	return []product{
		item("strawberry", "fruit", "红颜草莓", "辽宁丹东", "当季热卖", "strawberry", "果香浓郁，果肉细嫩多汁，单果饱满。收到后建议冷藏保存，食用前用清水轻轻冲洗即可。", "500g", "1kg", 3990, 7290, 4990, 8990, true, 1),
		item("grape", "fruit", "阳光玫瑰青提", "云南宾川", "清甜脆口", "grape", "颗颗饱满无籽，自带淡淡玫瑰花香，冰镇后脆甜爽口。", "500g", "1kg", 2990, 5590, 3990, 6990, true, 2),
		item("orange", "fruit", "赣南脐橙", "江西赣州", "产地直发", "orange", "皮薄肉厚、汁水充盈，酸甜黄金配比，鲜食榨汁皆宜。", "1kg", "2.5kg", 2390, 4990, 2990, 5990, true, 3),
		item("blueberry", "fruit", "大果蓝莓", "云南红河", "果粉自然", "blueberry", "18mm+ 脆甜大果，表面覆天然果粉，花青素丰富，收到请冷藏。", "125g × 2 盒", "125g × 4 盒", 3590, 6590, 4590, 7990, true, 4),
		item("apple", "fruit", "红富士苹果", "陕西洛川", "冰糖心脆甜", "apple", "海拔高日照足，果肉紧致爽脆，清甜多汁，日常鲜食优选。", "1kg", "2.5kg", 2690, 5990, 3490, 7290, false, 5),
		item("mango", "fruit", "金煌芒果", "海南三亚", "皮薄核小", "mango", "果肉金黄厚实无纤维，香甜软糯。常温放至微软轻捏有弹性时口感最佳。", "1kg", "2.5kg", 3290, 6990, 4290, 8590, true, 6),
		item("mushroom", "dry", "山野干香菇", "福建古田", "干货精选", "mushroom", "肉厚伞圆、菌香醇厚。温水泡发 30 分钟后炖汤、红烧皆香。", "150g", "300g", 2590, 4790, 3290, 5890, false, 7),
		item("date", "dry", "若羌红枣", "新疆若羌", "树上自然干", "date", "皮薄肉厚核小，甘甜不腻，开袋即食，也适合煲汤泡茶。", "500g", "1kg", 2690, 4890, 3590, 6290, false, 8),
		item("chili", "hunan", "湖南手工剁椒", "湖南长沙", "鲜辣下饭", "chili", "农家鲜椒手工剁碎坛子腌制，鲜辣醇香，蒸鱼拌面绝配，开封请冷藏。", "220g × 1 瓶", "220g × 2 瓶", 1890, 3390, 2490, 4290, false, 9),
		item("bacon", "hunan", "湘味烟熏腊肉", "湖南湘西", "传统柴火熏", "bacon", "农家土猪柴火慢熏，肥而不腻、瘦而不柴。烹煮前温水洗净充分加热。", "250g", "500g", 3590, 6490, 4590, 7990, false, 10),
		item("gift", "gift", "四季鲜果礼盒", "产地精选", "节礼推荐", "gift", "严选当季 6 款精品鲜果搭配手提礼盒，支持企业定制贺卡，走亲访友及单位团购首选。", "标准礼盒", "尊享双份礼盒", 12900, 23900, 15900, 28900, true, 11),
	}
}

func defaultCampaigns() []campaign {
	ends := time.Now().In(time.FixedZone("CST", 8*60*60)).Add(72 * time.Hour).Format("2006-01-02 15:04")
	return []campaign{
		{ID: "flash-strawberry", Kind: "flash", ProductID: "strawberry", SKUID: "strawberry-1", Title: "丹东红颜草莓 500g 限时秒杀", Badge: "直降 ¥10", Price: 2990, OriginalPrice: 3990, Active: true, EndsAt: ends},
		{ID: "flash-blueberry", Kind: "flash", ProductID: "blueberry", SKUID: "blueberry-1", Title: "云南大果蓝莓 2 盒装特惠", Badge: "限时 8 折", Price: 2890, OriginalPrice: 3590, Active: true, EndsAt: ends},
		{ID: "group-grape", Kind: "group", ProductID: "grape", SKUID: "grape-2", Title: "阳光玫瑰青提 1kg 2人拼团", Badge: "2人成团省¥10", Price: 4590, OriginalPrice: 5590, TargetSize: 2, Active: true, EndsAt: ends},
		{ID: "group-gift", Kind: "group", ProductID: "gift", SKUID: "gift-1", Title: "四季鲜果礼盒 3人团购价", Badge: "3人团立减¥20", Price: 10900, OriginalPrice: 12900, TargetSize: 3, Active: true, EndsAt: ends},
	}
}

func defaultRewards() []reward {
	return []reward{
		{coupon{ID: "welcome", Title: "新人礼券", Amount: 500, Minimum: 5900}, 0},
		{coupon{ID: "points", Title: "积分兑换券", Amount: 1000, Minimum: 9900}, 30},
		{coupon{ID: "member", Title: "会员礼券", Amount: 1500, Minimum: 12900}, 50},
	}
}

func defaultStoreProfile() storeProfile {
	name := env("MALL_STORE_NAME", "鲜果集")
	return storeProfile{
		Name:        name,
		BossName:    env("MALL_CONTACT_NAME", "门店主理人"),
		BossTitle:   "店长",
		Contact:     env("MALL_CONTACT_NAME", "门店客服"),
		Phone:       env("MALL_CONTACT_PHONE", ""),
		WeChat:      env("MALL_CONTACT_WECHAT", ""),
		Address:     env("MALL_CONTACT_ADDRESS", ""),
		Latitude:    env("MALL_CONTACT_LATITUDE", ""),
		Longitude:   env("MALL_CONTACT_LONGITUDE", ""),
		Notice:      "承接单位团购、企业采购、批发合作 · 每日现摘直发 · 满 ¥99 包邮 · 坏果包赔",
		Hours:       "每日 08:30 – 21:30",
		Description: name + "深耕社区、链接产地，精选时令水果、南北干货、湖南特产与精品礼盒，支持在线下单、社区团购及企业定制采购。",
		Views:       411,
		Likes:       86,
	}
}

func (d *data) findProduct(id string) (product, bool) {
	for _, p := range d.Products {
		if p.ID == id {
			return p, true
		}
	}
	return product{}, false
}

func (d *data) findSKU(id string) (product, sku, bool) {
	for _, p := range d.Products {
		for _, s := range p.SKUs {
			if s.ID == id {
				return p, s, true
			}
		}
	}
	return product{}, sku{}, false
}

func (d *data) findCampaign(id string) (campaign, bool) {
	for _, c := range d.Campaigns {
		if c.ID == id {
			return c, true
		}
	}
	return campaign{}, false
}

func normalizeProduct(p product) product {
	if len(p.SKUs) > 0 {
		minPrice := p.SKUs[0].Price
		minOrig := p.SKUs[0].OriginalPrice
		for _, s := range p.SKUs {
			if s.Price < minPrice {
				minPrice = s.Price
				minOrig = s.OriginalPrice
			}
		}
		p.Price = minPrice
		if minOrig > minPrice {
			p.OriginalPrice = minOrig
		}
	}
	return p
}

func withStock(p product, stock map[string]int) product {
	p.SKUs = append([]sku(nil), p.SKUs...)
	if len(p.Images) > 0 {
		p.Images = slices.Clone(p.Images)
	}
	for i := range p.SKUs {
		if v, ok := stock[p.SKUs[i].ID]; ok {
			p.SKUs[i].Stock = v
		}
	}
	return normalizeProduct(p)
}

func matches(p product, query string) bool {
	for _, word := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(strings.ToLower(p.Name+" "+p.Origin+" "+p.Tag+" "+p.Description), word) {
			return false
		}
	}
	return true
}

func sortedCategories(list []category) []category {
	out := slices.Clone(list)
	slices.SortStableFunc(out, func(a, b category) int { return a.SortOrder - b.SortOrder })
	return out
}

type benefit struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Price int    `json:"price"`
	Value int    `json:"value"`
	Days  int    `json:"days"`
	Rules string `json:"rules"`
}

var privilege = benefit{"fruit-pass", "鲜果特权卡", 3000, 3000, 365, "有效期内可抵扣普通商品订单金额，余额用完为止，可与门店优惠券叠加使用。"}
