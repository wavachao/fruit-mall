package service

import (
	"cmp"
	"math"
	"slices"
	"strings"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

// ReviewService manages verified-purchase customer reviews, append reviews,
// helpful votes, and merchant moderation.
type ReviewService struct {
	store repository.Store
}

func NewReviewService(store repository.Store) *ReviewService {
	return &ReviewService{store: store}
}

func storeTerminology(d *repository.StoreData) domain.TerminologyConfig {
	if d == nil {
		return domain.DefaultStorefrontConfig(domain.PresetFreshFruit).Terminology
	}
	return domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront).Terminology
}

func maskAuthorName(name, anonymousAuthor string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		if strings.TrimSpace(anonymousAuthor) != "" {
			return strings.TrimSpace(anonymousAuthor)
		}
		return "匿名顾客"
	}
	runes := []rune(trimmed)
	return string(runes[0]) + "**"
}

func reviewHasImages(r domain.Review) bool {
	return len(r.Images) > 0 || (r.Append != nil && len(r.Append.Images) > 0)
}

func cloneReview(r domain.Review) domain.Review {
	if len(r.Tags) > 0 {
		r.Tags = slices.Clone(r.Tags)
	}
	if len(r.Images) > 0 {
		r.Images = slices.Clone(r.Images)
	}
	if r.Append != nil {
		cp := *r.Append
		if len(cp.Images) > 0 {
			cp.Images = slices.Clone(cp.Images)
		}
		r.Append = &cp
	}
	if r.Reply != nil {
		cp := *r.Reply
		r.Reply = &cp
	}
	return r
}

func sanitizePublicReview(r domain.Review, viewerUserID, anonymousAuthor string) domain.Review {
	out := cloneReview(r)
	out.LikedByMe = viewerUserID != "" && slices.Contains(r.HelpfulUsers, viewerUserID)
	out.HelpfulUsers = nil
	out.OrderID = ""
	out.UserID = ""
	out.HideReason = ""
	if out.Reply != nil {
		out.Reply.MerchantID = ""
	}
	if out.IsAnonymous {
		out.AuthorName = maskAuthorName(out.AuthorName, anonymousAuthor)
		out.AuthorAvatar = ""
	}
	return out
}

func sanitizeOwnReview(r domain.Review, viewerUserID string, maskAnonymous bool, anonymousAuthor string) domain.Review {
	out := cloneReview(r)
	out.LikedByMe = viewerUserID != "" && slices.Contains(r.HelpfulUsers, viewerUserID)
	out.HelpfulUsers = nil
	if maskAnonymous && out.IsAnonymous {
		out.AuthorName = maskAuthorName(out.AuthorName, anonymousAuthor)
		out.AuthorAvatar = ""
	}
	return out
}

func sanitizeAdminReview(r domain.Review) domain.Review {
	out := cloneReview(r)
	out.HelpfulUsers = nil
	return out
}

func validateReviewImages(raw []string, maxCount int) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		img := strings.TrimSpace(item)
		if img == "" {
			continue
		}
		if !domain.ValidImageURL(img) {
			return nil, domain.ErrInvalid("评价图片地址无效")
		}
		if !seen[img] {
			seen[img] = true
			out = append(out, img)
		}
	}
	if len(out) > maxCount {
		return nil, domain.ErrInvalid("评价图片数量超出限制")
	}
	return out, nil
}

func validateReviewTags(raw []string, maxCount int) ([]string, error) {
	out := make([]string, 0, len(raw))
	seen := make(map[string]bool, len(raw))
	for _, item := range raw {
		tag := strings.TrimSpace(item)
		if tag == "" {
			continue
		}
		if !domain.Bounded(tag, 1, 12) {
			return nil, domain.ErrInvalid("评价标签需为 1–12 个字")
		}
		if !seen[tag] {
			seen[tag] = true
			out = append(out, tag)
		}
	}
	if len(out) > maxCount {
		return nil, domain.ErrInvalid("最多选择 5 个评价标签")
	}
	return out, nil
}

