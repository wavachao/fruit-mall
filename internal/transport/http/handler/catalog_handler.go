package handler

import (
	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
)

type CatalogHandler struct {
	catalog     *service.CatalogService
	store       repository.Store
	catalogOnly bool
}

func NewCatalogHandler(catalog *service.CatalogService, store repository.Store, catalogOnly bool) *CatalogHandler {
	return &CatalogHandler{catalog: catalog, store: store, catalogOnly: catalogOnly}
}

func (h *CatalogHandler) ListCategories(c *gin.Context) {
	res, err := h.catalog.ListCategories()
	Respond(c, res, err)
}

func (h *CatalogHandler) ListProducts(c *gin.Context) {
	q := service.ProductQuery{
		Category: c.Query("category"),
		Query:    c.Query("q"),
		Sort:     c.Query("sort"),
		SelfOnly: c.Query("self") == "1",
		Featured: c.Query("featured") == "1",
		InStock:  c.Query("stock") == "1",
	}
	res, err := h.catalog.ListProducts(q)
	Respond(c, res, err)
}

func (h *CatalogHandler) GetProduct(c *gin.Context) {
	res, err := h.catalog.GetProduct(c.Param("id"))
	Respond(c, res, err)
}

func (h *CatalogHandler) GetStore(c *gin.Context) {
	res, err := h.catalog.GetPublicStore()
	Respond(c, res, err)
}

func (h *CatalogHandler) LikeStore(c *gin.Context) {
	res, err := h.catalog.LikeStore(security.ClientKey(c.Request, "store-like"))
	Respond(c, res, err)
}

func (h *CatalogHandler) ListRewards(c *gin.Context) {
	res, err := h.catalog.ListRewards()
	Respond(c, res, err)
}

func (h *CatalogHandler) ListCampaigns(c *gin.Context) {
	res, err := h.catalog.ListCampaigns(c.Query("kind"))
	Respond(c, res, err)
}

func (h *CatalogHandler) ListGroups(c *gin.Context) {
	res, err := h.catalog.ListGroups()
	Respond(c, res, err)
}

func (h *CatalogHandler) JoinOrCreateGroup(c *gin.Context) {
	var req struct {
		CampaignID string `json:"campaignId"`
		GroupID    string `json:"groupId"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.catalog.JoinOrCreateGroup(u, d, req.CampaignID, req.GroupID)
	})
}

func (h *CatalogHandler) GetBenefit(c *gin.Context) {
	res, err := h.catalog.GetBenefit()
	Respond(c, res, err)
}
