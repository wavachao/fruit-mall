package deliveryclient

import (
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"fruitmall/internal/domain"
)

// WeChatDeliveryClient implements:
// 1. Stable access_token management (cgi-bin/stable_token)
// 2. WeChat Instant Delivery Open API (cgi-bin/express/local/business/*)
// 3. WeChat Mini Program Shipping Info Upload API (wxa/sec/order/upload_shipping_info)
type WeChatDeliveryClient struct {
	apiBase       string
	appID         string
	appSecret     string
	shopID        string
	instantSecret string
	defaultID     string
	providers     []string
	callbackToken string
	uploadEnabled bool
	httpClient    *http.Client

	tokenMu     sync.Mutex
	accessToken string
	tokenExpiry time.Time
}

type WeChatDeliveryOptions struct {
	APIBase        string
	AppID          string
	AppSecret      string
	ShopID         string
	InstantSecret  string
	DefaultID      string
	Providers      []string
	CallbackToken  string
	UploadShipping bool
	HTTPClient     *http.Client
}

func NewWeChatDeliveryClient(opts WeChatDeliveryOptions) *WeChatDeliveryClient {
	apiBase := strings.TrimRight(strings.TrimSpace(opts.APIBase), "/")
	if apiBase == "" {
		apiBase = "https://api.weixin.qq.com"
	}
	client := opts.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	providers := make([]string, 0, len(opts.Providers))
	for _, p := range opts.Providers {
		if v := strings.ToUpper(strings.TrimSpace(p)); v != "" && !slices.Contains(providers, v) {
			providers = append(providers, v)
		}
	}
	defID := strings.ToUpper(strings.TrimSpace(opts.DefaultID))
	if defID == "" && len(providers) > 0 {
		defID = providers[0]
	}
	if defID != "" && !slices.Contains(providers, defID) {
		providers = append([]string{defID}, providers...)
	}
	return &WeChatDeliveryClient{
		apiBase:       apiBase,
		appID:         strings.TrimSpace(opts.AppID),
		appSecret:     strings.TrimSpace(opts.AppSecret),
		shopID:        strings.TrimSpace(opts.ShopID),
		instantSecret: strings.TrimSpace(opts.InstantSecret),
		defaultID:     defID,
		providers:     providers,
		callbackToken: strings.TrimSpace(opts.CallbackToken),
		uploadEnabled: opts.UploadShipping,
		httpClient:    client,
	}
}

func (c *WeChatDeliveryClient) TokenConfigured() bool {
	return c != nil && c.appID != "" && c.appSecret != ""
}

func (c *WeChatDeliveryClient) InstantConfigured() bool {
	return c.TokenConfigured() && c.shopID != "" && c.instantSecret != "" && c.defaultID != ""
}

func (c *WeChatDeliveryClient) ShippingUploadConfigured() bool {
	return c.TokenConfigured() && c.uploadEnabled
}

func (c *WeChatDeliveryClient) DefaultDeliveryID() string {
	if c == nil {
		return ""
	}
	return c.defaultID
}

func (c *WeChatDeliveryClient) EnabledInstantProviders() []domain.InstantProviderOption {
	if !c.InstantConfigured() {
		return nil
	}
	out := make([]domain.InstantProviderOption, 0, len(c.providers))
	for _, id := range c.providers {
		name := id
		for _, opt := range domain.SupportedInstantProviders {
			if opt.ID == id {
				name = opt.Name
				break
			}
		}
		out = append(out, domain.InstantProviderOption{ID: id, Name: name})
	}
	return out
}

// DeliverySign computes SHA1(shopid + shop_order_id + appsecret) per WeChat Instant Delivery docs.
func (c *WeChatDeliveryClient) DeliverySign(shopOrderID string) string {
	sum := sha1.Sum([]byte(c.shopID + shopOrderID + c.instantSecret))
	return hex.EncodeToString(sum[:])
}

// VerifyDeliverySign validates an incoming callback's delivery_sign in constant time.
func (c *WeChatDeliveryClient) VerifyDeliverySign(shopOrderID, signature string) bool {
	if !c.InstantConfigured() || strings.TrimSpace(signature) == "" {
		return false
	}
	expected := c.DeliverySign(shopOrderID)
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(strings.TrimSpace(signature))), []byte(expected)) == 1
}