func (s *ReviewService) ListProductReviews(productID, viewerUserID, filter, skuID, sortBy string, page, limit int) (domain.ReviewListResponse, error) {
	productID = strings.TrimSpace(productID)
	filter = strings.ToLower(strings.TrimSpace(filter))
	skuID = strings.TrimSpace(skuID)
	sortBy = strings.ToLower(strings.TrimSpace(sortBy))
	if page < 1 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	} else if limit > 50 {
		limit = 50
	}

	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		summary := domain.ReviewSummary{
			ProductID:  productID,
			StarCounts: map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0},
			TopTags:    []domain.TagCount{},
		}

		visible := make([]domain.Review, 0)
		tagCounts := map[string]int{}
		ratingSum := 0

		for _, r := range d.Reviews {
			if r.ProductID != productID || r.Status == domain.ReviewStatusHidden {
				continue
			}
			visible = append(visible, r)
			summary.TotalCount++
			ratingSum += r.Rating
			if r.Rating >= 1 && r.Rating <= 5 {
				summary.StarCounts[r.Rating]++
			}
			if r.Rating >= 4 {
				summary.PositiveCount++
			} else if r.Rating == 3 {
				summary.NeutralCount++
			} else if r.Rating <= 2 {
				summary.NegativeCount++
			}
			if reviewHasImages(r) {
				summary.WithImageCnt++
			}
			if r.Append != nil {
				summary.WithAppendCnt++
			}
			for _, tag := range r.Tags {
				if tag != "" {
					tagCounts[tag]++
				}
			}
		}

		if summary.TotalCount > 0 {
			summary.AvgRating = math.Round(float64(ratingSum)/float64(summary.TotalCount)*10) / 10
			summary.PositiveRate = math.Round(float64(summary.PositiveCount)/float64(summary.TotalCount)*1000) / 10
		}

		if len(tagCounts) > 0 {
			topTags := make([]domain.TagCount, 0, len(tagCounts))
			for tag, cnt := range tagCounts {
				topTags = append(topTags, domain.TagCount{Tag: tag, Count: cnt})
			}
			slices.SortFunc(topTags, func(a, b domain.TagCount) int {
				if a.Count != b.Count {
					return cmp.Compare(b.Count, a.Count)
				}
				return cmp.Compare(a.Tag, b.Tag)
			})
			if len(topTags) > 8 {
				topTags = topTags[:8]
			}
			summary.TopTags = topTags
		}

		filtered := make([]domain.Review, 0, len(visible))
		for _, r := range visible {
			if skuID != "" && r.SKUID != skuID {
				continue
			}
			switch filter {
			case "", "all":
			case "with_image":
				if !reviewHasImages(r) {
					continue
				}
			case "positive":
				if r.Rating < 4 {
					continue
				}
			case "neutral":
				if r.Rating != 3 {
					continue
				}
			case "negative":
				if r.Rating > 2 {
					continue
				}
			case "append":
				if r.Append == nil {
					continue
				}
			}
			filtered = append(filtered, r)
		}

		slices.SortFunc(filtered, func(a, b domain.Review) int {
			if sortBy == "latest" {
				if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
					return c
				}
				return cmp.Compare(b.ID, a.ID)
			}
			if a.Featured != b.Featured {
				if a.Featured {
					return -1
				}
				return 1
			}
			aImg := reviewHasImages(a)
			bImg := reviewHasImages(b)
			if aImg != bImg {
				if aImg {
					return -1
				}
				return 1
			}
			if a.HelpfulCount != b.HelpfulCount {
				return cmp.Compare(b.HelpfulCount, a.HelpfulCount)
			}
			if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
				return c
			}
			return cmp.Compare(b.ID, a.ID)
		})

		total := len(filtered)
		start := (page - 1) * limit
		if start > total {
			start = total
		}
		end := min(start+limit, total)
		pageSlice := filtered[start:end]

		term := storeTerminology(d)
		items := make([]domain.Review, 0, len(pageSlice))
		for _, r := range pageSlice {
			items = append(items, sanitizePublicReview(r, viewerUserID, term.AnonymousAuthor))
		}

		return domain.ReviewListResponse{
			Summary: summary,
			Items:   items,
			Total:   total,
			Page:    page,
			Limit:   limit,
		}, nil
	})
	if err != nil {
		return domain.ReviewListResponse{}, err
	}
	return res.(domain.ReviewListResponse), nil
}

