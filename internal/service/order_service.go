package service

import (
	"slices"
	"strings"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

// PricingPolicy implements Strategy pattern for server-authoritative order calculation.
type PricingPolicy interface {
	Calculate(u *domain.User, d *repository.StoreData, req domain.OrderRequest) (*domain.Order, error)
}

type StandardPricingPolicy struct{}

func (StandardPricingPolicy) Calculate(u *domain.User, d *repository.StoreData, req domain.OrderRequest) (*domain.Order, error) {
	o := &domain.Order{
		Kind:       req.Kind,
		CampaignID: req.CampaignID,
		Status:     domain.OrderUnpaid,
		Note:       strings.TrimSpace(req.Note),
		Items:      []domain.OrderLine{},
	}
	if !domain.Bounded(o.Note, 0, 200) {
		return nil, domain.ErrInvalid("订单备注最多 200 字")
	}
	if req.Kind == "pass" {
		if u.Pass != nil && time.Now().Before(u.Pass.ExpiresAt) {
			return nil, domain.ErrConflict("已有生效的特权卡")
		}
		for _, existing := range d.Orders {
			if existing.UserID == u.ID && existing.Kind == "pass" && existing.Status == domain.OrderUnpaid {
				return nil, domain.ErrConflict("已有待付款的特权卡订单")
			}
		}
		o.Items = append(o.Items, domain.OrderLine{
			CartEntry: domain.CartEntry{SKU: domain.Privilege.ID, Qty: 1},
			Name:      domain.Privilege.Title,
			Label:     "有效期 365 天",
			Price:     domain.Privilege.Price,
		})
		o.Subtotal, o.Total = domain.Privilege.Price, domain.Privilege.Price
		return o, nil
	}
	if req.Kind != "goods" || len(req.Items) < 1 || len(req.Items) > 50 {
		return nil, domain.ErrInvalid("请选择有效的商品")
	}
	var promo *domain.Campaign
	if req.CampaignID != "" {
		c, ok := d.FindCampaign(req.CampaignID)
		if !ok || !c.Active || domain.CampaignExpired(c.EndsAt, time.Now()) {
			return nil, domain.ErrConflict("活动已结束或不存在")
		}
		promo = &c
	}
	seen := map[string]bool{}
	for _, line := range req.Items {
		if line.Qty < 1 || line.Qty > 99 || seen[line.SKU] {
			return nil, domain.ErrInvalid("商品规格或数量有误")
		}
		seen[line.SKU] = true
		p, sk, ok := d.FindSKU(line.SKU)
		if !ok || !p.OnSale || d.Stock[line.SKU] < line.Qty {
			return nil, domain.ErrConflict("商品库存不足或已下架，请调整数量")
		}
		if req.FromCart && !slices.ContainsFunc(u.Cart, func(c domain.CartEntry) bool { return c.SKU == line.SKU && c.Qty == line.Qty }) {
			return nil, domain.ErrConflict("购物车已更新，请返回后重新选择")
		}
		unitPrice := sk.Price
		if promo != nil && promo.SKUID == sk.ID && promo.Price > 0 && promo.Price < unitPrice {
			unitPrice = promo.Price
		}
		o.Items = append(o.Items, domain.OrderLine{
			CartEntry: line,
			ProductID: p.ID,
			Category:  p.Category,
			Name:      p.Name,
			Label:     sk.Label,
			Image:     p.Image,
			Price:     unitPrice,
			CostPrice: sk.CostPrice,
		})
		o.Subtotal += unitPrice * line.Qty
	}
	if req.AddressID != "" {
		i := slices.IndexFunc(u.Addresses, func(a domain.Address) bool { return a.ID == req.AddressID })
		if i < 0 {
			return nil, domain.ErrNotFound("收货地址不存在")
		}
		o.Address = u.Addresses[i]
	}
	if o.Subtotal < domain.FreeShippingThreshold {
		o.Freight = domain.StandardFreight
	}
	if req.CouponID != "" {
		i := slices.IndexFunc(u.Coupons, func(c domain.Coupon) bool { return c.ID == req.CouponID })
		if i < 0 || u.Coupons[i].Used || o.Subtotal < u.Coupons[i].Minimum {
			return nil, domain.ErrConflict("此优惠券当前不可用")
		}
		o.CouponID = req.CouponID
		o.Discount = u.Coupons[i].Amount
	}
	if req.UsePass && u.Pass != nil && time.Now().Before(u.Pass.ExpiresAt) {
		o.PassUsed = min(u.Pass.Balance, o.Subtotal-o.Discount)
	}
	o.Total = o.Subtotal - o.Discount - o.PassUsed + o.Freight
	return o, nil
}

type OrderService struct {
	store   repository.Store
	pricing PricingPolicy
	demo    bool
}

func NewOrderService(store repository.Store, demo bool) *OrderService {
	return &OrderService{store: store, pricing: StandardPricingPolicy{}, demo: demo}
}

func sanitizeCustomerOrder(o *domain.Order) *domain.Order {
	if o == nil {
		return nil
	}
	cp := *o
	if len(o.Items) > 0 {
		items := slices.Clone(o.Items)
		for i := range items {
			items[i].CostPrice = 0
		}
		cp.Items = items
	}
	return &cp
}

func sanitizeCustomerOrders(list []*domain.Order) []*domain.Order {
	out := make([]*domain.Order, len(list))
	for i, o := range list {
		out[i] = sanitizeCustomerOrder(o)
	}
	return out
}

func (s *OrderService) Quote(u *domain.User, d *repository.StoreData, req domain.OrderRequest) (*domain.Order, error) {
	o, err := s.pricing.Calculate(u, d, req)
	if err != nil {
		return nil, err
	}
	return sanitizeCustomerOrder(o), nil
}

func (s *OrderService) Create(u *domain.User, d *repository.StoreData, req domain.OrderRequest) (*domain.Order, error) {
	if !domain.Bounded(req.RequestID, 8, 100) {
		return nil, domain.ErrInvalid("订单请求编号无效")
	}
	for _, existing := range d.Orders {
		if existing.UserID == u.ID && existing.RequestID == req.RequestID {
			return sanitizeCustomerOrder(existing), nil
		}
	}
	o, err := s.pricing.Calculate(u, d, req)
	if err != nil {
		return nil, err
	}
	if o.Kind == "goods" && o.Address.ID == "" {
		return nil, domain.ErrInvalid("请选择收货地址")
	}
	o.ID, o.UserID, o.RequestID, o.CreatedAt = domain.RandomID(), u.ID, req.RequestID, time.Now()
	d.Orders[o.ID] = o
	if o.Kind == "goods" {
		for _, line := range o.Items {
			d.Stock[line.SKU] -= line.Qty
		}
		if o.CouponID != "" {
			i := slices.IndexFunc(u.Coupons, func(c domain.Coupon) bool { return c.ID == o.CouponID })
			u.Coupons[i].Used = true
		}
		if o.PassUsed > 0 {
			u.Pass.Balance -= o.PassUsed
			o.AppliedPass = u.Pass.OrderID
			u.Pass.Records = append(u.Pass.Records, "订单抵扣 ¥"+domain.FormatYuan(o.PassUsed))
		}
		if req.FromCart {
			u.Cart = slices.DeleteFunc(u.Cart, func(entry domain.CartEntry) bool {
				return slices.ContainsFunc(o.Items, func(line domain.OrderLine) bool { return entry.SKU == line.SKU })
			})
		}
	}
	return sanitizeCustomerOrder(o), nil
}

func FilterOrders(d *repository.StoreData, userID, status string) []*domain.Order {
	list := make([]*domain.Order, 0)
	for _, o := range d.Orders {
		if userID != "" && o.UserID != userID {
			continue
		}
		if status != "" && status != o.Status && !(status == "after-sale" && (o.Status == domain.OrderRefunding || o.Status == domain.OrderRefunded)) {
			continue
		}
		list = append(list, o)
	}
	slices.SortFunc(list, func(a, b *domain.Order) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return list
}

func (s *OrderService) ListCustomerOrders(u *domain.User, d *repository.StoreData, status string) []*domain.Order {
	return sanitizeCustomerOrders(FilterOrders(d, u.ID, status))
}

func (s *OrderService) GetCustomerOrder(u *domain.User, d *repository.StoreData, orderID string) (*domain.Order, error) {
	o := d.Orders[orderID]
	if o == nil || o.UserID != u.ID {
		return nil, domain.ErrNotFound("订单不存在")
	}
	return sanitizeCustomerOrder(o), nil
}

func (s *OrderService) CustomerAction(u *domain.User, d *repository.StoreData, orderID, action, refundReason string) (*domain.Order, error) {
	o := d.Orders[orderID]
	if o == nil || o.UserID != u.ID {
		return nil, domain.ErrNotFound("订单不存在")
	}
	switch action {
	case "pay":
		if domain.IsPaidRevenueStatus(o.Status) {
			return sanitizeCustomerOrder(o), nil
		}
		if o.Status != domain.OrderUnpaid {
			return nil, domain.ErrConflict("此订单不能付款")
		}
		if o.Total > 0 && !s.demo {
			return nil, domain.ErrUnavailable("微信支付尚未接入")
		}
		o.Status = domain.OrderPaid
		if o.Kind == "pass" {
			u.Pass = &domain.Pass{
				OrderID:   o.ID,
				Balance:   domain.Privilege.Value,
				ExpiresAt: time.Now().AddDate(0, 0, domain.Privilege.Days),
				Records:   []string{"特权卡已开通"},
			}
			o.Status = domain.OrderCompleted
		}
	case "cancel":
		if o.Status == domain.OrderCancelled {
			return sanitizeCustomerOrder(o), nil
		}
		if o.Status != domain.OrderUnpaid {
			return nil, domain.ErrConflict("只有待付款订单可以取消")
		}
		restoreOrder(u, d, o)
		o.Status = domain.OrderCancelled
	case "receive":
		if o.Status == domain.OrderCompleted {
			return sanitizeCustomerOrder(o), nil
		}
		if o.Status != domain.OrderShipped {
			return nil, domain.ErrConflict("订单尚未发货")
		}
		o.Status = domain.OrderCompleted
	case "refund":
		if o.Status == domain.OrderRefunding || o.Status == domain.OrderRefunded {
			return sanitizeCustomerOrder(o), nil
		}
		if o.Kind != "goods" || !domain.IsPaidRevenueStatus(o.Status) {
			return nil, domain.ErrConflict("此订单当前不能申请售后")
		}
		reason := strings.TrimSpace(refundReason)
		if !domain.Bounded(reason, 2, 200) {
			return nil, domain.ErrInvalid("请填写 2–200 字的售后原因")
		}
		o.RefundReason, o.PreviousState, o.Status = reason, o.Status, domain.OrderRefunding
	default:
		return nil, domain.ErrNotFound("找不到此订单操作")
	}
	return sanitizeCustomerOrder(o), nil
}

func (s *OrderService) StaffListOrders(status string) ([]*domain.Order, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		return FilterOrders(d, "", status), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]*domain.Order), nil
}

