package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

const (
	unpaid    = "unpaid"
	paid      = "paid"
	shipped   = "shipped"
	completed = "completed"
	cancelled = "cancelled"
	refunding = "refunding"
	refunded  = "refunded"
)

type orderRequest struct {
	RequestID  string      `json:"requestId"`
	Kind       string      `json:"kind"`
	CampaignID string      `json:"campaignId,omitempty"`
	FromCart   bool        `json:"fromCart"`
	Items      []cartEntry `json:"items"`
	AddressID  string      `json:"addressId"`
	CouponID   string      `json:"couponId"`
	UsePass    bool        `json:"usePass"`
	Note       string      `json:"note"`
}

func quoteOrder(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req orderRequest
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	return calculate(u, d, req)
}

func calculate(u *user, d *data, req orderRequest) (*order, error) {
	o := &order{Kind: req.Kind, CampaignID: req.CampaignID, Status: unpaid, Note: strings.TrimSpace(req.Note), Items: []orderLine{}}
	if !bounded(o.Note, 0, 200) {
		return nil, invalid("订单备注最多 200 字")
	}
	if req.Kind == "pass" {
		if u.Pass != nil && time.Now().Before(u.Pass.ExpiresAt) {
			return nil, conflict("已有生效的特权卡")
		}
		for _, existing := range d.Orders {
			if existing.UserID == u.ID && existing.Kind == "pass" && existing.Status == unpaid {
				return nil, conflict("已有待付款的特权卡订单")
			}
		}
		o.Items = append(o.Items, orderLine{cartEntry{privilege.ID, 1}, privilege.Title, "有效期 365 天", "", privilege.Price})
		o.Subtotal, o.Total = privilege.Price, privilege.Price
		return o, nil
	}
	if req.Kind != "goods" || len(req.Items) < 1 || len(req.Items) > 50 {
		return nil, invalid("请选择有效的商品")
	}
	var promo *campaign
	if req.CampaignID != "" {
		c, ok := d.findCampaign(req.CampaignID)
		if !ok || !c.Active || campaignExpired(c.EndsAt, time.Now()) {
			return nil, conflict("活动已结束或不存在")
		}
		promo = &c
	}
	seen := map[string]bool{}
	for _, line := range req.Items {
		if line.Qty < 1 || line.Qty > 99 || seen[line.SKU] {
			return nil, invalid("商品规格或数量有误")
		}
		seen[line.SKU] = true
		p, sku, ok := d.findSKU(line.SKU)
		if !ok || !p.OnSale || d.Stock[line.SKU] < line.Qty {
			return nil, conflict("商品库存不足或已下架，请调整数量")
		}
		if req.FromCart && !slices.ContainsFunc(u.Cart, func(c cartEntry) bool { return c.SKU == line.SKU && c.Qty == line.Qty }) {
			return nil, conflict("购物车已更新，请返回后重新选择")
		}
		unitPrice := sku.Price
		if promo != nil && promo.SKUID == sku.ID && promo.Price > 0 && promo.Price < unitPrice {
			unitPrice = promo.Price
		}
		o.Items = append(o.Items, orderLine{line, p.Name, sku.Label, p.Image, unitPrice})
		o.Subtotal += unitPrice * line.Qty
	}
	if req.AddressID != "" {
		i := slices.IndexFunc(u.Addresses, func(a address) bool { return a.ID == req.AddressID })
		if i < 0 {
			return nil, missing("收货地址不存在")
		}
		o.Address = u.Addresses[i]
	}
	if o.Subtotal < 9900 {
		o.Freight = 800
	}
	if req.CouponID != "" {
		i := slices.IndexFunc(u.Coupons, func(c coupon) bool { return c.ID == req.CouponID })
		if i < 0 || u.Coupons[i].Used || o.Subtotal < u.Coupons[i].Minimum {
			return nil, conflict("此优惠券当前不可用")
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

func createOrder(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req orderRequest
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	if !bounded(req.RequestID, 8, 100) {
		return nil, invalid("订单请求编号无效")
	}
	for _, existing := range d.Orders {
		if existing.UserID == u.ID && existing.RequestID == req.RequestID {
			return existing, nil
		}
	}
	o, err := calculate(u, d, req)
	if err != nil {
		return nil, err
	}
	if o.Kind == "goods" && o.Address.ID == "" {
		return nil, invalid("请选择收货地址")
	}
	o.ID, o.UserID, o.RequestID, o.CreatedAt = id(), u.ID, req.RequestID, time.Now()
	d.Orders[o.ID] = o
	if o.Kind == "goods" {
		for _, line := range o.Items {
			d.Stock[line.SKU] -= line.Qty
		}
		if o.CouponID != "" {
			i := slices.IndexFunc(u.Coupons, func(c coupon) bool { return c.ID == o.CouponID })
			u.Coupons[i].Used = true
		}
		if o.PassUsed > 0 {
			u.Pass.Balance -= o.PassUsed
			o.AppliedPass = u.Pass.OrderID
			u.Pass.Records = append(u.Pass.Records, "订单抵扣 ¥"+yuan(o.PassUsed))
		}
		if req.FromCart {
			u.Cart = slices.DeleteFunc(u.Cart, func(entry cartEntry) bool {
				return slices.ContainsFunc(o.Items, func(line orderLine) bool { return entry.SKU == line.SKU })
			})
		}
	}
	return o, nil
}

func yuan(amount int) string {
	return fmt.Sprintf("%d.%02d", amount/100, amount%100)
}

func listOrders(u *user, d *data, _ http.ResponseWriter, r *http.Request) (any, error) {
	return orders(d, u.ID, r.URL.Query().Get("status")), nil
}

func orders(d *data, userID, status string) []*order {
	list := make([]*order, 0)
	for _, o := range d.Orders {
		if userID != "" && o.UserID != userID {
			continue
		}
		if status != "" && status != o.Status && !(status == "after-sale" && (o.Status == refunding || o.Status == refunded)) {
			continue
		}
		list = append(list, o)
	}
	slices.SortFunc(list, func(a, b *order) int { return b.CreatedAt.Compare(a.CreatedAt) })
	return list
}

func getOrder(u *user, d *data, _ http.ResponseWriter, r *http.Request) (any, error) {
	o := d.Orders[r.PathValue("id")]
	if o == nil || o.UserID != u.ID {
		return nil, missing("订单不存在")
	}
	return o, nil
}

func (a *api) changeOrder(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	o := d.Orders[r.PathValue("id")]
	if o == nil || o.UserID != u.ID {
		return nil, missing("订单不存在")
	}
	switch r.PathValue("action") {
	case "pay":
		if o.Status == paid || o.Status == shipped || o.Status == completed {
			return o, nil
		}
		if o.Status != unpaid {
			return nil, conflict("此订单不能付款")
		}
		if o.Total > 0 && !a.demo {
			return nil, apiError{503, "微信支付尚未接入"}
		}
		o.Status = paid
		if o.Kind == "pass" {
			u.Pass = &pass{OrderID: o.ID, Balance: privilege.Value, ExpiresAt: time.Now().AddDate(0, 0, privilege.Days), Records: []string{"特权卡已开通"}}
			o.Status = completed
		}
	case "cancel":
		if o.Status == cancelled {
			return o, nil
		}
		if o.Status != unpaid {
			return nil, conflict("只有待付款订单可以取消")
		}
		restore(u, d, o)
		o.Status = cancelled
	case "receive":
		if o.Status == completed {
			return o, nil
		}
		if o.Status != shipped {
			return nil, conflict("订单尚未发货")
		}
		o.Status = completed
	case "refund":
		if o.Status == refunding || o.Status == refunded {
			return o, nil
		}
		if o.Kind != "goods" || !slices.Contains([]string{paid, shipped, completed}, o.Status) {
			return nil, conflict("此订单当前不能申请售后")
		}
		var req struct{ Reason string }
		if err := input(w, r, &req); err != nil {
			return nil, err
		}
		trim(&req.Reason)
		if !bounded(req.Reason, 2, 200) {
			return nil, invalid("请填写 2–200 字的售后原因")
		}
		o.RefundReason, o.PreviousState, o.Status = req.Reason, o.Status, refunding
	default:
		return nil, missing("找不到此订单操作")
	}
	return o, nil
}

func restore(u *user, d *data, o *order) {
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
		u.Pass.Records = append(u.Pass.Records, "订单退回 ¥"+yuan(o.PassUsed))
	}
}

func (a *api) staffOrders(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		return orders(d, "", r.URL.Query().Get("status")), nil
	})
}

