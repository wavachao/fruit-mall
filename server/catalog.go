package main

import (
	"strings"
)

type category struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type sku struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Price   int    `json:"price"`
	Initial int    `json:"-"`
	Stock   int    `json:"stock"`
}

type product struct {
	ID          string `json:"id"`
	Category    string `json:"category"`
	Name        string `json:"name"`
	Origin      string `json:"origin"`
	Tag         string `json:"tag"`
	Image       string `json:"image"`
	Description string `json:"description"`
	SKUs        []sku  `json:"skus"`
	Price       int    `json:"price"`
	Sold        int    `json:"sold"`
}

var categories = []category{
	{"fruit", "时令水果", "orange"},
	{"dry", "南北干货", "mushroom"},
	{"hunan", "湖南特产", "chili"},
	{"gift", "礼品礼盒", "gift"},
	{"beauty", "美妆护肤", ""},
	{"uniform", "深圳校服", ""},
	{"fitness", "美体瘦身", ""},
	{"pets", "宠物用品", ""},
	{"cleaning", "日用清洁", ""},
	{"flowers", "鲜花绿植", ""},
	{"grocery", "食品酒水", ""},
	{"personal-care", "美妆个护", ""},
	{"bags", "箱包配饰", ""},
	{"appliances", "家用电器", ""},
	{"furnishings", "家居家纺", ""},
	{"outdoors", "运动户外", ""},
	{"office", "数码办公", ""},
	{"home", "家居百货", ""},
}

func item(id, group, name, origin, tag, image, desc, small, large string, first, second int) product {
	return product{id, group, name, origin, tag, image, desc,
		[]sku{{id + "-1", small, first, 50, 0}, {id + "-2", large, second, 24, 0}}, first, 0}
}

var catalog = []product{
	item("strawberry", "fruit", "红颜草莓", "辽宁丹东", "当季热卖", "strawberry", "果香浓郁，果肉细嫩。收到后冷藏，食用前用清水轻轻冲洗。", "500g", "1kg", 3990, 7290),
	item("grape", "fruit", "阳光玫瑰青提", "云南宾川", "清甜脆口", "grape", "果粒饱满，带淡淡玫瑰香。冷藏后口感更清爽。", "500g", "1kg", 2990, 5590),
	item("orange", "fruit", "赣南脐橙", "江西赣州", "当季", "orange", "果肉多汁，酸甜均衡。可直接切食，也适合榨汁。", "1kg", "2.5kg", 2390, 4990),
	item("blueberry", "fruit", "大果蓝莓", "云南红河", "果粉自然", "blueberry", "果肉紧实，自然果粉覆盖。收到后请冷藏。", "125g × 2 盒", "125g × 4 盒", 3590, 6590),
	item("apple", "fruit", "红富士苹果", "陕西洛川", "爽脆", "apple", "果肉脆甜，适合日常鲜食。阴凉处存放，切开后尽快食用。", "1kg", "2.5kg", 2690, 5990),
	item("mango", "fruit", "金煌芒果", "海南三亚", "香甜", "mango", "果肉厚实，香气浓郁。常温放至轻捏略软后食用。", "1kg", "2.5kg", 3290, 6990),
	item("mushroom", "dry", "山野干香菇", "福建古田", "干货精选", "mushroom", "香气醇厚。烹煮前用温水泡发，适合炖汤或红烧。", "150g", "300g", 2590, 4790),
	item("date", "dry", "若羌红枣", "新疆若羌", "干货精选", "date", "果肉厚实，可直接食用，也适合煮粥或泡茶。", "500g", "1kg", 2690, 4890),
	item("chili", "hunan", "湖南手工剁椒", "湖南长沙", "鲜辣下饭", "chili", "鲜椒剁碎后腌制，适合蒸鱼、拌面。开封后冷藏。", "220g × 1 瓶", "220g × 2 瓶", 1890, 3390),
	item("bacon", "hunan", "湘味烟熏腊肉", "湖南湘西", "地方风味", "bacon", "传统烟熏工艺，风味醇厚。食用前清洗并充分加热。", "250g", "500g", 3590, 6490),
	item("gift", "gift", "四季鲜果礼盒", "产地精选", "节礼推荐", "gift", "组合时令水果，适合走亲访友及企业采购。", "标准礼盒", "双份礼盒", 12900, 23900),
}

func findProduct(id string) (product, bool) {
	for _, p := range catalog {
		if p.ID == id {
			return p, true
		}
	}
	return product{}, false
}

func findSKU(id string) (product, sku, bool) {
	for _, p := range catalog {
		for _, s := range p.SKUs {
			if s.ID == id {
				return p, s, true
			}
		}
	}
	return product{}, sku{}, false
}

func withStock(p product, stock map[string]int) product {
	p.SKUs = append([]sku(nil), p.SKUs...)
	for i := range p.SKUs {
		p.SKUs[i].Stock = stock[p.SKUs[i].ID]
	}
	return p
}

func matches(p product, query string) bool {
	for _, word := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(strings.ToLower(p.Name+" "+p.Origin+" "+p.Tag), word) {
			return false
		}
	}
	return true
}

type benefit struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Price int    `json:"price"`
	Value int    `json:"value"`
	Days  int    `json:"days"`
	Rules string `json:"rules"`
}

var privilege = benefit{"fruit-pass", "鲜果特权卡", 3000, 3000, 365, "有效期内可抵扣普通商品订单金额，余额用完为止。"}
