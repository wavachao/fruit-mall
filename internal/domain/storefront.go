package domain

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	PresetFreshFruit    = "fresh_fruit"
	PresetSupermarket   = "supermarket"
	PresetGeneralRetail = "general_retail"
)

var hexColorRegex = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// StorePromise defines a storefront trust/service guarantee badge.
type StorePromise struct {
	Title string `json:"title"`
	Desc  string `json:"desc"`
	Icon  string `json:"icon"`
}

// ThemeConfig defines dynamic storefront visual tokens and hero assets.
type ThemeConfig struct {
	Primary        string         `json:"primary"`
	PrimaryDark    string         `json:"primaryDark"`
	Accent         string         `json:"accent"`
	HeaderBgLight  string         `json:"headerBgLight"`
	HeaderBgDark   string         `json:"headerBgDark"`
	MeHeaderLight  string         `json:"meHeaderLight"`
	MeHeaderDark   string         `json:"meHeaderDark"`
	BrandBadgeText string         `json:"brandBadgeText"`
	LogoURL        string         `json:"logoUrl"`
	HeroImage      string         `json:"heroImage"`
	HeroBadge      string         `json:"heroBadge"`
	HeroTitle      string         `json:"heroTitle"`
	HeroSubtitle   string         `json:"heroSubtitle"`
	SiteHeroImage  string         `json:"siteHeroImage"`
	SiteTagline    string         `json:"siteTagline"`
	Promises       []StorePromise `json:"promises"`
}

// TerminologyConfig defines industry-specific UX copy, labels, and templates.
type TerminologyConfig struct {
	MemberTerm           string   `json:"memberTerm"`
	AnonymousAuthor      string   `json:"anonymousAuthor"`
	OriginLabel          string   `json:"originLabel"`
	OriginFallback       string   `json:"originFallback"`
	SearchPlaceholder    string   `json:"searchPlaceholder"`
	HotKeywords          []string `json:"hotKeywords"`
	HomeRecommendTitle   string   `json:"homeRecommendTitle"`
	EmptyShippingTip     string   `json:"emptyShippingTip"`
	B2BBannerText        string   `json:"b2bBannerText"`
	ReferralTitle        string   `json:"referralTitle"`
	ReferralSubtitle     string   `json:"referralSubtitle"`
	OrderNotePlaceholder string   `json:"orderNotePlaceholder"`
	DefaultGoodsDesc     string   `json:"defaultGoodsDesc"`
	DeliveredNote        string   `json:"deliveredNote"`
	DefaultCity          string   `json:"defaultCity"`
	ReviewDimensions     []string `json:"reviewDimensions"`
	ReviewQuickTags      []string `json:"reviewQuickTags"`
	MerchantQuickReplies []string `json:"merchantQuickReplies"`
	ReviewPlaceholder    string   `json:"reviewPlaceholder"`
	SKUUnitTemplates     []string `json:"skuUnitTemplates"`
	CargoFirstClass      string   `json:"cargoFirstClass"`
	CargoSecondClass     string   `json:"cargoSecondClass"`
}

// StorefrontModules toggles customer-facing retail features per vertical or merchant.
type StorefrontModules struct {
	Configured          bool `json:"configured,omitempty"`
	EnableFlashSale     bool `json:"enableFlashSale"`
	EnableGroupBuy      bool `json:"enableGroupBuy"`
	EnablePointsCheckIn bool `json:"enablePointsCheckIn"`
	EnableLuckyDraw     bool `json:"enableLuckyDraw"`
	EnablePrivilegePass bool `json:"enablePrivilegePass"`
	EnableReviews       bool `json:"enableReviews"`
	EnableBusinessCard  bool `json:"enableBusinessCard"`
	EnableOfficialSite  bool `json:"enableOfficialSite"`
	EnableInquiries     bool `json:"enableInquiries"`
}

// UnmarshalJSON detects explicit module keys in JSON payloads so saving all-false
// module toggles is preserved distinctly from an unconfigured zero-value struct.
func (m *StorefrontModules) UnmarshalJSON(b []byte) error {
	type modulesAlias StorefrontModules
	var aux modulesAlias
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	*m = StorefrontModules(aux)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err == nil {
		for _, key := range []string{
			"configured",
			"enableFlashSale", "enableGroupBuy", "enablePointsCheckIn",
			"enableLuckyDraw", "enablePrivilegePass", "enableReviews",
			"enableBusinessCard", "enableOfficialSite", "enableInquiries",
		} {
			if _, ok := raw[key]; ok {
				m.Configured = true
				break
			}
		}
	}
	return nil
}

// AnalyticsDefaults holds vertical-specific fallback BI & inventory thresholds.
type AnalyticsDefaults struct {
	DefaultMarginPct  int `json:"defaultMarginPct"`
	DefaultSafetyDays int `json:"defaultSafetyDays"`
	LowStockThreshold int `json:"lowStockThreshold"`
}

// StorefrontConfig is the root multi-vertical configuration persisted on StoreProfile.
type StorefrontConfig struct {
	PresetID          string            `json:"presetId"`
	Theme             ThemeConfig       `json:"theme"`
	Terminology       TerminologyConfig `json:"terminology"`
	Modules           StorefrontModules `json:"modules"`
	Privilege         Benefit           `json:"privilege"`
	AnalyticsDefaults AnalyticsDefaults `json:"analyticsDefaults"`
}

