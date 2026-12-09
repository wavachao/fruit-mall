package domain

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	DeliveryExpress = "express"
	DeliveryLocal   = "local"
	DeliveryPickup  = "pickup"

	DeliveryStatusPending    = "pending"
	DeliveryStatusReady      = "ready"
	DeliveryStatusAssigned   = "assigned"
	DeliveryStatusPickedUp   = "picked_up"
	DeliveryStatusDelivering = "delivering"
	DeliveryStatusDelivered  = "delivered"
	DeliveryStatusCancelled  = "cancelled"

	DeliveryProviderSelf          = "self"
	DeliveryProviderWeChatInstant = "wechat_instant"
	DeliveryProviderManualExpress = "manual_express"
	DeliveryProviderPickup        = "pickup"
)

type CourierOption struct {
	Code       string `json:"code"`       // Kuaidi100 carrier code (e.g. shunfeng)
	WeChatCode string `json:"wechatCode"` // WeChat express company code (e.g. SF)
	Name       string `json:"name"`
}

var SupportedCouriers = []CourierOption{
	{Code: "shunfeng", WeChatCode: "SF", Name: "顺丰速运"},
	{Code: "jd", WeChatCode: "JD", Name: "京东物流"},
	{Code: "zhongtong", WeChatCode: "ZTO", Name: "中通快递"},
	{Code: "yuantong", WeChatCode: "YTO", Name: "圆通速递"},
	{Code: "yunda", WeChatCode: "YD", Name: "韵达快递"},
	{Code: "shentong", WeChatCode: "STO", Name: "申通快递"},
	{Code: "ems", WeChatCode: "EMS", Name: "EMS邮政"},
	{Code: "jtexpress", WeChatCode: "JTSD", Name: "极兔速递"},
	{Code: "debangkuaidi", WeChatCode: "DBL", Name: "德邦快递"},
}

type InstantProviderOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var SupportedInstantProviders = []InstantProviderOption{
	{ID: "SFTC", Name: "顺丰同城"},
	{ID: "DADA", Name: "达达快送"},
	{ID: "SANS", Name: "闪送"},
	{ID: "MTPS", Name: "美团配送"},
}

func FindCourier(codeOrName string) (CourierOption, bool) {
	q := strings.TrimSpace(codeOrName)
	if q == "" {
		return CourierOption{}, false
	}
	lower := strings.ToLower(q)
	upper := strings.ToUpper(q)
	for _, c := range SupportedCouriers {
		if c.Code == lower || c.WeChatCode == upper || c.Name == q {
			return c, true
		}
	}
	return CourierOption{}, false
}

func ValidDeliveryMethod(method string) bool {
	return method == DeliveryLocal || method == DeliveryPickup || method == DeliveryExpress
}

// DeliveryConfig stores merchant-editable fulfillment rules for all three modes.
type DeliveryConfig struct {
	Configured           bool     `json:"configured,omitempty"`
	LocalEnabled         bool     `json:"localEnabled"`
	LocalMinOrder        int      `json:"localMinOrder"`        // fen
	LocalBaseFee         int      `json:"localBaseFee"`         // fen
	LocalFreeThreshold   int      `json:"localFreeThreshold"`   // fen (0 = never free)
	LocalMaxRadiusKM     float64  `json:"localMaxRadiusKm"`     // km (0 = unlimited)
	LocalBaseDistanceKM  float64  `json:"localBaseDistanceKm"`  // km covered by base fee
	LocalExtraFeePerKM   int      `json:"localExtraFeePerKm"`   // fen per extra started km
	PickupEnabled        bool     `json:"pickupEnabled"`
	PickupNote           string   `json:"pickupNote"`
	ExpressEnabled       bool     `json:"expressEnabled"`
	ExpressBaseFee       int      `json:"expressBaseFee"`       // fen
	ExpressFreeThreshold int      `json:"expressFreeThreshold"` // fen (0 = never free)
	TimeSlots            []string `json:"timeSlots"`
}

func DefaultDeliveryConfig() DeliveryConfig {
	return DeliveryConfig{
		Configured:           true,
		LocalEnabled:         true,
		LocalMinOrder:        2900, // ¥29 起送
		LocalBaseFee:         500,  // ¥5 基础同城配送费
		LocalFreeThreshold:   FreeShippingThreshold,
		LocalMaxRadiusKM:     5,
		LocalBaseDistanceKM:  3,
		LocalExtraFeePerKM:   200, // 超 3km 每公里 +¥2
		PickupEnabled:        true,
		PickupNote:           "到店后请向店员出示订单中的 6 位自提核销码",
		ExpressEnabled:       true,
		ExpressBaseFee:       StandardFreight,
		ExpressFreeThreshold: FreeShippingThreshold,
		TimeSlots: []string{
			"尽快送达（约 30–60 分钟）",
			"今日上午 09:00–12:00",
			"今日下午 14:00–18:00",
			"今日晚间 18:00–21:00",
			"明日上午 09:00–12:00",
		},
	}
}

