package service

import (
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

// AnalyticsService computes merchant BI overview (图 1) and smart replenishment reports (图 2).
// Full computation logic is implemented on the feat/admin-analytics worktree.
type AnalyticsService struct {
	store repository.Store
	nowFn func() time.Time
}

func NewAnalyticsService(store repository.Store) *AnalyticsService {
	return &AnalyticsService{store: store, nowFn: time.Now}
}

func (s *AnalyticsService) Overview(month string) (domain.AnalyticsOverview, error) {
	now := s.nowFn().In(domain.CSTZone)
	if month == "" {
		month = now.Format("2006-01")
	}
	return domain.AnalyticsOverview{
		Month:           month,
		AvailableMonths: []string{month},
		SyncedAt:        now.Format("15:04:05"),
		WeeklyAvgBars:   []domain.WeekdayBar{},
		EightWeekTrend:  []domain.WeeklyTrendPoint{},
		CategoryShares:  []domain.CategoryShare{},
		TopProducts:     []domain.TopProductStat{},
	}, nil
}

func (s *AnalyticsService) Replenishment(filter, sortBy string, targetDays int) (domain.ReplenishmentReport, error) {
	if targetDays <= 0 {
		targetDays = 15
	}
	return domain.ReplenishmentReport{
		TargetDays: targetDays,
		Items:      []domain.ReplenishmentItem{},
	}, nil
}

func (s *AnalyticsService) SaveActualProfit(req domain.ActualProfitPayload) (map[string]any, error) {
	return map[string]any{"ok": true, "month": req.Month}, nil
}

func (s *AnalyticsService) QuickRestock(req domain.QuickRestockPayload) (map[string]any, error) {
	return map[string]any{"ok": true, "skuId": req.SKUID}, nil
}