// PresetSpec describes a built-in industry preset template.
type PresetSpec struct {
	ID                 string
	Name               string
	Subtitle           string
	Description        string
	DefaultStoreName   string
	DefaultHours       string
	DefaultNotice      string
	DefaultDescription string
	Storefront         StorefrontConfig
	DeliveryConfig     DeliveryConfig
}

// IndustryPresetSummary is the public/admin API view for listing industry presets.
type IndustryPresetSummary struct {
	ID                 string           `json:"id"`
	Name               string           `json:"name"`
	Subtitle           string           `json:"subtitle"`
	Description        string           `json:"description"`
	DefaultStoreName   string           `json:"defaultStoreName"`
	SampleCategories   []string         `json:"sampleCategories"`
	SampleProductCount int              `json:"sampleProductCount"`
	Storefront         StorefrontConfig `json:"storefront"`
	DeliveryConfig     DeliveryConfig   `json:"deliveryConfig"`
}

// ApplyPresetRequest configures how an industry preset is applied to a store.
type ApplyPresetRequest struct {
	PresetID         string `json:"presetId"`
	ApplyTheme       *bool  `json:"applyTheme"`
	ApplyTerminology *bool  `json:"applyTerminology"`
	ApplyDelivery    *bool  `json:"applyDelivery"`
	ApplyModules     *bool  `json:"applyModules"`
	ApplyPrivilege   *bool  `json:"applyPrivilege"`
	ApplyAnalytics   *bool  `json:"applyAnalytics"`
	ApplyStoreCopy   *bool  `json:"applyStoreCopy"`
	ReplaceCatalog   bool   `json:"replaceCatalog"`
}

// ApplyPresetResult is returned by POST /api/admin/presets/apply.
type ApplyPresetResult struct {
	Store           StoreProfile `json:"store"`
	PresetID        string       `json:"presetId"`
	CatalogReplaced bool         `json:"catalogReplaced"`
	CategoryCount   int          `json:"categoryCount"`
	ProductCount    int          `json:"productCount"`
	CampaignCount   int          `json:"campaignCount"`
	RewardCount     int          `json:"rewardCount"`
}

// ListPresetIDs returns the canonical ordered list of supported industry preset IDs.
func ListPresetIDs() []string {
	return []string{PresetSupermarket, PresetFreshFruit, PresetGeneralRetail}
}

// IsValidPresetID reports whether id matches one of the built-in industry presets.
func IsValidPresetID(id string) bool {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case PresetSupermarket, PresetFreshFruit, PresetGeneralRetail:
		return true
	default:
		return false
	}
}

// NormalizePresetID canonicalizes presetID and defaults unknown/empty values to fresh_fruit.
func NormalizePresetID(id string) string {
	switch strings.ToLower(strings.TrimSpace(id)) {
	case PresetSupermarket:
		return PresetSupermarket
	case PresetGeneralRetail:
		return PresetGeneralRetail
	default:
		return PresetFreshFruit
	}
}

func defaultEnabledModules() StorefrontModules {
	return StorefrontModules{
		Configured:          true,
		EnableFlashSale:     true,
		EnableGroupBuy:      true,
		EnablePointsCheckIn: true,
		EnableLuckyDraw:     true,
		EnablePrivilegePass: true,
		EnableReviews:       true,
		EnableBusinessCard:  true,
		EnableOfficialSite:  true,
		EnableInquiries:     true,
	}
}

// DefaultDeliveryConfigForPreset returns the recommended fulfillment rules for a preset.
func DefaultDeliveryConfigForPreset(presetID string) DeliveryConfig {
	switch NormalizePresetID(presetID) {
	case PresetSupermarket:
		return DeliveryConfig{
			Configured:           true,
			LocalEnabled:         true,
			LocalMinOrder:        2900,
			LocalBaseFee:         500,
			LocalFreeThreshold:   5900,
			LocalMaxRadiusKM:     5,
			LocalBaseDistanceKM:  3,
			LocalExtraFeePerKM:   200,
			PickupEnabled:        true,
			PickupNote:           "到店后请向收银台出示订单中的 6 位自提核销码",
			ExpressEnabled:       true,
			ExpressBaseFee:       800,
			ExpressFreeThreshold: 8800,
			TimeSlots: []string{
				"尽快送达（约 30–60 分钟）",
				"今日上午 08:30–12:00",
				"今日下午 14:00–18:00",
				"今日晚间 18:00–22:00",
				"明日上午 08:30–12:00",
			},
		}
	case PresetGeneralRetail:
		return DeliveryConfig{
			Configured:           true,
			LocalEnabled:         true,
			LocalMinOrder:        3900,
			LocalBaseFee:         600,
			LocalFreeThreshold:   7900,
			LocalMaxRadiusKM:     8,
			LocalBaseDistanceKM:  3,
			LocalExtraFeePerKM:   200,
			PickupEnabled:        true,
			PickupNote:           "到店后请向店员出示订单中的 6 位自提核销码",
			ExpressEnabled:       true,
			ExpressBaseFee:       800,
			ExpressFreeThreshold: 9900,
			TimeSlots: []string{
				"尽快送达（约 1 小时内）",
				"今日上午 09:00–12:00",
				"今日下午 14:00–18:00",
				"今日晚间 18:00–21:00",
				"明日上午 09:00–12:00",
			},
		}
	default:
		return DefaultDeliveryConfig()
	}
}

