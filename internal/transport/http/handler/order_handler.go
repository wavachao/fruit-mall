package handler

import (
	"slices"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/middleware"
)

type OrderHandler struct {
	orders      *service.OrderService
	delivery    *service.DeliveryService
	store       repository.Store
	catalogOnly bool
}

func NewOrderHandler(orders *service.OrderService, delivery *service.DeliveryService, store repository.Store, catalogOnly bool) *OrderHandler {
	return &OrderHandler{orders: orders, delivery: delivery, store: store, catalogOnly: catalogOnly}
}

func (h *OrderHandler) resolveQuoteMeta(c *gin.Context, req domain.OrderRequest) service.QuoteMeta {
	if h.delivery == nil || req.Kind != "goods" || req.DeliveryMethod != domain.DeliveryLocal || req.AddressID == "" {
		return service.QuoteMeta{}
	}
	uid := c.GetString(middleware.ContextCustomerID)
	if uid == "" {
		return service.QuoteMeta{}
	}
	var (
		st   domain.StoreProfile
		addr domain.Address
		ok   bool
	)
	_, _ = h.store.Run(false, func(d *repository.StoreData) (any, error) {
		u := d.Users[uid]
		if u == nil {
			return nil, nil
		}
		idx := slices.IndexFunc(u.Addresses, func(a domain.Address) bool { return a.ID == req.AddressID })
		if idx >= 0 {
			addr = u.Addresses[idx]
			st = d.Store
			ok = true
		}
		return nil, nil
	})
	if !ok {
		return service.QuoteMeta{}
	}
	distM, distSrc, lat, lng := h.delivery.ResolveDistance(c.Request.Context(), st, addr)
	return service.QuoteMeta{
		DistanceM:      distM,
		DistanceSource: distSrc,
		AddrLat:        lat,
		AddrLng:        lng,
	}
}

func (h *OrderHandler) Quote(c *gin.Context) {
	var req domain.OrderRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	meta := h.resolveQuoteMeta(c, req)
	RunCustomerTx(c, h.store, h.catalogOnly, false, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.QuoteWithMeta(u, d, req, meta)
	})
}

func (h *OrderHandler) Create(c *gin.Context) {
	var req domain.OrderRequest
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	meta := h.resolveQuoteMeta(c, req)
	RunCustomerTx(c, h.store, h.catalogOnly, true, func(u *domain.User, d *repository.StoreData) (any, error) {
		return h.orders.CreateWithMeta(u, d, req, meta)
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
	switch action {
	case "ship":
		var req domain.ShipOrderRequest
		if err := DecodeJSON(c, &req); err != nil {
			Respond(c, nil, err)
			return
		}
		if h.delivery != nil {
			res, err := h.delivery.ShipOrder(c.Request.Context(), id, req)
			Respond(c, res, err)
			return
		}
		res, err := h.orders.StaffAction(id, action, req.Tracking)
		Respond(c, res, err)
		return
	case "deliver":
		var req domain.DeliverOrderRequest
		_ = DecodeJSON(c, &req)
		if h.delivery == nil {
			Respond(c, nil, domain.ErrUnavailable("配送服务不可用"))
			return
		}
		res, err := h.delivery.MarkLocalDelivered(id, req.Note)
		Respond(c, res, err)
		return
	case "verify-pickup":
		var req domain.VerifyPickupRequest
		if err := DecodeJSON(c, &req); err != nil {
			Respond(c, nil, err)
			return
		}
		if h.delivery == nil {
			Respond(c, nil, domain.ErrUnavailable("配送服务不可用"))
			return
		}
		res, err := h.delivery.VerifyPickup(id, req.PickupCode)
		Respond(c, res, err)
		return
	case "cancel-delivery":
		var req struct {
			Reason string `json:"reason"`
		}
		_ = DecodeJSON(c, &req)
		if h.delivery == nil {
			Respond(c, nil, domain.ErrUnavailable("配送服务不可用"))
			return
		}
		res, err := h.delivery.CancelInstantDispatch(c.Request.Context(), id, req.Reason)
		Respond(c, res, err)
		return
	default:
		res, err := h.orders.StaffAction(id, action, "")
		Respond(c, res, err)
	}
}