func (s *ReviewService) CreateReview(u *domain.User, d *repository.StoreData, req domain.CreateReviewRequest) (domain.Review, error) {
	domain.Trim(&req.OrderID, &req.SKUID, &req.Content)

	order, ok := d.Orders[req.OrderID]
	if !ok || order == nil || order.UserID != u.ID {
		return domain.Review{}, domain.ErrNotFound("订单不存在")
	}
	if order.Kind != "goods" || order.Status != domain.OrderCompleted {
		return domain.Review{}, domain.ErrConflict("仅已完成订单的商品可以评价")
	}

	var matchedLine *domain.OrderLine
	for i := range order.Items {
		if order.Items[i].SKU == req.SKUID {
			matchedLine = &order.Items[i]
			break
		}
	}
	if matchedLine == nil {
		return domain.Review{}, domain.ErrNotFound("订单中不包含该商品规格")
	}

	for _, existing := range d.Reviews {
		if existing.OrderID == req.OrderID && existing.SKUID == req.SKUID {
			return domain.Review{}, domain.ErrConflict("该商品已评价过，可进行追加评价")
		}
	}

	if req.Rating < 1 || req.Rating > 5 {
		return domain.Review{}, domain.ErrInvalid("综合评分需为 1–5 星")
	}
	if req.Freshness < 0 || req.Freshness > 5 || req.Taste < 0 || req.Taste > 5 || req.Packaging < 0 || req.Packaging > 5 {
		return domain.Review{}, domain.ErrInvalid("分项评分需为 0–5 星")
	}
	if !domain.Bounded(req.Content, 5, 500) {
		return domain.Review{}, domain.ErrInvalid("评价内容需为 5–500 个字")
	}

	tags, err := validateReviewTags(req.Tags, 5)
	if err != nil {
		return domain.Review{}, err
	}
	images, err := validateReviewImages(req.Images, 6)
	if err != nil {
		return domain.Review{}, err
	}

	productID := matchedLine.ProductID
	productName := matchedLine.Name
	productImage := matchedLine.Image
	skuLabel := matchedLine.Label
	if prod, sku, found := d.FindSKU(req.SKUID); found {
		if productID == "" {
			productID = prod.ID
		}
		if productName == "" {
			productName = prod.Name
		}
		if productImage == "" {
			productImage = prod.Image
		}
		if skuLabel == "" {
			skuLabel = sku.Label
		}
	}

	term := storeTerminology(d)
	authorName := strings.TrimSpace(u.Name)
	if authorName == "" {
		authorName = term.MemberTerm
	}

	rev := domain.Review{
		ID:           "rev-" + domain.RandomID()[:16],
		ProductID:    productID,
		ProductName:  productName,
		ProductImage: productImage,
		SKUID:        req.SKUID,
		SKULabel:     skuLabel,
		OrderID:      req.OrderID,
		UserID:       u.ID,
		AuthorName:   authorName,
		AuthorAvatar: u.Avatar,
		IsAnonymous:  req.IsAnonymous,
		Rating:       req.Rating,
		Freshness:    req.Freshness,
		Taste:        req.Taste,
		Packaging:    req.Packaging,
		Tags:         tags,
		Content:      req.Content,
		Images:       images,
		Status:       domain.ReviewStatusVisible,
		PurchasedAt:  order.CreatedAt,
		CreatedAt:    time.Now(),
	}
	d.Reviews = append(d.Reviews, rev)
	return sanitizeOwnReview(rev, u.ID, true, term.AnonymousAuthor), nil
}