// DefaultStorefrontConfig returns a complete normalized StorefrontConfig for presetID.
func DefaultStorefrontConfig(presetID string) StorefrontConfig {
	switch NormalizePresetID(presetID) {
	case PresetSupermarket:
		return StorefrontConfig{
			PresetID: PresetSupermarket,
			Theme: ThemeConfig{
				Primary:        "#1668DC",
				PrimaryDark:    "#0F4EA8",
				Accent:         "#FF5A1F",
				HeaderBgLight:  "#D6ECFF",
				HeaderBgDark:   "#0F223A",
				MeHeaderLight:  "#FF7A2F",
				MeHeaderDark:   "#331C12",
				BrandBadgeText: "超",
				LogoURL:        "",
				HeroImage:      "market-hero",
				HeroBadge:      "社区直供 · 品质严选",
				HeroTitle:      "每日新鲜补货，民生好物一站配齐",
				HeroSubtitle:   "乳品烘焙、酒水饮料、米面粮油与日用百货一站配齐",
				SiteHeroImage:  "market-hero",
				SiteTagline:    "社区严选便利生活超市 · 正品保障 · 便捷履约",
				Promises: []StorePromise{
					{Title: "正品直采", Desc: "商超品牌直供，生产日期新鲜可溯", Icon: "✓"},
					{Title: "多元履约", Desc: "同城配送与到店自提可选，时效以地址及门店运力为准", Icon: "⚡"},
					{Title: "售后无忧", Desc: "破损漏液包赔，门店客服快速响应", Icon: "♥"},
				},
			},
			Terminology: TerminologyConfig{
				MemberTerm:           "会员",
				AnonymousAuthor:      "匿名顾客",
				OriginLabel:          "品牌/产地",
				OriginFallback:       "商超严选",
				SearchPlaceholder:    "搜索牛奶、矿泉水、大米、零食、抽纸",
				HotKeywords:          []string{"鲜牛奶", "矿泉水", "五常大米", "抽纸", "混合坚果", "洗衣液"},
				HomeRecommendTitle:   "热销榜单",
				EmptyShippingTip:     "支持同城配送、到店自提与全国快递",
				B2BBannerText:        "承接企业福利采购、社区团购、批量供货合作",
				ReferralTitle:        "邀请邻里逛超市",
				ReferralSubtitle:     "把好物分享给邻居与好友，下单同享超市会员优惠",
				OrderNotePlaceholder: "选填：如放门口、需要购物袋、指定送货时间等",
				DefaultGoodsDesc:     "商超日用商品",
				DeliveredNote:        "商品已送达指定收货点，请及时核对签收",
				DefaultCity:          "长沙市",
				ReviewDimensions:     []string{"商品品质", "生产日期", "包装配送"},
				ReviewQuickTags:      []string{"日期新鲜", "正品保障", "包装严实", "配送很快", "性价比高", "会回购"},
				MerchantQuickReplies: []string{
					"感谢您的认可！门店每日补货保障日期新鲜，欢迎常来～",
					"收到您的宝贵反馈，我们会持续优化打包与配送体验！",
					"非常抱歉给您带来不便，请联系门店客服第一时间为您补发或退款。",
				},
				ReviewPlaceholder: "分享商品品质、生产日期与包装配送体验，帮助更多邻里选购",
				SKUUnitTemplates:  []string{"单瓶/单件", "整箱/多连包", "家庭装", "500g", "1kg", "5kg"},
				CargoFirstClass:   "百货",
				CargoSecondClass:  "便利店",
			},
			Modules: defaultEnabledModules(),
			Privilege: Benefit{
				ID:    "supermarket-pass",
				Title: "超市省钱卡",
				Price: 1990,
				Value: 3000,
				Days:  365,
				Rules: "有效期内可抵扣超市常规商品订单金额，余额用完为止，可与门店优惠券叠加使用。",
			},
			AnalyticsDefaults: AnalyticsDefaults{
				DefaultMarginPct:  22,
				DefaultSafetyDays: 14,
				LowStockThreshold: 15,
			},
		}

	case PresetGeneralRetail:
		return StorefrontConfig{
			PresetID: PresetGeneralRetail,
			Theme: ThemeConfig{
				Primary:        "#3B5BDB",
				PrimaryDark:    "#2B44B3",
				Accent:         "#F76707",
				HeaderBgLight:  "#E2E8F0",
				HeaderBgDark:   "#161E2E",
				MeHeaderLight:  "#F76707",
				MeHeaderDark:   "#331D10",
				BrandBadgeText: "选",
				LogoURL:        "",
				HeroImage:      "market-hero",
				HeroBadge:      "品质优选 · 门店直发",
				HeroTitle:      "精选生活好物，质感日常随心购",
				HeroSubtitle:   "家居日用、精选食品、个护香氛与伴手礼盒一站选购",
				SiteHeroImage:  "market-hero",
				SiteTagline:    "品质生活零售集合店 · 严选好物 · 贴心售后",
				Promises: []StorePromise{
					{Title: "品质严选", Desc: "源头品牌直供，注重质感与实用体验", Icon: "✓"},
					{Title: "多元履约", Desc: "支持同城闪送、到店自提与全国快递", Icon: "⚡"},
					{Title: "售后保障", Desc: "7 天无忧售后，专属客服快速跟进", Icon: "♥"},
				},
			},
			Terminology: TerminologyConfig{
				MemberTerm:           "会员",
				AnonymousAuthor:      "匿名用户",
				OriginLabel:          "品牌/产地",
				OriginFallback:       "门店严选",
				SearchPlaceholder:    "搜索家居、香薰、零食礼盒、个护好物",
				HotKeywords:          []string{"保温杯", "香薰", "坚果礼盒", "收纳箱", "洗护套装"},
				HomeRecommendTitle:   "店主推荐",
				EmptyShippingTip:     "支持同城配送、到店自提与全国快递",
				B2BBannerText:        "企业团购、商务伴手礼定制及批量采购欢迎咨询",
				ReferralTitle:        "分享好物给好友",
				ReferralSubtitle:     "把心仪好物分享给朋友，同享门店会员礼遇",
				OrderNotePlaceholder: "选填：如颜色款式偏好、礼盒包装、开票或配送要求等",
				DefaultGoodsDesc:     "精选零售商品",
				DeliveredNote:        "商品已送达指定收货点，请及时查收确认",
				DefaultCity:          "长沙市",
				ReviewDimensions:     []string{"商品质量", "描述相符", "物流包装"},
				ReviewQuickTags:      []string{"质量很好", "描述相符", "包装精致", "发货迅速", "服务周到", "值得回购"},
				MerchantQuickReplies: []string{
					"感谢您的信任与支持！我们会持续为您严选高性价比好物～",
					"感谢您的真实反馈，我们会不断打磨商品与服务体验！",
					"非常抱歉给您带来不便，请联系门店客服第一时间妥善处理。",
				},
				ReviewPlaceholder: "分享商品质量、使用体验与物流包装，帮助更多顾客参考",
				SKUUnitTemplates:  []string{"标准款", "升级款", "套装", "礼盒装", "单件"},
				CargoFirstClass:   "百货",
				CargoSecondClass:  "日用百货",
			},
			Modules: defaultEnabledModules(),
			Privilege: Benefit{
				ID:    "member-pass",
				Title: "会员储值卡",
				Price: 5000,
				Value: 5500,
				Days:  365,
				Rules: "有效期内可抵扣门店常规商品订单金额，充值即享加赠余额，可与优惠券叠加使用。",
			},
			AnalyticsDefaults: AnalyticsDefaults{
				DefaultMarginPct:  30,
				DefaultSafetyDays: 21,
				LowStockThreshold: 10,
			},
		}

	default:
		return StorefrontConfig{
			PresetID: PresetFreshFruit,
			Theme: ThemeConfig{
				Primary:        "#2D7A46",
				PrimaryDark:    "#1D5A31",
				Accent:         "#FF5D22",
				HeaderBgLight:  "#D3EFB6",
				HeaderBgDark:   "#14241A",
				MeHeaderLight:  "#FF8C3E",
				MeHeaderDark:   "#321C12",
				BrandBadgeText: "鲜",
				LogoURL:        "",
				HeroImage:      "seasonal",
				HeroBadge:      "当季现摘 · 产地直发",
				HeroTitle:      "时令鲜果每日鲜达，坏果包赔",
				HeroSubtitle:   "精选丹东草莓、云南蓝莓、赣南脐橙与定制礼盒，产地直发",
				SiteHeroImage:  "basket",
				SiteTagline:    "深耕社区 · 链接产地 · 每日现摘直发",
				Promises: []StorePromise{
					{Title: "产地直采", Desc: "核心产区现摘，拒绝隔夜库存", Icon: "✓"},
					{Title: "冷链鲜达", Desc: "同城即时配送 / 全国顺丰冷链", Icon: "⚡"},
					{Title: "坏果包赔", Desc: "签收 24 小时内坏果极速赔付", Icon: "♥"},
				},
			},
			Terminology: TerminologyConfig{
				MemberTerm:           "果友",
				AnonymousAuthor:      "匿名果友",
				OriginLabel:          "产地",
				OriginFallback:       "产地精选",
				SearchPlaceholder:    "搜索草莓、蓝莓、脐橙、青提、礼盒",
				HotKeywords:          []string{"红颜草莓", "阳光玫瑰", "大果蓝莓", "赣南脐橙", "鲜果礼盒"},
				HomeRecommendTitle:   "当季热卖",
				EmptyShippingTip:     "支持同城配送、到店自提与全国冷链快递",
				B2BBannerText:        "承接单位团购、企业采购、批发合作 · 每日现摘直发 · 坏果包赔",
				ReferralTitle:        "分享好果给好友",
				ReferralSubtitle:     "邀请果友一起尝鲜，共享当季产地直发好礼",
				OrderNotePlaceholder: "选填：如需要贺卡、去皮切盒、送货时间要求等",
				DefaultGoodsDesc:     "鲜果商品",
				DeliveredNote:        "鲜果已送达指定收货点，请及时签收冷藏保鲜",
				DefaultCity:          "长沙市",
				ReviewDimensions:     []string{"新鲜度", "口感甜度", "包装物流"},
				ReviewQuickTags:      []string{"新鲜多汁", "甜度刚好", "果粒饱满", "包装严实", "冷链给力", "送礼有面"},
				MerchantQuickReplies: []string{
					"感谢果友的好评支持！我们会继续坚持产地每日现摘直发～",
					"感谢您的宝贵建议，门店已记录并持续优化品质与包装！",
					"非常抱歉未能让您满意，请联系门店客服第一时间为您补发或退款。",
				},
				ReviewPlaceholder: "分享新鲜度、口感甜度和包装体验，帮助更多果友选购",
				SKUUnitTemplates:  []string{"500g", "1kg", "2.5kg", "礼盒装", "家庭分享装"},
				CargoFirstClass:   "美食夜宵",
				CargoSecondClass:  "水果生鲜",
			},
			Modules:   defaultEnabledModules(),
			Privilege: Privilege,
			AnalyticsDefaults: AnalyticsDefaults{
				DefaultMarginPct:  28,
				DefaultSafetyDays: 15,
				LowStockThreshold: 10,
			},
		}
	}
}

