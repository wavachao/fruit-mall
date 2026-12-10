package service

import (
	"slices"
	"strings"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

type AdminService struct {
	store repository.Store
}

func NewAdminService(store repository.Store) *AdminService {
	return &AdminService{store: store}
}

func (s *AdminService) Stats() (domain.AdminStats, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		var st domain.AdminStats
		for _, o := range d.Orders {
			st.OrderCount++
			if domain.IsPaidRevenueStatus(o.Status) {
				st.Revenue += o.Total
			}
			if o.Status == domain.OrderPaid {
				st.PendingShip++
			}
			if o.Status == domain.OrderRefunding {
				st.RefundCount++
			}
		}
		sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
		lowStockThreshold := sf.AnalyticsDefaults.LowStockThreshold
		st.ProductCount = len(d.Products)
		for _, p := range d.Products {
			if !p.OnSale {
				continue
			}
			st.OnSaleCount++
			for _, sk := range p.SKUs {
				if d.Stock[sk.ID] <= lowStockThreshold {
					st.LowStockCount++
				}
			}
		}
		st.InquiryCount = len(d.Inquiries)
		for _, inq := range d.Inquiries {
			if !inq.Resolved {
				st.UnreadInquiries++
			}
		}
		for _, rev := range d.Reviews {
			if rev.Status != domain.ReviewStatusHidden && rev.Reply == nil {
				st.PendingReviews++
			}
		}
		st.UserCount = len(d.Users)
		return st, nil
	})
	if err != nil {
		return domain.AdminStats{}, err
	}
	return res.(domain.AdminStats), nil
}

func (s *AdminService) ListProducts() ([]domain.Product, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		sales := d.ProductSales()
		out := make([]domain.Product, 0, len(d.Products))
		for _, p := range d.Products {
			p = repository.WithStock(p, d.Stock)
			for _, sk := range p.SKUs {
				p.Sold += sales[sk.ID]
			}
			out = append(out, p)
		}
		slices.SortStableFunc(out, func(a, b domain.Product) int { return a.SortOrder - b.SortOrder })
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Product), nil
}

