package service

import (
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
)

var analyticsMonthRegex = regexp.MustCompile(`^\d{4}-\d{2}$`)

// AnalyticsService computes merchant BI overview (图 1) and smart replenishment reports (图 2).
type AnalyticsService struct {
	store repository.Store
	nowFn func() time.Time
}

func NewAnalyticsService(store repository.Store) *AnalyticsService {
	return &AnalyticsService{store: store, nowFn: time.Now}
}

func parseAnalyticsMonth(raw string) (string, error) {
	m := strings.TrimSpace(raw)
	if !analyticsMonthRegex.MatchString(m) {
		return "", domain.ErrInvalid("月份格式应为 YYYY-MM")
	}
	if _, err := time.Parse("2006-01", m); err != nil {
		return "", domain.ErrInvalid("月份格式无效")
	}
	return m, nil
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func cstStartOfDay(t time.Time) time.Time {
	c := t.In(domain.CSTZone)
	return time.Date(c.Year(), c.Month(), c.Day(), 0, 0, 0, 0, domain.CSTZone)
}

func cstMondayOfWeek(t time.Time) time.Time {
	day := cstStartOfDay(t)
	offset := (int(day.Weekday()) + 6) % 7 // Mon=0 .. Sun=6
	return day.AddDate(0, 0, -offset)
}

type orderLineAnalysis struct {
	productID   string
	productName string
	image       string
	categoryID  string
	qty         int
	revenue     int
	cogs        int
}

func analyzeOrder(
	o *domain.Order,
	prodByID map[string]domain.Product,
	skuProd map[string]domain.Product,
	skuByID map[string]domain.SKU,
	fallbackCostRatio float64,
) (profit int, usedFallback bool, lines []orderLineAnalysis) {
	if o.Kind == "pass" {
		p := int(math.Round(float64(o.Total) * 0.30))
		if p < 0 {
			p = 0
		}
		return p, false, nil
	}

	netGoodsRev := o.Total - o.Freight
	if netGoodsRev < 0 {
		netGoodsRev = 0
	}

	rawGross := make([]int, len(o.Items))
	totalGross := 0
	for i, line := range o.Items {
		g := line.Price * line.Qty
		if g < 0 {
			g = 0
		}
		rawGross[i] = g
		totalGross += g
	}

	lines = make([]orderLineAnalysis, 0, len(o.Items))
	totalCOGS := 0
	allocated := 0

	for i, line := range o.Items {
		prod, hasProd := skuProd[line.SKU]
		if !hasProd && line.ProductID != "" {
			prod, hasProd = prodByID[line.ProductID]
		}
		catID := strings.TrimSpace(line.Category)
		if catID == "" && hasProd {
			catID = prod.Category
		}
		if catID == "" {
			catID = "other"
		}
		pid := strings.TrimSpace(line.ProductID)
		if pid == "" && hasProd {
			pid = prod.ID
		}
		if pid == "" {
			pid = line.SKU
		}
		pName := strings.TrimSpace(line.Name)
		if pName == "" && hasProd {
			pName = prod.Name
		}
		img := strings.TrimSpace(line.Image)
		if img == "" && hasProd {
			img = prod.Image
		}

		unitCost := line.CostPrice
		if unitCost <= 0 {
			if sk, ok := skuByID[line.SKU]; ok && sk.CostPrice > 0 {
				unitCost = sk.CostPrice
			}
		}
		if unitCost <= 0 {
			unitCost = int(math.Round(float64(line.Price) * fallbackCostRatio))
			usedFallback = true
		}
		lineCOGS := unitCost * line.Qty
		totalCOGS += lineCOGS

		lineRev := 0
		if totalGross > 0 && netGoodsRev > 0 {
			if i == len(o.Items)-1 {
				lineRev = netGoodsRev - allocated
				if lineRev < 0 {
					lineRev = 0
				}
			} else {
				lineRev = int(math.Round(float64(rawGross[i]) * float64(netGoodsRev) / float64(totalGross)))
				allocated += lineRev
			}
		}

		lines = append(lines, orderLineAnalysis{
			productID:   pid,
			productName: pName,
			image:       img,
			categoryID:  catID,
			qty:         line.Qty,
			revenue:     lineRev,
			cogs:        lineCOGS,
		})
	}

	profit = netGoodsRev - totalCOGS
	if profit < 0 {
		profit = 0
	}
	return profit, usedFallback, lines
}

func (s *AnalyticsService) Overview(month string) (domain.AnalyticsOverview, error) {
	now := s.nowFn().In(domain.CSTZone)
	selectedMonth := strings.TrimSpace(month)
	if selectedMonth == "" {
		selectedMonth = now.Format("2006-01")
	} else {
		parsed, err := parseAnalyticsMonth(selectedMonth)
		if err != nil {
			return domain.AnalyticsOverview{}, err
		}
		selectedMonth = parsed
	}

	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
		fallbackCostRatio := float64(100-sf.AnalyticsDefaults.DefaultMarginPct) / 100.0
		catNames := make(map[string]string, len(d.Categories))
		for _, c := range d.Categories {
			catNames[c.ID] = c.Name
		}
		prodByID := make(map[string]domain.Product, len(d.Products))
		skuProd := make(map[string]domain.Product, len(d.Products)*2)
		skuByID := make(map[string]domain.SKU, len(d.Products)*2)
		for _, p := range d.Products {
			prodByID[p.ID] = p
			for _, sk := range p.SKUs {
				skuProd[sk.ID] = p
				skuByID[sk.ID] = sk
			}
		}
		reviewStats := d.ProductReviewStats()

		// Build selectable months: recent 6 months + selectedMonth + any order / manual profit months.
		monthSet := map[string]bool{selectedMonth: true}
		firstOfCurMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, domain.CSTZone)
		for i := 0; i < 6; i++ {
			monthSet[firstOfCurMonth.AddDate(0, -i, 0).Format("2006-01")] = true
		}
		for mKey := range d.MonthlyNetProfit {
			if analyticsMonthRegex.MatchString(mKey) {
				monthSet[mKey] = true
			}
		}

		todayStart := cstStartOfDay(now)
		todayStr := todayStart.Format("2006-01-02")
		thisMon := cstMondayOfWeek(now)
		nextMon := thisMon.AddDate(0, 0, 7)
		lastMon := thisMon.AddDate(0, 0, -7)
		fourWeekStart := todayStart.AddDate(0, 0, -27)
		fourWeekEnd := todayStart.AddDate(0, 0, 1)

		// Prepare 8-week trend buckets (oldest -> current week).
		eightWeeks := make([]domain.WeeklyTrendPoint, 8)
		weekStarts := make([]time.Time, 8)
		for i := 0; i < 8; i++ {
			wStart := thisMon.AddDate(0, 0, -7*(7-i))
			weekStarts[i] = wStart
			eightWeeks[i] = domain.WeeklyTrendPoint{
				WeekLabel: wStart.Format("01/02"),
				StartDate: wStart.Format("2006-01-02"),
				EndDate:   wStart.AddDate(0, 0, 6).Format("2006-01-02"),
			}
		}
		eightWeekStart := weekStarts[0]

		var out domain.AnalyticsOverview
		out.Month = selectedMonth
		out.SyncedAt = now.Format("15:04:05")
		out.UserCount = len(d.Users)

		if val, ok := d.MonthlyNetProfit[selectedMonth]; ok {
			v := val
			out.ActualNetProfit = &v
		}

		type catAgg struct {
			revenue int
			qty     int
		}
		type prodAgg struct {
			id       string
			name     string
			image    string
			category string
			soldQty  int
			revenue  int
			profit   int
		}
		monthCats := map[string]*catAgg{}
		monthProds := map[string]*prodAgg{}
		todayCats := map[string]int{}
		var weekdaySums [7]int
		monthRefundedCount := 0

		for _, o := range d.Orders {
			if o == nil {
				continue
			}
			oCST := o.CreatedAt.In(domain.CSTZone)
			oMonth := oCST.Format("2006-01")
			monthSet[oMonth] = true

			if o.Status == domain.OrderPaid {
				out.PendingShip++
			}
			if o.Status == domain.OrderRefunding {
				out.RefundCount++
			}

			if oMonth == selectedMonth && o.Status == domain.OrderRefunded {
				out.MonthlyRefundAmount += o.Total
				monthRefundedCount++
			}

			if !domain.IsPaidRevenueStatus(o.Status) {
				continue
			}

			orderProfit, usedFallback, lineItems := analyzeOrder(o, prodByID, skuProd, skuByID, fallbackCostRatio)

			// Selected month metrics.
			if oMonth == selectedMonth {
				out.MonthlyRevenue += o.Total
				out.MonthlyOrderCount++
				out.EstimatedNetProfit += orderProfit
				if usedFallback {
					out.ProfitEstimatedByMargin = true
				}
				switch {
				case o.Kind == "pass":
					out.Channel.PassRevenue += o.Total
				case o.CampaignID != "":
					out.Channel.CampaignRevenue += o.Total
				default:
					out.Channel.StandardRevenue += o.Total
				}

				for _, ln := range lineItems {
					ca := monthCats[ln.categoryID]
					if ca == nil {
						ca = &catAgg{}
						monthCats[ln.categoryID] = ca
					}
					ca.revenue += ln.revenue
					ca.qty += ln.qty

					pa := monthProds[ln.productID]
					if pa == nil {
						pa = &prodAgg{
							id:       ln.productID,
							name:     ln.productName,
							image:    ln.image,
							category: ln.categoryID,
						}
						monthProds[ln.productID] = pa
					}
					pa.soldQty += ln.qty
					pa.revenue += ln.revenue
					lineProfit := ln.revenue - ln.cogs
					if lineProfit > 0 {
						pa.profit += lineProfit
					}
				}
			}

			// Today metrics (always CST today).
			if oCST.Format("2006-01-02") == todayStr {
				out.TodayRevenue += o.Total
				out.TodayOrders++
				out.TodayEstimatedProfit += orderProfit
				for _, ln := range lineItems {
					todayCats[ln.categoryID] += ln.revenue
				}
			}

			// Week-over-week metrics.
			if !oCST.Before(thisMon) && oCST.Before(nextMon) {
				out.ThisWeekRevenue += o.Total
			} else if !oCST.Before(lastMon) && oCST.Before(thisMon) {
				out.LastWeekRevenue += o.Total
			}

			// Past 4 weeks (28 days ending today CST) weekday distribution.
			if !oCST.Before(fourWeekStart) && oCST.Before(fourWeekEnd) {
				wIdx := (int(oCST.Weekday()) + 6) % 7
				weekdaySums[wIdx] += o.Total
			}

			// Recent 8-week trend.
			if !oCST.Before(eightWeekStart) && oCST.Before(nextMon) {
				daysDiff := int(cstStartOfDay(oCST).Sub(eightWeekStart).Hours() / 24)
				bucket := daysDiff / 7
				if bucket >= 0 && bucket < 8 {
					eightWeeks[bucket].Revenue += o.Total
					eightWeeks[bucket].OrderCount++
					eightWeeks[bucket].Profit += orderProfit
				}
			}
		}

		// Finalize AvailableMonths descending.
		avail := make([]string, 0, len(monthSet))
		for mKey := range monthSet {
			avail = append(avail, mKey)
		}
		slices.SortFunc(avail, func(a, b string) int { return strings.Compare(b, a) })
		out.AvailableMonths = avail

		// Monthly AOV & refund rate.
		if out.MonthlyOrderCount > 0 {
			out.MonthlyAvgOrderValue = int(math.Round(float64(out.MonthlyRevenue) / float64(out.MonthlyOrderCount)))
		}
		if totalDenominator := out.MonthlyOrderCount + monthRefundedCount; totalDenominator > 0 {
			out.MonthlyRefundRate = round1(float64(monthRefundedCount) * 100 / float64(totalDenominator))
		}

		// Category shares.
		totalCatRev := 0
		for _, ca := range monthCats {
			totalCatRev += ca.revenue
		}
		shares := make([]domain.CategoryShare, 0, len(monthCats))
		for catID, ca := range monthCats {
			name := catNames[catID]
			if name == "" {
				if catID == "other" {
					name = "其他商品"
				} else {
					name = catID
				}
			}
			pct := 0.0
			if totalCatRev > 0 {
				pct = round1(float64(ca.revenue) * 100 / float64(totalCatRev))
			}
			shares = append(shares, domain.CategoryShare{
				CategoryID:   catID,
				CategoryName: name,
				Revenue:      ca.revenue,
				OrderQty:     ca.qty,
				SharePct:     pct,
			})
		}
		slices.SortFunc(shares, func(a, b domain.CategoryShare) int {
			if a.Revenue != b.Revenue {
				return b.Revenue - a.Revenue
			}
			if a.OrderQty != b.OrderQty {
				return b.OrderQty - a.OrderQty
			}
			return strings.Compare(a.CategoryID, b.CategoryID)
		})
		out.CategoryShares = shares
		topCatID := ""
		if len(shares) > 0 {
			topCatID = shares[0].CategoryID
			out.TopCategoryName = shares[0].CategoryName
			out.TopCategoryRevenue = shares[0].Revenue
			out.TopCategorySharePct = shares[0].SharePct
		}

		// Today top category revenue & share.
		totalTodayCatRev := 0
		bestTodayCatRev := 0
		for _, rev := range todayCats {
			totalTodayCatRev += rev
			if rev > bestTodayCatRev {
				bestTodayCatRev = rev
			}
		}
		if topCatID != "" && todayCats[topCatID] > 0 {
			out.TodayTopCategoryRevenue = todayCats[topCatID]
		} else {
			out.TodayTopCategoryRevenue = bestTodayCatRev
		}
		if totalTodayCatRev > 0 {
			out.TodayTopCategoryShare = round1(float64(out.TodayTopCategoryRevenue) * 100 / float64(totalTodayCatRev))
		}

		// Top 6 products.
		topProds := make([]domain.TopProductStat, 0, len(monthProds))
		for _, pa := range monthProds {
			ratingAvg := 0.0
			if rs, ok := reviewStats[pa.id]; ok && rs.Count > 0 {
				ratingAvg = round1(float64(rs.Sum) / float64(rs.Count))
			}
			topProds = append(topProds, domain.TopProductStat{
				ProductID:   pa.id,
				ProductName: pa.name,
				Image:       pa.image,
				Category:    pa.category,
				SoldQty:     pa.soldQty,
				Revenue:     pa.revenue,
				Profit:      pa.profit,
				RatingAvg:   ratingAvg,
			})
		}
		slices.SortFunc(topProds, func(a, b domain.TopProductStat) int {
			if a.Revenue != b.Revenue {
				return b.Revenue - a.Revenue
			}
			if a.SoldQty != b.SoldQty {
				return b.SoldQty - a.SoldQty
			}
			return strings.Compare(a.ProductID, b.ProductID)
		})
		if len(topProds) > 6 {
			topProds = topProds[:6]
		}
		out.TopProducts = topProds

		// Week-over-week percentage.
		if out.LastWeekRevenue > 0 {
			out.WeekOverWeekPct = round2(float64(out.ThisWeekRevenue-out.LastWeekRevenue) * 100 / float64(out.LastWeekRevenue))
		} else if out.ThisWeekRevenue > 0 {
			out.WeekOverWeekPct = 100
		}

		// WeeklyAvgBars (Mon..Sun over recent 28 days = 4 occurrences per weekday).
		weekdayLabels := [7]string{"一", "二", "三", "四", "五", "六", "日"}
		bars := make([]domain.WeekdayBar, 7)
		maxAvg := 0
		peakIdx := -1
		for i := 0; i < 7; i++ {
			avg := int(math.Round(float64(weekdaySums[i]) / 4.0))
			bars[i] = domain.WeekdayBar{
				Weekday:    i + 1,
				Label:      weekdayLabels[i],
				AvgRevenue: avg,
			}
			if avg > maxAvg {
				maxAvg = avg
				peakIdx = i
			}
		}
		if maxAvg > 0 {
			bars[peakIdx].IsPeak = true
			troughIdx := -1
			for i := 0; i < 7; i++ {
				bars[i].Ratio = round2(float64(bars[i].AvgRevenue) / float64(maxAvg))
				if bars[i].AvgRevenue > 0 {
					if troughIdx < 0 || bars[i].AvgRevenue < bars[troughIdx].AvgRevenue {
						troughIdx = i
					}
				}
			}
			if troughIdx >= 0 {
				bars[troughIdx].IsTrough = true
				out.TroughDayLabel = "周" + bars[troughIdx].Label
				out.TroughDayAvg = bars[troughIdx].AvgRevenue
			}
		} else {
			bars[0].IsTrough = true
			out.TroughDayLabel = "周" + bars[0].Label
			out.TroughDayAvg = 0
		}
		out.WeeklyAvgBars = bars
		out.EightWeekTrend = eightWeeks

		// Live operational counters for inquiries & reviews.
		for _, inq := range d.Inquiries {
			if !inq.Resolved {
				out.UnreadInquiries++
			}
		}
		visibleReviews := 0
		positiveReviews := 0
		for _, rev := range d.Reviews {
			if rev.Status == domain.ReviewStatusHidden {
				continue
			}
			visibleReviews++
			if rev.Rating >= 4 {
				positiveReviews++
			}
			if rev.Reply == nil {
				out.PendingReplyReviews++
			}
		}
		if visibleReviews > 0 {
			out.PositiveReviewRate = round1(float64(positiveReviews) * 100 / float64(visibleReviews))
		}

		return out, nil
	})
	if err != nil {
		return domain.AnalyticsOverview{}, err
	}
	return res.(domain.AnalyticsOverview), nil
}