// VerifyPushSignature validates WeChat server push query signature SHA1(sort(token, timestamp, nonce)).
func (c *WeChatDeliveryClient) VerifyPushSignature(signature, timestamp, nonce string) bool {
	if c == nil || c.callbackToken == "" || signature == "" || timestamp == "" || nonce == "" {
		return false
	}
	parts := []string{c.callbackToken, timestamp, nonce}
	slices.Sort(parts)
	sum := sha1.Sum([]byte(strings.Join(parts, "")))
	expected := hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(strings.ToLower(strings.TrimSpace(signature))), []byte(expected)) == 1
}

// AccessToken retrieves a cached WeChat stable access_token, refreshing automatically before expiry.
func (c *WeChatDeliveryClient) AccessToken(ctx context.Context) (string, error) {
	if !c.TokenConfigured() {
		return "", fmt.Errorf("wechat app credentials not configured")
	}
	c.tokenMu.Lock()
	defer c.tokenMu.Unlock()

	if c.accessToken != "" && time.Now().Before(c.tokenExpiry) {
		return c.accessToken, nil
	}

	payload := map[string]any{
		"grant_type":    "client_credential",
		"appid":         c.appID,
		"secret":        c.appSecret,
		"force_refresh": false,
	}
	var resp struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := c.postJSON(ctx, c.apiBase+"/cgi-bin/stable_token", payload, &resp); err != nil {
		return "", err
	}
	if resp.ErrCode != 0 || resp.AccessToken == "" {
		return "", fmt.Errorf("wechat stable_token failed (%d): %s", resp.ErrCode, resp.ErrMsg)
	}
	ttl := time.Duration(max(resp.ExpiresIn-300, 60)) * time.Second
	c.accessToken = resp.AccessToken
	c.tokenExpiry = time.Now().Add(ttl)
	return c.accessToken, nil
}

type InstantContact struct {
	Name    string  `json:"name"`
	City    string  `json:"city"`
	Address string  `json:"address"`
	Detail  string  `json:"address_detail"`
	Phone   string  `json:"phone"`
	Lng     float64 `json:"lng"`
	Lat     float64 `json:"lat"`
}

type InstantOrderParams struct {
	ShopOrderID      string
	DeliveryID       string
	OpenID           string
	Sender           InstantContact
	Receiver         InstantContact
	GoodsValueYuan   float64
	GoodsWeightKG    float64
	GoodsCount       int
	GoodsName        string
	CargoFirstClass  string
	CargoSecondClass string
	DefaultGoodsDesc string
	Note             string
	DeliveryToken    string
}

type InstantDispatchResult struct {
	DeliveryID      string
	WaybillID       string
	FeeFen          int
	DistanceM       int
	DispatchMinutes int
	DeliveryToken   string
}

// PreAddOrder calls WeChat Instant Delivery pre_add to obtain real-time delivery fee & token.
func (c *WeChatDeliveryClient) PreAddOrder(ctx context.Context, p InstantOrderParams) (InstantDispatchResult, error) {
	if !c.InstantConfigured() {
		return InstantDispatchResult{}, fmt.Errorf("wechat instant delivery not configured")
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return InstantDispatchResult{}, err
	}
	deliveryID := strings.ToUpper(strings.TrimSpace(p.DeliveryID))
	if deliveryID == "" {
		deliveryID = c.defaultID
	}
	body := c.buildInstantPayload(p, deliveryID)
	var resp struct {
		ResultCode       int     `json:"resultcode"`
		ResultMsg        string  `json:"resultmsg"`
		ErrCode          int     `json:"errcode"`
		ErrMsg           string  `json:"errmsg"`
		Fee              float64 `json:"fee"`
		DeliverFee       float64 `json:"deliverfee"`
		Distance         float64 `json:"distance"`
		DispatchDuration int     `json:"dispatch_duration"`
		DeliveryToken    string  `json:"delivery_token"`
	}
	endpoint := c.apiBase + "/cgi-bin/express/local/business/order/pre_add?access_token=" + url.QueryEscape(token)
	if err := c.postJSON(ctx, endpoint, body, &resp); err != nil {
		return InstantDispatchResult{}, err
	}
	if resp.ErrCode != 0 {
		return InstantDispatchResult{}, fmt.Errorf("wechat pre_add errcode=%d: %s", resp.ErrCode, resp.ErrMsg)
	}
	if resp.ResultCode != 0 {
		return InstantDispatchResult{}, fmt.Errorf("wechat pre_add resultcode=%d: %s", resp.ResultCode, resp.ResultMsg)
	}
	feeYuan := resp.Fee
	if feeYuan <= 0 {
		feeYuan = resp.DeliverFee
	}
	return InstantDispatchResult{
		DeliveryID:      deliveryID,
		FeeFen:          int(math.Round(feeYuan * 100)),
		DistanceM:       int(math.Round(resp.Distance)),
		DispatchMinutes: resp.DispatchDuration,
		DeliveryToken:   resp.DeliveryToken,
	}, nil
}

