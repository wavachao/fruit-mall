package service

import (
	"math"
	"slices"
	"strings"
	"time"

	"fruitmall/internal/config"
	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
)

type ProductQuery struct {
	Category string
	Query    string
	Sort     string
	SelfOnly bool
	Featured bool
	InStock  bool
}

type CatalogService struct {
	store       repository.Store
	limiter     *security.Limiter
	demo        bool
	catalogOnly bool
}

func NewCatalogService(store repository.Store, limiter *security.Limiter, demo, catalogOnly bool) *CatalogService {
	return &CatalogService{store: store, limiter: limiter, demo: demo, catalogOnly: catalogOnly}
}

func sanitizePublicProduct(p domain.Product) domain.Product {
	if len(p.SKUs) > 0 {
		skus := slices.Clone(p.SKUs)
		for i := range skus {
			skus[i].CostPrice = 0
			skus[i].SafetyDays = 0
		}
		p.SKUs = skus
	}
	return p
}

func (s *CatalogService) ListCategories() ([]domain.Category, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		cats := repository.SortedCategories(d.Categories)
		if s.catalogOnly {
			return slices.DeleteFunc(cats, func(c domain.Category) bool { return c.Image == "" }), nil
		}
		return cats, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Category), nil
}

func (s *CatalogService) ListProducts(q ProductQuery) ([]domain.Product, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		result := make([]domain.Product, 0)
		sales := d.ProductSales()
		reviewStats := d.ProductReviewStats()
		for _, p := range d.Products {
			if !p.OnSale {
				continue
			}
			if q.SelfOnly && !p.SelfOperated {
				continue
			}
			if q.Featured && !p.Featured {
				continue
			}
			if (q.Category == "" || p.Category == q.Category) && repository.MatchesProduct(p, q.Query) {
				p = repository.WithStock(p, d.Stock)
				if q.InStock && !slices.ContainsFunc(p.SKUs, func(sk domain.SKU) bool { return sk.Stock > 0 }) {
					continue
				}
				for _, sk := range p.SKUs {
					p.Sold += sales[sk.ID]
				}
				if rs, ok := reviewStats[p.ID]; ok && rs.Count > 0 {
					p.ReviewCount = rs.Count
					p.RatingAvg = math.Round((float64(rs.Sum)/float64(rs.Count))*10) / 10
				}
				result = append(result, sanitizePublicProduct(p))
			}
		}
		switch q.Sort {
		case "sales":
			slices.SortStableFunc(result, func(a, b domain.Product) int { return b.Sold - a.Sold })
		case "price":
			slices.SortStableFunc(result, func(a, b domain.Product) int { return a.Price - b.Price })
		case "price-desc":
			slices.SortStableFunc(result, func(a, b domain.Product) int { return b.Price - a.Price })
		default:
			slices.SortStableFunc(result, func(a, b domain.Product) int { return a.SortOrder - b.SortOrder })
		}
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Product), nil
}

func (s *CatalogService) GetProduct(id string) (domain.Product, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		p, ok := d.FindProduct(id)
		if !ok || !p.OnSale {
			return nil, domain.ErrNotFound("商品不存在")
		}
		p = repository.WithStock(p, d.Stock)
		for _, o := range d.Orders {
			if o == nil || !domain.IsPaidRevenueStatus(o.Status) {
				continue
			}
			for _, line := range o.Items {
				for _, sk := range p.SKUs {
					if line.SKU == sk.ID {
						p.Sold += line.Qty
						break
					}
				}
			}
		}
		var reviewSum, reviewCount int
		for _, r := range d.Reviews {
			if r.Status == domain.ReviewStatusHidden || r.ProductID != p.ID {
				continue
			}
			reviewSum += r.Rating
			reviewCount++
		}
		if reviewCount > 0 {
			p.ReviewCount = reviewCount
			p.RatingAvg = math.Round((float64(reviewSum)/float64(reviewCount))*10) / 10
		}
		return sanitizePublicProduct(p), nil
	})
	if err != nil {
		return domain.Product{}, err
	}
	return res.(domain.Product), nil
}

func (s *CatalogService) GetStore() (domain.StoreProfile, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		st := d.Store
		presetID := domain.NormalizePresetID(st.Storefront.PresetID)
		if !st.Customized {
			overrideName := ""
			if strings.TrimSpace(st.Name) != "" && config.Env("MALL_STORE_NAME", "") == "" {
				overrideName = st.Name
			}
			def := repository.DefaultStoreProfileForPreset(presetID, overrideName)
			if st.Likes > 0 {
				def.Likes = st.Likes
			}
			if st.Views > 0 {
				def.Views = st.Views
			}
			st = def
		}
		st.DeliveryConfig = domain.NormalizeDeliveryConfig(st.DeliveryConfig)
		st.Storefront = domain.NormalizeStorefrontConfig(presetID, st.Storefront)
		st.Notice = domain.NormalizeStoreNotice(presetID, st.Notice)
		return st, nil
	})
	if err != nil {
		return domain.StoreProfile{}, err
	}
	return res.(domain.StoreProfile), nil
}

