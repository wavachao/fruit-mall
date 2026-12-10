package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/deliveryclient"
	"fruitmall/internal/repository"
)

type DeliveryService struct {
	store  repository.Store
	lbs    *deliveryclient.TencentLBSClient
	kuaidi *deliveryclient.Kuaidi100Client
	wechat *deliveryclient.WeChatDeliveryClient
}

func NewDeliveryService(
	store repository.Store,
	lbs *deliveryclient.TencentLBSClient,
	kuaidi *deliveryclient.Kuaidi100Client,
	wechat *deliveryclient.WeChatDeliveryClient,
) *DeliveryService {
	return &DeliveryService{
		store:  store,
		lbs:    lbs,
		kuaidi: kuaidi,
		wechat: wechat,
	}
}

func (s *DeliveryService) Capabilities() domain.DeliveryCapabilities {
	engine := "haversine"
	lbsReady := false
	if s != nil && s.lbs != nil && s.lbs.Configured() {
		engine = "tencent_lbs"
		lbsReady = true
	}
	return domain.DeliveryCapabilities{
		WeChatInstantReady:        s != nil && s.wechat != nil && s.wechat.InstantConfigured(),
		WeChatInstantProviders:    s.instantProviders(),
		WeChatShippingUploadReady: s != nil && s.wechat != nil && s.wechat.ShippingUploadConfigured(),
		Kuaidi100Ready:            s != nil && s.kuaidi != nil && s.kuaidi.Configured(),
		TencentLBSReady:           lbsReady,
		DistanceEngine:            engine,
		Couriers:                  domain.SupportedCouriers,
	}
}

func (s *DeliveryService) instantProviders() []domain.InstantProviderOption {
	if s == nil || s.wechat == nil {
		return nil
	}
	return s.wechat.EnabledInstantProviders()
}

// EnrichAddressCoordinates attempts to geocode an address using Tencent LBS when
// latitude/longitude are missing. Safe no-op if LBS is not configured.
func (s *DeliveryService) EnrichAddressCoordinates(ctx context.Context, addr domain.Address) domain.Address {
	if s == nil || s.lbs == nil || !s.lbs.Configured() {
		return addr
	}
	if deliveryclient.ValidCoord(addr.Latitude, addr.Longitude) {
		return addr
	}
	full := strings.TrimSpace(addr.Region + " " + addr.Detail)
	if full == "" {
		return addr
	}
	if lat, lng, err := s.lbs.Geocode(ctx, full); err == nil && deliveryclient.ValidCoord(lat, lng) {
		addr.Latitude = lat
		addr.Longitude = lng
	}
	return addr
}

// ResolveDistance computes the delivery distance in meters between store and receiver address.
// Performs any external Tencent LBS HTTP calls outside store locks.
func (s *DeliveryService) ResolveDistance(ctx context.Context, st domain.StoreProfile, addr domain.Address) (int, string, float64, float64) {
	storeLat, storeLng := parseStoreCoords(st)
	if !deliveryclient.ValidCoord(storeLat, storeLng) && s != nil && s.lbs != nil && s.lbs.Configured() && strings.TrimSpace(st.Address) != "" {
		if lat, lng, err := s.lbs.Geocode(ctx, st.Address); err == nil {
			storeLat, storeLng = lat, lng
		}
	}
	addrLat, addrLng := addr.Latitude, addr.Longitude
	if !deliveryclient.ValidCoord(addrLat, addrLng) && s != nil && s.lbs != nil && s.lbs.Configured() {
		full := strings.TrimSpace(addr.Region + " " + addr.Detail)
		if full != "" {
			if lat, lng, err := s.lbs.Geocode(ctx, full); err == nil {
				addrLat, addrLng = lat, lng
			}
		}
	}
	if !deliveryclient.ValidCoord(storeLat, storeLng) || !deliveryclient.ValidCoord(addrLat, addrLng) {
		return 0, "", addrLat, addrLng
	}
	if s != nil && s.lbs != nil {
		dist, src := s.lbs.DistanceMeters(ctx, storeLat, storeLng, addrLat, addrLng)
		return dist, src, addrLat, addrLng
	}
	return deliveryclient.HaversineDistanceMeters(storeLat, storeLng, addrLat, addrLng), "haversine", addrLat, addrLng
}

func unavailableLocalHint(cfg domain.DeliveryConfig) string {
	switch {
	case cfg.ExpressEnabled && cfg.PickupEnabled:
		return "请在下方改选全国快递或到店自提"
	case cfg.ExpressEnabled:
		return "请在下方改选全国快递"
	case cfg.PickupEnabled:
		return "请在下方改选到店自提"
	default:
		return "当前暂无其他可用配送方式"
	}
}

func deliveryMethodName(method string) string {
	switch method {
	case domain.DeliveryLocal:
		return "同城配送"
	case domain.DeliveryPickup:
		return "到店自提"
	case domain.DeliveryExpress:
		return "全国快递"
	default:
		return method
	}
}