// AddOrder dispatches a real rider via WeChat Instant Delivery.
func (c *WeChatDeliveryClient) AddOrder(ctx context.Context, p InstantOrderParams) (InstantDispatchResult, error) {
	if !c.InstantConfigured() {
		return InstantDispatchResult{}, fmt.Errorf("wechat instant delivery not configured")
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return InstantDispatchResult{}, err
	}
	deliveryID := strings.ToUpper(strings.TrimSpace(p.DeliveryID))
	if deliveryID == "" {
		deliveryID = c.defaultID
	}
	body := c.buildInstantPayload(p, deliveryID)
	if strings.TrimSpace(p.DeliveryToken) != "" {
		body["delivery_token"] = strings.TrimSpace(p.DeliveryToken)
	}
	var resp struct {
		ResultCode       int     `json:"resultcode"`
		ResultMsg        string  `json:"resultmsg"`
		ErrCode          int     `json:"errcode"`
		ErrMsg           string  `json:"errmsg"`
		Fee              float64 `json:"fee"`
		DeliverFee       float64 `json:"deliverfee"`
		WaybillID        string  `json:"waybill_id"`
		Distance         float64 `json:"distance"`
		DispatchDuration int     `json:"dispatch_duration"`
	}
	endpoint := c.apiBase + "/cgi-bin/express/local/business/order/add?access_token=" + url.QueryEscape(token)
	if err := c.postJSON(ctx, endpoint, body, &resp); err != nil {
		return InstantDispatchResult{}, err
	}
	if resp.ErrCode != 0 {
		return InstantDispatchResult{}, fmt.Errorf("wechat instant add errcode=%d: %s", resp.ErrCode, resp.ErrMsg)
	}
	if resp.ResultCode != 0 {
		return InstantDispatchResult{}, fmt.Errorf("wechat instant add resultcode=%d: %s", resp.ResultCode, resp.ResultMsg)
	}
	feeYuan := resp.Fee
	if feeYuan <= 0 {
		feeYuan = resp.DeliverFee
	}
	return InstantDispatchResult{
		DeliveryID:      deliveryID,
		WaybillID:       resp.WaybillID,
		FeeFen:          int(math.Round(feeYuan * 100)),
		DistanceM:       int(math.Round(resp.Distance)),
		DispatchMinutes: resp.DispatchDuration,
	}, nil
}

