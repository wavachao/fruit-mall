package main

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	safeFilename    = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(jpg|jpeg|png|webp)$`)
	safePresetImage = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

func validImageURL(raw string) bool {
	if raw == "" || len(raw) > 256 {
		return false
	}
	if strings.ContainsAny(raw, " \t\r\n<>\"'") {
		return false
	}
	if safePresetImage.MatchString(raw) {
		return true
	}
	if name, ok := strings.CutPrefix(raw, "/api/uploads/"); ok {
		return safeFilename.MatchString(name)
	}
	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		u, err := url.Parse(raw)
		return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
	}
	return false
}

func (a *api) staffLogin(w http.ResponseWriter, r *http.Request) (any, error) {
	if a.adminKey == "" {
		return nil, apiError{503, "商家后台密钥未配置（请设置 MALL_ADMIN_KEY）"}
	}
	limKey := clientKey(r, "merchant")
	if a.limiter.blocked(limKey) {
		return nil, apiError{429, "登录失败次数过多，请 15 分钟后再试"}
	}
	var req struct {
		Key string `json:"key"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	key := strings.TrimSpace(req.Key)
	if subtle.ConstantTimeCompare([]byte(key), []byte(a.adminKey)) != 1 {
		a.limiter.recordFailure(limKey)
		return nil, apiError{403, "商家密钥不正确"}
	}
	a.limiter.reset(limKey)
	return map[string]any{"ok": true, "demo": a.demo}, nil
}

func (a *api) staffStats(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		var revenue, orderCount, pendingShip, refundCount, onSaleCount, lowStockCount, unreadInquiries int
		for _, o := range d.Orders {
			orderCount++
			if o.Status == paid || o.Status == shipped || o.Status == completed {
				revenue += o.Total
			}
			if o.Status == paid {
				pendingShip++
			}
			if o.Status == refunding {
				refundCount++
			}
		}
		for _, p := range d.Products {
			if !p.OnSale {
				continue
			}
			onSaleCount++
			for _, s := range p.SKUs {
				if d.Stock[s.ID] <= 10 {
					lowStockCount++
				}
			}
		}
		for _, inq := range d.Inquiries {
			if !inq.Resolved {
				unreadInquiries++
			}
		}
		return map[string]any{
			"revenue":         revenue,
			"orderCount":      orderCount,
			"pendingShip":     pendingShip,
			"refundCount":     refundCount,
			"productCount":    len(d.Products),
			"onSaleCount":     onSaleCount,
			"lowStockCount":   lowStockCount,
			"inquiryCount":    len(d.Inquiries),
			"unreadInquiries": unreadInquiries,
			"userCount":       len(d.Users),
		}, nil
	})
}

func (a *api) staffProducts(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		sales := productSales(d)
		out := make([]product, 0, len(d.Products))
		for _, p := range d.Products {
			p = withStock(p, d.Stock)
			for _, s := range p.SKUs {
				p.Sold += sales[s.ID]
			}
			out = append(out, p)
		}
		slices.SortStableFunc(out, func(a, b product) int { return a.SortOrder - b.SortOrder })
		return out, nil
	})
}

type productPayload struct {
	Category     string   `json:"category"`
	Name         string   `json:"name"`
	Origin       string   `json:"origin"`
	Tag          string   `json:"tag"`
	Image        string   `json:"image"`
	Images       []string `json:"images,omitempty"`
	Description  string   `json:"description"`
	OnSale       *bool    `json:"onSale"`
	SelfOperated *bool    `json:"selfOperated"`
	Featured     *bool    `json:"featured"`
	SortOrder    *int     `json:"sortOrder"`
	SKUs         []sku    `json:"skus"`
}