func hasShippingAddress(addr domain.Address) bool {
	return strings.TrimSpace(addr.Name) != "" && strings.TrimSpace(addr.Detail) != ""
}

// CalculateFreight enforces store-authoritative delivery eligibility and calculates freight in fen.
func CalculateFreight(cfg domain.DeliveryConfig, method string, subtotal int, distanceM int) (int, error) {
	return CalculateFreightWithDistance(cfg, method, subtotal, distanceM, distanceM > 0)
}

// CalculateFreightWithDistance enforces store-authoritative delivery eligibility and calculates
// freight in fen, distinguishing a known 0m distance from an uncomputable distance.
func CalculateFreightWithDistance(cfg domain.DeliveryConfig, method string, subtotal int, distanceM int, distanceKnown bool) (int, error) {
	cfg = domain.NormalizeDeliveryConfig(cfg)
	switch method {
	case domain.DeliveryPickup:
		if !cfg.PickupEnabled {
			return 0, domain.ErrConflict("门店暂未开启到店自提服务")
		}
		return 0, nil
	case domain.DeliveryLocal:
		if !cfg.LocalEnabled {
			return 0, domain.ErrConflict("门店暂未开启同城配送服务")
		}
		if cfg.LocalMinOrder > 0 && subtotal < cfg.LocalMinOrder {
			return 0, domain.ErrConflict(fmt.Sprintf("同城配送满 ¥%s 起送，当前还差 ¥%s", domain.FormatYuan(cfg.LocalMinOrder), domain.FormatYuan(cfg.LocalMinOrder-subtotal)))
		}
		if cfg.LocalMaxRadiusKM > 0 {
			if !distanceKnown || distanceM < 0 {
				return 0, domain.ErrConflict(fmt.Sprintf("暂无法解析该地址距门店的距离（无法核验同城 %.1f km 配送范围），请检查收货地址详情；%s", cfg.LocalMaxRadiusKM, unavailableLocalHint(cfg)))
			}
			maxM := int(math.Round(cfg.LocalMaxRadiusKM * 1000))
			if distanceM > maxM {
				return 0, domain.ErrConflict(fmt.Sprintf("此地址距门店 %.1f km，已超出同城 %.1f km 配送范围，%s", float64(distanceM)/1000.0, cfg.LocalMaxRadiusKM, unavailableLocalHint(cfg)))
			}
		}
		if cfg.LocalFreeThreshold > 0 && subtotal >= cfg.LocalFreeThreshold {
			return 0, nil
		}
		fee := cfg.LocalBaseFee
		if distanceKnown && distanceM > 0 && cfg.LocalExtraFeePerKM > 0 {
			baseM := cfg.LocalBaseDistanceKM * 1000.0
			if float64(distanceM) > baseM {
				extraKM := int(math.Ceil((float64(distanceM) - baseM) / 1000.0))
				fee += extraKM * cfg.LocalExtraFeePerKM
			}
		}
		return fee, nil
	case domain.DeliveryExpress, "":
		if !cfg.ExpressEnabled {
			return 0, domain.ErrConflict("门店暂未开启全国快递发货")
		}
		if cfg.ExpressFreeThreshold > 0 && subtotal >= cfg.ExpressFreeThreshold {
			return 0, nil
		}
		return cfg.ExpressBaseFee, nil
	default:
		return 0, domain.ErrInvalid("不支持的配送方式")
	}
}

// PreQuoteInstant queries real-time rider fee from WeChat Instant Delivery before dispatching.
func (s *DeliveryService) PreQuoteInstant(ctx context.Context, orderID, deliveryID string) (domain.DeliveryQuoteEstimate, error) {
	if s == nil || s.wechat == nil || !s.wechat.InstantConfigured() {
		return domain.DeliveryQuoteEstimate{}, domain.ErrUnavailable("微信即时配送尚未配置（请先在环境变量中配置 WECHAT_INSTANT_SHOP_ID 与 WECHAT_INSTANT_APP_SECRET）")
	}
	snap, err := s.loadOrderDispatchSnapshot(orderID)
	if err != nil {
		return domain.DeliveryQuoteEstimate{}, err
	}
	params, err := s.buildInstantParams(ctx, snap, deliveryID, 1000, "")
	if err != nil {
		return domain.DeliveryQuoteEstimate{}, err
	}
	res, err := s.wechat.PreAddOrder(ctx, params)
	if err != nil {
		return domain.DeliveryQuoteEstimate{}, domain.ErrUnavailable("微信即时配送询价失败：" + err.Error())
	}
	return domain.DeliveryQuoteEstimate{
		Provider:      domain.DeliveryProviderWeChatInstant,
		DeliveryID:    res.DeliveryID,
		Fee:           res.FeeFen,
		DistanceM:     res.DistanceM,
		DispatchMin:   res.DispatchMinutes,
		DeliveryToken: res.DeliveryToken,
	}, nil
}