// GetPresetSpec returns metadata and default configs for a built-in industry preset.
func GetPresetSpec(presetID string) PresetSpec {
	id := NormalizePresetID(presetID)
	sf := DefaultStorefrontConfig(id)
	del := DefaultDeliveryConfigForPreset(id)
	switch id {
	case PresetSupermarket:
		return PresetSpec{
			ID:                 PresetSupermarket,
			Name:               "社区生活超市",
			Subtitle:           "商超日百 · 便捷履约",
			Description:        "适合社区超市、便利店与生鲜百货门店，内置 8 大商超分类、12 款高频民生商品、省钱卡与同城配送、到店自提履约规则。",
			DefaultStoreName:   "优鲜生活超市",
			DefaultHours:       "每日 07:30 – 22:30",
			DefaultNotice:      "社区好物严选直供 · 支持同城配送与到店自提 · 正品保障破损包赔",
			DefaultDescription: "专注社区一站式便利购物，覆盖乳品烘焙、酒水饮料、米面粮油、休闲零食、生鲜果蔬与家居日用，支持同城即时配送、到店秒提与企业福利团购。",
			Storefront:         sf,
			DeliveryConfig:     del,
		}
	case PresetGeneralRetail:
		return PresetSpec{
			ID:                 PresetGeneralRetail,
			Name:               "品质生活零售",
			Subtitle:           "精选百货 · 品牌集合",
			Description:        "适合家居百货、文创伴手礼、个护香氛与综合生活集合店，内置会员储值卡、质感蓝色主题与通用零售评价维度。",
			DefaultStoreName:   "精选生活馆",
			DefaultHours:       "每日 09:00 – 21:30",
			DefaultNotice:      "严选品质好物 · 支持到店自提与全国快递 · 7 天无忧售后保障",
			DefaultDescription: "严选家居日用、精选食品、个护香氛与商务礼盒，致力于为邻里与企业客户带来省心、高质感的日常零售体验。",
			Storefront:         sf,
			DeliveryConfig:     del,
		}
	default:
		return PresetSpec{
			ID:                 PresetFreshFruit,
			Name:               "鲜果生鲜门店",
			Subtitle:           "产地直采 · 坏果包赔",
			Description:        "适合社区水果店、产地直发鲜果铺与礼盒团购门店，内置时令鲜果分类、冷链包邮门槛与鲜果专属评价维度。",
			DefaultStoreName:   "鲜果集",
			DefaultHours:       "每日 08:30 – 21:30",
			DefaultNotice:      "承接单位团购、企业采购、批发合作 · 每日现摘直发 · 坏果包赔",
			DefaultDescription: "深耕社区、链接产地，精选时令水果、南北干货、湖南特产与精品礼盒，支持在线下单、社区团购及企业定制采购。",
			Storefront:         sf,
			DeliveryConfig:     del,
		}
	}
}