func (s *AnalyticsService) SaveActualProfit(req domain.ActualProfitPayload) (map[string]any, error) {
	month, err := parseAnalyticsMonth(req.Month)
	if err != nil {
		return nil, err
	}
	if req.Amount != nil {
		if *req.Amount < -999999900 || *req.Amount > 999999900 {
			return nil, domain.ErrInvalid("净利金额超出允许范围")
		}
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		if d.MonthlyNetProfit == nil {
			d.MonthlyNetProfit = map[string]int{}
		}
		if req.Amount == nil {
			delete(d.MonthlyNetProfit, month)
			return map[string]any{"ok": true, "month": month, "actualNetProfit": nil}, nil
		}
		val := *req.Amount
		d.MonthlyNetProfit[month] = val
		return map[string]any{"ok": true, "month": month, "actualNetProfit": val}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]any), nil
}

func replenishmentAlertRank(level string) int {
	switch level {
	case "out":
		return 0
	case "urgent":
		return 1
	case "low":
		return 2
	default:
		return 3
	}
}

func (s *AnalyticsService) Replenishment(filter, sortBy string, targetDays int) (domain.ReplenishmentReport, error) {
	filter = strings.ToLower(strings.TrimSpace(filter))
	sortBy = strings.ToLower(strings.TrimSpace(sortBy))

	now := s.nowFn().In(domain.CSTZone)
	cutoff30 := now.AddDate(0, 0, -30)
	cutoff180 := now.AddDate(0, 0, -180)

	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
		defaultSafetyDays := sf.AnalyticsDefaults.DefaultSafetyDays
		lowStockThreshold := sf.AnalyticsDefaults.LowStockThreshold
		effTargetDays := targetDays
		if effTargetDays <= 0 {
			effTargetDays = defaultSafetyDays
		}
		if effTargetDays > 90 {
			effTargetDays = 90
		}

		catNames := make(map[string]string, len(d.Categories))
		for _, c := range d.Categories {
			catNames[c.ID] = c.Name
		}

		sales30 := map[string]int{}
		sales180 := map[string]int{}
		for _, o := range d.Orders {
			if o == nil || !domain.IsPaidRevenueStatus(o.Status) {
				continue
			}
			oCST := o.CreatedAt.In(domain.CSTZone)
			if oCST.Before(cutoff180) {
				continue
			}
			in30 := !oCST.Before(cutoff30)
			for _, line := range o.Items {
				if line.Qty <= 0 {
					continue
				}
				sales180[line.SKU] += line.Qty
				if in30 {
					sales30[line.SKU] += line.Qty
				}
			}
		}

		report := domain.ReplenishmentReport{
			TargetDays: effTargetDays,
			Items:      []domain.ReplenishmentItem{},
		}

		allItems := make([]domain.ReplenishmentItem, 0, len(d.Products)*2)
		for _, p := range d.Products {
			if !p.OnSale {
				continue
			}
			catName := catNames[p.Category]
			if catName == "" {
				catName = p.Category
			}
			for _, sku := range p.SKUs {
				curStock := d.Stock[sku.ID]
				s30 := sales30[sku.ID]
				s180 := sales180[sku.ID]

				dailyAvg := 0.0
				if s30 > 0 {
					dailyAvg = float64(s30) / 30.0
				} else if s180 > 0 {
					dailyAvg = float64(s180) / 180.0
				}
				monthlyAvg := round1(dailyAvg * 30.0)

				safetyDays := sku.SafetyDays
				if safetyDays <= 0 {
					safetyDays = effTargetDays
				}

				daysUntil := 999
				if curStock <= 0 {
					daysUntil = 0
				} else if dailyAvg > 0 {
					daysUntil = int(math.Floor(float64(curStock) / dailyAvg))
				}

				alertLevel := "healthy"
				switch {
				case curStock <= 0:
					alertLevel = "out"
				case daysUntil <= 7 || curStock <= 5:
					alertLevel = "urgent"
				case daysUntil <= effTargetDays || curStock <= lowStockThreshold:
					alertLevel = "low"
				}

				halfNeed := 0
				if dailyAvg > 0 {
					halfNeed = int(math.Ceil(dailyAvg*float64(effTargetDays))) - curStock
				} else if curStock <= lowStockThreshold {
					halfNeed = defaultSafetyDays - curStock
				}
				if halfNeed < 0 {
					halfNeed = 0
				}

				suggested := 0
				if dailyAvg > 0 {
					safetyNeed := int(math.Ceil(dailyAvg*float64(safetyDays)*1.2)) - curStock
					if safetyNeed < 0 {
						safetyNeed = 0
					}
					suggested = max(halfNeed, safetyNeed)
				} else if curStock <= lowStockThreshold {
					suggested = max(defaultSafetyDays-curStock, lowStockThreshold)
				}

				costPrice := sku.CostPrice
				costEstimated := false
				if costPrice <= 0 {
					costPrice = int(math.Round(float64(sku.Price) * 0.65))
					costEstimated = true
				}
				restockCost := suggested * costPrice

				report.HalfMonthNeedQty += halfNeed
				report.SuggestedRestockQty += suggested
				report.RestockBudget += restockCost
				switch alertLevel {
				case "out":
					report.OutOfStockCount++
				case "urgent":
					report.UrgentCount++
				case "low":
					report.LowCount++
				default:
					report.HealthyCount++
				}

				allItems = append(allItems, domain.ReplenishmentItem{
					ProductID:          p.ID,
					ProductName:        p.Name,
					ProductImage:       p.Image,
					Category:           p.Category,
					CategoryName:       catName,
					SKUID:              sku.ID,
					SKULabel:           sku.Label,
					CurrentStock:       curStock,
					Price:              sku.Price,
					CostPrice:          costPrice,
					CostEstimated:      costEstimated,
					MonthlyAvgSales:    monthlyAvg,
					Cumulative180Sales: s180,
					DailyAvgSales:      round2(dailyAvg),
					SafetyDays:         safetyDays,
					DaysUntilStockout:  daysUntil,
					AlertLevel:         alertLevel,
					HalfMonthNeedQty:   halfNeed,
					SuggestedRestock:   suggested,
					RestockCost:        restockCost,
				})
			}
		}

		filtered := make([]domain.ReplenishmentItem, 0, len(allItems))
		for _, item := range allItems {
			switch filter {
			case "", "all":
				filtered = append(filtered, item)
			case "actionable":
				if item.AlertLevel == "out" || item.AlertLevel == "urgent" || item.AlertLevel == "low" {
					filtered = append(filtered, item)
				}
			case "out", "urgent", "low", "healthy":
				if item.AlertLevel == filter {
					filtered = append(filtered, item)
				}
			default:
				filtered = append(filtered, item)
			}
		}

		slices.SortFunc(filtered, func(a, b domain.ReplenishmentItem) int {
			switch sortBy {
			case "sales":
				if a.MonthlyAvgSales != b.MonthlyAvgSales {
					if a.MonthlyAvgSales > b.MonthlyAvgSales {
						return -1
					}
					return 1
				}
				if a.Cumulative180Sales != b.Cumulative180Sales {
					return b.Cumulative180Sales - a.Cumulative180Sales
				}
			case "cost":
				if a.RestockCost != b.RestockCost {
					return b.RestockCost - a.RestockCost
				}
				if a.SuggestedRestock != b.SuggestedRestock {
					return b.SuggestedRestock - a.SuggestedRestock
				}
			case "stock":
				if a.CurrentStock != b.CurrentStock {
					return a.CurrentStock - b.CurrentStock
				}
				if a.DaysUntilStockout != b.DaysUntilStockout {
					return a.DaysUntilStockout - b.DaysUntilStockout
				}
			default: // "days"
				ra, rb := replenishmentAlertRank(a.AlertLevel), replenishmentAlertRank(b.AlertLevel)
				if ra != rb {
					return ra - rb
				}
				if a.DaysUntilStockout != b.DaysUntilStockout {
					return a.DaysUntilStockout - b.DaysUntilStockout
				}
				if a.SuggestedRestock != b.SuggestedRestock {
					return b.SuggestedRestock - a.SuggestedRestock
				}
			}
			return strings.Compare(a.SKUID, b.SKUID)
		})

		report.Items = filtered
		return report, nil
	})
	if err != nil {
		return domain.ReplenishmentReport{}, err
	}
	return res.(domain.ReplenishmentReport), nil
}

