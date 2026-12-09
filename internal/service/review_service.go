package service

import (
	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

// ReviewService manages verified-purchase customer reviews, append reviews,
// helpful votes, and merchant moderation. Full logic is built on feat/review-system.
type ReviewService struct {
	store repository.Store
}

func NewReviewService(store repository.Store) *ReviewService {
	return &ReviewService{store: store}
}

func (s *ReviewService) ListProductReviews(productID, viewerUserID, filter, skuID, sortBy string, page, limit int) (domain.ReviewListResponse, error) {
	return domain.ReviewListResponse{
		Summary: domain.ReviewSummary{ProductID: productID, StarCounts: map[int]int{}, TopTags: []domain.TagCount{}},
		Items:   []domain.Review{},
		Page:    1,
		Limit:   20,
	}, nil
}

func (s *ReviewService) CreateReview(u *domain.User, d *repository.StoreData, req domain.CreateReviewRequest) (domain.Review, error) {
	return domain.Review{}, domain.ErrUnavailable("评论服务初始化中")
}

func (s *ReviewService) AppendReview(u *domain.User, d *repository.StoreData, reviewID string, req domain.AppendReviewRequest) (domain.Review, error) {
	return domain.Review{}, domain.ErrUnavailable("评论服务初始化中")
}

func (s *ReviewService) ToggleHelpful(u *domain.User, d *repository.StoreData, reviewID string) (map[string]any, error) {
	return map[string]any{"helpfulCount": 0, "likedByMe": false}, nil
}

func (s *ReviewService) ListMyReviews(u *domain.User, d *repository.StoreData) []domain.Review {
	return []domain.Review{}
}

func (s *ReviewService) OrderReviewStatuses(u *domain.User, d *repository.StoreData, orderID string) ([]domain.OrderReviewStatus, error) {
	return []domain.OrderReviewStatus{}, nil
}

func (s *ReviewService) AdminListReviews(filter, query string) ([]domain.Review, error) {
	return []domain.Review{}, nil
}

func (s *ReviewService) AdminReply(m *domain.MerchantAccount, reviewID string, req domain.MerchantReplyRequest) (domain.Review, error) {
	return domain.Review{}, domain.ErrUnavailable("评论服务初始化中")
}

func (s *ReviewService) AdminSetVisibility(reviewID string, req domain.ReviewVisibilityRequest) (domain.Review, error) {
	return domain.Review{}, domain.ErrUnavailable("评论服务初始化中")
}

func (s *ReviewService) AdminSetFeatured(reviewID string, req domain.ReviewFeatureRequest) (domain.Review, error) {
	return domain.Review{}, domain.ErrUnavailable("评论服务初始化中")
}
