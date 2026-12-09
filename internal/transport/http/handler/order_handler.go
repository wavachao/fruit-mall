package handler

import (
	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
)

type OrderHandler struct {
	orders      *service.OrderService
	store       repository.Store
	catalogOnly bool
}

func NewOrderHandler(orders *service.OrderService, store repository.Store, catalogOnly bool) *OrderHandler {
	return &OrderHandler{orders: orders, store: store, catalogOnly: catalogOnly}
}

func (h *OrderHandler) Quote(c *gin.Context) {
	var req domain.OrderRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.Quote(u, d, req)
	})
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req domain.OrderRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.Create(u, d, req)
	})
}

func (h *OrderHandler) List(c *gin.Context) {
	status := c.Query("status")
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.ListCustomerOrders(u, d, status), nil
	})
}

func (h *OrderHandler) Get(c *gin.Context) {
	id := c.Param("id")
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.GetCustomerOrder(u, d, id)
	})
}

func (h *OrderHandler) Action(c *gin.Context) {
	id := c.Param("id")
	action := c.Param("action")
	var reason string
	if action == "refund" {
		var req struct {
			Reason string `json:"reason"`
		}
		if err := DecodeJSON(c, &req); err != nil {
			Respond(c, nil, err)
			return
		}
		reason = req.Reason
	}
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.CustomerAction(u, d, id, action, reason)
	})
}

func (h *OrderHandler) StaffList(c *gin.Context) {
	res, err := h.orders.StaffListOrders(c.Query("status"))
	Respond(c, res, err)
}

func (h *OrderHandler) StaffAction(c *gin.Context) {
	id := c.Param("id")
	action := c.Param("action")
	var tracking string
	if action == "ship" {
		var req struct {
			Tracking string `json:"tracking"`
		}
		if err := DecodeJSON(c, &req); err != nil {
			Respond(c, nil, err)
			return
		}
		tracking = req.Tracking
	}
	res, err := h.orders.StaffAction(id, action, tracking)
	Respond(c, res, err)
}
