package domain

import (
	"encoding/json"
	"time"
)

type Category struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Image        string `json:"image"`
	SelfOperated bool   `json:"selfOperated"`
	SortOrder    int    `json:"sortOrder"`
}

type SKU struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Price         int    `json:"price"`
	OriginalPrice int    `json:"originalPrice,omitempty"`
	CostPrice     int    `json:"costPrice,omitempty"`  // Optional purchase cost in fen (0 = not set)
	SafetyDays    int    `json:"safetyDays,omitempty"` // Optional target safety stock days (default 15)
	CostPriceSet  bool   `json:"-"`
	SafetyDaysSet bool   `json:"-"`
	Initial       int    `json:"-"`
	Stock         int    `json:"stock"`
}

func (s *SKU) UnmarshalJSON(b []byte) error {
	type skuAlias SKU
	var aux skuAlias
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	*s = SKU(aux)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err == nil {
		_, s.CostPriceSet = raw["costPrice"]
		_, s.SafetyDaysSet = raw["safetyDays"]
	}
	return nil
}

type ProductSpec struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

type Product struct {
	ID            string        `json:"id"`
	Category      string        `json:"category"`
	Name          string        `json:"name"`
	Origin        string        `json:"origin"`
	Tag           string        `json:"tag"`
	Image         string        `json:"image"`
	Images        []string      `json:"images,omitempty"`
	Specs         []ProductSpec `json:"specs,omitempty"`
	Description   string        `json:"description"`
	SKUs          []SKU         `json:"skus"`
	Price         int           `json:"price"`
	OriginalPrice int           `json:"originalPrice,omitempty"`
	Sold          int           `json:"sold"`
	RatingAvg     float64       `json:"ratingAvg,omitempty"`
	ReviewCount   int           `json:"reviewCount,omitempty"`
	OnSale        bool          `json:"onSale"`
	SelfOperated  bool          `json:"selfOperated"`
	Featured      bool          `json:"featured"`
	Views         int           `json:"views"`
	SortOrder     int           `json:"sortOrder"`
}

type ProductPayload struct {
	Category     string        `json:"category"`
	Name         string        `json:"name"`
	Origin       string        `json:"origin"`
	Tag          string        `json:"tag"`
	Image        string        `json:"image"`
	Images       []string      `json:"images,omitempty"`
	Specs        []ProductSpec `json:"specs,omitempty"`
	Description  string        `json:"description"`
	OnSale       *bool         `json:"onSale"`
	SelfOperated *bool         `json:"selfOperated"`
	Featured     *bool         `json:"featured"`
	SortOrder    *int          `json:"sortOrder"`
	SKUs         []SKU         `json:"skus"`
}

type Campaign struct {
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

type CampaignView struct {
	Campaign
	ProductName string `json:"productName"`
	Image       string `json:"image"`
	Origin      string `json:"origin"`
	SKULabel    string `json:"skuLabel"`
	Stock       int    `json:"stock"`
}

type GroupSession struct {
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

type StoreProfile struct {
	Name           string           `json:"name"`
	BossName       string           `json:"bossName"`
	BossTitle      string           `json:"bossTitle"`
	Contact        string           `json:"contact"`
	Phone          string           `json:"phone"`
	WeChat         string           `json:"wechat"`
	Address        string           `json:"address"`
	Latitude       string           `json:"latitude"`
	Longitude      string           `json:"longitude"`
	Notice         string           `json:"notice"`
	Hours          string           `json:"hours"`
	Description    string           `json:"description"`
	DeliveryConfig DeliveryConfig   `json:"deliveryConfig"`
	Storefront     StorefrontConfig `json:"storefront"`
	Views          int              `json:"views"`
	Likes          int              `json:"likes"`
	Customized     bool             `json:"-"`
}

// StorePublicView extends StoreProfile with runtime-computed availability flags
// for customer-facing GET /api/store responses without altering persisted schemas.
type StorePublicView struct {
	StoreProfile
	DemoMode           bool   `json:"demoMode"`
	PaymentAvailable   bool   `json:"paymentAvailable"`
	PaymentNotice      string `json:"paymentNotice,omitempty"`
	LuckyDrawAvailable bool   `json:"luckyDrawAvailable"`
	LuckyDrawNotice    string `json:"luckyDrawNotice,omitempty"`
	DeliverySummary    string `json:"deliverySummary,omitempty"`
}

type Benefit struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Price int    `json:"price"`
	Value int    `json:"value"`
	Days  int    `json:"days"`
	Rules string `json:"rules"`
}

var Privilege = Benefit{
	ID:    "fruit-pass",
	Title: "鲜果特权卡",
	Price: 3000,
	Value: 3000,
	Days:  365,
	Rules: "有效期内可抵扣普通商品订单金额，余额用完为止，可与门店优惠券叠加使用。",
}