func validateProductPayload(d *repository.StoreData, req domain.ProductPayload, existingID string) (domain.Product, error) {
	domain.Trim(&req.Category, &req.Name, &req.Origin, &req.Tag, &req.Image, &req.Description)
	if !domain.Bounded(req.Name, 1, 50) {
		return domain.Product{}, domain.ErrInvalid("商品名称应为 1–50 个字")
	}
	if !domain.Bounded(req.Origin, 0, 30) || !domain.Bounded(req.Tag, 0, 20) || !domain.Bounded(req.Description, 0, 1000) {
		return domain.Product{}, domain.ErrInvalid("产地、标签或详情描述超出长度限制")
	}
	if req.Category == "" && len(d.Categories) > 0 {
		req.Category = repository.SortedCategories(d.Categories)[0].ID
	}
	if !slices.ContainsFunc(d.Categories, func(c domain.Category) bool { return c.ID == req.Category }) {
		return domain.Product{}, domain.ErrInvalid("所选商品分类不存在")
	}
	if req.Image != "" && !domain.ValidImageURL(req.Image) {
		return domain.Product{}, domain.ErrInvalid("商品主图地址无效")
	}
	images := make([]string, 0, len(req.Images))
	seenImg := map[string]bool{}
	for _, rawImg := range req.Images {
		img := strings.TrimSpace(rawImg)
		if img == "" {
			continue
		}
		if !domain.ValidImageURL(img) {
			return domain.Product{}, domain.ErrInvalid("商品图片地址无效")
		}
		if !seenImg[img] {
			seenImg[img] = true
			images = append(images, img)
		}
	}
	if req.Image == "" {
		if len(images) > 0 {
			req.Image = images[0]
		} else {
			presetID := domain.NormalizePresetID(d.Store.Storefront.PresetID)
			if presetID == domain.PresetFreshFruit {
				req.Image = "gift"
			} else {
				for _, c := range d.Categories {
					if c.ID == req.Category && c.Image != "" {
						req.Image = c.Image
						break
					}
				}
				if req.Image == "" {
					req.Image = "daily"
				}
			}
		}
	} else if len(images) > 0 && !seenImg[req.Image] {
		images = append([]string{req.Image}, images...)
	}
	if len(images) > 9 {
		return domain.Product{}, domain.ErrInvalid("商品图片最多 9 张")
	}
	if len(images) == 0 {
		images = nil
	}
	specs := make([]domain.ProductSpec, 0, len(req.Specs))
	for _, sp := range req.Specs {
		label := strings.TrimSpace(sp.Label)
		val := strings.TrimSpace(sp.Value)
		if label == "" && val == "" {
			continue
		}
		if !domain.Bounded(label, 1, 20) || !domain.Bounded(val, 1, 60) {
			return domain.Product{}, domain.ErrInvalid("商品参数名需为 1–20 字，参数值需为 1–60 字")
		}
		specs = append(specs, domain.ProductSpec{Label: label, Value: val})
	}
	if len(specs) > 12 {
		return domain.Product{}, domain.ErrInvalid("商品参数最多配置 12 项")
	}
	if len(specs) == 0 {
		specs = nil
	}
	if len(req.SKUs) == 0 || len(req.SKUs) > 20 {
		return domain.Product{}, domain.ErrInvalid("请至少配置 1 个商品规格（最多 20 个）")
	}
	pid := existingID
	if pid == "" {
		pid = "p-" + domain.RandomID()[:10]
	}
	otherSKUs := map[string]bool{}
	for _, existing := range d.Products {
		if existing.ID == existingID {
			continue
		}
		for _, es := range existing.SKUs {
			otherSKUs[es.ID] = true
		}
	}
	skus := make([]domain.SKU, 0, len(req.SKUs))
	seenSKU := map[string]bool{}
	for i, sk := range req.SKUs {
		sk.Label = strings.TrimSpace(sk.Label)
		sk.ID = strings.TrimSpace(sk.ID)
		if !domain.Bounded(sk.Label, 1, 40) {
			return domain.Product{}, domain.ErrInvalid("规格名称应为 1–40 个字")
		}
		if sk.Price < 1 || sk.Price > 99999900 {
			return domain.Product{}, domain.ErrInvalid("规格售价必须大于 ¥0.01")
		}
		if sk.OriginalPrice < 0 || sk.OriginalPrice > 99999900 {
			return domain.Product{}, domain.ErrInvalid("规格原价无效")
		}
		if sk.CostPrice < 0 || sk.CostPrice > 99999900 {
			return domain.Product{}, domain.ErrInvalid("规格进货成本无效")
		}
		if sk.SafetyDays < 0 || sk.SafetyDays > 180 {
			return domain.Product{}, domain.ErrInvalid("安全库存天数应为 0–180 天")
		}
		if sk.Stock < 0 || sk.Stock > 99999 {
			return domain.Product{}, domain.ErrInvalid("库存应为 0–99999")
		}
		if sk.ID != "" {
			if !domain.Bounded(sk.ID, 1, 64) {
				return domain.Product{}, domain.ErrInvalid("规格编号长度无效")
			}
			if otherSKUs[sk.ID] {
				return domain.Product{}, domain.ErrConflict("规格编号与其他商品冲突")
			}
		}
		if sk.ID == "" {
			sk.ID = pid + "-sku-" + domain.RandomID()[:6]
		}
		if seenSKU[sk.ID] || otherSKUs[sk.ID] {
			sk.ID = pid + "-sku-" + domain.RandomID()[:6] + string(rune('a'+i%26))
		}
		seenSKU[sk.ID] = true
		skus = append(skus, sk)
	}
	onSale := true
	if req.OnSale != nil {
		onSale = *req.OnSale
	}
	selfOp := true
	if req.SelfOperated != nil {
		selfOp = *req.SelfOperated
	}
	featured := false
	if req.Featured != nil {
		featured = *req.Featured
	}
	sortOrder := len(d.Products) + 1
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	p := domain.Product{
		ID:           pid,
		Category:     req.Category,
		Name:         req.Name,
		Origin:       req.Origin,
		Tag:          req.Tag,
		Image:        req.Image,
		Images:       images,
		Specs:        specs,
		Description:  req.Description,
		SKUs:         skus,
		OnSale:       onSale,
		SelfOperated: selfOp,
		Featured:     featured,
		SortOrder:    sortOrder,
	}
	return repository.NormalizeProduct(p), nil
}

func (s *AdminService) CreateProduct(req domain.ProductPayload) (domain.Product, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		p, err := validateProductPayload(d, req, "")
		if err != nil {
			return nil, err
		}
		d.Products = append(d.Products, p)
		for _, sk := range p.SKUs {
			d.Stock[sk.ID] = sk.Stock
		}
		return repository.WithStock(p, d.Stock), nil
	})
	if err != nil {
		return domain.Product{}, err
	}
	return res.(domain.Product), nil
}