type orderDispatchSnapshot struct {
	order  domain.Order
	store  domain.StoreProfile
	openID string
}

func (s *DeliveryService) loadOrderDispatchSnapshot(orderID string) (orderDispatchSnapshot, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		if o.Kind != "goods" {
			return nil, domain.ErrConflict("虚拟商品订单不支持配送")
		}
		openID := extractOpenID(o.UserID)
		if u := d.Users[o.UserID]; u != nil && u.WeChatOpenID != "" {
			openID = u.WeChatOpenID
		}
		return orderDispatchSnapshot{
			order:  *o,
			store:  d.Store,
			openID: openID,
		}, nil
	})
	if err != nil {
		return orderDispatchSnapshot{}, err
	}
	return res.(orderDispatchSnapshot), nil
}

func (s *DeliveryService) buildInstantParams(ctx context.Context, snap orderDispatchSnapshot, deliveryID string, weightG int, note string) (deliveryclient.InstantOrderParams, error) {
	storeLat, storeLng := parseStoreCoords(snap.store)
	if !deliveryclient.ValidCoord(storeLat, storeLng) && s.lbs != nil && s.lbs.Configured() && strings.TrimSpace(snap.store.Address) != "" {
		if lat, lng, err := s.lbs.Geocode(ctx, snap.store.Address); err == nil {
			storeLat, storeLng = lat, lng
		}
	}
	if !deliveryclient.ValidCoord(storeLat, storeLng) {
		return deliveryclient.InstantOrderParams{}, domain.ErrInvalid("门店尚未配置经纬度坐标，请在「店铺设置」中补全门店坐标后再呼叫同城骑手")
	}

	addr := snap.order.Address
	addrLat, addrLng := addr.Latitude, addr.Longitude
	if !deliveryclient.ValidCoord(addrLat, addrLng) && s.lbs != nil && s.lbs.Configured() {
		if lat, lng, err := s.lbs.Geocode(ctx, strings.TrimSpace(addr.Region+" "+addr.Detail)); err == nil {
			addrLat, addrLng = lat, lng
		}
	}
	if !deliveryclient.ValidCoord(addrLat, addrLng) {
		return deliveryclient.InstantOrderParams{}, domain.ErrInvalid("收货地址缺少经纬度坐标，无法呼叫微信即时配送（建议配置腾讯位置服务 Key 自动解析，或使用门店自配）")
	}

	sf := domain.NormalizeStorefrontConfig(snap.store.Storefront.PresetID, snap.store.Storefront)
	term := sf.Terminology

	goodsCount := 0
	goodsName := term.DefaultGoodsDesc
	for i, item := range snap.order.Items {
		goodsCount += item.Qty
		if i == 0 {
			goodsName = item.Name
		}
	}
	if len(snap.order.Items) > 1 {
		goodsName += fmt.Sprintf(" 等%d种", len(snap.order.Items))
	}
	if weightG <= 0 {
		weightG = max(goodsCount*500, 1000)
	}
	city := extractCity(addr.Region, snap.store.Address, term.DefaultCity)
	senderPhone := strings.TrimSpace(snap.store.Phone)
	if senderPhone == "" {
		senderPhone = addr.Phone
	}
	senderName := strings.TrimSpace(snap.store.Name)
	if senderName == "" {
		senderName = domain.GetPresetSpec(sf.PresetID).DefaultStoreName
	}
	if note == "" {
		note = snap.order.Note
	}

	return deliveryclient.InstantOrderParams{
		ShopOrderID: snap.order.ID,
		DeliveryID:  deliveryID,
		OpenID:      snap.openID,
		Sender: deliveryclient.InstantContact{
			Name:    senderName,
			City:    city,
			Address: strings.TrimSpace(snap.store.Address),
			Detail:  senderName,
			Phone:   senderPhone,
			Lng:     storeLng,
			Lat:     storeLat,
		},
		Receiver: deliveryclient.InstantContact{
			Name:    addr.Name,
			City:    city,
			Address: strings.TrimSpace(addr.Region),
			Detail:  strings.TrimSpace(addr.Detail),
			Phone:   addr.Phone,
			Lng:     addrLng,
			Lat:     addrLat,
		},
		GoodsValueYuan:   float64(max(snap.order.Subtotal, 100)) / 100.0,
		GoodsWeightKG:    float64(weightG) / 1000.0,
		GoodsCount:       max(goodsCount, 1),
		GoodsName:        goodsName,
		CargoFirstClass:  term.CargoFirstClass,
		CargoSecondClass: term.CargoSecondClass,
		DefaultGoodsDesc: term.DefaultGoodsDesc,
		Note:             note,
	}, nil
}