func (s *CatalogService) GetPublicStore() (domain.StorePublicView, error) {
	st, err := s.GetStore()
	if err != nil {
		return domain.StorePublicView{}, err
	}
	paymentAvailable := s.demo
	luckyDrawAvailable := s.demo && st.Storefront.Modules.EnableLuckyDraw

	// Reflect effective public availability on the returned view copy without
	// mutating persisted StoreProfile seen by merchant admin.
	st.Storefront.Modules.EnableLuckyDraw = luckyDrawAvailable

	deliverySummary := domain.FormatDeliveryThresholdSummary(st.DeliveryConfig)
	if domain.IsDefaultEmptyShippingTip(st.Storefront.Terminology.EmptyShippingTip) {
		st.Storefront.Terminology.EmptyShippingTip = deliverySummary
	}

	view := domain.StorePublicView{
		StoreProfile:       st,
		DemoMode:           s.demo,
		PaymentAvailable:   paymentAvailable,
		LuckyDrawAvailable: luckyDrawAvailable,
		DeliverySummary:    deliverySummary,
	}
	if !paymentAvailable {
		view.PaymentNotice = "在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服"
	}
	if !luckyDrawAvailable {
		view.LuckyDrawNotice = "当前暂未开放幸运抽奖活动"
	}
	return view, nil
}

func (s *CatalogService) GetBenefit() (domain.Benefit, error) {
	st, err := s.GetStore()
	if err != nil {
		return domain.Benefit{}, err
	}
	return st.Storefront.Privilege, nil
}

func (s *CatalogService) LikeStore(limKey string) (map[string]int, error) {
	if !s.limiter.Allow(limKey, 20, 15*time.Minute) {
		return nil, domain.ErrRateLimit("点赞过于频繁，请稍后再试")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		if d.Store.Name == "" {
			d.Store = repository.DefaultStoreProfileForPreset(d.Store.Storefront.PresetID, "")
		}
		d.Store.Likes++
		return map[string]int{"likes": d.Store.Likes}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]int), nil
}

func (s *CatalogService) ListRewards() ([]domain.Reward, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		return slices.Clone(d.Rewards), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Reward), nil
}

func (s *CatalogService) ListCampaigns(kind string) ([]domain.CampaignView, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		now := time.Now()
		out := make([]domain.CampaignView, 0)
		for _, c := range d.Campaigns {
			if !c.Active || domain.CampaignExpired(c.EndsAt, now) {
				continue
			}
			if kind != "" && c.Kind != kind {
				continue
			}
			p, sk, ok := d.FindSKU(c.SKUID)
			if !ok || !p.OnSale {
				continue
			}
			out = append(out, domain.CampaignView{
				Campaign:    c,
				ProductName: p.Name,
				Image:       p.Image,
				Origin:      p.Origin,
				SKULabel:    sk.Label,
				Stock:       d.Stock[sk.ID],
			})
		}
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.CampaignView), nil
}

func (s *CatalogService) ListGroups() ([]domain.GroupSession, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		if len(d.Groups) == 0 {
			return []domain.GroupSession{}, nil
		}
		out := slices.Clone(d.Groups)
		slices.SortFunc(out, func(a, b domain.GroupSession) int { return b.CreatedAt.Compare(a.CreatedAt) })
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.GroupSession), nil
}

func (s *CatalogService) JoinOrCreateGroup(u *domain.User, d *repository.StoreData, campaignID, groupID string) (domain.GroupSession, error) {
	now := time.Now()
	memberName := u.Name
	if memberName == "" {
		memberName = "微信用户"
	}
	if groupID != "" {
		idx := slices.IndexFunc(d.Groups, func(g domain.GroupSession) bool { return g.ID == groupID })
		if idx < 0 {
			return domain.GroupSession{}, domain.ErrNotFound("拼团不存在")
		}
		g := &d.Groups[idx]
		if g.Status != "open" {
			return domain.GroupSession{}, domain.ErrConflict("该拼团已满员")
		}
		if c, ok := d.FindCampaign(g.CampaignID); !ok || !c.Active || domain.CampaignExpired(c.EndsAt, now) {
			return domain.GroupSession{}, domain.ErrConflict("拼团活动已结束")
		}
		legacy := len(g.MemberIDs) == 0 && len(g.Members) > 0
		var alreadyJoined bool
		if legacy {
			alreadyJoined = slices.Contains(g.Members, memberName)
		} else {
			alreadyJoined = slices.Contains(g.MemberIDs, u.ID)
		}
		if !alreadyJoined {
			g.Members = append(g.Members, memberName)
			if !legacy {
				g.MemberIDs = append(g.MemberIDs, u.ID)
			}
		}
		if len(g.Members) >= g.TargetSize {
			g.Status = "completed"
		}
		return *g, nil
	}
	c, ok := d.FindCampaign(campaignID)
	if !ok || !c.Active || c.Kind != "group" || domain.CampaignExpired(c.EndsAt, now) {
		return domain.GroupSession{}, domain.ErrNotFound("拼团活动不存在或已结束")
	}
	p, _, ok := d.FindSKU(c.SKUID)
	if !ok || !p.OnSale {
		return domain.GroupSession{}, domain.ErrConflict("活动商品已下架")
	}
	target := c.TargetSize
	if target < 2 {
		target = 2
	}
	g := domain.GroupSession{
		ID: domain.RandomID()[:12], CampaignID: c.ID, ProductID: p.ID, SKUID: c.SKUID,
		ProductName: p.Name, Image: p.Image, Price: c.Price,
		LeaderName: memberName, TargetSize: target,
		Members: []string{memberName}, MemberIDs: []string{u.ID},
		Status: "open", CreatedAt: now,
	}
	d.Groups = append(d.Groups, g)
	return g, nil
}
