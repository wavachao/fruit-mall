package handler

import (
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/middleware"
)

type CustomerHandler struct {
	customer    *service.CustomerService
	delivery    *service.DeliveryService
	media       *service.MediaService
	limiter     *security.Limiter
	store       repository.Store
	catalogOnly bool
}

func NewCustomerHandler(customer *service.CustomerService, delivery *service.DeliveryService, media *service.MediaService, limiter *security.Limiter, store repository.Store, catalogOnly bool) *CustomerHandler {
	return &CustomerHandler{customer: customer, delivery: delivery, media: media, limiter: limiter, store: store, catalogOnly: catalogOnly}
}

func (h *CustomerHandler) Me(c *gin.Context) {
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return service.BuildUserView(u, d), nil
	})
}

func (h *CustomerHandler) UpdateProfile(c *gin.Context) {
	var req struct {
		Name   *string `json:"name"`
		Avatar *string `json:"avatar"`
		Follow *bool   `json:"follow"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.UpdateProfile(u, d, req.Name, req.Avatar, req.Follow)
	})
}

func (h *CustomerHandler) RecordHistory(c *gin.Context) {
	pid := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.RecordHistory(u, d, pid)
	})
}

func (h *CustomerHandler) ToggleFavorite(c *gin.Context) {
	pid := c.Param("id")
	var req struct {
		Selected bool `json:"selected"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.ToggleFavorite(u, d, pid, req.Selected)
	})
}

func (h *CustomerHandler) CheckIn(c *gin.Context) {
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.CheckIn(u, d), nil
	})
}

func (h *CustomerHandler) ClaimCoupon(c *gin.Context) {
	var req struct {
		ID string `json:"id"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.ClaimCoupon(u, d, req.ID)
	})
}

func (h *CustomerHandler) Draw(c *gin.Context) {
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.Draw(u, d)
	})
}

func (h *CustomerHandler) EditAddress(c *gin.Context) {
	var req domain.Address
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	key := c.Param("id")
	if key != "new" {
		uid := c.GetString(middleware.ContextCustomerID)
		_, _ = h.store.Run(false, func(d *repository.StoreData) (any, error) {
			if u := d.Users[uid]; u != nil {
				if idx := slices.IndexFunc(u.Addresses, func(a domain.Address) bool { return a.ID == key }); idx >= 0 {
					prev := u.Addresses[idx]
					textChanged := strings.TrimSpace(prev.Region) != strings.TrimSpace(req.Region) ||
						strings.TrimSpace(prev.Detail) != strings.TrimSpace(req.Detail)
					if textChanged && prev.Latitude == req.Latitude && prev.Longitude == req.Longitude {
						req.Latitude, req.Longitude = 0, 0
					} else if !textChanged && req.Latitude == 0 && req.Longitude == 0 && (prev.Latitude != 0 || prev.Longitude != 0) {
						req.Latitude, req.Longitude = prev.Latitude, prev.Longitude
					}
				}
			}
			return nil, nil
		})
	}
	if h.delivery != nil {
		req = h.delivery.EnrichAddressCoordinates(c.Request.Context(), req)
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, _ *repository.StoreData) (any, error) {
		return h.customer.EditAddress(u, key, req)
	})
}

func (h *CustomerHandler) DeleteAddress(c *gin.Context) {
	key := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, _ *repository.StoreData) (any, error) {
		return h.customer.DeleteAddress(u, key), nil
	})
}

func (h *CustomerHandler) ListCart(c *gin.Context) {
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return service.CartLines(u, d), nil
	})
}

func (h *CustomerHandler) EditCart(c *gin.Context) {
	var req struct {
		Qty   *int `json:"qty"`
		Delta *int `json:"delta"`
	}
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	skuID := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.EditCart(u, d, skuID, req.Qty, req.Delta)
	})
}

func (h *CustomerHandler) SaveInquiry(c *gin.Context) {
	var req domain.Inquiry
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	if h.catalogOnly {
		res, err := h.customer.PublicInquiry(req)
		Respond(c, res, err)
		return
	}
	RunCustomerTx(c, h.store, false, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.customer.SaveInquiry(u, d, req)
	})
}

// CustomerUploadImage allows authenticated customers to upload review photos safely.
func (h *CustomerHandler) CustomerUploadImage(c *gin.Context) {
	if h.catalogOnly {
		Respond(c, nil, domain.ErrForbidden("当前仅开放商品展示和咨询"))
		return
	}
	uid := c.GetString(middleware.ContextCustomerID)
	if uid == "" {
		Respond(c, nil, domain.ErrUnauthorized("请重新登录"))
		return
	}
	if !h.limiter.Allow("cust-upload:user:"+uid, 30, 15*time.Minute) {
		Respond(c, nil, domain.ErrRateLimit("图片上传过于频繁，请稍后再试"))
		return
	}
	if !h.limiter.Allow(security.ClientKey(c.Request, "cust-upload-ip"), 300, 15*time.Minute) {
		Respond(c, nil, domain.ErrRateLimit("图片上传过于频繁，请稍后再试"))
		return
	}
	res, err := DecodeUpload(c, h.media)
	Respond(c, res, err)
}