func (s *OrderService) StaffAction(orderID, action, tracking string) (*domain.Order, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		o := d.Orders[orderID]
		if o == nil {
			return nil, domain.ErrNotFound("订单不存在")
		}
		switch action {
		case "ship":
			if o.Status == domain.OrderShipped {
				return o, nil
			}
			if o.Status != domain.OrderPaid || o.Kind != "goods" {
				return nil, domain.ErrConflict("此订单不能发货")
			}
			t := strings.TrimSpace(tracking)
			if !domain.Bounded(t, 3, 100) {
				return nil, domain.ErrInvalid("请填写物流信息")
			}
			o.Status, o.Tracking = domain.OrderShipped, t
		case "approve-refund":
			if o.Status == domain.OrderRefunded {
				return o, nil
			}
			if o.Status != domain.OrderRefunding {
				return nil, domain.ErrConflict("订单没有待处理的售后")
			}
			restoreOrder(d.Users[o.UserID], d, o)
			o.Status = domain.OrderRefunded
		case "reject-refund":
			if o.Status != domain.OrderRefunding {
				return nil, domain.ErrConflict("订单没有待处理的售后")
			}
			if o.PreviousState != "" {
				o.Status = o.PreviousState
			} else if o.Tracking != "" {
				o.Status = domain.OrderShipped
			} else {
				o.Status = domain.OrderPaid
			}
		default:
			return nil, domain.ErrNotFound("找不到此订单操作")
		}
		o.PreviousState = ""
		return o, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(*domain.Order), nil
}

func restoreOrder(u *domain.User, d *repository.StoreData, o *domain.Order) {
	if o.Kind != "goods" {
		return
	}
	for _, line := range o.Items {
		d.Stock[line.SKU] += line.Qty
	}
	if u == nil {
		return
	}
	for i := range u.Coupons {
		if u.Coupons[i].ID == o.CouponID {
			u.Coupons[i].Used = false
		}
	}
	if o.PassUsed > 0 && u.Pass != nil && u.Pass.OrderID == o.AppliedPass {
		u.Pass.Balance += o.PassUsed
		u.Pass.Records = append(u.Pass.Records, "订单退回 ¥"+domain.FormatYuan(o.PassUsed))
	}
}