func validateProductPayload(d *data, req productPayload, existingID string) (product, error) {
	trim(&req.Category, &req.Name, &req.Origin, &req.Tag, &req.Image, &req.Description)
	if !bounded(req.Name, 1, 50) {
		return product{}, invalid("商品名称应为 1–50 个字")
	}
	if !bounded(req.Origin, 0, 30) || !bounded(req.Tag, 0, 20) || !bounded(req.Description, 0, 1000) {
		return product{}, invalid("产地、标签或详情描述超出长度限制")
	}
	if req.Category == "" {
		req.Category = "fruit"
	}
	if !slices.ContainsFunc(d.Categories, func(c category) bool { return c.ID == req.Category }) {
		return product{}, invalid("所选商品分类不存在")
	}
	if req.Image != "" && !validImageURL(req.Image) {
		return product{}, invalid("商品主图地址无效")
	}
	images := make([]string, 0, len(req.Images))
	seenImg := map[string]bool{}
	for _, rawImg := range req.Images {
		img := strings.TrimSpace(rawImg)
		if img == "" {
			continue
		}
		if !validImageURL(img) {
			return product{}, invalid("商品图片地址无效")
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
			req.Image = "gift"
		}
	} else if len(images) > 0 && !seenImg[req.Image] {
		images = append([]string{req.Image}, images...)
	}
	if len(images) > 9 {
		return product{}, invalid("商品图片最多 9 张")
	}
	if len(images) == 0 {
		images = nil
	}
	if len(req.SKUs) == 0 || len(req.SKUs) > 20 {
		return product{}, invalid("请至少配置 1 个商品规格（最多 20 个）")
	}
	pid := existingID
	if pid == "" {
		pid = "p-" + id()[:10]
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
	skus := make([]sku, 0, len(req.SKUs))
	seenSKU := map[string]bool{}
	for i, s := range req.SKUs {
		s.Label = strings.TrimSpace(s.Label)
		s.ID = strings.TrimSpace(s.ID)
		if !bounded(s.Label, 1, 40) {
			return product{}, invalid("规格名称应为 1–40 个字")
		}
		if s.Price < 1 || s.Price > 99999900 {
			return product{}, invalid("规格售价必须大于 ¥0.01")
		}
		if s.OriginalPrice < 0 || s.OriginalPrice > 99999900 {
			return product{}, invalid("规格原价无效")
		}
		if s.Stock < 0 || s.Stock > 99999 {
			return product{}, invalid("库存应为 0–99999")
		}
		if s.ID != "" {
			if !bounded(s.ID, 1, 64) {
				return product{}, invalid("规格编号长度无效")
			}
			if otherSKUs[s.ID] {
				return product{}, conflict("规格编号与其他商品冲突")
			}
		}
		if s.ID == "" {
			s.ID = pid + "-sku-" + id()[:6]
		}
		if seenSKU[s.ID] || otherSKUs[s.ID] {
			s.ID = pid + "-sku-" + id()[:6] + string(rune('a'+i%26))
		}
		seenSKU[s.ID] = true
		skus = append(skus, s)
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
	p := product{
		ID:           pid,
		Category:     req.Category,
		Name:         req.Name,
		Origin:       req.Origin,
		Tag:          req.Tag,
		Image:        req.Image,
		Images:       images,
		Description:  req.Description,
		SKUs:         skus,
		OnSale:       onSale,
		SelfOperated: selfOp,
		Featured:     featured,
		SortOrder:    sortOrder,
	}
	return normalizeProduct(p), nil
}

func (a *api) staffCreateProduct(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	var req productPayload
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	return a.store.run(true, func(d *data) (any, error) {
		p, err := validateProductPayload(d, req, "")
		if err != nil {
			return nil, err
		}
		d.Products = append(d.Products, p)
		for _, s := range p.SKUs {
			d.Stock[s.ID] = s.Stock
		}
		return withStock(p, d.Stock), nil
	})
}

func (a *api) staffUpdateProduct(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	pid := r.PathValue("id")
	var req productPayload
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	return a.store.run(true, func(d *data) (any, error) {
		idx := slices.IndexFunc(d.Products, func(p product) bool { return p.ID == pid })
		if idx < 0 {
			return nil, missing("商品不存在")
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
		p, err := validateProductPayload(d, req, pid)
		if err != nil {
			return nil, err
		}
		p.Views = prev.Views
		d.Products[idx] = p
		for _, s := range p.SKUs {
			d.Stock[s.ID] = s.Stock
		}
		return withStock(p, d.Stock), nil
	})
}

func (a *api) staffDeleteProduct(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	pid := r.PathValue("id")
	return a.store.run(true, func(d *data) (any, error) {
		idx := slices.IndexFunc(d.Products, func(p product) bool { return p.ID == pid })
		if idx < 0 {
			return nil, missing("商品不存在")
		}
		prev := d.Products[idx]
		d.Products = slices.Delete(d.Products, idx, idx+1)
		for _, s := range prev.SKUs {
			delete(d.Stock, s.ID)
		}
		d.Campaigns = slices.DeleteFunc(d.Campaigns, func(c campaign) bool {
			return c.ProductID == pid || slices.ContainsFunc(prev.SKUs, func(s sku) bool { return s.ID == c.SKUID })
		})
		return map[string]bool{"deleted": true}, nil
	})
}

func (a *api) staffUploadImage(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	const maxSize = 5 << 20
	var raw []byte
	var err error
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, maxSize+1024*64)
		if err := r.ParseMultipartForm(maxSize); err != nil {
			return nil, invalid("图片大小不能超过 5MB")
		}
		defer func() {
			if r.MultipartForm != nil {
				_ = r.MultipartForm.RemoveAll()
			}
		}()
		file, _, err := r.FormFile("file")
		if err != nil {
			return nil, invalid("未收到上传的图片文件")
		}
		defer file.Close()
		raw, err = io.ReadAll(io.LimitReader(file, maxSize+1))
		if err != nil {
			return nil, invalid("读取图片失败")
		}
	} else {
		var req struct {
			Data string `json:"data"`
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxSize*2))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil || dec.Decode(new(any)) != io.EOF {
			return nil, invalid("请求内容无效")
		}
		encoded := req.Data
		if idx := strings.Index(encoded, ","); idx >= 0 {
			encoded = encoded[idx+1:]
		}
		raw, err = base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
		if err != nil {
			return nil, invalid("图片编码无效")
		}
	}
	if len(raw) == 0 || len(raw) > maxSize {
		return nil, invalid("图片为空或超过 5MB 限制")
	}
	mimeType := http.DetectContentType(raw)
	var ext string
	switch mimeType {
	case "image/jpeg":
		ext = ".jpg"
	case "image/png":
		ext = ".png"
	case "image/webp":
		ext = ".webp"
	default:
		return nil, invalid("仅支持 JPG、PNG 或 WebP 格式图片")
	}
	dir := a.store.uploadsDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	name := "img-" + id()[:16] + ext
	if err := os.WriteFile(filepath.Join(dir, name), raw, 0644); err != nil {
		return nil, err
	}
	return map[string]string{"url": "/api/uploads/" + name, "name": name}, nil
}

