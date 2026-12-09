package service_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/jsonstore"
	"fruitmall/internal/service"
)

func setupReviewFixture(t *testing.T) (*jsonstore.JSONStore, *service.ReviewService, *domain.User, *domain.User, string, string) {
	t.Helper()
	storePath := filepath.Join(t.TempDir(), "mall.json")
	st, err := jsonstore.Open(storePath)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	svc := service.NewReviewService(st)

	var productID, skuID string
	user1 := &domain.User{ID: "u-buyer-1", Name: "林小果", Avatar: "https://example.com/a1.jpg"}
	user2 := &domain.User{ID: "u-buyer-2", Name: "陈甜橙", Avatar: "https://example.com/a2.jpg"}

	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		d.Users[user1.ID] = user1
		d.Users[user2.ID] = user2
		if len(d.Products) == 0 || len(d.Products[0].SKUs) == 0 {
			t.Fatal("default catalog empty")
		}
		prod := d.Products[0]
		productID = prod.ID
		skuID = prod.SKUs[0].ID

		d.Orders["ord-completed"] = &domain.Order{
			ID:     "ord-completed",
			UserID: user1.ID,
			Status: domain.OrderCompleted,
			Kind:   "goods",
			Items: []domain.OrderLine{
				{
					CartEntry: domain.CartEntry{SKU: skuID, Qty: 2},
					ProductID: productID,
					Name:      prod.Name,
					Label:     prod.SKUs[0].Label,
					Image:     prod.Image,
					Price:     prod.SKUs[0].Price,
				},
			},
			CreatedAt: time.Now().Add(-72 * time.Hour),
		}
		d.Orders["ord-completed-u2"] = &domain.Order{
			ID:     "ord-completed-u2",
			UserID: user2.ID,
			Status: domain.OrderCompleted,
			Kind:   "goods",
			Items: []domain.OrderLine{
				{
					CartEntry: domain.CartEntry{SKU: skuID, Qty: 1},
					ProductID: productID,
					Name:      prod.Name,
					Label:     prod.SKUs[0].Label,
					Image:     prod.Image,
					Price:     prod.SKUs[0].Price,
				},
			},
			CreatedAt: time.Now().Add(-48 * time.Hour),
		}
		d.Orders["ord-paid"] = &domain.Order{
			ID:     "ord-paid",
			UserID: user1.ID,
			Status: domain.OrderPaid,
			Kind:   "goods",
			Items: []domain.OrderLine{
				{CartEntry: domain.CartEntry{SKU: skuID, Qty: 1}, ProductID: productID},
			},
			CreatedAt: time.Now().Add(-2 * time.Hour),
		}
		d.Orders["ord-pass"] = &domain.Order{
			ID:        "ord-pass",
			UserID:    user1.ID,
			Status:    domain.OrderCompleted,
			Kind:      "pass",
			Items:     []domain.OrderLine{{CartEntry: domain.CartEntry{SKU: skuID, Qty: 1}, ProductID: productID}},
			CreatedAt: time.Now().Add(-24 * time.Hour),
		}
		return nil, nil
	})
	if err != nil {
		t.Fatalf("seed fixture: %v", err)
	}
	return st, svc, user1, user2, productID, skuID
}

func assertAppErrStatus(t *testing.T, err error, wantStatus int) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error with status %d, got nil", wantStatus)
	}
	var appErr domain.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %T (%v)", err, err)
	}
	if appErr.Status != wantStatus {
		t.Fatalf("expected status %d, got %d (%s)", wantStatus, appErr.Status, appErr.Msg)
	}
}