func (s *AnalyticsService) QuickRestock(req domain.QuickRestockPayload) (map[string]any, error) {
	skuID := strings.TrimSpace(req.SKUID)
	if skuID == "" {
		return nil, domain.ErrInvalid("请指定商品规格编号")
	}
	if req.AddQty < 1 || req.AddQty > 99999 {
		return nil, domain.ErrInvalid("补货数量需为 1–99999 件")
	}
	if req.CostPrice != nil && (*req.CostPrice < 0 || *req.CostPrice > 99999900) {
		return nil, domain.ErrInvalid("进货成本无效")
	}

	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		pIdx, sIdx := -1, -1
		for i, p := range d.Products {
			for j, sk := range p.SKUs {
				if sk.ID == skuID {
					pIdx = i
					sIdx = j
					break
				}
			}
			if pIdx >= 0 {
				break
			}
		}
		if pIdx < 0 {
			return nil, domain.ErrNotFound("商品规格不存在")
		}

		newStock := d.Stock[skuID] + req.AddQty
		if newStock > 999999 {
			newStock = 999999
		}
		d.Stock[skuID] = newStock
		d.Products[pIdx].SKUs[sIdx].Stock = newStock
		if req.CostPrice != nil {
			d.Products[pIdx].SKUs[sIdx].CostPrice = *req.CostPrice
		}
		return map[string]any{
			"ok":        true,
			"skuId":     skuID,
			"stock":     newStock,
			"costPrice": d.Products[pIdx].SKUs[sIdx].CostPrice,
		}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]any), nil
}