func (a *api) serveUpload(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !safeFilename.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	full := filepath.Join(a.store.uploadsDir(), name)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, full)
}

func (a *api) staffCategories(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		return sortedCategories(d.Categories), nil
	})
}

func (a *api) staffSaveCategory(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	var req category
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.ID, &req.Name, &req.Image)
	if !bounded(req.Name, 1, 20) {
		return nil, invalid("分类名称应为 1–20 个字")
	}
	if req.ID != "" && (!bounded(req.ID, 1, 40) || !safePresetImage.MatchString(req.ID)) {
		return nil, invalid("分类编号格式无效")
	}
	if req.Image != "" && !validImageURL(req.Image) {
		return nil, invalid("分类图片地址无效")
	}
	return a.store.run(true, func(d *data) (any, error) {
		if req.ID == "" {
			req.ID = "cat-" + id()[:8]
		}
		if req.SortOrder == 0 {
			req.SortOrder = len(d.Categories) + 1
		}
		idx := slices.IndexFunc(d.Categories, func(c category) bool { return c.ID == req.ID })
		if idx >= 0 {
			d.Categories[idx] = req
		} else {
			d.Categories = append(d.Categories, req)
		}
		return sortedCategories(d.Categories), nil
	})
}

func (a *api) staffDeleteCategory(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	cid := r.PathValue("id")
	return a.store.run(true, func(d *data) (any, error) {
		if slices.ContainsFunc(d.Products, func(p product) bool { return p.Category == cid }) {
			return nil, conflict("该分类下仍有商品，请先转移或删除商品")
		}
		d.Categories = slices.DeleteFunc(d.Categories, func(c category) bool { return c.ID == cid })
		return sortedCategories(d.Categories), nil
	})
}

func (a *api) staffStore(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		return d.Store, nil
	})
}

func (a *api) staffUpdateStore(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	var req storeProfile
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Name, &req.BossName, &req.BossTitle, &req.Contact, &req.Phone, &req.WeChat, &req.Address, &req.Latitude, &req.Longitude, &req.Notice, &req.Hours, &req.Description)
	if !bounded(req.Name, 1, 40) {
		return nil, invalid("店铺名称应为 1–40 个字")
	}
	if !bounded(req.BossName, 0, 30) || !bounded(req.BossTitle, 0, 30) || !bounded(req.Contact, 0, 30) ||
		!bounded(req.Phone, 0, 30) || !bounded(req.WeChat, 0, 50) || !bounded(req.Address, 0, 200) ||
		!bounded(req.Latitude, 0, 32) || !bounded(req.Longitude, 0, 32) ||
		!bounded(req.Notice, 0, 300) || !bounded(req.Hours, 0, 60) || !bounded(req.Description, 0, 1000) {
		return nil, invalid("门店信息字段超出长度限制")
	}
	return a.store.run(true, func(d *data) (any, error) {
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
		d.Store = req
		return d.Store, nil
	})
}