func TestCreateReviewVerificationAndValidation(t *testing.T) {
	st, svc, user1, user2, _, skuID := setupReviewFixture(t)

	// Non-owner rejected with 404
	_, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user2, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   skuID,
			Rating:  5,
			Content: "果子非常新鲜甜脆，五星好评！",
		})
	})
	assertAppErrStatus(t, err, http.StatusNotFound)

	// Uncompleted order rejected with 409
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-paid",
			SKUID:   skuID,
			Rating:  5,
			Content: "还没收货就想评价试试看。",
		})
	})
	assertAppErrStatus(t, err, http.StatusConflict)

	// Non-goods (pass) order rejected with 409
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-pass",
			SKUID:   skuID,
			Rating:  5,
			Content: "特权卡订单不应该允许写商品评价。",
		})
	})
	assertAppErrStatus(t, err, http.StatusConflict)

	// Wrong SKU rejected with 404
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   "non-existent-sku",
			Rating:  5,
			Content: "规格不在订单中应该报错。",
		})
	})
	assertAppErrStatus(t, err, http.StatusNotFound)

	// Invalid rating / short content / bad image URL
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   skuID,
			Rating:  0,
			Content: "评分超出范围的测试用例。",
		})
	})
	assertAppErrStatus(t, err, http.StatusBadRequest)

	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   skuID,
			Rating:  5,
			Content: "太短了",
		})
	})
	assertAppErrStatus(t, err, http.StatusBadRequest)

	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   skuID,
			Rating:  5,
			Content: "图片地址非法应该被拒绝。",
			Images:  []string{"javascript:alert(1)"},
		})
	})
	assertAppErrStatus(t, err, http.StatusBadRequest)

	// Valid anonymous creation with duplicate tags & images
	res, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID:     "ord-completed",
			SKUID:       skuID,
			Rating:      5,
			Freshness:   5,
			Taste:       5,
			Packaging:   4,
			Tags:        []string{"新鲜脆甜", "新鲜脆甜", " 包装严实 "},
			Content:     "  果肉特别饱满，打开箱子果香十足，会继续回购！ ",
			Images:      []string{"/api/uploads/photo1.jpg", "/api/uploads/photo1.jpg", "strawberry"},
			IsAnonymous: true,
		})
	})
	if err != nil {
		t.Fatalf("create valid review: %v", err)
	}
	created := res.(domain.Review)
	if created.AuthorName != "林**" || created.AuthorAvatar != "" {
		t.Fatalf("expected masked anonymous author, got name=%q avatar=%q", created.AuthorName, created.AuthorAvatar)
	}
	if len(created.Tags) != 2 || len(created.Images) != 2 {
		t.Fatalf("expected deduplicated tags=2 images=2, got tags=%d images=%d", len(created.Tags), len(created.Images))
	}
	if created.Status != domain.ReviewStatusVisible {
		t.Fatalf("expected visible status, got %q", created.Status)
	}

	// Duplicate review on same order+sku rejected with 409
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   skuID,
			Rating:  4,
			Content: "重复提交同一订单规格的评价。",
		})
	})
	assertAppErrStatus(t, err, http.StatusConflict)
}

