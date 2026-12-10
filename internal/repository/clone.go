package repository

import (
	"slices"

	"fruitmall/internal/domain"
)

// Clone returns a complete deep copy of StoreData with zero shared mutable slices, maps, or pointers.
func (d *StoreData) Clone() StoreData {
	if d == nil {
		var out StoreData
		EnsureMaps(&out)
		return out
	}

	out := StoreData{
		Categories: slices.Clone(d.Categories),
		Campaigns:  slices.Clone(d.Campaigns),
		Rewards:    slices.Clone(d.Rewards),
		Store:      d.Store,
		Merchants:  slices.Clone(d.Merchants),
		Inquiries:  slices.Clone(d.Inquiries),
	}
	out.Store.Customized = d.Store.Customized
	out.Store.DeliveryConfig.TimeSlots = slices.Clone(d.Store.DeliveryConfig.TimeSlots)
	out.Store.Storefront = cloneStorefrontConfig(d.Store.Storefront)

	if d.Products != nil {
		out.Products = make([]domain.Product, len(d.Products))
		for i, p := range d.Products {
			p.Images = slices.Clone(p.Images)
			p.Specs = slices.Clone(p.Specs)
			p.SKUs = slices.Clone(p.SKUs)
			out.Products[i] = p
		}
	}

	if d.Groups != nil {
		out.Groups = make([]domain.GroupSession, len(d.Groups))
		for i, g := range d.Groups {
			g.Members = slices.Clone(g.Members)
			g.MemberIDs = slices.Clone(g.MemberIDs)
			out.Groups[i] = g
		}
	}

	if d.Reviews != nil {
		out.Reviews = make([]domain.Review, len(d.Reviews))
		for i, r := range d.Reviews {
			r.Tags = slices.Clone(r.Tags)
			r.Images = slices.Clone(r.Images)
			r.HelpfulUsers = slices.Clone(r.HelpfulUsers)
			if r.Append != nil {
				ap := *r.Append
				ap.Images = slices.Clone(r.Append.Images)
				r.Append = &ap
			}
			if r.Reply != nil {
				rp := *r.Reply
				r.Reply = &rp
			}
			out.Reviews[i] = r
		}
	}

	out.MerchantSessions = make(map[string]domain.MerchantSession, len(d.MerchantSessions))
	for k, v := range d.MerchantSessions {
		out.MerchantSessions[k] = v
	}

	out.Users = make(map[string]*domain.User, len(d.Users))
	for k, u := range d.Users {
		out.Users[k] = cloneUser(u)
	}

	out.Credentials = make(map[string]string, len(d.Credentials))
	for k, v := range d.Credentials {
		out.Credentials[k] = v
	}

	out.PhoneUsers = make(map[string]string, len(d.PhoneUsers))
	for k, v := range d.PhoneUsers {
		out.PhoneUsers[k] = v
	}

	out.Sessions = make(map[string]domain.Session, len(d.Sessions))
	for k, v := range d.Sessions {
		out.Sessions[k] = v
	}

	out.Stock = make(map[string]int, len(d.Stock))
	for k, v := range d.Stock {
		out.Stock[k] = v
	}

	out.Orders = make(map[string]*domain.Order, len(d.Orders))
	for k, o := range d.Orders {
		out.Orders[k] = cloneOrder(o)
	}

	out.MonthlyNetProfit = make(map[string]int, len(d.MonthlyNetProfit))
	for k, v := range d.MonthlyNetProfit {
		out.MonthlyNetProfit[k] = v
	}

	EnsureMaps(&out)
	return out
}

func cloneStorefrontConfig(sf domain.StorefrontConfig) domain.StorefrontConfig {
	sf.Theme.Promises = slices.Clone(sf.Theme.Promises)
	sf.Terminology.HotKeywords = slices.Clone(sf.Terminology.HotKeywords)
	sf.Terminology.ReviewDimensions = slices.Clone(sf.Terminology.ReviewDimensions)
	sf.Terminology.ReviewQuickTags = slices.Clone(sf.Terminology.ReviewQuickTags)
	sf.Terminology.MerchantQuickReplies = slices.Clone(sf.Terminology.MerchantQuickReplies)
	sf.Terminology.SKUUnitTemplates = slices.Clone(sf.Terminology.SKUUnitTemplates)
	return sf
}

func cloneUser(u *domain.User) *domain.User {
	if u == nil {
		return nil
	}
	cp := *u
	cp.Cart = slices.Clone(u.Cart)
	cp.Addresses = slices.Clone(u.Addresses)
	cp.Favorites = slices.Clone(u.Favorites)
	cp.History = slices.Clone(u.History)
	cp.Coupons = slices.Clone(u.Coupons)
	cp.Prizes = slices.Clone(u.Prizes)
	if u.Pass != nil {
		p := *u.Pass
		p.Records = slices.Clone(u.Pass.Records)
		cp.Pass = &p
	}
	return &cp
}

func cloneOrder(o *domain.Order) *domain.Order {
	if o == nil {
		return nil
	}
	cp := *o
	cp.Items = slices.Clone(o.Items)
	if o.Delivery != nil {
		del := *o.Delivery
		del.Events = slices.Clone(o.Delivery.Events)
		if o.Delivery.ShippedAt != nil {
			t := *o.Delivery.ShippedAt
			del.ShippedAt = &t
		}
		if o.Delivery.DeliveredAt != nil {
			t := *o.Delivery.DeliveredAt
			del.DeliveredAt = &t
		}
		if o.Delivery.UpdatedAt != nil {
			t := *o.Delivery.UpdatedAt
			del.UpdatedAt = &t
		}
		cp.Delivery = &del
	}
	return &cp
}