// ShipOrder dispatches an order across express, local (self or WeChat Instant Delivery), or pickup.
// Any external WeChat API calls execute outside the repository write lock.
func (s *DeliveryService) ShipOrder(ctx context.Context, orderID string, req domain.ShipOrderRequest) (*domain.Order, error) {
	snap, err := s.loadOrderDispatchSnapshot(orderID)
	if err != nil {
		return nil, err
	}
	if snap.order.Status == domain.OrderShipped {
		return &snap.order, nil
	}
	if snap.order.Status != domain.OrderPaid {
		return nil, domain.ErrConflict("只有待发货状态的订单可以发货")
	}

	origMethod := domain.DeliveryExpress
	if snap.order.Delivery != nil && strings.TrimSpace(snap.order.Delivery.Method) != "" {
		origMethod = strings.TrimSpace(snap.order.Delivery.Method)
	}
	reqMethod := strings.TrimSpace(req.Method)
	if reqMethod != "" {
		if !domain.ValidDeliveryMethod(reqMethod) {
			return nil, domain.ErrInvalid("配送方式无效")
		}
		if reqMethod != origMethod {
			return nil, domain.ErrConflict(fmt.Sprintf("订单下单方式为「%s」，不支持发货时直接切换为「%s」", deliveryMethodName(origMethod), deliveryMethodName(reqMethod)))
		}
	}
	method := origMethod
	if !domain.ValidDeliveryMethod(method) {
		return nil, domain.ErrInvalid("配送方式无效")
	}
	if (method == domain.DeliveryExpress || method == domain.DeliveryLocal) && !hasShippingAddress(snap.order.Address) {
		return nil, domain.ErrConflict("该订单缺少收货地址，无法按快递或同城配送发货")
	}

	provider := strings.TrimSpace(req.Provider)
	var instantRes deliveryclient.InstantDispatchResult

	// Pre-dispatch external call for WeChat Instant Delivery before entering store write transaction.
	if method == domain.DeliveryLocal && provider == domain.DeliveryProviderWeChatInstant {
		if s.wechat == nil || !s.wechat.InstantConfigured() {
			return nil, domain.ErrUnavailable("微信即时配送尚未配置，请先配置商户参数或选择「门店自配」")
		}
		params, pErr := s.buildInstantParams(ctx, snap, req.DeliveryID, req.CargoWeightG, req.Note)
		if pErr != nil {
			return nil, pErr
		}
		if quote, qErr := s.wechat.PreAddOrder(ctx, params); qErr == nil && quote.DeliveryToken != "" {
			params.DeliveryToken = quote.DeliveryToken
		}
		dispatchRes, dErr := s.wechat.AddOrder(ctx, params)
		if dErr != nil {
			return nil, domain.ErrUnavailable("呼叫微信即时配送骑手失败：" + dErr.Error())
		}
		instantRes = dispatchRes
	}

	now := time.Now()
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		if o.Status == domain.OrderShipped {
			return o, nil
		}
		if o.Status != domain.OrderPaid || o.Kind != "goods" {
			return nil, domain.ErrConflict("此订单不能发货")
		}
		txOrigMethod := domain.DeliveryExpress
		if o.Delivery != nil && strings.TrimSpace(o.Delivery.Method) != "" {
			txOrigMethod = strings.TrimSpace(o.Delivery.Method)
		}
		if reqMethod != "" && reqMethod != txOrigMethod {
			return nil, domain.ErrConflict(fmt.Sprintf("订单下单方式为「%s」，不支持发货时直接切换为「%s」", deliveryMethodName(txOrigMethod), deliveryMethodName(reqMethod)))
		}
		if txOrigMethod != method {
			return nil, domain.ErrConflict(fmt.Sprintf("订单下单方式为「%s」，不支持发货时直接切换为「%s」", deliveryMethodName(txOrigMethod), deliveryMethodName(method)))
		}
		if (method == domain.DeliveryExpress || method == domain.DeliveryLocal) && !hasShippingAddress(o.Address) {
			return nil, domain.ErrConflict("该订单缺少收货地址，无法按快递或同城配送发货")
		}
		if o.Delivery == nil {
			o.Delivery = &domain.DeliveryInfo{Method: method}
		}
		o.Delivery.Method = method
		o.Delivery.ShippedAt = &now
		o.Delivery.UpdatedAt = &now

		switch method {
		case domain.DeliveryPickup:
			o.Delivery.Provider = domain.DeliveryProviderPickup
			if o.Delivery.PickupCode == "" {
				o.Delivery.PickupCode = GeneratePickupCode()
			}
			o.Delivery.Status = domain.DeliveryStatusReady
			o.Tracking = "门店自提 · 核销码 " + o.Delivery.PickupCode
			detail := strings.TrimSpace(req.Note)
			if detail == "" {
				detail = "商品已备齐，请凭核销码 " + o.Delivery.PickupCode + " 到店取货"
			}
			o.Delivery.AppendEvent(domain.DeliveryStatusReady, "门店备货完成，待顾客自提", detail, d.Store.Address, now)
			o.Status = domain.OrderShipped

		case domain.DeliveryLocal:
			if provider == domain.DeliveryProviderWeChatInstant {
				provName := instantProviderName(instantRes.DeliveryID)
				o.Delivery.Provider = domain.DeliveryProviderWeChatInstant
				o.Delivery.DeliveryID = instantRes.DeliveryID
				o.Delivery.ExternalOrderID = instantRes.WaybillID
				o.Delivery.ExternalFee = instantRes.FeeFen
				if instantRes.DistanceM > 0 {
					o.Delivery.DistanceM = instantRes.DistanceM
				}
				o.Delivery.Status = domain.DeliveryStatusReady
				o.Tracking = strings.TrimSpace(provName + " " + instantRes.WaybillID)
				o.Delivery.AppendEvent(
					domain.DeliveryStatusReady,
					"已呼叫"+provName+"骑手",
					fmt.Sprintf("运单号 %s，预计 %d 分钟内送达", instantRes.WaybillID, max(instantRes.DispatchMinutes, 30)),
					d.Store.Address,
					now,
				)
			} else {
				riderName := strings.TrimSpace(req.RiderName)
				if riderName == "" {
					riderName = "门店配送员"
				}
				riderPhone := strings.TrimSpace(req.RiderPhone)
				if riderPhone == "" {
					riderPhone = strings.TrimSpace(d.Store.Phone)
				}
				if !domain.Bounded(riderName, 1, 30) || !domain.Bounded(riderPhone, 0, 30) {
					return nil, domain.ErrInvalid("请填写有效的配送员姓名与联系方式")
				}
				o.Delivery.Provider = domain.DeliveryProviderSelf
				o.Delivery.RiderName = riderName
				o.Delivery.RiderPhone = riderPhone
				o.Delivery.Status = domain.DeliveryStatusDelivering
				if riderPhone != "" {
					o.Tracking = fmt.Sprintf("门店自配 · %s %s", riderName, riderPhone)
				} else {
					o.Tracking = "门店自配 · " + riderName
				}
				detail := strings.TrimSpace(req.Note)
				if detail == "" {
					detail = "配送员 " + riderName + " 已出发配送"
					if riderPhone != "" {
						detail += "（" + riderPhone + "）"
					}
				}
				o.Delivery.AppendEvent(domain.DeliveryStatusDelivering, "门店自配已出发", detail, d.Store.Address, now)
			}
			o.Status = domain.OrderShipped

		case domain.DeliveryExpress:
			carrierCode := strings.ToLower(strings.TrimSpace(req.CarrierCode))
			carrierName := strings.TrimSpace(req.CarrierName)
			trackingNo := strings.TrimSpace(req.TrackingNo)
			legacyTracking := strings.TrimSpace(req.Tracking)

			if trackingNo == "" && legacyTracking != "" {
				carrierCode, carrierName, trackingNo = parseLegacyTracking(legacyTracking)
			}
			if carrierCode != "" && carrierName == "" {
				if opt, ok := domain.FindCourier(carrierCode); ok {
					carrierName = opt.Name
				}
			}
			if carrierName != "" && carrierCode == "" {
				if opt, ok := domain.FindCourier(carrierName); ok {
					carrierCode = opt.Code
				}
			}
			fullTracking := strings.TrimSpace(strings.Join(nonEmptyStrings(carrierName, trackingNo), " "))
			if fullTracking == "" {
				fullTracking = legacyTracking
			}
			if !domain.Bounded(fullTracking, 3, 100) {
				return nil, domain.ErrInvalid("请填写快递公司及物流单号")
			}
			o.Delivery.Provider = domain.DeliveryProviderManualExpress
			o.Delivery.CarrierCode = carrierCode
			o.Delivery.CarrierName = carrierName
			o.Delivery.TrackingNo = trackingNo
			o.Delivery.Status = domain.DeliveryStatusDelivering
			o.Tracking = fullTracking
			o.Delivery.AppendEvent(domain.DeliveryStatusDelivering, "商家已交付快递发出", fullTracking, d.Store.Address, now)
			o.Status = domain.OrderShipped
		}

		o.PreviousState = ""
		return o, nil
	})
	if err != nil {
		return nil, err
	}
	shipped := res.(*domain.Order)

	// Best-effort report to WeChat Mini Program Shipping Info Management API when enabled.
	if s.wechat != nil && s.wechat.ShippingUploadConfigured() && snap.openID != "" {
		sf := domain.NormalizeStorefrontConfig(snap.store.Storefront.PresetID, snap.store.Storefront)
		if upErr := s.wechat.UploadShippingInfo(ctx, shipped, snap.openID, sf.Terminology.DefaultGoodsDesc); upErr == nil {
			updated, _ := s.store.Run(true, func(d *repository.StoreData) (any, error) {
				if cur := d.Orders[orderID]; cur != nil && cur.Delivery != nil {
					cur.Delivery.WeChatUploaded = true
					return cur, nil
				}
				return shipped, nil
			})
			if uo, ok := updated.(*domain.Order); ok && uo != nil {
				shipped = uo
			}
		}
	}

	return shipped, nil
}

