package service

import (
	"crypto/sha256"
	"slices"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

type CustomerService struct {
	store repository.Store
	demo  bool
}

func NewCustomerService(store repository.Store, demo bool) *CustomerService {
	return &CustomerService{store: store, demo: demo}
}

func (s *CustomerService) UpdateProfile(u *domain.User, d *repository.StoreData, name, avatar *string, follow *bool) (domain.UserProfileView, error) {
	if name != nil {
		domain.Trim(name)
		if !domain.Bounded(*name, 1, 24) {
			return domain.UserProfileView{}, domain.ErrInvalid("昵称应为 1–24 个字")
		}
		u.Name = *name
	}
	if avatar != nil {
		domain.Trim(avatar)
		if !domain.Bounded(*avatar, 0, 500) {
			return domain.UserProfileView{}, domain.ErrInvalid("头像地址过长")
		}
		u.Avatar = *avatar
	}
	if follow != nil {
		u.Follow = *follow
	}
	return BuildUserView(u, d), nil
}

func (s *CustomerService) RecordHistory(u *domain.User, d *repository.StoreData, productID string) ([]string, error) {
	if _, ok := d.FindProduct(productID); !ok {
		return nil, domain.ErrNotFound("商品不存在")
	}
	u.History = repository.RememberID(u.History, productID)
	return u.History, nil
}

func (s *CustomerService) ToggleFavorite(u *domain.User, d *repository.StoreData, productID string, selected bool) ([]string, error) {
	if _, ok := d.FindProduct(productID); !ok {
		return nil, domain.ErrNotFound("商品不存在")
	}
	if selected {
		u.Favorites = repository.RememberID(u.Favorites, productID)
	} else {
		u.Favorites = slices.DeleteFunc(u.Favorites, func(v string) bool { return v == productID })
	}
	return u.Favorites, nil
}

func (s *CustomerService) CheckIn(u *domain.User, d *repository.StoreData) domain.UserProfileView {
	date := domain.TodayCST()
	if u.CheckIn != date {
		u.CheckIn = date
		u.Points += 10
	}
	return BuildUserView(u, d)
}

func (s *CustomerService) ClaimCoupon(u *domain.User, d *repository.StoreData, rewardID string) (domain.UserProfileView, error) {
	for _, existing := range u.Coupons {
		if existing.ID == rewardID {
			return BuildUserView(u, d), nil
		}
	}
	for _, available := range d.Rewards {
		if available.ID == rewardID {
			if u.Points < available.Points {
				return domain.UserProfileView{}, domain.ErrConflict("当前积分不足")
			}
			u.Points -= available.Points
			u.Coupons = append(u.Coupons, available.Coupon)
			return BuildUserView(u, d), nil
		}
	}
	return domain.UserProfileView{}, domain.ErrNotFound("优惠券不存在")
}

func (s *CustomerService) Draw(u *domain.User, d *repository.StoreData) (domain.DrawResult, error) {
	if !s.demo {
		return domain.DrawResult{}, domain.ErrConflict("当前没有开放的抽奖活动")
	}
	memberTerm := "会员"
	if d != nil {
		sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
		if !sf.Modules.EnableLuckyDraw {
			return domain.DrawResult{}, domain.ErrConflict("当前没有开放的抽奖活动")
		}
		if sf.Terminology.MemberTerm != "" {
			memberTerm = sf.Terminology.MemberTerm
		}
	}
	day := domain.TodayCST()
	for _, existing := range u.Prizes {
		if existing.Day == day || existing.Date.In(domain.CSTZone).Format("2006-01-02") == day {
			return domain.DrawResult{Prize: existing, AlreadyDrawn: true, PrizeObj: existing}, nil
		}
	}
	sum := sha256.Sum256([]byte(u.ID + ":" + day))
	slot := int(sum[0]) % 6
	now := time.Now()
	var won domain.Prize
	switch slot {
	case 0:
		won = domain.Prize{Title: "每日幸运奖 · 10 积分", Day: day, Date: now, Slot: 0}
		u.Points += 10
	case 1:
		won = domain.Prize{Title: "新人礼券 · 满59减5", Day: day, Date: now, Slot: 1}
		u.Coupons = append(u.Coupons, domain.Coupon{ID: "draw-" + day + "-500", Title: "抽奖礼券 · 满59减5", Amount: 500, Minimum: 5900})
	case 2:
		won = domain.Prize{Title: memberTerm + "福利 · 20 积分", Day: day, Date: now, Slot: 2}
		u.Points += 20
	case 3:
		won = domain.Prize{Title: "门店满减 · 满99减10", Day: day, Date: now, Slot: 3}
		u.Coupons = append(u.Coupons, domain.Coupon{ID: "draw-" + day + "-1000", Title: "抽奖礼券 · 满99减10", Amount: 1000, Minimum: 9900})
	case 4:
		won = domain.Prize{Title: "超级好运 · 30 积分", Day: day, Date: now, Slot: 4}
		u.Points += 30
	default:
		won = domain.Prize{Title: "会员专享 · 满59减5", Day: day, Date: now, Slot: 5}
		u.Coupons = append(u.Coupons, domain.Coupon{ID: "draw-" + day + "-vip", Title: "会员专享 · 满59减5", Amount: 500, Minimum: 5900})
	}
	u.Prizes = append(u.Prizes, won)
	return domain.DrawResult{Prize: won, AlreadyDrawn: false, PrizeObj: won}, nil
}

func (s *CustomerService) EditAddress(u *domain.User, key string, req domain.Address) ([]domain.Address, error) {
	domain.Trim(&req.Name, &req.Phone, &req.Region, &req.Detail)
	if !domain.Bounded(req.Name, 1, 30) || !domain.MobileRegex.MatchString(req.Phone) ||
		!domain.Bounded(req.Region, 2, 100) || !domain.Bounded(req.Detail, 2, 150) {
		return nil, domain.ErrInvalid("请填写收货人、11 位手机号、地区和详细地址")
	}
	if req.Latitude < -90 || req.Latitude > 90 || req.Longitude < -180 || req.Longitude > 180 {
		return nil, domain.ErrInvalid("收货地址经纬度坐标无效")
	}
	if key == "new" {
		if len(u.Addresses) >= 30 {
			return nil, domain.ErrConflict("收货地址已达上限")
		}
		req.ID = domain.RandomID()
		req.Default = req.Default || len(u.Addresses) == 0
		u.Addresses = append(u.Addresses, req)
	} else {
		index := slices.IndexFunc(u.Addresses, func(a domain.Address) bool { return a.ID == key })
		if index < 0 {
			return nil, domain.ErrNotFound("地址不存在")
		}
		req.ID = key
		u.Addresses[index] = req
	}
	if req.Default {
		for i := range u.Addresses {
			u.Addresses[i].Default = u.Addresses[i].ID == req.ID
		}
	}
	return u.Addresses, nil
}

func (s *CustomerService) DeleteAddress(u *domain.User, key string) []domain.Address {
	u.Addresses = slices.DeleteFunc(u.Addresses, func(a domain.Address) bool { return a.ID == key })
	if len(u.Addresses) > 0 && !slices.ContainsFunc(u.Addresses, func(a domain.Address) bool { return a.Default }) {
		u.Addresses[0].Default = true
	}
	return u.Addresses
}

func (s *CustomerService) EditCart(u *domain.User, d *repository.StoreData, skuID string, qtyPtr, deltaPtr *int) ([]domain.CartLine, error) {
	if (qtyPtr == nil) == (deltaPtr == nil) {
		return nil, domain.ErrInvalid("请填写商品数量")
	}
	index := slices.IndexFunc(u.Cart, func(e domain.CartEntry) bool { return e.SKU == skuID })
	existingQty := 0
	if index >= 0 {
		existingQty = u.Cart[index].Qty
	}
	qty := 0
	if deltaPtr != nil {
		if *deltaPtr < -99 || *deltaPtr > 99 {
			return nil, domain.ErrInvalid("商品数量超出范围")
		}
		qty = existingQty + *deltaPtr
	} else {
		qty = *qtyPtr
	}
	if qty <= 0 {
		if index >= 0 {
			u.Cart = slices.Delete(u.Cart, index, index+1)
		}
		return CartLines(u, d), nil
	}
	p, _, ok := d.FindSKU(skuID)
	if !ok || !p.OnSale {
		return nil, domain.ErrNotFound("规格不存在或商品已下架")
	}
	decreasing := index >= 0 && qty < existingQty
	if qty > 99 || (!decreasing && qty > d.Stock[skuID]) {
		return nil, domain.ErrConflict("商品数量超出库存")
	}
	if index >= 0 {
		u.Cart[index].Qty = qty
	} else {
		u.Cart = append(u.Cart, domain.CartEntry{SKU: skuID, Qty: qty})
	}
	return CartLines(u, d), nil
}

func validateInquiry(d *repository.StoreData, req domain.Inquiry) (domain.Inquiry, error) {
	domain.Trim(&req.Type, &req.Product, &req.Name, &req.Phone, &req.Message)
	if (req.Type != "customer" && req.Type != "business") || !domain.Bounded(req.Name, 1, 30) ||
		!domain.MobileRegex.MatchString(req.Phone) || !domain.Bounded(req.Message, 3, 600) {
		return req, domain.ErrInvalid("请填写称呼、有效手机号及 3–600 字留言")
	}
	if req.Product != "" {
		if _, ok := d.FindProduct(req.Product); !ok {
			return req, domain.ErrNotFound("咨询商品不存在")
		}
	}
	req.UserID = ""
	return req, nil
}

func recordInquiry(d *repository.StoreData, req domain.Inquiry) map[string]string {
	req.ID, req.Created = domain.RandomID(), time.Now()
	d.Inquiries = append(d.Inquiries, req)
	return map[string]string{"id": req.ID}
}

func (s *CustomerService) SaveInquiry(u *domain.User, d *repository.StoreData, req domain.Inquiry) (map[string]string, error) {
	clean, err := validateInquiry(d, req)
	if err != nil {
		return nil, err
	}
	clean.UserID = u.ID
	return recordInquiry(d, clean), nil
}

func (s *CustomerService) PublicInquiry(req domain.Inquiry) (map[string]string, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		clean, err := validateInquiry(d, req)
		if err != nil {
			return nil, err
		}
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
			if item.Phone == clean.Phone {
				if age <= 2*time.Minute && item.Name == clean.Name && item.Type == clean.Type &&
					item.Product == clean.Product && item.Message == clean.Message {
					return map[string]string{"id": item.ID}, nil
				}
				samePhone++
			}
		}
		if recent >= 30 || samePhone >= 5 {
			return nil, domain.ErrRateLimit("留言提交过于频繁，请稍后再试")
		}
		return recordInquiry(d, clean), nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]string), nil
}
