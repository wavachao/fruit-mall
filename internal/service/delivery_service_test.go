package service

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"fruitmall/internal/domain"
)

func assertAppErrorStatus(t *testing.T, err error, wantStatus int) string {
	t.Helper()
	if err == nil {
		t.Fatalf("expected AppError with status %d, got nil", wantStatus)
	}
	var appErr domain.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected domain.AppError, got %T: %v", err, err)
	}
	if appErr.Status != wantStatus {
		t.Fatalf("expected HTTP status %d, got %d (%s)", wantStatus, appErr.Status, appErr.Msg)
	}
	return appErr.Msg
}

func TestValidateDeliverySlot(t *testing.T) {
	cfg := domain.DefaultDeliveryConfig()
	cfg.TimeSlots = append(cfg.TimeSlots, "今天 14:00-18:00")

	t1030 := time.Date(2026, 12, 9, 10, 30, 0, 0, domain.CSTZone)
	t1159 := time.Date(2026, 12, 9, 11, 59, 0, 0, domain.CSTZone)
	t1200 := time.Date(2026, 12, 9, 12, 0, 0, 0, domain.CSTZone)
	t1700 := time.Date(2026, 12, 9, 17, 0, 0, 0, domain.CSTZone)
	t1800 := time.Date(2026, 12, 9, 18, 0, 0, 0, domain.CSTZone)
	t2300 := time.Date(2026, 12, 9, 23, 0, 0, 0, domain.CSTZone)

	// Empty slot is optional and allowed.
	if err := domain.ValidateDeliverySlot(cfg, "   ", t2300); err != nil {
		t.Fatalf("empty slot should be accepted, got %v", err)
	}

	// Unconfigured slot text is rejected with 400.
	assertAppErrorStatus(t, domain.ValidateDeliverySlot(cfg, "今日凌晨 03:00–05:00", t1030), http.StatusBadRequest)

	// Same-day morning slot: accepted before end time (10:30, 11:59), rejected at/after end time (12:00, 17:00).
	if err := domain.ValidateDeliverySlot(cfg, "今日上午 09:00–12:00", t1030); err != nil {
		t.Fatalf("expected 09:00-12:00 accepted at 10:30 CST, got %v", err)
	}
	if err := domain.ValidateDeliverySlot(cfg, "今日上午 09:00–12:00", t1159); err != nil {
		t.Fatalf("expected 09:00-12:00 accepted at 11:59 CST, got %v", err)
	}
	assertAppErrorStatus(t, domain.ValidateDeliverySlot(cfg, "今日上午 09:00–12:00", t1200), http.StatusConflict)
	assertAppErrorStatus(t, domain.ValidateDeliverySlot(cfg, "今日上午 09:00–12:00", t1700), http.StatusConflict)

	// Alternate "今天" phrasing with ASCII hyphen.
	if err := domain.ValidateDeliverySlot(cfg, "今天 14:00-18:00", t1700); err != nil {
		t.Fatalf("expected 今天 14:00-18:00 accepted at 17:00 CST, got %v", err)
	}
	assertAppErrorStatus(t, domain.ValidateDeliverySlot(cfg, "今天 14:00-18:00", t1800), http.StatusConflict)

	// Tomorrow and ASAP slots remain accepted even at 23:00 CST.
	if err := domain.ValidateDeliverySlot(cfg, "明日上午 09:00–12:00", t2300); err != nil {
		t.Fatalf("expected tomorrow slot accepted at 23:00 CST, got %v", err)
	}
	if err := domain.ValidateDeliverySlot(cfg, "尽快送达（约 30–60 分钟）", t2300); err != nil {
		t.Fatalf("expected ASAP slot accepted at 23:00 CST, got %v", err)
	}

	// Verify UTC input is converted to CST properly (04:00 UTC == 12:00 CST -> expired).
	t1200UTC := time.Date(2026, 12, 9, 4, 0, 0, 0, time.UTC)
	assertAppErrorStatus(t, domain.ValidateDeliverySlot(cfg, "今日上午 09:00–12:00", t1200UTC), http.StatusConflict)
}

func TestNormalizeDeliveryConfigPickupNote(t *testing.T) {
	def := domain.DefaultDeliveryConfig()
	if def.PickupNote != "到店后请向店员出示订单中的 6 位自提核销码" {
		t.Fatalf("unexpected default PickupNote: %q", def.PickupNote)
	}
	legacy := domain.DeliveryConfig{
		Configured:    true,
		PickupEnabled: true,
		PickupNote:    "凭 6 位取货码或下单手机号到门店前台核销取货",
	}
	norm := domain.NormalizeDeliveryConfig(legacy)
	if norm.PickupNote != def.PickupNote {
		t.Fatalf("expected legacy PickupNote to migrate to %q, got %q", def.PickupNote, norm.PickupNote)
	}
	custom := domain.DeliveryConfig{
		Configured:    true,
		PickupEnabled: true,
		PickupNote:    "到前台报 6 位取货码即可",
	}
	if got := domain.NormalizeDeliveryConfig(custom).PickupNote; got != custom.PickupNote {
		t.Fatalf("expected custom PickupNote preserved, got %q", got)
	}
}