func (s *AdminService) UpdateProduct(pid string, req domain.ProductPayload) (domain.Product, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Products, func(p domain.Product) bool { return p.ID == pid })
		if idx < 0 {
			return nil, domain.ErrNotFound("商品不存在")
		}
		prev := d.Products[idx]
		if req.SortOrder == nil {
			so := prev.SortOrder
			req.SortOrder = &so
		}
		if req.OnSale == nil {
			v := prev.OnSale
			req.OnSale = &v
		}
		if req.SelfOperated == nil {
			v := prev.SelfOperated
			req.SelfOperated = &v
		}
		if req.Featured == nil {
			v := prev.Featured
			req.Featured = &v
		}
		prevSKUs := make(map[string]domain.SKU, len(prev.SKUs))
		for _, psk := range prev.SKUs {
			prevSKUs[psk.ID] = psk
		}
		req.SKUs = slices.Clone(req.SKUs)
		for i, sk := range req.SKUs {
			if prevSKU, ok := prevSKUs[strings.TrimSpace(sk.ID)]; ok {
				if !sk.CostPriceSet && sk.CostPrice == 0 {
					req.SKUs[i].CostPrice = prevSKU.CostPrice
				}
				if !sk.SafetyDaysSet && sk.SafetyDays == 0 {
					req.SKUs[i].SafetyDays = prevSKU.SafetyDays
				}
			}
		}
		p, err := validateProductPayload(d, req, pid)
		if err != nil {
			return nil, err
		}
		p.Views = prev.Views
		d.Products[idx] = p
		for _, sk := range p.SKUs {
			d.Stock[sk.ID] = sk.Stock
		}
		return repository.WithStock(p, d.Stock), nil
	})
	if err != nil {
		return domain.Product{}, err
	}
	return res.(domain.Product), nil
}

func (s *AdminService) DeleteProduct(pid string) (map[string]bool, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Products, func(p domain.Product) bool { return p.ID == pid })
		if idx < 0 {
			return nil, domain.ErrNotFound("商品不存在")
		}
		prev := d.Products[idx]
		d.Products = slices.Delete(d.Products, idx, idx+1)
		for _, sk := range prev.SKUs {
			delete(d.Stock, sk.ID)
		}
		d.Campaigns = slices.DeleteFunc(d.Campaigns, func(c domain.Campaign) bool {
			return c.ProductID == pid || slices.ContainsFunc(prev.SKUs, func(sk domain.SKU) bool { return sk.ID == c.SKUID })
		})
		return map[string]bool{"deleted": true}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]bool), nil
}

func (s *AdminService) ListCategories() ([]domain.Category, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		return repository.SortedCategories(d.Categories), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Category), nil
}

func (s *AdminService) SaveCategory(req domain.Category) ([]domain.Category, error) {
	domain.Trim(&req.ID, &req.Name, &req.Image)
	if !domain.Bounded(req.Name, 1, 20) {
		return nil, domain.ErrInvalid("分类名称应为 1–20 个字")
	}
	if req.ID != "" && (!domain.Bounded(req.ID, 1, 40) || !domain.SafePresetImageRegex.MatchString(req.ID)) {
		return nil, domain.ErrInvalid("分类编号格式无效")
	}
	if req.Image != "" && !domain.ValidImageURL(req.Image) {
		return nil, domain.ErrInvalid("分类图片地址无效")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		if req.ID == "" {
			req.ID = "cat-" + domain.RandomID()[:8]
		}
		if req.SortOrder == 0 {
			req.SortOrder = len(d.Categories) + 1
		}
		idx := slices.IndexFunc(d.Categories, func(c domain.Category) bool { return c.ID == req.ID })
		if idx >= 0 {
			d.Categories[idx] = req
		} else {
			d.Categories = append(d.Categories, req)
		}
		return repository.SortedCategories(d.Categories), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Category), nil
}

func (s *AdminService) DeleteCategory(cid string) ([]domain.Category, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		if slices.ContainsFunc(d.Products, func(p domain.Product) bool { return p.Category == cid }) {
			return nil, domain.ErrConflict("该分类下仍有商品，请先转移或删除商品")
		}
		d.Categories = slices.DeleteFunc(d.Categories, func(c domain.Category) bool { return c.ID == cid })
		return repository.SortedCategories(d.Categories), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Category), nil
}