// MarkLocalDelivered marks an active local delivery order as arrived.
func (s *DeliveryService) MarkLocalDelivered(orderID, note string) (*domain.Order, error) {
	now := time.Now()
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		if o.Status != domain.OrderShipped {
			return nil, domain.ErrConflict("只有配送中的订单可以标记送达")
		}
		if o.Delivery == nil {
			o.Delivery = &domain.DeliveryInfo{Method: domain.DeliveryLocal}
		}
		o.Delivery.Status = domain.DeliveryStatusDelivered
		o.Delivery.DeliveredAt = &now
		detail := strings.TrimSpace(note)
		if detail == "" {
			sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
			detail = sf.Terminology.DeliveredNote
		}
		o.Delivery.AppendEvent(domain.DeliveryStatusDelivered, "同城配送已送达", detail, o.Address.Region+" "+o.Address.Detail, now)
		return o, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(*domain.Order), nil
}

// VerifyPickup verifies a customer's 6-digit pickup code and completes the order.
func (s *DeliveryService) VerifyPickup(orderID, code string) (*domain.Order, error) {
	cleanCode := strings.TrimSpace(code)
	if len(cleanCode) < 4 || len(cleanCode) > 12 {
		return nil, domain.ErrInvalid("请输入正确的自提核销码")
	}
	now := time.Now()
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		if o.Delivery == nil || o.Delivery.Method != domain.DeliveryPickup {
			return nil, domain.ErrConflict("该订单不是到店自提订单")
		}
		if o.Status == domain.OrderCompleted {
			return o, nil
		}
		if o.Status != domain.OrderPaid && o.Status != domain.OrderShipped {
			return nil, domain.ErrConflict("当前订单状态不能核销自提")
		}
		if o.Delivery.PickupCode == "" || o.Delivery.PickupCode != cleanCode {
			return nil, domain.ErrInvalid("自提核销码不匹配，请核对后再试")
		}
		o.Delivery.Status = domain.DeliveryStatusDelivered
		o.Delivery.DeliveredAt = &now
		o.Delivery.AppendEvent(domain.DeliveryStatusDelivered, "门店已核销自提", "核销码 "+cleanCode+" 验证通过，顾客已取货", d.Store.Address, now)
		o.Status = domain.OrderCompleted
		o.PreviousState = ""
		return o, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(*domain.Order), nil
}