func (s *ReviewService) AppendReview(u *domain.User, d *repository.StoreData, reviewID string, req domain.AppendReviewRequest) (domain.Review, error) {
	domain.Trim(&req.Content)
	reviewID = strings.TrimSpace(reviewID)

	idx := -1
	for i := range d.Reviews {
		if d.Reviews[i].ID == reviewID && d.Reviews[i].UserID == u.ID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return domain.Review{}, domain.ErrNotFound("评价不存在")
	}

	rev := &d.Reviews[idx]
	if rev.Append != nil {
		return domain.Review{}, domain.ErrConflict("每条评价仅可追加一次")
	}
	if !domain.Bounded(req.Content, 3, 300) {
		return domain.Review{}, domain.ErrInvalid("追评内容需为 3–300 个字")
	}
	images, err := validateReviewImages(req.Images, 4)
	if err != nil {
		return domain.Review{}, err
	}

	daysAfter := 0
	if !rev.PurchasedAt.IsZero() {
		if days := int(time.Since(rev.PurchasedAt).Hours() / 24); days > 0 {
			daysAfter = days
		}
	}

	rev.Append = &domain.ReviewAppend{
		Content:   req.Content,
		Images:    images,
		CreatedAt: time.Now(),
		DaysAfter: daysAfter,
	}
	term := storeTerminology(d)
	return sanitizeOwnReview(*rev, u.ID, true, term.AnonymousAuthor), nil
}

func (s *ReviewService) ToggleHelpful(u *domain.User, d *repository.StoreData, reviewID string) (map[string]any, error) {
	reviewID = strings.TrimSpace(reviewID)
	idx := -1
	for i := range d.Reviews {
		if d.Reviews[i].ID == reviewID && d.Reviews[i].Status != domain.ReviewStatusHidden {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, domain.ErrNotFound("评价不存在")
	}

	rev := &d.Reviews[idx]
	liked := false
	if pos := slices.Index(rev.HelpfulUsers, u.ID); pos >= 0 {
		rev.HelpfulUsers = slices.Delete(rev.HelpfulUsers, pos, pos+1)
		liked = false
	} else {
		rev.HelpfulUsers = append(rev.HelpfulUsers, u.ID)
		liked = true
	}
	rev.HelpfulCount = len(rev.HelpfulUsers)

	return map[string]any{
		"reviewId":     reviewID,
		"helpfulCount": rev.HelpfulCount,
		"likedByMe":    liked,
	}, nil
}

func (s *ReviewService) ListMyReviews(u *domain.User, d *repository.StoreData) []domain.Review {
	term := storeTerminology(d)
	out := make([]domain.Review, 0)
	for _, r := range d.Reviews {
		if r.UserID == u.ID {
			out = append(out, sanitizeOwnReview(r, u.ID, false, term.AnonymousAuthor))
		}
	}
	slices.SortFunc(out, func(a, b domain.Review) int {
		if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(b.ID, a.ID)
	})
	return out
}

func (s *ReviewService) OrderReviewStatuses(u *domain.User, d *repository.StoreData, orderID string) ([]domain.OrderReviewStatus, error) {
	orderID = strings.TrimSpace(orderID)
	order, ok := d.Orders[orderID]
	if !ok || order == nil || order.UserID != u.ID {
		return nil, domain.ErrNotFound("订单不存在")
	}

	bySKU := make(map[string]domain.Review, len(order.Items))
	for _, r := range d.Reviews {
		if r.OrderID == orderID {
			bySKU[r.SKUID] = r
		}
	}

	eligibleOrder := order.Kind == "goods" && order.Status == domain.OrderCompleted
	out := make([]domain.OrderReviewStatus, 0, len(order.Items))
	for _, line := range order.Items {
		existing, hasReview := bySKU[line.SKU]
		st := domain.OrderReviewStatus{
			OrderID:   orderID,
			SKUID:     line.SKU,
			CanReview: eligibleOrder && !hasReview,
			CanAppend: hasReview && existing.Append == nil,
		}
		if hasReview {
			st.ReviewID = existing.ID
		}
		out = append(out, st)
	}
	return out, nil
}

func (s *ReviewService) AdminListReviews(filter, query string) ([]domain.Review, error) {
	filter = strings.ToLower(strings.TrimSpace(filter))
	q := strings.ToLower(strings.TrimSpace(query))

	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		out := make([]domain.Review, 0, len(d.Reviews))
		for _, r := range d.Reviews {
			switch filter {
			case "", "all":
			case "pending_reply":
				if r.Reply != nil || r.Status == domain.ReviewStatusHidden {
					continue
				}
			case "negative":
				if r.Rating > 2 {
					continue
				}
			case "hidden":
				if r.Status != domain.ReviewStatusHidden {
					continue
				}
			case "featured":
				if !r.Featured {
					continue
				}
			}

			if q != "" {
				haystack := strings.ToLower(strings.Join([]string{
					r.ProductName,
					r.SKULabel,
					r.AuthorName,
					r.Content,
					r.OrderID,
				}, " "))
				if !strings.Contains(haystack, q) {
					continue
				}
			}

			out = append(out, sanitizeAdminReview(r))
		}
		slices.SortFunc(out, func(a, b domain.Review) int {
			if c := b.CreatedAt.Compare(a.CreatedAt); c != 0 {
				return c
			}
			return cmp.Compare(b.ID, a.ID)
		})
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.Review), nil
}