func formatCompactYuan(fen int) string {
	if fen%100 == 0 {
		return strconv.Itoa(fen / 100)
	}
	return strings.TrimRight(strings.TrimRight(FormatYuan(fen), "0"), ".")
}

// FormatDeliveryThresholdSummary builds an accurate customer-facing delivery & free-shipping
// summary directly from the store's active DeliveryConfig so UI copy never drifts from rules.
func FormatDeliveryThresholdSummary(cfg DeliveryConfig) string {
	cfg = NormalizeDeliveryConfig(cfg)
	parts := make([]string, 0, 3)
	if cfg.LocalEnabled {
		if cfg.LocalFreeThreshold > 0 {
			parts = append(parts, "同城满 ¥"+formatCompactYuan(cfg.LocalFreeThreshold)+" 免配送费")
		} else {
			parts = append(parts, "支持同城配送")
		}
	}
	if cfg.ExpressEnabled {
		if cfg.ExpressFreeThreshold > 0 {
			parts = append(parts, "快递满 ¥"+formatCompactYuan(cfg.ExpressFreeThreshold)+" 包邮")
		} else {
			parts = append(parts, "支持全国快递")
		}
	}
	if cfg.PickupEnabled {
		parts = append(parts, "到店自提免运费")
	}
	if len(parts) == 0 {
		return "配送规则以结算页显示为准"
	}
	return strings.Join(parts, " · ")
}