func (a *api) staffCampaigns(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		if len(d.Campaigns) == 0 {
			return []campaign{}, nil
		}
		return slices.Clone(d.Campaigns), nil
	})
}

func (a *api) staffSaveCampaign(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	var req campaign
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.ID, &req.Kind, &req.ProductID, &req.SKUID, &req.Title, &req.Badge, &req.EndsAt)
	if req.Kind != "flash" && req.Kind != "group" {
		return nil, invalid("活动类型必须为 flash 或 group")
	}
	if !bounded(req.ID, 0, 64) || !bounded(req.Title, 2, 60) || !bounded(req.Badge, 0, 30) || !bounded(req.EndsAt, 0, 40) || req.Price < 1 {
		return nil, invalid("请填写有效的活动标题、标签和活动价")
	}
	if req.Kind == "group" {
		if req.TargetSize == 0 {
			req.TargetSize = 2
		}
		if req.TargetSize < 2 || req.TargetSize > 20 {
			return nil, invalid("拼团人数需为 2–20 人")
		}
	} else {
		req.TargetSize = 0
	}
	return a.store.run(true, func(d *data) (any, error) {
		p, s, ok := d.findSKU(req.SKUID)
		if !ok {
			return nil, missing("所选商品规格不存在")
		}
		if req.Price > s.Price {
			return nil, invalid("活动价不能高于商品规格原价")
		}
		req.ProductID = p.ID
		if req.OriginalPrice <= req.Price {
			req.OriginalPrice = s.Price
		}
		if req.ID == "" {
			req.ID = req.Kind + "-" + id()[:8]
		}
		idx := slices.IndexFunc(d.Campaigns, func(c campaign) bool { return c.ID == req.ID })
		if idx >= 0 {
			d.Campaigns[idx] = req
		} else {
			d.Campaigns = append(d.Campaigns, req)
		}
		return slices.Clone(d.Campaigns), nil
	})
}

func (a *api) staffDeleteCampaign(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	cid := r.PathValue("id")
	return a.store.run(true, func(d *data) (any, error) {
		d.Campaigns = slices.DeleteFunc(d.Campaigns, func(c campaign) bool { return c.ID == cid })
		if len(d.Campaigns) == 0 {
			return []campaign{}, nil
		}
		return slices.Clone(d.Campaigns), nil
	})
}

func (a *api) staffCoupons(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		if len(d.Rewards) == 0 {
			return []reward{}, nil
		}
		return slices.Clone(d.Rewards), nil
	})
}

func (a *api) staffSaveCoupon(w http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	var req reward
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.ID, &req.Title)
	req.Used = false
	if !bounded(req.ID, 0, 64) || !bounded(req.Title, 2, 30) ||
		req.Amount < 1 || req.Amount > 100000 ||
		req.Minimum < req.Amount || req.Minimum > 1000000 ||
		req.Points < 0 || req.Points > 1000000 {
		return nil, invalid("请填写有效的优惠券名称、面额与门槛")
	}
	return a.store.run(true, func(d *data) (any, error) {
		if req.ID == "" {
			req.ID = "cpn-" + id()[:8]
		}
		idx := slices.IndexFunc(d.Rewards, func(c reward) bool { return c.ID == req.ID })
		if idx >= 0 {
			d.Rewards[idx] = req
		} else {
			d.Rewards = append(d.Rewards, req)
		}
		return slices.Clone(d.Rewards), nil
	})
}

func (a *api) staffDeleteCoupon(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	cid := r.PathValue("id")
	return a.store.run(true, func(d *data) (any, error) {
		d.Rewards = slices.DeleteFunc(d.Rewards, func(c reward) bool { return c.ID == cid })
		if len(d.Rewards) == 0 {
			return []reward{}, nil
		}
		return slices.Clone(d.Rewards), nil
	})
}

func (a *api) staffResolveInquiry(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	iid := r.PathValue("id")
	return a.store.run(true, func(d *data) (any, error) {
		idx := slices.IndexFunc(d.Inquiries, func(i inquiry) bool { return i.ID == iid })
		if idx < 0 {
			return nil, missing("留言不存在")
		}
		d.Inquiries[idx].Resolved = true
		return d.Inquiries[idx], nil
	})
}