// CancelInstantDispatch cancels an external WeChat Instant Delivery rider dispatch and reverts the order to paid.
func (s *DeliveryService) CancelInstantDispatch(ctx context.Context, orderID, reason string) (*domain.Order, error) {
	snap, err := s.loadOrderDispatchSnapshot(orderID)
	if err != nil {
		return nil, err
	}
	if snap.order.Delivery == nil || snap.order.Delivery.Provider != domain.DeliveryProviderWeChatInstant || snap.order.Delivery.ExternalOrderID == "" {
		return nil, domain.ErrConflict("该订单未绑定微信即时配送运单")
	}
	if s.wechat == nil || !s.wechat.InstantConfigured() {
		return nil, domain.ErrUnavailable("微信即时配送未配置")
	}
	if err := s.wechat.CancelOrder(ctx, snap.order.ID, snap.order.Delivery.ExternalOrderID, snap.order.Delivery.DeliveryID, reason); err != nil {
		return nil, domain.ErrUnavailable("取消微信即时配送失败：" + err.Error())
	}
	now := time.Now()
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		if o.Delivery != nil {
			o.Delivery.Status = domain.DeliveryStatusCancelled
			o.Delivery.AppendEvent(domain.DeliveryStatusCancelled, "已取消外部同城骑手", strings.TrimSpace(reason), "", now)
			o.Delivery.ExternalOrderID = ""
		}
		if o.Status == domain.OrderShipped {
			o.Status = domain.OrderPaid
			o.Tracking = ""
		}
		return o, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(*domain.Order), nil
}