func (s *AdminService) GetStore() (domain.StoreProfile, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		st := d.Store
		presetID := domain.NormalizePresetID(st.Storefront.PresetID)
		if st.Name == "" {
			st = repository.DefaultStoreProfileForPreset(presetID, "")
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

func (s *AdminService) UpdateStore(req domain.StoreProfile) (domain.StoreProfile, error) {
	domain.Trim(&req.Name, &req.BossName, &req.BossTitle, &req.Contact, &req.Phone, &req.WeChat, &req.Address, &req.Latitude, &req.Longitude, &req.Notice, &req.Hours, &req.Description)
	if !domain.Bounded(req.Name, 1, 40) {
		return domain.StoreProfile{}, domain.ErrInvalid("店铺名称应为 1–40 个字")
	}
	if !domain.Bounded(req.BossName, 0, 30) || !domain.Bounded(req.BossTitle, 0, 30) || !domain.Bounded(req.Contact, 0, 30) ||
		!domain.Bounded(req.Phone, 0, 30) || !domain.Bounded(req.WeChat, 0, 50) || !domain.Bounded(req.Address, 0, 200) ||
		!domain.Bounded(req.Latitude, 0, 32) || !domain.Bounded(req.Longitude, 0, 32) ||
		!domain.Bounded(req.Notice, 0, 300) || !domain.Bounded(req.Hours, 0, 60) || !domain.Bounded(req.Description, 0, 1000) {
		return domain.StoreProfile{}, domain.ErrInvalid("门店信息字段超出长度限制")
	}
	if logo := strings.TrimSpace(req.Storefront.Theme.LogoURL); logo != "" && !domain.ValidImageURL(logo) {
		return domain.StoreProfile{}, domain.ErrInvalid("品牌 Logo 图片地址无效")
	}
	if hero := strings.TrimSpace(req.Storefront.Theme.HeroImage); hero != "" && !domain.ValidImageURL(hero) {
		return domain.StoreProfile{}, domain.ErrInvalid("首页主视觉图片地址无效")
	}
	if siteHero := strings.TrimSpace(req.Storefront.Theme.SiteHeroImage); siteHero != "" && !domain.ValidImageURL(siteHero) {
		return domain.StoreProfile{}, domain.ErrInvalid("官网头图地址无效")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		req.Views = d.Store.Views
		req.Likes = d.Store.Likes
		req.Customized = true
		if (req.Latitude == "" || req.Latitude == "0") && (req.Longitude == "" || req.Longitude == "0") &&
			(d.Store.Latitude != "" || d.Store.Longitude != "") {
			req.Latitude = d.Store.Latitude
			req.Longitude = d.Store.Longitude
		}
		if req.Contact == "" {
			req.Contact = req.BossName
		}
		if !req.DeliveryConfig.Configured &&
			!req.DeliveryConfig.LocalEnabled && !req.DeliveryConfig.PickupEnabled && !req.DeliveryConfig.ExpressEnabled &&
			req.DeliveryConfig.LocalMinOrder == 0 && req.DeliveryConfig.LocalBaseFee == 0 && req.DeliveryConfig.ExpressBaseFee == 0 &&
			len(req.DeliveryConfig.TimeSlots) == 0 && strings.TrimSpace(req.DeliveryConfig.PickupNote) == "" {
			req.DeliveryConfig = domain.NormalizeDeliveryConfig(d.Store.DeliveryConfig)
		} else {
			req.DeliveryConfig.Configured = true
			req.DeliveryConfig = domain.NormalizeDeliveryConfig(req.DeliveryConfig)
			if !req.DeliveryConfig.LocalEnabled && !req.DeliveryConfig.PickupEnabled && !req.DeliveryConfig.ExpressEnabled {
				return nil, domain.ErrInvalid("请至少开启一种履约方式（同城配送、到店自提或快递发货）")
			}
		}

		existingSF := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
		if domain.IsZeroStorefrontConfig(req.Storefront) {
			req.Storefront = existingSF
		} else {
			targetPreset := existingSF.PresetID
			if domain.IsValidPresetID(req.Storefront.PresetID) {
				targetPreset = domain.NormalizePresetID(req.Storefront.PresetID)
			}
			merged := req.Storefront
			merged.PresetID = targetPreset
			if targetPreset == existingSF.PresetID {
				if domain.IsZeroThemeConfig(merged.Theme) {
					merged.Theme = existingSF.Theme
				}
				if domain.IsZeroTerminologyConfig(merged.Terminology) {
					merged.Terminology = existingSF.Terminology
				}
				if domain.IsZeroStorefrontModules(merged.Modules) {
					merged.Modules = existingSF.Modules
				}
				if domain.IsZeroBenefit(merged.Privilege) {
					merged.Privilege = existingSF.Privilege
				}
				if domain.IsZeroAnalyticsDefaults(merged.AnalyticsDefaults) {
					merged.AnalyticsDefaults = existingSF.AnalyticsDefaults
				}
			}
			req.Storefront = domain.NormalizeStorefrontConfig(targetPreset, merged)
		}
		req.Notice = domain.NormalizeStoreNotice(req.Storefront.PresetID, req.Notice)
		d.Store = req
		return d.Store, nil
	})
	if err != nil {
		return domain.StoreProfile{}, err
	}
	return res.(domain.StoreProfile), nil
}

func (s *AdminService) ListPresets() []domain.IndustryPresetSummary {
	return repository.ListIndustryPresetSummaries()
}

func boolPtrOrDefault(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func (s *AdminService) ApplyPreset(req domain.ApplyPresetRequest) (domain.ApplyPresetResult, error) {
	if !domain.IsValidPresetID(req.PresetID) {
		return domain.ApplyPresetResult{}, domain.ErrInvalid("不支持的行业模板")
	}
	presetID := domain.NormalizePresetID(req.PresetID)
	spec := domain.GetPresetSpec(presetID)
	defProfile := repository.DefaultStoreProfileForPreset(presetID, spec.DefaultStoreName)

	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
		sf.PresetID = presetID
		if boolPtrOrDefault(req.ApplyTheme, true) {
			sf.Theme = spec.Storefront.Theme
		}
		if boolPtrOrDefault(req.ApplyTerminology, true) {
			sf.Terminology = spec.Storefront.Terminology
		}
		if boolPtrOrDefault(req.ApplyModules, true) {
			sf.Modules = spec.Storefront.Modules
		}
		if boolPtrOrDefault(req.ApplyPrivilege, true) {
			sf.Privilege = spec.Storefront.Privilege
		}
		if boolPtrOrDefault(req.ApplyAnalytics, true) {
			sf.AnalyticsDefaults = spec.Storefront.AnalyticsDefaults
		}
		d.Store.Storefront = domain.NormalizeStorefrontConfig(presetID, sf)

		if boolPtrOrDefault(req.ApplyDelivery, true) {
			d.Store.DeliveryConfig = domain.NormalizeDeliveryConfig(spec.DeliveryConfig)
		} else {
			d.Store.DeliveryConfig = domain.NormalizeDeliveryConfig(d.Store.DeliveryConfig)
		}

		if boolPtrOrDefault(req.ApplyStoreCopy, true) {
			d.Store.Name = spec.DefaultStoreName
			d.Store.Hours = defProfile.Hours
			d.Store.Notice = defProfile.Notice
			d.Store.Description = defProfile.Description
		} else if strings.TrimSpace(d.Store.Name) == "" {
			d.Store.Name = spec.DefaultStoreName
		}
		d.Store.Customized = true

		if req.ReplaceCatalog {
			for _, oldP := range d.Products {
				for _, oldSKU := range oldP.SKUs {
					delete(d.Stock, oldSKU.ID)
				}
			}
			tpl := repository.CatalogTemplateForPreset(presetID)
			d.Categories = tpl.Categories
			d.Products = make([]domain.Product, len(tpl.Products))
			for i, p := range tpl.Products {
				norm := repository.NormalizeProduct(p)
				d.Products[i] = norm
				for _, sk := range norm.SKUs {
					stock := sk.Stock
					if stock <= 0 && sk.Initial > 0 {
						stock = sk.Initial
					}
					d.Stock[sk.ID] = stock
				}
			}
			d.Campaigns = tpl.Campaigns
			d.Rewards = tpl.Rewards
		}

		return domain.ApplyPresetResult{
			Store:           d.Store,
			PresetID:        presetID,
			CatalogReplaced: req.ReplaceCatalog,
			CategoryCount:   len(d.Categories),
			ProductCount:    len(d.Products),
			CampaignCount:   len(d.Campaigns),
			RewardCount:     len(d.Rewards),
		}, nil
	})
	if err != nil {
		return domain.ApplyPresetResult{}, err
	}
	return res.(domain.ApplyPresetResult), nil
}