func TestCalculateFreightWithDistanceAndDynamicHints(t *testing.T) {
	baseCfg := domain.DefaultDeliveryConfig()
	baseCfg.LocalMaxRadiusKM = 5
	baseCfg.LocalBaseDistanceKM = 3
	baseCfg.LocalBaseFee = 500
	baseCfg.LocalExtraFeePerKM = 200
	baseCfg.LocalFreeThreshold = 9900
	baseCfg.LocalMinOrder = 2900

	// 1. Unknown distance rejected with 409 when LocalMaxRadiusKM > 0.
	msg := assertAppErrorStatus(t, func() error {
		_, err := CalculateFreightWithDistance(baseCfg, domain.DeliveryLocal, 3990, 0, false)
		return err
	}(), http.StatusConflict)
	if !strings.Contains(msg, "5.0 km") || !strings.Contains(msg, "全国快递或到店自提") {
		t.Fatalf("unexpected unknown-distance message: %q", msg)
	}

	// CalculateFreight(distanceM=0) treats 0 as unknown distance as well.
	assertAppErrorStatus(t, func() error {
		_, err := CalculateFreight(baseCfg, domain.DeliveryLocal, 3990, 0)
		return err
	}(), http.StatusConflict)

	// 2. Known 0m distance (same location as store) is accepted with base fee.
	fee, err := CalculateFreightWithDistance(baseCfg, domain.DeliveryLocal, 3990, 0, true)
	if err != nil || fee != 500 {
		t.Fatalf("expected known 0m distance accepted with 500 fen fee, got fee=%d err=%v", fee, err)
	}

	// 3. Unlimited radius (LocalMaxRadiusKM == 0) allows unknown distance.
	unlimited := baseCfg
	unlimited.LocalMaxRadiusKM = 0
	fee, err = CalculateFreightWithDistance(unlimited, domain.DeliveryLocal, 3990, 0, false)
	if err != nil || fee != 500 {
		t.Fatalf("expected unlimited radius to accept unknown distance, got fee=%d err=%v", fee, err)
	}

	// 4. Dynamic hints for both out-of-range and unknown-distance across ExpressEnabled/PickupEnabled combinations.
	cases := []struct {
		name           string
		expressEnabled bool
		pickupEnabled  bool
		wantContain    string
		wantNotContain []string
	}{
		{
			name:           "both enabled",
			expressEnabled: true,
			pickupEnabled:  true,
			wantContain:    "请在下方改选全国快递或到店自提",
		},
		{
			name:           "express only",
			expressEnabled: true,
			pickupEnabled:  false,
			wantContain:    "请在下方改选全国快递",
			wantNotContain: []string{"到店自提"},
		},
		{
			name:           "pickup only",
			expressEnabled: false,
			pickupEnabled:  true,
			wantContain:    "请在下方改选到店自提",
			wantNotContain: []string{"全国快递"},
		},
		{
			name:           "neither enabled",
			expressEnabled: false,
			pickupEnabled:  false,
			wantContain:    "当前暂无其他可用配送方式",
			wantNotContain: []string{"全国快递", "到店自提"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := baseCfg
			cfg.ExpressEnabled = tc.expressEnabled
			cfg.PickupEnabled = tc.pickupEnabled

			// Out of range (7.5 km > 5.0 km)
			_, err := CalculateFreightWithDistance(cfg, domain.DeliveryLocal, 3990, 7500, true)
			outMsg := assertAppErrorStatus(t, err, http.StatusConflict)
			if !strings.Contains(outMsg, "7.5 km") || !strings.Contains(outMsg, "5.0 km") || !strings.Contains(outMsg, tc.wantContain) {
				t.Fatalf("out-of-range message %q missing expected %q", outMsg, tc.wantContain)
			}
			for _, bad := range tc.wantNotContain {
				if strings.Contains(outMsg, bad) {
					t.Fatalf("out-of-range message %q should not contain %q", outMsg, bad)
				}
			}

			// Unknown distance
			_, err = CalculateFreightWithDistance(cfg, domain.DeliveryLocal, 3990, 0, false)
			unkMsg := assertAppErrorStatus(t, err, http.StatusConflict)
			if !strings.Contains(unkMsg, "5.0 km") || !strings.Contains(unkMsg, tc.wantContain) {
				t.Fatalf("unknown-distance message %q missing expected %q", unkMsg, tc.wantContain)
			}
			for _, bad := range tc.wantNotContain {
				if strings.Contains(unkMsg, bad) {
					t.Fatalf("unknown-distance message %q should not contain %q", unkMsg, bad)
				}
			}
		})
	}
}