// QueryTrack retrieves live courier traces (Kuaidi100) or live rider status (WeChat Instant Delivery),
// falling back to stored delivery events when external keys are not configured.
func (s *DeliveryService) QueryTrack(ctx context.Context, orderID, userID string, isAdmin, forceRefresh bool) (domain.DeliveryTrackView, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil || (!isAdmin && o.UserID != userID) {
			return nil, domain.ErrNotFound("订单不存在")
		}
		return *o, nil
	})
	if err != nil {
		return domain.DeliveryTrackView{}, err
	}
	o := res.(domain.Order)
	del := o.Delivery
	if del == nil {
		del = &domain.DeliveryInfo{
			Method: domain.DeliveryExpress,
			Status: domain.DeliveryStatusPending,
		}
		if o.Tracking != "" {
			code, name, num := parseLegacyTracking(o.Tracking)
			del.CarrierCode = code
			del.CarrierName = name
			del.TrackingNo = num
			del.Status = domain.DeliveryStatusDelivering
		}
	}

	view := domain.DeliveryTrackView{
		OrderID:    o.ID,
		Delivery:   del,
		LiveTraces: del.Events,
		Source:     "local_events",
	}

	// 1. Express live query via Kuaidi100
	if del.Method == domain.DeliveryExpress && del.TrackingNo != "" {
		if s.kuaidi != nil && s.kuaidi.Configured() && del.CarrierCode != "" {
			kRes, kErr := s.kuaidi.Query(ctx, del.CarrierCode, del.TrackingNo, o.Address.Phone, forceRefresh)
			if kErr == nil {
				view.Source = "kuaidi100"
				view.LiveTraces = kRes.Traces
				view.LastSyncedAt = &kRes.Synced
				if kRes.Status != "" && kRes.Status != del.Status {
					_, _ = s.store.Run(true, func(d *repository.StoreData) (any, error) {
						if cur := d.Orders[o.ID]; cur != nil && cur.Delivery != nil {
							cur.Delivery.Status = kRes.Status
							if kRes.Status == domain.DeliveryStatusDelivered && cur.Delivery.DeliveredAt == nil {
								t := kRes.Synced
								cur.Delivery.DeliveredAt = &t
							}
							cur.Delivery.UpdatedAt = &kRes.Synced
						}
						return nil, nil
					})
					del.Status = kRes.Status
				}
				return view, nil
			}
			if isAdmin {
				view.Notice = "实时快递轨迹查询暂不可用：" + kErr.Error()
			} else {
				view.Notice = "实时物流暂不可用，以下为门店发货记录"
			}
		} else {
			if isAdmin {
				view.Notice = "暂未配置快递100实时查询密钥（KUAIDI100_KEY / KUAIDI100_CUSTOMER），当前展示门店发货记录"
			} else {
				view.Notice = "实时物流暂不可用，以下为门店发货记录"
			}
		}
	}

	// 2. Local WeChat Instant Delivery live rider sync
	if del.Method == domain.DeliveryLocal && del.Provider == domain.DeliveryProviderWeChatInstant && del.ExternalOrderID != "" {
		if s.wechat != nil && s.wechat.InstantConfigured() {
			qRes, qErr := s.wechat.GetOrder(ctx, o.ID)
			if qErr == nil {
				now := time.Now()
				mapped, title := deliveryclient.MapWeChatInstantStatus(qRes.OrderStatus)
				updated, _ := s.store.Run(true, func(d *repository.StoreData) (any, error) {
					cur := d.Orders[o.ID]
					if cur == nil || cur.Delivery == nil {
						return del, nil
					}
					changed := false
					if qRes.RiderName != "" && cur.Delivery.RiderName != qRes.RiderName {
						cur.Delivery.RiderName = qRes.RiderName
						changed = true
					}
					if qRes.RiderPhone != "" && cur.Delivery.RiderPhone != qRes.RiderPhone {
						cur.Delivery.RiderPhone = qRes.RiderPhone
						changed = true
					}
					if mapped != "" && cur.Delivery.Status != mapped {
						cur.Delivery.Status = mapped
						detail := ""
						if cur.Delivery.RiderName != "" {
							detail = "骑手：" + cur.Delivery.RiderName
							if cur.Delivery.RiderPhone != "" {
								detail += " " + cur.Delivery.RiderPhone
							}
						}
						cur.Delivery.AppendEvent(mapped, title, detail, "", now)
						if mapped == domain.DeliveryStatusDelivered && cur.Delivery.DeliveredAt == nil {
							t := now
							cur.Delivery.DeliveredAt = &t
						}
						changed = true
					}
					if changed {
						cur.Delivery.UpdatedAt = &now
					}
					return cur.Delivery, nil
				})
				if ud, ok := updated.(*domain.DeliveryInfo); ok && ud != nil {
					view.Delivery = ud
					view.LiveTraces = ud.Events
				}
				view.Source = "wechat_instant"
				view.LastSyncedAt = &now
			}
		}
	}

	return view, nil
}

type WeChatInstantCallbackPayload struct {
	ShopID       string `json:"shopid"`
	ShopOrderID  string `json:"shop_order_id"`
	WaybillID    string `json:"waybill_id"`
	OrderStatus  int    `json:"order_status"`
	ActionTime   int64  `json:"action_time"`
	ActionMsg    string `json:"action_msg"`
	DeliverySign string `json:"delivery_sign"`
	Agent        struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
	} `json:"agent"`
}

func (s *DeliveryService) VerifyWeChatPush(signature, timestamp, nonce string) bool {
	if s == nil || s.wechat == nil {
		return false
	}
	return s.wechat.VerifyPushSignature(signature, timestamp, nonce)
}