// CancelOrder cancels an active WeChat Instant Delivery dispatch.
func (c *WeChatDeliveryClient) CancelOrder(ctx context.Context, shopOrderID, waybillID, deliveryID, reason string) error {
	if !c.InstantConfigured() {
		return fmt.Errorf("wechat instant delivery not configured")
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(deliveryID) == "" {
		deliveryID = c.defaultID
	}
	if strings.TrimSpace(reason) == "" {
		reason = "商家取消配送"
	}
	payload := map[string]any{
		"shopid":          c.shopID,
		"shop_order_id":   shopOrderID,
		"shop_no":         c.shopID,
		"delivery_sign":   c.DeliverySign(shopOrderID),
		"delivery_id":     strings.ToUpper(deliveryID),
		"waybill_id":      waybillID,
		"cancel_reason_id": 1,
		"cancel_reason":   reason,
	}
	var resp struct {
		ResultCode int    `json:"resultcode"`
		ResultMsg  string `json:"resultmsg"`
		ErrCode    int    `json:"errcode"`
		ErrMsg     string `json:"errmsg"`
	}
	endpoint := c.apiBase + "/cgi-bin/express/local/business/order/cancel?access_token=" + url.QueryEscape(token)
	if err := c.postJSON(ctx, endpoint, payload, &resp); err != nil {
		return err
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("wechat instant cancel errcode=%d: %s", resp.ErrCode, resp.ErrMsg)
	}
	if resp.ResultCode != 0 {
		return fmt.Errorf("wechat instant cancel resultcode=%d: %s", resp.ResultCode, resp.ResultMsg)
	}
	return nil
}

type InstantOrderQueryResult struct {
	OrderStatus int
	RiderName   string
	RiderPhone  string
	RiderLat    float64
	RiderLng    float64
}

// GetOrder queries live order & rider status from WeChat Instant Delivery.
func (c *WeChatDeliveryClient) GetOrder(ctx context.Context, shopOrderID string) (InstantOrderQueryResult, error) {
	if !c.InstantConfigured() {
		return InstantOrderQueryResult{}, fmt.Errorf("wechat instant delivery not configured")
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return InstantOrderQueryResult{}, err
	}
	payload := map[string]any{
		"shopid":        c.shopID,
		"shop_order_id": shopOrderID,
		"shop_no":       c.shopID,
		"delivery_sign": c.DeliverySign(shopOrderID),
	}
	var resp struct {
		ResultCode  int     `json:"resultcode"`
		ResultMsg   string  `json:"resultmsg"`
		ErrCode     int     `json:"errcode"`
		ErrMsg      string  `json:"errmsg"`
		OrderStatus int     `json:"order_status"`
		RiderName   string  `json:"rider_name"`
		RiderPhone  string  `json:"rider_phone"`
		RiderLat    float64 `json:"rider_lat"`
		RiderLng    float64 `json:"rider_lng"`
	}
	endpoint := c.apiBase + "/cgi-bin/express/local/business/order/get?access_token=" + url.QueryEscape(token)
	if err := c.postJSON(ctx, endpoint, payload, &resp); err != nil {
		return InstantOrderQueryResult{}, err
	}
	if resp.ErrCode != 0 {
		return InstantOrderQueryResult{}, fmt.Errorf("wechat instant get errcode=%d: %s", resp.ErrCode, resp.ErrMsg)
	}
	if resp.ResultCode != 0 {
		return InstantOrderQueryResult{}, fmt.Errorf("wechat instant get resultcode=%d: %s", resp.ResultCode, resp.ResultMsg)
	}
	return InstantOrderQueryResult{
		OrderStatus: resp.OrderStatus,
		RiderName:   resp.RiderName,
		RiderPhone:  resp.RiderPhone,
		RiderLat:    resp.RiderLat,
		RiderLng:    resp.RiderLng,
	}, nil
}

// UploadShippingInfo calls WeChat Mini Program Shipping Info Management API
// (wxa/sec/order/upload_shipping_info) required for physical commerce with WeChat Pay.
func (c *WeChatDeliveryClient) UploadShippingInfo(ctx context.Context, order *domain.Order, openID string, defaultGoodsDesc ...string) error {
	if !c.ShippingUploadConfigured() || order == nil || strings.TrimSpace(openID) == "" {
		return nil
	}
	token, err := c.AccessToken(ctx)
	if err != nil {
		return err
	}
	logisticsType := 1 // 1=express, 2=local, 4=pickup
	if order.Delivery != nil {
		switch order.Delivery.Method {
		case domain.DeliveryLocal:
			logisticsType = 2
		case domain.DeliveryPickup:
			logisticsType = 4
		}
	}
	itemDesc := "门店商品"
	if len(defaultGoodsDesc) > 0 && strings.TrimSpace(defaultGoodsDesc[0]) != "" {
		itemDesc = strings.TrimSpace(defaultGoodsDesc[0])
	}
	if len(order.Items) > 0 {
		itemDesc = order.Items[0].Name
		if len(order.Items) > 1 {
			itemDesc += fmt.Sprintf(" 等%d件商品", len(order.Items))
		}
	}
	shippingItem := map[string]any{
		"item_desc": itemDesc,
	}
	if logisticsType == 1 && order.Delivery != nil && order.Delivery.TrackingNo != "" {
		shippingItem["tracking_no"] = order.Delivery.TrackingNo
		expressCode := order.Delivery.CarrierCode
		if opt, ok := domain.FindCourier(order.Delivery.CarrierCode); ok {
			expressCode = opt.WeChatCode
		}
		if expressCode != "" {
			shippingItem["express_company"] = expressCode
		}
		if order.Address.Phone != "" {
			shippingItem["contact"] = map[string]any{
				"receiver_contact": maskPhoneMiddle(order.Address.Phone),
			}
		}
	}
	payload := map[string]any{
		"order_key": map[string]any{
			"order_number_type": 1,
			"out_trade_no":      order.ID,
		},
		"logistics_type": logisticsType,
		"delivery_mode":  1,
		"shipping_list":  []any{shippingItem},
		"upload_time":    time.Now().In(domain.CSTZone).Format(time.RFC3339),
		"payer": map[string]any{
			"openid": openID,
		},
	}
	var resp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	endpoint := c.apiBase + "/wxa/sec/order/upload_shipping_info?access_token=" + url.QueryEscape(token)
	if err := c.postJSON(ctx, endpoint, payload, &resp); err != nil {
		return err
	}
	if resp.ErrCode != 0 {
		return fmt.Errorf("wechat upload_shipping_info errcode=%d: %s", resp.ErrCode, resp.ErrMsg)
	}
	return nil
}

func (c *WeChatDeliveryClient) buildInstantPayload(p InstantOrderParams, deliveryID string) map[string]any {
	weight := p.GoodsWeightKG
	if weight <= 0 {
		weight = 1.0
	}
	goodsCount := p.GoodsCount
	if goodsCount <= 0 {
		goodsCount = 1
	}
	goodsName := strings.TrimSpace(p.GoodsName)
	if goodsName == "" {
		goodsName = strings.TrimSpace(p.DefaultGoodsDesc)
	}
	if goodsName == "" {
		goodsName = "门店商品"
	}
	cargoFirst := strings.TrimSpace(p.CargoFirstClass)
	if cargoFirst == "" {
		cargoFirst = "百货"
	}
	cargoSecond := strings.TrimSpace(p.CargoSecondClass)
	if cargoSecond == "" {
		cargoSecond = "日用百货"
	}
	return map[string]any{
		"shopid":        c.shopID,
		"shop_order_id": p.ShopOrderID,
		"shop_no":       c.shopID,
		"delivery_sign": c.DeliverySign(p.ShopOrderID),
		"delivery_id":   deliveryID,
		"openid":        p.OpenID,
		"sender": map[string]any{
			"name":            p.Sender.Name,
			"city":            p.Sender.City,
			"address":         p.Sender.Address,
			"address_detail":  p.Sender.Detail,
			"phone":           p.Sender.Phone,
			"lng":             p.Sender.Lng,
			"lat":             p.Sender.Lat,
			"coordinate_type": 0, // GCJ-02
		},
		"receiver": map[string]any{
			"name":            p.Receiver.Name,
			"city":            p.Receiver.City,
			"address":         p.Receiver.Address,
			"address_detail":  p.Receiver.Detail,
			"phone":           p.Receiver.Phone,
			"lng":             p.Receiver.Lng,
			"lat":             p.Receiver.Lat,
			"coordinate_type": 0, // GCJ-02
		},
		"cargo": map[string]any{
			"goods_value":        p.GoodsValueYuan,
			"goods_weight":       weight,
			"cargo_first_class":  cargoFirst,
			"cargo_second_class": cargoSecond,
			"goods_detail": map[string]any{
				"goods": []map[string]any{
					{
						"good_count": goodsCount,
						"good_name":  goodsName,
						"good_price": p.GoodsValueYuan,
						"good_unit":  "份",
					},
				},
			},
		},
		"order_info": map[string]any{
			"delivery_service_code": "",
			"order_type":            0,
			"note":                  p.Note,
		},
		"shop": map[string]any{
			"wxa_path":   "/pkg-trade/pages/order-detail/index?id=" + p.ShopOrderID,
			"img_url":    "",
			"goods_name": goodsName,
			"goods_count": goodsCount,
		},
	}
}

func (c *WeChatDeliveryClient) postJSON(ctx context.Context, endpoint string, payload any, out any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("http %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, out)
}

// MapWeChatInstantStatus translates official WeChat Instant Delivery order_status codes.
func MapWeChatInstantStatus(code int) (status string, title string) {
	switch code {
	case 101:
		return domain.DeliveryStatusReady, "配送平台分配骑手中"
	case 102:
		return domain.DeliveryStatusAssigned, "骑手已接单"
	case 201:
		return domain.DeliveryStatusAssigned, "骑手已到店取货"
	case 202:
		return domain.DeliveryStatusPickedUp, "骑手已取货"
	case 301:
		return domain.DeliveryStatusDelivering, "骑手正在配送中"
	case 302:
		return domain.DeliveryStatusDelivered, "骑手已送达"
	case 401, 402, 501, 502:
		return domain.DeliveryStatusCancelled, "同城配送已取消"
	default:
		return domain.DeliveryStatusDelivering, fmt.Sprintf("同城配送状态更新(%d)", code)
	}
}

func maskPhoneMiddle(phone string) string {
	p := strings.TrimSpace(phone)
	if len(p) == 11 {
		return p[:3] + "****" + p[7:]
	}
	return p
}