func (s *AdminService) ListCampaigns() ([]domain.Campaign, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		if len(d.Campaigns) == 0 {
			return []domain.Campaign{}, nil
		}
		return slices.Clone(d.Campaigns), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Campaign), nil
}

func (s *AdminService) SaveCampaign(req domain.Campaign) ([]domain.Campaign, error) {
	domain.Trim(&req.ID, &req.Kind, &req.ProductID, &req.SKUID, &req.Title, &req.Badge, &req.EndsAt)
	if req.Kind != "flash" && req.Kind != "group" {
		return nil, domain.ErrInvalid("活动类型必须为 flash 或 group")
	}
	if !domain.Bounded(req.ID, 0, 64) || !domain.Bounded(req.Title, 2, 60) || !domain.Bounded(req.Badge, 0, 30) || !domain.Bounded(req.EndsAt, 0, 40) || req.Price < 1 {
		return nil, domain.ErrInvalid("请填写有效的活动标题、标签和活动价")
	}
	if req.Kind == "group" {
		if req.TargetSize == 0 {
			req.TargetSize = 2
		}
		if req.TargetSize < 2 || req.TargetSize > 20 {
			return nil, domain.ErrInvalid("拼团人数需为 2–20 人")
		}
	} else {
		req.TargetSize = 0
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		p, sk, ok := d.FindSKU(req.SKUID)
		if !ok {
			return nil, domain.ErrNotFound("所选商品规格不存在")
		}
		if req.Price > sk.Price {
			return nil, domain.ErrInvalid("活动价不能高于商品规格原价")
		}
		req.ProductID = p.ID
		if req.OriginalPrice <= req.Price {
			req.OriginalPrice = sk.Price
		}
		if req.ID == "" {
			req.ID = req.Kind + "-" + domain.RandomID()[:8]
		}
		idx := slices.IndexFunc(d.Campaigns, func(c domain.Campaign) bool { return c.ID == req.ID })
		if idx >= 0 {
			d.Campaigns[idx] = req
		} else {
			d.Campaigns = append(d.Campaigns, req)
		}
		return slices.Clone(d.Campaigns), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Campaign), nil
}

