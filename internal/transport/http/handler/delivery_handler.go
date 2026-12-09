package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/middleware"
)

type DeliveryHandler struct {
	delivery    *service.DeliveryService
	catalogOnly bool
}

func NewDeliveryHandler(delivery *service.DeliveryService, catalogOnly bool) *DeliveryHandler {
	return &DeliveryHandler{delivery: delivery, catalogOnly: catalogOnly}
}

func (h *DeliveryHandler) PublicCouriers(c *gin.Context) {
	caps := h.delivery.Capabilities()
	c.JSON(http.StatusOK, gin.H{
		"couriers":        caps.Couriers,
		"instantProviders": caps.WeChatInstantProviders,
		"distanceEngine":  caps.DistanceEngine,
	})
}

func (h *DeliveryHandler) AdminCapabilities(c *gin.Context) {
	c.JSON(http.StatusOK, h.delivery.Capabilities())
}

func (h *DeliveryHandler) CustomerTrack(c *gin.Context) {
	if h.catalogOnly {
		Respond(c, nil, domain.ErrForbidden("当前仅开放商品展示和咨询"))
		return
	}
	uid := c.GetString(middleware.ContextCustomerID)
	if uid == "" {
		Respond(c, nil, domain.ErrUnauthorized("请重新登录"))
		return
	}
	force := c.Query("refresh") == "1"
	view, err := h.delivery.QueryTrack(c.Request.Context(), c.Param("id"), uid, false, force)
	Respond(c, view, err)
}

func (h *DeliveryHandler) AdminTrack(c *gin.Context) {
	force := c.Query("refresh") == "1"
	view, err := h.delivery.QueryTrack(c.Request.Context(), c.Param("id"), "", true, force)
	Respond(c, view, err)
}

func (h *DeliveryHandler) AdminPreQuoteInstant(c *gin.Context) {
	var req struct {
		DeliveryID string `json:"deliveryId"`
	}
	_ = DecodeJSON(c, &req)
	res, err := h.delivery.PreQuoteInstant(c.Request.Context(), c.Param("id"), req.DeliveryID)
	Respond(c, res, err)
}

// WeChatInstantCallbackVerify responds to WeChat Server URL verification (GET echostr).
func (h *DeliveryHandler) WeChatInstantCallbackVerify(c *gin.Context) {
	sig := c.Query("signature")
	ts := c.Query("timestamp")
	nonce := c.Query("nonce")
	echostr := c.Query("echostr")
	if echostr != "" && h.delivery.VerifyWeChatPush(sig, ts, nonce) {
		c.String(http.StatusOK, echostr)
		return
	}
	c.String(http.StatusForbidden, "invalid signature")
}

// WeChatInstantCallback receives real-time rider status callbacks from WeChat Instant Delivery.
func (h *DeliveryHandler) WeChatInstantCallback(c *gin.Context) {
	var payload service.WeChatInstantCallbackPayload
	if err := DecodeJSON(c, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"resultcode": -1, "resultmsg": "invalid payload"})
		return
	}
	err := h.delivery.HandleWeChatInstantCallback(
		payload,
		strings.TrimSpace(c.Query("signature")),
		strings.TrimSpace(c.Query("timestamp")),
		strings.TrimSpace(c.Query("nonce")),
	)
	if err != nil {
		var appErr domain.AppError
		if errors.As(err, &appErr) {
			c.JSON(appErr.Status, gin.H{"resultcode": -1, "resultmsg": appErr.Msg})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"resultcode": -1, "resultmsg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"resultcode": 0, "resultmsg": "ok"})
}
