package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/middleware"
)

type ReviewHandler struct {
	reviews     *service.ReviewService
	store       repository.Store
	catalogOnly bool
}

func NewReviewHandler(reviews *service.ReviewService, store repository.Store, catalogOnly bool) *ReviewHandler {
	return &ReviewHandler{reviews: reviews, store: store, catalogOnly: catalogOnly}
}

func (h *ReviewHandler) ListProductReviews(c *gin.Context) {
	viewerID := c.GetString(middleware.ContextCustomerID)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	res, err := h.reviews.ListProductReviews(
		c.Param("id"),
		viewerID,
		c.Query("filter"),
		c.Query("skuId"),
		c.Query("sort"),
		page,
		limit,
	)
	Respond(c, res, err)
}

func (h *ReviewHandler) CreateReview(c *gin.Context) {
	var req domain.CreateReviewRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.reviews.CreateReview(u, d, req)
	})
}

func (h *ReviewHandler) AppendReview(c *gin.Context) {
	var req domain.AppendReviewRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	rid := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.reviews.AppendReview(u, d, rid, req)
	})
}

func (h *ReviewHandler) ToggleHelpful(c *gin.Context) {
	rid := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.reviews.ToggleHelpful(u, d, rid)
	})
}

func (h *ReviewHandler) ListMyReviews(c *gin.Context) {
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.reviews.ListMyReviews(u, d), nil
	})
}

func (h *ReviewHandler) OrderReviewStatuses(c *gin.Context) {
	oid := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.reviews.OrderReviewStatuses(u, d, oid)
	})
}

func (h *ReviewHandler) AdminListReviews(c *gin.Context) {
	res, err := h.reviews.AdminListReviews(c.Query("filter"), c.Query("q"))
	Respond(c, res, err)
}

func (h *ReviewHandler) AdminReply(c *gin.Context) {
	m, _ := middleware.MerchantFromContext(c)
	var req domain.MerchantReplyRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.reviews.AdminReply(m, c.Param("id"), req)
	Respond(c, res, err)
}

func (h *ReviewHandler) AdminSetVisibility(c *gin.Context) {
	var req domain.ReviewVisibilityRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.reviews.AdminSetVisibility(c.Param("id"), req)
	Respond(c, res, err)
}

func (h *ReviewHandler) AdminSetFeatured(c *gin.Context) {
	var req domain.ReviewFeatureRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.reviews.AdminSetFeatured(c.Param("id"), req)
	Respond(c, res, err)
}
