package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/service"
)

type AdminHandler struct {
	admin *service.AdminService
	media *service.MediaService
}

func NewAdminHandler(admin *service.AdminService, media *service.MediaService) *AdminHandler {
	return &AdminHandler{admin: admin, media: media}
}

func (h *AdminHandler) Stats(c *gin.Context) {
	res, err := h.admin.Stats()
	Respond(c, res, err)
}

func (h *AdminHandler) ListProducts(c *gin.Context) {
	res, err := h.admin.ListProducts()
	Respond(c, res, err)
}

func (h *AdminHandler) CreateProduct(c *gin.Context) {
	var req domain.ProductPayload
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.CreateProduct(req)
	Respond(c, res, err)
}

func (h *AdminHandler) UpdateProduct(c *gin.Context) {
	var req domain.ProductPayload
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.UpdateProduct(c.Param("id"), req)
	Respond(c, res, err)
}

func (h *AdminHandler) DeleteProduct(c *gin.Context) {
	res, err := h.admin.DeleteProduct(c.Param("id"))
	Respond(c, res, err)
}

func (h *AdminHandler) UploadImage(c *gin.Context) {
	res, err := DecodeUpload(c, h.media)
	Respond(c, res, err)
}

func (h *AdminHandler) ServeUpload(c *gin.Context) {
	full, ok := h.media.ResolveUploadPath(c.Param("name"))
	if !ok {
		c.Status(http.StatusNotFound)
		return
	}
	c.Header("Cache-Control", "public, max-age=86400")
	c.File(full)
}

func (h *AdminHandler) ListCategories(c *gin.Context) {
	res, err := h.admin.ListCategories()
	Respond(c, res, err)
}

func (h *AdminHandler) SaveCategory(c *gin.Context) {
	var req domain.Category
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.SaveCategory(req)
	Respond(c, res, err)
}

func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	res, err := h.admin.DeleteCategory(c.Param("id"))
	Respond(c, res, err)
}

func (h *AdminHandler) GetStore(c *gin.Context) {
	res, err := h.admin.GetStore()
	Respond(c, res, err)
}

func (h *AdminHandler) UpdateStore(c *gin.Context) {
	var req domain.StoreProfile
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.UpdateStore(req)
	Respond(c, res, err)
}

func (h *AdminHandler) ListPresets(c *gin.Context) {
	Respond(c, h.admin.ListPresets(), nil)
}

func (h *AdminHandler) ApplyPreset(c *gin.Context) {
	var req domain.ApplyPresetRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.ApplyPreset(req)
	Respond(c, res, err)
}

func (h *AdminHandler) ListCampaigns(c *gin.Context) {
	res, err := h.admin.ListCampaigns()
	Respond(c, res, err)
}

func (h *AdminHandler) SaveCampaign(c *gin.Context) {
	var req domain.Campaign
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.SaveCampaign(req)
	Respond(c, res, err)
}

func (h *AdminHandler) DeleteCampaign(c *gin.Context) {
	res, err := h.admin.DeleteCampaign(c.Param("id"))
	Respond(c, res, err)
}

func (h *AdminHandler) ListCoupons(c *gin.Context) {
	res, err := h.admin.ListCoupons()
	Respond(c, res, err)
}

func (h *AdminHandler) SaveCoupon(c *gin.Context) {
	var req domain.Reward
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.admin.SaveCoupon(req)
	Respond(c, res, err)
}

func (h *AdminHandler) DeleteCoupon(c *gin.Context) {
	res, err := h.admin.DeleteCoupon(c.Param("id"))
	Respond(c, res, err)
}

func (h *AdminHandler) ListInquiries(c *gin.Context) {
	res, err := h.admin.ListInquiries()
	Respond(c, res, err)
}

func (h *AdminHandler) ResolveInquiry(c *gin.Context) {
	res, err := h.admin.ResolveInquiry(c.Param("id"))
	Respond(c, res, err)
}