func TestAppendHelpfulStatusesSummaryAndModeration(t *testing.T) {
	st, svc, user1, user2, productID, skuID := setupReviewFixture(t)

	// Before review: CanReview=true, CanAppend=false
	stBefore, err := st.Run(false, func(d *repository.StoreData) (any, error) {
		return svc.OrderReviewStatuses(user1, d, "ord-completed")
	})
	if err != nil {
		t.Fatalf("status before: %v", err)
	}
	statuses := stBefore.([]domain.OrderReviewStatus)
	if len(statuses) != 1 || !statuses[0].CanReview || statuses[0].CanAppend {
		t.Fatalf("unexpected status before review: %+v", statuses)
	}

	// User1 leaves a 5-star review with photo
	r1Raw, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID:     "ord-completed",
			SKUID:       skuID,
			Rating:      5,
			Freshness:   5,
			Taste:       5,
			Packaging:   5,
			Tags:        []string{"新鲜脆甜", "回购推荐"},
			Content:     "昨天拍下今天就到了，个头很均匀，非常脆甜！",
			Images:      []string{"/api/uploads/fresh1.jpg"},
			IsAnonymous: true,
		})
	})
	if err != nil {
		t.Fatalf("create r1: %v", err)
	}
	r1 := r1Raw.(domain.Review)

	// User2 leaves a 2-star negative review without photo
	r2Raw, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user2, d, domain.CreateReviewRequest{
			OrderID: "ord-completed-u2",
			SKUID:   skuID,
			Rating:  2,
			Tags:    []string{"新鲜脆甜"},
			Content: "有两颗有点碰伤，希望以后泡沫网包厚一点。",
		})
	})
	if err != nil {
		t.Fatalf("create r2: %v", err)
	}
	r2 := r2Raw.(domain.Review)

	// Status after review: CanReview=false, CanAppend=true
	stMid, err := st.Run(false, func(d *repository.StoreData) (any, error) {
		return svc.OrderReviewStatuses(user1, d, "ord-completed")
	})
	if err != nil {
		t.Fatalf("status mid: %v", err)
	}
	statuses = stMid.([]domain.OrderReviewStatus)
	if statuses[0].CanReview || !statuses[0].CanAppend || statuses[0].ReviewID != r1.ID {
		t.Fatalf("unexpected status after review: %+v", statuses[0])
	}

	// Non-owner append rejected
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.AppendReview(user2, d, r1.ID, domain.AppendReviewRequest{Content: "冒充别人追加评价"})
	})
	assertAppErrStatus(t, err, http.StatusNotFound)

	// Owner append succeeds with DaysAfter >= 2 (order was 72h ago)
	appRaw, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.AppendReview(user1, d, r1.ID, domain.AppendReviewRequest{
			Content: "放冰箱三天依然很水灵，家里人都喜欢。",
			Images:  []string{"/api/uploads/append1.png"},
		})
	})
	if err != nil {
		t.Fatalf("append review: %v", err)
	}
	appended := appRaw.(domain.Review)
	if appended.Append == nil || appended.Append.DaysAfter < 2 {
		t.Fatalf("expected append with daysAfter >= 2, got %+v", appended.Append)
	}

	// Second append rejected with 409
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.AppendReview(user1, d, r1.ID, domain.AppendReviewRequest{Content: "第二次追评应该失败"})
	})
	assertAppErrStatus(t, err, http.StatusConflict)

	// Status after append: CanReview=false, CanAppend=false
	stAfter, err := st.Run(false, func(d *repository.StoreData) (any, error) {
		return svc.OrderReviewStatuses(user1, d, "ord-completed")
	})
	if err != nil {
		t.Fatalf("status after: %v", err)
	}
	statuses = stAfter.([]domain.OrderReviewStatus)
	if statuses[0].CanReview || statuses[0].CanAppend {
		t.Fatalf("expected neither review nor append allowed, got %+v", statuses[0])
	}

	// Helpful vote toggle dedup
	likeRes, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.ToggleHelpful(user2, d, r1.ID)
	})
	if err != nil {
		t.Fatalf("toggle helpful 1: %v", err)
	}
	lm := likeRes.(map[string]any)
	if lm["helpfulCount"] != 1 || lm["likedByMe"] != true {
		t.Fatalf("unexpected helpful res: %+v", lm)
	}
	// Toggle again by same user -> removes vote
	unlikeRes, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.ToggleHelpful(user2, d, r1.ID)
	})
	if err != nil {
		t.Fatalf("toggle helpful 2: %v", err)
	}
	um := unlikeRes.(map[string]any)
	if um["helpfulCount"] != 0 || um["likedByMe"] != false {
		t.Fatalf("unexpected un-helpful res: %+v", um)
	}
	// Like again so user2 likes r1
	_, _ = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.ToggleHelpful(user2, d, r1.ID)
	})

	// ListProductReviews summary & filters
	listAll, err := svc.ListProductReviews(productID, user2.ID, "all", "", "default", 1, 20)
	if err != nil {
		t.Fatalf("list product reviews: %v", err)
	}
	if listAll.Summary.TotalCount != 2 || listAll.Summary.AvgRating != 3.5 || listAll.Summary.PositiveRate != 50 {
		t.Fatalf("unexpected summary: %+v", listAll.Summary)
	}
	if listAll.Summary.WithImageCnt != 1 || listAll.Summary.WithAppendCnt != 1 || listAll.Summary.PositiveCount != 1 || listAll.Summary.NegativeCount != 1 {
		t.Fatalf("unexpected summary buckets: %+v", listAll.Summary)
	}
	if len(listAll.Summary.TopTags) < 2 || listAll.Summary.TopTags[0].Tag != "新鲜脆甜" || listAll.Summary.TopTags[0].Count != 2 {
		t.Fatalf("unexpected top tags: %+v", listAll.Summary.TopTags)
	}
	if len(listAll.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(listAll.Items))
	}
	// r1 has photo & helpful=1 -> comes first in default sort; public view hides UserID & HelpfulUsers & masks anonymous
	if listAll.Items[0].ID != r1.ID || !listAll.Items[0].LikedByMe || listAll.Items[0].UserID != "" || listAll.Items[0].HelpfulUsers != nil || listAll.Items[0].AuthorName != "林**" {
		t.Fatalf("unexpected sanitized first item: %+v", listAll.Items[0])
	}

	// Filter negative & with_image & append
	negList, err := svc.ListProductReviews(productID, "", "negative", "", "latest", 1, 20)
	if err != nil || len(negList.Items) != 1 || negList.Items[0].ID != r2.ID {
		t.Fatalf("unexpected negative filter result: %+v err=%v", negList, err)
	}
	imgList, err := svc.ListProductReviews(productID, "", "with_image", "", "latest", 1, 20)
	if err != nil || len(imgList.Items) != 1 || imgList.Items[0].ID != r1.ID {
		t.Fatalf("unexpected with_image filter result: %+v err=%v", imgList, err)
	}
	appList, err := svc.ListProductReviews(productID, "", "append", "", "latest", 1, 20)
	if err != nil || len(appList.Items) != 1 || appList.Items[0].ID != r1.ID {
		t.Fatalf("unexpected append filter result: %+v err=%v", appList, err)
	}

	// ListMyReviews
	myRaw, err := st.Run(false, func(d *repository.StoreData) (any, error) {
		return svc.ListMyReviews(user1, d), nil
	})
	if err != nil {
		t.Fatalf("list my reviews: %v", err)
	}
	myList := myRaw.([]domain.Review)
	if len(myList) != 1 || myList[0].ID != r1.ID || myList[0].HelpfulUsers != nil {
		t.Fatalf("unexpected my reviews: %+v", myList)
	}

	// Merchant Moderation: reply, feature, hide, restore
	merchant := &domain.MerchantAccount{ID: "m-boss", Name: "鲜果集店长", Role: "owner"}
	replied, err := svc.AdminReply(merchant, r2.ID, domain.MerchantReplyRequest{
		Content: "非常抱歉让您有不好的体验，已联系客服为您办理坏果补发！",
	})
	if err != nil || replied.Reply == nil || replied.Reply.MerchantName != "鲜果集店长" {
		t.Fatalf("admin reply failed: %+v err=%v", replied, err)
	}

	// Pending reply should now only contain r1
	pending, err := svc.AdminListReviews("pending_reply", "")
	if err != nil || len(pending) != 1 || pending[0].ID != r1.ID {
		t.Fatalf("unexpected pending_reply list: %+v err=%v", pending, err)
	}

	// Feature r2 -> now r2 should sort before r1 in default product listing
	feat, err := svc.AdminSetFeatured(r2.ID, domain.ReviewFeatureRequest{Featured: true})
	if err != nil || !feat.Featured {
		t.Fatalf("admin feature failed: %+v err=%v", feat, err)
	}
	afterFeat, err := svc.ListProductReviews(productID, "", "all", "", "default", 1, 20)
	if err != nil || len(afterFeat.Items) != 2 || afterFeat.Items[0].ID != r2.ID {
		t.Fatalf("expected featured r2 first, got %+v", afterFeat.Items)
	}

	// Hide r2 -> excluded from public list & summary, appears in admin hidden filter
	hidden, err := svc.AdminSetVisibility(r2.ID, domain.ReviewVisibilityRequest{
		Status: domain.ReviewStatusHidden,
		Reason: "重复恶意刷评",
	})
	if err != nil || hidden.Status != domain.ReviewStatusHidden || hidden.HideReason != "重复恶意刷评" {
		t.Fatalf("admin hide failed: %+v err=%v", hidden, err)
	}

	afterHide, err := svc.ListProductReviews(productID, "", "all", "", "default", 1, 20)
	if err != nil {
		t.Fatalf("list after hide: %v", err)
	}
	if afterHide.Summary.TotalCount != 1 || afterHide.Summary.AvgRating != 5 || afterHide.Summary.PositiveRate != 100 || len(afterHide.Items) != 1 {
		t.Fatalf("hidden review leaked into public list/summary: %+v", afterHide)
	}

	// Helpful vote on hidden review should 404
	_, err = st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.ToggleHelpful(user1, d, r2.ID)
	})
	assertAppErrStatus(t, err, http.StatusNotFound)

	// Admin search & hidden filter
	hiddenAdmin, err := svc.AdminListReviews("hidden", "碰伤")
	if err != nil || len(hiddenAdmin) != 1 || hiddenAdmin[0].ID != r2.ID {
		t.Fatalf("expected hidden admin match, got %+v err=%v", hiddenAdmin, err)
	}

	// Restore visibility clears HideReason
	restored, err := svc.AdminSetVisibility(r2.ID, domain.ReviewVisibilityRequest{Status: domain.ReviewStatusVisible})
	if err != nil || restored.Status != domain.ReviewStatusVisible || restored.HideReason != "" {
		t.Fatalf("restore failed: %+v err=%v", restored, err)
	}
}