// NormalizeDeliveryConfig fills defaults for legacy records that never saved DeliveryConfig.
func NormalizeDeliveryConfig(cfg DeliveryConfig) DeliveryConfig {
	def := DefaultDeliveryConfig()
	if !cfg.Configured &&
		!cfg.LocalEnabled && !cfg.PickupEnabled && !cfg.ExpressEnabled &&
		cfg.LocalMinOrder == 0 && cfg.LocalBaseFee == 0 && cfg.ExpressBaseFee == 0 &&
		len(cfg.TimeSlots) == 0 && cfg.PickupNote == "" {
		return def
	}
	cfg.Configured = true
	if cfg.LocalMinOrder < 0 {
		cfg.LocalMinOrder = 0
	}
	if cfg.LocalBaseFee < 0 {
		cfg.LocalBaseFee = 0
	}
	if cfg.LocalFreeThreshold < 0 {
		cfg.LocalFreeThreshold = 0
	}
	if cfg.LocalMaxRadiusKM < 0 {
		cfg.LocalMaxRadiusKM = 0
	}
	if cfg.LocalBaseDistanceKM < 0 {
		cfg.LocalBaseDistanceKM = 0
	}
	if cfg.LocalExtraFeePerKM < 0 {
		cfg.LocalExtraFeePerKM = 0
	}
	if cfg.ExpressBaseFee < 0 {
		cfg.ExpressBaseFee = 0
	}
	if cfg.ExpressFreeThreshold < 0 {
		cfg.ExpressFreeThreshold = 0
	}
	cfg.PickupNote = strings.TrimSpace(cfg.PickupNote)
	if cfg.PickupNote == "" || cfg.PickupNote == "凭 6 位取货码或下单手机号到门店前台核销取货" {
		cfg.PickupNote = def.PickupNote
	}
	cleanSlots := make([]string, 0, len(cfg.TimeSlots))
	for _, s := range cfg.TimeSlots {
		s = strings.TrimSpace(s)
		if s != "" && !slices.Contains(cleanSlots, s) {
			cleanSlots = append(cleanSlots, s)
		}
	}
	if len(cleanSlots) == 0 {
		cleanSlots = slices.Clone(def.TimeSlots)
	}
	cfg.TimeSlots = cleanSlots
	return cfg
}

var deliverySlotTimeRangeRegex = regexp.MustCompile(`(\d{1,2})[:：](\d{2})\s*[-–—~至]\s*(\d{1,2})[:：](\d{2})`)

// IsDeliverySlotExpired reports whether a same-day delivery/pickup slot has already passed in CST.
func IsDeliverySlotExpired(slot string, now time.Time) bool {
	s := strings.TrimSpace(slot)
	if s == "" {
		return false
	}
	if (!strings.Contains(s, "今日") && !strings.Contains(s, "今天")) ||
		strings.Contains(s, "明日") || strings.Contains(s, "明天") || strings.Contains(s, "尽快") {
		return false
	}
	matches := deliverySlotTimeRangeRegex.FindStringSubmatch(s)
	if len(matches) != 5 {
		return false
	}
	startH, err1 := strconv.Atoi(matches[1])
	startM, err2 := strconv.Atoi(matches[2])
	endH, err3 := strconv.Atoi(matches[3])
	endM, err4 := strconv.Atoi(matches[4])
	if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
		return false
	}
	if startH < 0 || startH > 24 || startM < 0 || startM > 59 || endH < 0 || endH > 24 || endM < 0 || endM > 59 {
		return false
	}
	if (startH == 24 && startM > 0) || (endH == 24 && endM > 0) {
		return false
	}
	endMin := endH*60 + endM
	nowCST := now.In(CSTZone)
	nowMin := nowCST.Hour()*60 + nowCST.Minute()
	return nowMin >= endMin
}