func (a *api) staffChangeOrder(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(true, func(d *data) (any, error) {
		o := d.Orders[r.PathValue("id")]
		if o == nil {
			return nil, missing("订单不存在")
		}
		switch r.PathValue("action") {
		case "ship":
			if o.Status == shipped {
				return o, nil
			}
			if o.Status != paid || o.Kind != "goods" {
				return nil, conflict("此订单不能发货")
			}
			var req struct{ Tracking string }
			if err := input(w, r, &req); err != nil {
				return nil, err
			}
			trim(&req.Tracking)
			if !bounded(req.Tracking, 3, 100) {
				return nil, invalid("请填写物流信息")
			}
			o.Status, o.Tracking = shipped, req.Tracking
		case "approve-refund":
			if o.Status == refunded {
				return o, nil
			}
			if o.Status != refunding {
				return nil, conflict("订单没有待处理的售后")
			}
			restore(d.Users[o.UserID], d, o)
			o.Status = refunded
		case "reject-refund":
			if o.Status != refunding {
				return nil, conflict("订单没有待处理的售后")
			}
			if o.PreviousState != "" {
				o.Status = o.PreviousState
			} else if o.Tracking != "" {
				o.Status = shipped
			} else {
				o.Status = paid
			}
		default:
			return nil, missing("找不到此订单操作")
		}
		o.PreviousState = ""
		return o, nil
	})
}