func TestReviewServiceConcurrentRaceSafety(t *testing.T) {
	st, svc, user1, user2, productID, skuID := setupReviewFixture(t)

	rRaw, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID: "ord-completed",
			SKUID:   skuID,
			Rating:  5,
			Content: "并发读写压力测试商品评价内容。",
		})
	})
	if err != nil {
		t.Fatalf("seed review: %v", err)
	}
	revID := rRaw.(domain.Review).ID

	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				_, _ = svc.ListProductReviews(productID, user2.ID, "all", "", "default", 1, 20)
				_, _ = svc.AdminListReviews("all", "")
			} else {
				_, _ = st.Run(true, func(d *repository.StoreData) (any, error) {
					return svc.ToggleHelpful(user2, d, revID)
				})
			}
		}(i)
	}
	wg.Wait()
}

func TestPublicReviewSanitizationOmitsInternalFields(t *testing.T) {
	st, svc, user1, user2, productID, skuID := setupReviewFixture(t)

	// Seed an anonymous review (user1) and a non-anonymous review (user2).
	r1Raw, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user1, d, domain.CreateReviewRequest{
			OrderID:     "ord-completed",
			SKUID:       skuID,
			Rating:      5,
			Content:     "匿名好评测试：新鲜多汁，包装很扎实！",
			IsAnonymous: true,
		})
	})
	if err != nil {
		t.Fatalf("create anonymous review: %v", err)
	}
	r1 := r1Raw.(domain.Review)

	r2Raw, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.CreateReview(user2, d, domain.CreateReviewRequest{
			OrderID:     "ord-completed-u2",
			SKUID:       skuID,
			Rating:      4,
			Content:     "实名评价测试：味道甜脆，物流速度很快！",
			IsAnonymous: false,
		})
	})
	if err != nil {
		t.Fatalf("create non-anonymous review: %v", err)
	}
	r2 := r2Raw.(domain.Review)

	// Add helpful vote and merchant replies (with MerchantID) on both reviews.
	if _, err := st.Run(true, func(d *repository.StoreData) (any, error) {
		return svc.ToggleHelpful(user2, d, r1.ID)
	}); err != nil {
		t.Fatalf("toggle helpful: %v", err)
	}
	merchant := &domain.MerchantAccount{ID: "m-boss", Name: "鲜果集店长", Role: "owner"}
	for _, id := range []string{r1.ID, r2.ID} {
		if _, err := svc.AdminReply(merchant, id, domain.MerchantReplyRequest{
			Content: "感谢您的认可，欢迎再次光临！",
		}); err != nil {
			t.Fatalf("admin reply %s: %v", id, err)
		}
	}

	// Verify serialized JSON of public ListProductReviews strips internal fields for both anonymous & non-anonymous reviews.
	pubList, err := svc.ListProductReviews(productID, user2.ID, "all", "", "default", 1, 20)
	if err != nil {
		t.Fatalf("list product reviews: %v", err)
	}
	if len(pubList.Items) != 2 {
		t.Fatalf("expected 2 public reviews, got %d", len(pubList.Items))
	}
	pubJSONBytes, err := json.Marshal(pubList)
	if err != nil {
		t.Fatalf("marshal public reviews: %v", err)
	}
	pubJSON := string(pubJSONBytes)
	for _, forbidden := range []string{
		`"orderId"`,
		`"userId"`,
		`"helpfulUsers"`,
		`"hideReason"`,
		`"merchantId"`,
		"ord-completed",
		"ord-completed-u2",
		user1.ID,
		user2.ID,
		merchant.ID,
	} {
		if strings.Contains(pubJSON, forbidden) {
			t.Fatalf("public review JSON leaked %q: %s", forbidden, pubJSON)
		}
	}
	for _, item := range pubList.Items {
		if item.Reply == nil || item.Reply.MerchantName != "鲜果集店长" || item.Reply.MerchantID != "" {
			t.Fatalf("expected public reply with merchantName and stripped merchantId, got %+v", item.Reply)
		}
	}

	// Verify ListMyReviews still includes OrderID for both owners.
	for _, tc := range []struct {
		u           *domain.User
		wantOrderID string
	}{
		{user1, "ord-completed"},
		{user2, "ord-completed-u2"},
	} {
		raw, err := st.Run(false, func(d *repository.StoreData) (any, error) {
			return svc.ListMyReviews(tc.u, d), nil
		})
		if err != nil {
			t.Fatalf("list my reviews for %s: %v", tc.u.ID, err)
		}
		mine := raw.([]domain.Review)
		if len(mine) != 1 || mine[0].OrderID != tc.wantOrderID {
			t.Fatalf("expected ListMyReviews to keep orderId=%q, got %+v", tc.wantOrderID, mine)
		}
	}

	// Verify AdminListReviews still includes OrderID and Reply.MerchantID.
	adminList, err := svc.AdminListReviews("all", "")
	if err != nil {
		t.Fatalf("admin list reviews: %v", err)
	}
	if len(adminList) != 2 {
		t.Fatalf("expected 2 admin reviews, got %d", len(adminList))
	}
	seenOrders := map[string]bool{}
	for _, item := range adminList {
		if item.OrderID == "" {
			t.Fatalf("expected AdminListReviews to retain OrderID, got %+v", item)
		}
		if item.Reply == nil || item.Reply.MerchantID != merchant.ID {
			t.Fatalf("expected AdminListReviews to retain Reply.MerchantID=%q, got %+v", merchant.ID, item.Reply)
		}
		seenOrders[item.OrderID] = true
	}
	if !seenOrders["ord-completed"] || !seenOrders["ord-completed-u2"] {
		t.Fatalf("missing expected orderIds in admin reviews: %+v", seenOrders)
	}
}