// ValidateDeliverySlot verifies that a chosen delivery/pickup slot belongs to the store's
// configured timeSlots and, if it is a same-day slot, has not expired in CST.
func ValidateDeliverySlot(cfg DeliveryConfig, slot string, now time.Time) error {
	s := strings.TrimSpace(slot)
	if s == "" {
		return nil
	}
	cfg = NormalizeDeliveryConfig(cfg)
	if !slices.Contains(cfg.TimeSlots, s) {
		return ErrInvalid("所选预约时段不在门店配置范围内，请重新选择")
	}
	if IsDeliverySlotExpired(s, now) {
		return ErrConflict("所选预约时段已过，请重新选择可用时段")
	}
	return nil
}

type DeliveryEvent struct {
	Time     time.Time `json:"time"`
	Status   string    `json:"status"`
	Title    string    `json:"title"`
	Detail   string    `json:"detail,omitempty"`
	Location string    `json:"location,omitempty"`
}

type DeliveryInfo struct {
	Method          string          `json:"method"`
	Status          string          `json:"status"`
	Provider        string          `json:"provider,omitempty"`
	DeliveryID      string          `json:"deliveryId,omitempty"`
	Slot            string          `json:"slot,omitempty"`
	DistanceM       int             `json:"distanceM,omitempty"`
	DistanceSource  string          `json:"distanceSource,omitempty"`
	CarrierCode     string          `json:"carrierCode,omitempty"`
	CarrierName     string          `json:"carrierName,omitempty"`
	TrackingNo      string          `json:"trackingNo,omitempty"`
	RiderName       string          `json:"riderName,omitempty"`
	RiderPhone      string          `json:"riderPhone,omitempty"`
	PickupCode      string          `json:"pickupCode,omitempty"`
	PickupPhone     string          `json:"pickupPhone,omitempty"`
	ExternalOrderID string          `json:"externalOrderId,omitempty"`
	ExternalFee     int             `json:"externalFee,omitempty"`
	WeChatUploaded  bool            `json:"wechatUploaded,omitempty"`
	Events          []DeliveryEvent `json:"events,omitempty"`
	ShippedAt       *time.Time      `json:"shippedAt,omitempty"`
	DeliveredAt     *time.Time      `json:"deliveredAt,omitempty"`
	UpdatedAt       *time.Time      `json:"updatedAt,omitempty"`
}

func (d *DeliveryInfo) AppendEvent(status, title, detail, location string, at time.Time) {
	if d == nil {
		return
	}
	if at.IsZero() {
		at = time.Now()
	}
	d.Events = append(d.Events, DeliveryEvent{
		Time:     at,
		Status:   status,
		Title:    title,
		Detail:   detail,
		Location: location,
	})
	d.UpdatedAt = &at
}

type ShipOrderRequest struct {
	Tracking     string `json:"tracking"`
	Method       string `json:"method"`
	Provider     string `json:"provider"`
	DeliveryID   string `json:"deliveryId"`
	CarrierCode  string `json:"carrierCode"`
	CarrierName  string `json:"carrierName"`
	TrackingNo   string `json:"trackingNo"`
	RiderName    string `json:"riderName"`
	RiderPhone   string `json:"riderPhone"`
	CargoWeightG int    `json:"cargoWeightG"`
	Note         string `json:"note"`
}

type DeliverOrderRequest struct {
	Note string `json:"note"`
}

type VerifyPickupRequest struct {
	PickupCode string `json:"pickupCode"`
}

type DeliveryQuoteEstimate struct {
	Provider      string `json:"provider"`
	DeliveryID    string `json:"deliveryId"`
	Fee           int    `json:"fee"`
	DistanceM     int    `json:"distanceM,omitempty"`
	DispatchMin   int    `json:"dispatchMin,omitempty"`
	DeliveryToken string `json:"deliveryToken,omitempty"`
}

type DeliveryTrackView struct {
	OrderID      string          `json:"orderId"`
	Delivery     *DeliveryInfo   `json:"delivery"`
	LiveTraces   []DeliveryEvent `json:"liveTraces"`
	Source       string          `json:"source"`
	LastSyncedAt *time.Time      `json:"lastSyncedAt,omitempty"`
	Notice       string          `json:"notice,omitempty"`
}

type DeliveryCapabilities struct {
	WeChatInstantReady        bool                    `json:"wechatInstantReady"`
	WeChatInstantProviders    []InstantProviderOption `json:"wechatInstantProviders"`
	WeChatShippingUploadReady bool                    `json:"wechatShippingUploadReady"`
	Kuaidi100Ready            bool                    `json:"kuaidi100Ready"`
	TencentLBSReady           bool                    `json:"tencentLbsReady"`
	DistanceEngine            string                  `json:"distanceEngine"`
	Couriers                  []CourierOption         `json:"couriers"`
}