// IsDefaultEmptyShippingTip reports whether tip is empty or matches one of the built-in
// preset shipping tips (including legacy ones), indicating it can safely track live DeliveryConfig.
func IsDefaultEmptyShippingTip(tip string) bool {
	switch strings.TrimSpace(tip) {
	case "",
		"支持同城配送、到店自提与全国快递",
		"支持同城配送、到店自提与全国冷链快递",
		"同城满 ¥59 免配送费 · 快递满 ¥88 包邮",
		"满 ¥99 包邮 · 到店自提免运费",
		"满 ¥99 免运费 · 同城最快 30 分钟送达":
		return true
	default:
		return false
	}
}

// NormalizeStoreNotice upgrades exact legacy preset default notices that contained hardcoded
// monetary thresholds or unconditioned 30-minute promises while preserving custom merchant copy.
func NormalizeStoreNotice(presetID, notice string) string {
	switch strings.TrimSpace(notice) {
	case "同城满 ¥59 免配送费 · 30 分钟极速达 · 正品保障破损包赔",
		"全场满 ¥99 包邮 · 支持到店自提 · 7 天无忧售后保障":
		return GetPresetSpec(presetID).DefaultNotice
	default:
		return notice
	}
}

func cleanHexColor(val, fallback string) string {
	v := strings.TrimSpace(val)
	if hexColorRegex.MatchString(v) {
		return v
	}
	return fallback
}

func cleanText(val, fallback string, maxLen int) string {
	v := strings.TrimSpace(val)
	if v == "" {
		return fallback
	}
	if maxLen > 0 && !Bounded(v, 1, maxLen) {
		runes := []rune(v)
		if len(runes) > maxLen {
			v = string(runes[:maxLen])
		}
	}
	return v
}

