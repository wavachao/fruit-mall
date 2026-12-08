package main

import (
	"net/http"
	"regexp"
	"slices"
	"time"
)

var mobile = regexp.MustCompile(`^1[0-9]{10}$`)

func profile(u *user, _ *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req struct {
		Name   *string
		Follow *bool
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	if req.Name != nil {
		trim(req.Name)
		if !bounded(*req.Name, 1, 24) {
			return nil, invalid("昵称应为 1–24 个字")
		}
		u.Name = *req.Name
	}
	if req.Follow != nil {
		u.Follow = *req.Follow
	}
	return u, nil
}

func history(u *user, _ *data, _ http.ResponseWriter, r *http.Request) (any, error) {
	key := r.PathValue("id")
	if _, ok := findProduct(key); !ok {
		return nil, missing("商品不存在")
	}
	u.History = remember(u.History, key)
	return u.History, nil
}

func favorite(u *user, _ *data, w http.ResponseWriter, r *http.Request) (any, error) {
	key := r.PathValue("id")
	if _, ok := findProduct(key); !ok {
		return nil, missing("商品不存在")
	}
	var req struct{ Selected bool }
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	if req.Selected {
		u.Favorites = remember(u.Favorites, key)
	} else {
		u.Favorites = slices.DeleteFunc(u.Favorites, func(v string) bool { return v == key })
	}
	return u.Favorites, nil
}

func today() string {
	return time.Now().In(time.FixedZone("CST", 8*60*60)).Format("2006-01-02")
}

func checkIn(u *user, _ *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
	date := today()
	if u.CheckIn != date {
		u.CheckIn = date
		u.Points += 10
	}
	return u, nil
}

type reward struct {
	coupon
	Points int `json:"points"`
}

var rewards = []reward{
	{coupon{ID: "welcome", Title: "新人礼券", Amount: 500, Minimum: 5900}, 0},
	{coupon{ID: "points", Title: "积分兑换券", Amount: 1000, Minimum: 9900}, 30},
	{coupon{ID: "member", Title: "会员礼券", Amount: 1500, Minimum: 12900}, 50},
}

func claimCoupon(u *user, _ *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req struct{ ID string }
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	for _, existing := range u.Coupons {
		if existing.ID == req.ID {
			return u, nil
		}
	}
	for _, available := range rewards {
		if available.ID == req.ID {
			if u.Points < available.Points {
				return nil, conflict("当前积分不足")
			}
			u.Points -= available.Points
			u.Coupons = append(u.Coupons, available.coupon)
			return u, nil
		}
	}
	return nil, missing("优惠券不存在")
}

func editAddress(u *user, _ *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req address
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Name, &req.Phone, &req.Region, &req.Detail)
	if !bounded(req.Name, 1, 30) || !mobile.MatchString(req.Phone) ||
		!bounded(req.Region, 2, 100) || !bounded(req.Detail, 2, 150) {
		return nil, invalid("请填写收货人、11 位手机号、地区和详细地址")
	}
	key := r.PathValue("id")
	if key == "new" {
		if len(u.Addresses) >= 30 {
			return nil, conflict("收货地址已达上限")
		}
		req.ID = id()
		req.Default = req.Default || len(u.Addresses) == 0
		u.Addresses = append(u.Addresses, req)
	} else {
		index := slices.IndexFunc(u.Addresses, func(a address) bool { return a.ID == key })
		if index < 0 {
			return nil, missing("地址不存在")
		}
		req.ID = key
		req.Default = req.Default || u.Addresses[index].Default
		u.Addresses[index] = req
	}
	if req.Default {
		for i := range u.Addresses {
			u.Addresses[i].Default = u.Addresses[i].ID == req.ID
		}
	}
	return u.Addresses, nil
}

func deleteAddress(u *user, _ *data, _ http.ResponseWriter, r *http.Request) (any, error) {
	key := r.PathValue("id")
	u.Addresses = slices.DeleteFunc(u.Addresses, func(a address) bool { return a.ID == key })
	if len(u.Addresses) > 0 && !slices.ContainsFunc(u.Addresses, func(a address) bool { return a.Default }) {
		u.Addresses[0].Default = true
	}
	return u.Addresses, nil
}

