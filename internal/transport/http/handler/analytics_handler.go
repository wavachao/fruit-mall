package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/service"
)

type AnalyticsHandler struct {
	analytics *service.AnalyticsService
}

func NewAnalyticsHandler(analytics *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{analytics: analytics}
}

func (h *AnalyticsHandler) Overview(c *gin.Context) {
	res, err := h.analytics.Overview(c.Query("month"))
	Respond(c, res, err)
}

func (h *AnalyticsHandler) Replenishment(c *gin.Context) {
	targetDays, _ := strconv.Atoi(c.DefaultQuery("days", "15"))
	res, err := h.analytics.Replenishment(c.Query("filter"), c.Query("sort"), targetDays)
	Respond(c, res, err)
}

func (h *AnalyticsHandler) SaveActualProfit(c *gin.Context) {
	var req domain.ActualProfitPayload
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.analytics.SaveActualProfit(req)
	Respond(c, res, err)
}

func (h *AnalyticsHandler) QuickRestock(c *gin.Context) {
	var req domain.QuickRestockPayload
	if err := DecodeJSON(c, &req); err != nil {
		Respond(c, nil, err)
		return
	}
	res, err := h.analytics.QuickRestock(req)
	Respond(c, res, err)
}