func cleanStringList(items, fallback []string, maxItems, maxLen int) []string {
	out := make([]string, 0, len(items))
	for _, raw := range items {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if maxLen > 0 {
			runes := []rune(s)
			if len(runes) > maxLen {
				s = string(runes[:maxLen])
			}
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
		if maxItems > 0 && len(out) >= maxItems {
			break
		}
	}
	if len(out) == 0 {
		return slices.Clone(fallback)
	}
	return out
}

func modulesAnyEnabled(m StorefrontModules) bool {
	return m.EnableFlashSale ||
		m.EnableGroupBuy ||
		m.EnablePointsCheckIn ||
		m.EnableLuckyDraw ||
		m.EnablePrivilegePass ||
		m.EnableReviews ||
		m.EnableBusinessCard ||
		m.EnableOfficialSite ||
		m.EnableInquiries
}

// IsZeroThemeConfig reports whether t has no fields set.
func IsZeroThemeConfig(t ThemeConfig) bool {
	return t.Primary == "" && t.PrimaryDark == "" && t.Accent == "" &&
		t.HeaderBgLight == "" && t.HeaderBgDark == "" &&
		t.MeHeaderLight == "" && t.MeHeaderDark == "" &&
		t.BrandBadgeText == "" && t.LogoURL == "" &&
		t.HeroImage == "" && t.HeroBadge == "" && t.HeroTitle == "" && t.HeroSubtitle == "" &&
		t.SiteHeroImage == "" && t.SiteTagline == "" && len(t.Promises) == 0
}

// IsZeroTerminologyConfig reports whether t has no fields set.
func IsZeroTerminologyConfig(t TerminologyConfig) bool {
	return t.MemberTerm == "" && t.AnonymousAuthor == "" &&
		t.OriginLabel == "" && t.OriginFallback == "" &&
		t.SearchPlaceholder == "" && len(t.HotKeywords) == 0 &&
		t.HomeRecommendTitle == "" && t.EmptyShippingTip == "" &&
		t.B2BBannerText == "" && t.ReferralTitle == "" && t.ReferralSubtitle == "" &&
		t.OrderNotePlaceholder == "" && t.DefaultGoodsDesc == "" &&
		t.DeliveredNote == "" && t.DefaultCity == "" &&
		len(t.ReviewDimensions) == 0 && len(t.ReviewQuickTags) == 0 &&
		len(t.MerchantQuickReplies) == 0 && t.ReviewPlaceholder == "" &&
		len(t.SKUUnitTemplates) == 0 && t.CargoFirstClass == "" && t.CargoSecondClass == ""
}

// IsZeroStorefrontModules reports whether m is completely unconfigured and unset.
func IsZeroStorefrontModules(m StorefrontModules) bool {
	return !m.Configured && !modulesAnyEnabled(m)
}

// IsZeroBenefit reports whether b has no fields set.
func IsZeroBenefit(b Benefit) bool {
	return b.ID == "" && b.Title == "" && b.Price == 0 && b.Value == 0 && b.Days == 0 && b.Rules == ""
}

// IsZeroAnalyticsDefaults reports whether a has no fields set.
func IsZeroAnalyticsDefaults(a AnalyticsDefaults) bool {
	return a.DefaultMarginPct == 0 && a.DefaultSafetyDays == 0 && a.LowStockThreshold == 0
}

// IsZeroStorefrontConfig reports whether cfg is completely empty/omitted.
func IsZeroStorefrontConfig(cfg StorefrontConfig) bool {
	return strings.TrimSpace(cfg.PresetID) == "" &&
		IsZeroThemeConfig(cfg.Theme) &&
		IsZeroTerminologyConfig(cfg.Terminology) &&
		IsZeroStorefrontModules(cfg.Modules) &&
		IsZeroBenefit(cfg.Privilege) &&
		IsZeroAnalyticsDefaults(cfg.AnalyticsDefaults)
}

// NormalizeStorefrontConfig hydrates missing fields from preset defaults, validates colors/bounds,
// and ensures deterministic slices and module flags.
func NormalizeStorefrontConfig(presetID string, cfg StorefrontConfig) StorefrontConfig {
	resolvedID := strings.TrimSpace(cfg.PresetID)
	if !IsValidPresetID(resolvedID) {
		resolvedID = NormalizePresetID(presetID)
	} else {
		resolvedID = NormalizePresetID(resolvedID)
	}
	def := DefaultStorefrontConfig(resolvedID)

	out := StorefrontConfig{
		PresetID: resolvedID,
	}

	// Theme
	out.Theme = ThemeConfig{
		Primary:        cleanHexColor(cfg.Theme.Primary, def.Theme.Primary),
		PrimaryDark:    cleanHexColor(cfg.Theme.PrimaryDark, def.Theme.PrimaryDark),
		Accent:         cleanHexColor(cfg.Theme.Accent, def.Theme.Accent),
		HeaderBgLight:  cleanHexColor(cfg.Theme.HeaderBgLight, def.Theme.HeaderBgLight),
		HeaderBgDark:   cleanHexColor(cfg.Theme.HeaderBgDark, def.Theme.HeaderBgDark),
		MeHeaderLight:  cleanHexColor(cfg.Theme.MeHeaderLight, def.Theme.MeHeaderLight),
		MeHeaderDark:   cleanHexColor(cfg.Theme.MeHeaderDark, def.Theme.MeHeaderDark),
		BrandBadgeText: cleanText(cfg.Theme.BrandBadgeText, def.Theme.BrandBadgeText, 4),
		LogoURL:        strings.TrimSpace(cfg.Theme.LogoURL),
		HeroImage:      strings.TrimSpace(cfg.Theme.HeroImage),
		HeroBadge:      cleanText(cfg.Theme.HeroBadge, def.Theme.HeroBadge, 30),
		HeroTitle:      cleanText(cfg.Theme.HeroTitle, def.Theme.HeroTitle, 50),
		HeroSubtitle:   cleanText(cfg.Theme.HeroSubtitle, def.Theme.HeroSubtitle, 120),
		SiteHeroImage:  strings.TrimSpace(cfg.Theme.SiteHeroImage),
		SiteTagline:    cleanText(cfg.Theme.SiteTagline, def.Theme.SiteTagline, 80),
	}
	if out.Theme.HeroBadge == "社区直供 · 30分钟达" {
		out.Theme.HeroBadge = def.Theme.HeroBadge
	}
	switch out.Theme.HeroSubtitle {
	case "乳品烘焙、酒水饮料、米面粮油与日用百货，同城满 ¥59 免配送费",
		"家居日用、精选食品、个护香氛与伴手礼盒，满 ¥99 包邮",
		"精选丹东草莓、云南蓝莓、赣南脐橙与定制礼盒，满 ¥99 包邮":
		out.Theme.HeroSubtitle = def.Theme.HeroSubtitle
	}
	if out.Theme.SiteTagline == "社区严选便利生活超市 · 正品保障 · 极速送达" {
		out.Theme.SiteTagline = def.Theme.SiteTagline
	}
	if out.Theme.LogoURL != "" && !ValidImageURL(out.Theme.LogoURL) {
		out.Theme.LogoURL = ""
	}
	if out.Theme.HeroImage == "" || !ValidImageURL(out.Theme.HeroImage) {
		out.Theme.HeroImage = def.Theme.HeroImage
	}
	if out.Theme.SiteHeroImage == "" || !ValidImageURL(out.Theme.SiteHeroImage) {
		out.Theme.SiteHeroImage = def.Theme.SiteHeroImage
	}
	promises := make([]StorePromise, 0, len(cfg.Theme.Promises))
	for _, p := range cfg.Theme.Promises {
		title := cleanText(p.Title, "", 16)
		desc := cleanText(p.Desc, "", 60)
		icon := cleanText(p.Icon, "✓", 4)
		if title == "" {
			continue
		}
		if title == "极速履约" && desc == "同城 30 分钟送达 / 到店核销秒提" {
			title = "多元履约"
			desc = "同城配送与到店自提可选，时效以地址及门店运力为准"
		}
		promises = append(promises, StorePromise{Title: title, Desc: desc, Icon: icon})
		if len(promises) >= 6 {
			break
		}
	}
	if len(promises) == 0 {
		promises = slices.Clone(def.Theme.Promises)
	}
	out.Theme.Promises = promises

	// Terminology
	dims := make([]string, 3)
	for i := 0; i < 3; i++ {
		if i < len(cfg.Terminology.ReviewDimensions) {
			dims[i] = cleanText(cfg.Terminology.ReviewDimensions[i], def.Terminology.ReviewDimensions[i], 12)
		} else {
			dims[i] = def.Terminology.ReviewDimensions[i]
		}
	}
	out.Terminology = TerminologyConfig{
		MemberTerm:           cleanText(cfg.Terminology.MemberTerm, def.Terminology.MemberTerm, 10),
		AnonymousAuthor:      cleanText(cfg.Terminology.AnonymousAuthor, def.Terminology.AnonymousAuthor, 16),
		OriginLabel:          cleanText(cfg.Terminology.OriginLabel, def.Terminology.OriginLabel, 12),
		OriginFallback:       cleanText(cfg.Terminology.OriginFallback, def.Terminology.OriginFallback, 20),
		SearchPlaceholder:    cleanText(cfg.Terminology.SearchPlaceholder, def.Terminology.SearchPlaceholder, 60),
		HotKeywords:          cleanStringList(cfg.Terminology.HotKeywords, def.Terminology.HotKeywords, 12, 16),
		HomeRecommendTitle:   cleanText(cfg.Terminology.HomeRecommendTitle, def.Terminology.HomeRecommendTitle, 20),
		EmptyShippingTip:     cleanText(cfg.Terminology.EmptyShippingTip, def.Terminology.EmptyShippingTip, 60),
		B2BBannerText:        cleanText(cfg.Terminology.B2BBannerText, def.Terminology.B2BBannerText, 120),
		ReferralTitle:        cleanText(cfg.Terminology.ReferralTitle, def.Terminology.ReferralTitle, 30),
		ReferralSubtitle:     cleanText(cfg.Terminology.ReferralSubtitle, def.Terminology.ReferralSubtitle, 80),
		OrderNotePlaceholder: cleanText(cfg.Terminology.OrderNotePlaceholder, def.Terminology.OrderNotePlaceholder, 80),
		DefaultGoodsDesc:     cleanText(cfg.Terminology.DefaultGoodsDesc, def.Terminology.DefaultGoodsDesc, 30),
		DeliveredNote:        cleanText(cfg.Terminology.DeliveredNote, def.Terminology.DeliveredNote, 100),
		DefaultCity:          cleanText(cfg.Terminology.DefaultCity, def.Terminology.DefaultCity, 20),
		ReviewDimensions:     dims,
		ReviewQuickTags:      cleanStringList(cfg.Terminology.ReviewQuickTags, def.Terminology.ReviewQuickTags, 12, 12),
		MerchantQuickReplies: cleanStringList(cfg.Terminology.MerchantQuickReplies, def.Terminology.MerchantQuickReplies, 8, 200),
		ReviewPlaceholder:    cleanText(cfg.Terminology.ReviewPlaceholder, def.Terminology.ReviewPlaceholder, 100),
		SKUUnitTemplates:     cleanStringList(cfg.Terminology.SKUUnitTemplates, def.Terminology.SKUUnitTemplates, 12, 16),
		CargoFirstClass:      cleanText(cfg.Terminology.CargoFirstClass, def.Terminology.CargoFirstClass, 20),
		CargoSecondClass:     cleanText(cfg.Terminology.CargoSecondClass, def.Terminology.CargoSecondClass, 20),
	}
	if IsDefaultEmptyShippingTip(out.Terminology.EmptyShippingTip) {
		out.Terminology.EmptyShippingTip = def.Terminology.EmptyShippingTip
	}

	// Modules: hydrate all-true only when unconfigured and all-false
	if !cfg.Modules.Configured && !modulesAnyEnabled(cfg.Modules) {
		out.Modules = def.Modules
	} else {
		out.Modules = cfg.Modules
		out.Modules.Configured = true
	}

	// Privilege pass
	priv := cfg.Privilege
	priv.ID = cleanText(priv.ID, def.Privilege.ID, 40)
	priv.Title = cleanText(priv.Title, def.Privilege.Title, 30)
	if priv.Price <= 0 || priv.Price > 99999900 {
		priv.Price = def.Privilege.Price
	}
	if priv.Value <= 0 || priv.Value > 99999900 {
		priv.Value = def.Privilege.Value
	}
	if priv.Days <= 0 || priv.Days > 3650 {
		priv.Days = def.Privilege.Days
	}
	priv.Rules = cleanText(priv.Rules, def.Privilege.Rules, 300)
	out.Privilege = priv

	// Analytics defaults
	margin := cfg.AnalyticsDefaults.DefaultMarginPct
	if margin <= 0 {
		margin = def.AnalyticsDefaults.DefaultMarginPct
	}
	margin = min(max(margin, 1), 95)

	safety := cfg.AnalyticsDefaults.DefaultSafetyDays
	if safety <= 0 {
		safety = def.AnalyticsDefaults.DefaultSafetyDays
	}
	safety = min(max(safety, 1), 180)

	lowStock := cfg.AnalyticsDefaults.LowStockThreshold
	if lowStock <= 0 {
		lowStock = def.AnalyticsDefaults.LowStockThreshold
	}
	lowStock = min(max(lowStock, 1), 9999)

	out.AnalyticsDefaults = AnalyticsDefaults{
		DefaultMarginPct:  margin,
		DefaultSafetyDays: safety,
		LowStockThreshold: lowStock,
	}

	return out
}