func (s *ReviewService) AdminReply(m *domain.MerchantAccount, reviewID string, req domain.MerchantReplyRequest) (domain.Review, error) {
	reviewID = strings.TrimSpace(reviewID)
	domain.Trim(&req.Content)
	if !domain.Bounded(req.Content, 2, 300) {
		return domain.Review{}, domain.ErrInvalid("商家回复需为 2–300 个字")
	}

	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := -1
		for i := range d.Reviews {
			if d.Reviews[i].ID == reviewID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, domain.ErrNotFound("评价不存在")
		}

		merchantID := ""
		merchantName := "门店客服"
		if m != nil {
			merchantID = m.ID
			if name := strings.TrimSpace(m.Name); name != "" {
				merchantName = name
			}
		}

		d.Reviews[idx].Reply = &domain.ReviewReply{
			Content:      req.Content,
			MerchantID:   merchantID,
			MerchantName: merchantName,
			RepliedAt:    time.Now(),
		}
		return sanitizeAdminReview(d.Reviews[idx]), nil
	})
	if err != nil {
		return domain.Review{}, err
	}
	return res.(domain.Review), nil
}

func (s *ReviewService) AdminSetVisibility(reviewID string, req domain.ReviewVisibilityRequest) (domain.Review, error) {
	reviewID = strings.TrimSpace(reviewID)
	domain.Trim(&req.Status, &req.Reason)
	if req.Status != domain.ReviewStatusVisible && req.Status != domain.ReviewStatusHidden {
		return domain.Review{}, domain.ErrInvalid("评价状态仅支持 visible 或 hidden")
	}
	if !domain.Bounded(req.Reason, 0, 100) {
		return domain.Review{}, domain.ErrInvalid("隐藏原因不能超过 100 个字")
	}

	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := -1
		for i := range d.Reviews {
			if d.Reviews[i].ID == reviewID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, domain.ErrNotFound("评价不存在")
		}
		d.Reviews[idx].Status = req.Status
		if req.Status == domain.ReviewStatusHidden {
			d.Reviews[idx].HideReason = req.Reason
		} else {
			d.Reviews[idx].HideReason = ""
		}
		return sanitizeAdminReview(d.Reviews[idx]), nil
	})
	if err != nil {
		return domain.Review{}, err
	}
	return res.(domain.Review), nil
}

func (s *ReviewService) AdminSetFeatured(reviewID string, req domain.ReviewFeatureRequest) (domain.Review, error) {
	reviewID = strings.TrimSpace(reviewID)

	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := -1
		for i := range d.Reviews {
			if d.Reviews[i].ID == reviewID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, domain.ErrNotFound("评价不存在")
		}
		d.Reviews[idx].Featured = req.Featured
		return sanitizeAdminReview(d.Reviews[idx]), nil
	})
	if err != nil {
		return domain.Review{}, err
	}
	return res.(domain.Review), nil
}