type cartLine struct {
	orderLine
	Stock int `json:"stock"`
}

func listCart(u *user, d *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
	return cartLines(u, d), nil
}

func cartLines(u *user, d *data) []cartLine {
	result := make([]cartLine, 0, len(u.Cart))
	for _, line := range u.Cart {
		p, sku, ok := findSKU(line.SKU)
		if ok {
			result = append(result, cartLine{orderLine{line, p.Name, sku.Label, p.Image, sku.Price}, d.Stock[sku.ID]})
		}
	}
	return result
}

func editCart(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	key := r.PathValue("id")
	if _, _, ok := findSKU(key); !ok {
		return nil, missing("规格不存在")
	}
	var req struct {
		Qty   *int
		Delta *int
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	if (req.Qty == nil) == (req.Delta == nil) {
		return nil, invalid("请填写商品数量")
	}
	index := slices.IndexFunc(u.Cart, func(e cartEntry) bool { return e.SKU == key })
	qty := 0
	if req.Delta != nil {
		if *req.Delta < -99 || *req.Delta > 99 {
			return nil, invalid("商品数量超出范围")
		}
		qty = *req.Delta
		if index >= 0 {
			qty += u.Cart[index].Qty
		}
	} else {
		qty = *req.Qty
	}
	if qty < 0 || qty > 99 || qty > d.Stock[key] {
		return nil, conflict("商品数量超出库存")
	}
	switch {
	case qty == 0 && index >= 0:
		u.Cart = slices.Delete(u.Cart, index, index+1)
	case qty > 0 && index >= 0:
		u.Cart[index].Qty = qty
	case qty > 0:
		u.Cart = append(u.Cart, cartEntry{key, qty})
	}
	return cartLines(u, d), nil
}

func saveInquiry(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := readInquiry(w, r)
	if err != nil {
		return nil, err
	}
	req.UserID = u.ID
	return recordInquiry(d, req), nil
}

func readInquiry(w http.ResponseWriter, r *http.Request) (inquiry, error) {
	var req inquiry
	if err := input(w, r, &req); err != nil {
		return req, err
	}
	trim(&req.Type, &req.Product, &req.Name, &req.Phone, &req.Message)
	if (req.Type != "customer" && req.Type != "business") || !bounded(req.Name, 1, 30) ||
		!mobile.MatchString(req.Phone) || !bounded(req.Message, 3, 600) {
		return req, invalid("请填写称呼、有效手机号及 3–600 字留言")
	}
	if req.Product != "" {
		if _, ok := findProduct(req.Product); !ok {
			return req, missing("咨询商品不存在")
		}
	}
	req.UserID = ""
	return req, nil
}

func (a *api) publicInquiry(w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := readInquiry(w, r)
	if err != nil {
		return nil, err
	}
	return a.store.run(true, func(d *data) (any, error) {
		now := time.Now()
		recent, samePhone := 0, 0
		for i := len(d.Inquiries) - 1; i >= 0; i-- {
			item := d.Inquiries[i]
			age := now.Sub(item.Created)
			if age > time.Hour {
				break
			}
			if age <= time.Minute {
				recent++
			}
			if item.Phone == req.Phone {
				if age <= 2*time.Minute && item.Name == req.Name && item.Type == req.Type &&
					item.Product == req.Product && item.Message == req.Message {
					return map[string]string{"id": item.ID}, nil
				}
				samePhone++
			}
		}
		if recent >= 30 || samePhone >= 5 {
			return nil, apiError{429, "留言提交过于频繁，请稍后再试"}
		}
		return recordInquiry(d, req), nil
	})
}

func recordInquiry(d *data, req inquiry) map[string]string {
	req.ID, req.Created = id(), time.Now()
	d.Inquiries = append(d.Inquiries, req)
	return map[string]string{"id": req.ID}
}