func (s *AdminService) DeleteCampaign(cid string) ([]domain.Campaign, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		d.Campaigns = slices.DeleteFunc(d.Campaigns, func(c domain.Campaign) bool { return c.ID == cid })
		if len(d.Campaigns) == 0 {
			return []domain.Campaign{}, nil
		}
		return slices.Clone(d.Campaigns), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Campaign), nil
}

func (s *AdminService) ListCoupons() ([]domain.Reward, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		if len(d.Rewards) == 0 {
			return []domain.Reward{}, nil
		}
		return slices.Clone(d.Rewards), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Reward), nil
}

func (s *AdminService) SaveCoupon(req domain.Reward) ([]domain.Reward, error) {
	domain.Trim(&req.ID, &req.Title)
	req.Used = false
	if !domain.Bounded(req.ID, 0, 64) || !domain.Bounded(req.Title, 2, 30) ||
		req.Amount < 1 || req.Amount > 100000 ||
		req.Minimum < req.Amount || req.Minimum > 1000000 ||
		req.Points < 0 || req.Points > 1000000 {
		return nil, domain.ErrInvalid("请填写有效的优惠券名称、面额与门槛")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		if req.ID == "" {
			req.ID = "cpn-" + domain.RandomID()[:8]
		}
		idx := slices.IndexFunc(d.Rewards, func(c domain.Reward) bool { return c.ID == req.ID })
		if idx >= 0 {
			d.Rewards[idx] = req
		} else {
			d.Rewards = append(d.Rewards, req)
		}
		return slices.Clone(d.Rewards), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Reward), nil
}

func (s *AdminService) DeleteCoupon(cid string) ([]domain.Reward, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		d.Rewards = slices.DeleteFunc(d.Rewards, func(c domain.Reward) bool { return c.ID == cid })
		if len(d.Rewards) == 0 {
			return []domain.Reward{}, nil
		}
		return slices.Clone(d.Rewards), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Reward), nil
}

func (s *AdminService) ListInquiries() ([]domain.Inquiry, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		if len(d.Inquiries) == 0 {
			return []domain.Inquiry{}, nil
		}
		return slices.Clone(d.Inquiries), nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Inquiry), nil
}

func (s *AdminService) ResolveInquiry(iid string) (domain.Inquiry, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Inquiries, func(i domain.Inquiry) bool { return i.ID == iid })
		if idx < 0 {
			return nil, domain.ErrNotFound("留言不存在")
		}
		d.Inquiries[idx].Resolved = true
		return d.Inquiries[idx], nil
	})
	if err != nil {
		return domain.Inquiry{}, err
	}
	return res.(domain.Inquiry), nil
}