// HandleWeChatInstantCallback verifies signature and idempotently persists live rider status callbacks.
func (s *DeliveryService) HandleWeChatInstantCallback(payload WeChatInstantCallbackPayload, pushSig, pushTS, pushNonce string) error {
	if s == nil || s.wechat == nil {
		return domain.ErrUnavailable("微信即时配送未配置")
	}
	if strings.TrimSpace(payload.ShopOrderID) == "" {
		return domain.ErrInvalid("缺少 shop_order_id")
	}
	signOK := s.wechat.VerifyDeliverySign(payload.ShopOrderID, payload.DeliverySign) ||
		s.wechat.VerifyPushSignature(pushSig, pushTS, pushNonce)
	if !signOK {
		return domain.ErrForbidden("回调签名验证失败")
	}

	at := time.Now()
	if payload.ActionTime > 0 {
		at = time.Unix(payload.ActionTime, 0)
	}
	mapped, title := deliveryclient.MapWeChatInstantStatus(payload.OrderStatus)

	_, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		o := d.Orders[payload.ShopOrderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		if o.Delivery == nil {
			o.Delivery = &domain.DeliveryInfo{Method: domain.DeliveryLocal, Provider: domain.DeliveryProviderWeChatInstant}
		}
		if payload.WaybillID != "" {
			o.Delivery.ExternalOrderID = payload.WaybillID
		}
		if strings.TrimSpace(payload.Agent.Name) != "" {
			o.Delivery.RiderName = strings.TrimSpace(payload.Agent.Name)
		}
		if strings.TrimSpace(payload.Agent.Phone) != "" {
			o.Delivery.RiderPhone = strings.TrimSpace(payload.Agent.Phone)
		}
		detail := strings.TrimSpace(payload.ActionMsg)
		if detail == "" && o.Delivery.RiderName != "" {
			detail = "骑手：" + o.Delivery.RiderName
			if o.Delivery.RiderPhone != "" {
				detail += " " + o.Delivery.RiderPhone
			}
		}
		// Deduplicate repeated callback deliveries for the same status+title
		dup := false
		if n := len(o.Delivery.Events); n > 0 {
			last := o.Delivery.Events[n-1]
			if last.Status == mapped && last.Title == title && last.Detail == detail {
				dup = true
			}
		}
		o.Delivery.Status = mapped
		if !dup {
			o.Delivery.AppendEvent(mapped, title, detail, "", at)
		}
		if mapped == domain.DeliveryStatusDelivered {
			t := at
			o.Delivery.DeliveredAt = &t
		}
		o.Delivery.UpdatedAt = &at
		return nil, nil
	})
	return err
}

// GeneratePickupCode returns a cryptographically random 6-digit numeric pickup verification code.
func GeneratePickupCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return fmt.Sprintf("%06d", time.Now().UnixNano()%900000+100000)
	}
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

func parseStoreCoords(st domain.StoreProfile) (float64, float64) {
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(st.Latitude), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(st.Longitude), 64)
	if err1 != nil || err2 != nil || !deliveryclient.ValidCoord(lat, lng) {
		return 0, 0
	}
	return lat, lng
}

func extractOpenID(userID string) string {
	if strings.HasPrefix(userID, "wx-") && len(userID) > 3 {
		return strings.TrimPrefix(userID, "wx-")
	}
	return ""
}

func extractCity(region, storeAddr, defaultCity string) string {
	for _, src := range []string{region, storeAddr} {
		parts := strings.Fields(strings.TrimSpace(src))
		for _, p := range parts {
			if strings.HasSuffix(p, "市") {
				return p
			}
		}
		if len(parts) >= 2 {
			return parts[1]
		}
		if len(parts) == 1 && parts[0] != "" {
			return parts[0]
		}
	}
	if strings.TrimSpace(defaultCity) != "" {
		return strings.TrimSpace(defaultCity)
	}
	return "长沙市"
}

func instantProviderName(id string) string {
	for _, p := range domain.SupportedInstantProviders {
		if p.ID == strings.ToUpper(strings.TrimSpace(id)) {
			return p.Name
		}
	}
	return "同城即时配"
}

func parseLegacyTracking(raw string) (code, name, num string) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", "", ""
	}
	for _, c := range domain.SupportedCouriers {
		if strings.HasPrefix(s, c.Name) {
			rest := strings.TrimSpace(strings.TrimPrefix(s, c.Name))
			return c.Code, c.Name, rest
		}
		if strings.HasPrefix(strings.ToUpper(s), c.WeChatCode+" ") {
			rest := strings.TrimSpace(s[len(c.WeChatCode):])
			return c.Code, c.Name, rest
		}
	}
	parts := strings.Fields(s)
	if len(parts) >= 2 {
		if opt, ok := domain.FindCourier(parts[0]); ok {
			return opt.Code, opt.Name, strings.Join(parts[1:], "")
		}
		return "", parts[0], strings.Join(parts[1:], "")
	}
	return "", "", s
}

func nonEmptyStrings(vals ...string) []string {
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			out = append(out, s)
		}
	}
	return out
}
