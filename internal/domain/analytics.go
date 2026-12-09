package domain

// AdminStats preserves backward-compatible overview KPIs for /api/admin/stats.
type AdminStats struct {
	Revenue         int `json:"revenue"`
	OrderCount      int `json:"orderCount"`
	PendingShip     int `json:"pendingShip"`
	RefundCount     int `json:"refundCount"`
	ProductCount    int `json:"productCount"`
	OnSaleCount     int `json:"onSaleCount"`
	LowStockCount   int `json:"lowStockCount"`
	InquiryCount    int `json:"inquiryCount"`
	UnreadInquiries int `json:"unreadInquiries"`
	UserCount       int `json:"userCount"`
	PendingReviews  int `json:"pendingReviews"`
}

// WeekdayBar represents Monday..Sunday average daily revenue over the recent 4 weeks (图 1).
type WeekdayBar struct {
	Weekday    int     `json:"weekday"`    // 1=Mon .. 7=Sun
	Label      string  `json:"label"`      // 一..日
	AvgRevenue int     `json:"avgRevenue"` // fen
	IsTrough   bool    `json:"isTrough"`
	IsPeak     bool    `json:"isPeak"`
	Ratio      float64 `json:"ratio"` // 0..1 relative to max bar
}

// WeeklyTrendPoint represents a single week in the recent 8-week trend (图 1).
type WeeklyTrendPoint struct {
	WeekLabel  string `json:"weekLabel"` // e.g. "10/19"
	StartDate  string `json:"startDate"`
	EndDate    string `json:"endDate"`
	Revenue    int    `json:"revenue"` // fen
	OrderCount int    `json:"orderCount"`
	Profit     int    `json:"profit"` // fen
}

// CategoryShare represents sales breakdown by product category.
type CategoryShare struct {
	CategoryID   string  `json:"categoryId"`
	CategoryName string  `json:"categoryName"`
	Revenue      int     `json:"revenue"` // fen
	OrderQty     int     `json:"orderQty"`
	SharePct     float64 `json:"sharePct"` // 0..100
}

// TopProductStat represents a best-selling product in the selected period.
type TopProductStat struct {
	ProductID   string  `json:"productId"`
	ProductName string  `json:"productName"`
	Image       string  `json:"image"`
	Category    string  `json:"category"`
	SoldQty     int     `json:"soldQty"`
	Revenue     int     `json:"revenue"`
	Profit      int     `json:"profit"`
	RatingAvg   float64 `json:"ratingAvg"`
}

// ChannelBreakdown splits monthly revenue by order channel/kind.
type ChannelBreakdown struct {
	StandardRevenue int `json:"standardRevenue"` // Regular goods orders
	CampaignRevenue int `json:"campaignRevenue"` // Flash / group orders
	PassRevenue     int `json:"passRevenue"`     // Privilege pass orders
}

// AnalyticsOverview powers the 图 1 business ledger & retail BI dashboard.
type AnalyticsOverview struct {
	Month                   string             `json:"month"`                   // YYYY-MM
	AvailableMonths         []string           `json:"availableMonths"`         // Recent selectable months
	SyncedAt                string             `json:"syncedAt"`                // Timestamp text
	MonthlyRevenue          int                `json:"monthlyRevenue"`          // fen
	MonthlyOrderCount       int                `json:"monthlyOrderCount"`
	MonthlyAvgOrderValue    int                `json:"monthlyAvgOrderValue"`    // AOV in fen
	MonthlyRefundAmount     int                `json:"monthlyRefundAmount"`     // fen
	MonthlyRefundRate       float64            `json:"monthlyRefundRate"`       // %
	TopCategoryName         string             `json:"topCategoryName"`         // e.g. 时令水果
	TopCategoryRevenue      int                `json:"topCategoryRevenue"`      // fen
	TopCategorySharePct     float64            `json:"topCategorySharePct"`     // %
	EstimatedNetProfit      int                `json:"estimatedNetProfit"`      // fen (from SKU costPrice or fallback margin)
	ProfitEstimatedByMargin bool               `json:"profitEstimatedByMargin"` // true if any items fell back to reference margin
	ActualNetProfit         *int               `json:"actualNetProfit"`         // nil => "待录入"
	Channel                 ChannelBreakdown   `json:"channel"`
	TodayRevenue            int                `json:"todayRevenue"`
	TodayOrders             int                `json:"todayOrders"`
	TodayTopCategoryRevenue int                `json:"todayTopCategoryRevenue"`
	TodayTopCategoryShare   float64            `json:"todayTopCategoryShare"`
	TodayEstimatedProfit    int                `json:"todayEstimatedProfit"`
	ThisWeekRevenue         int                `json:"thisWeekRevenue"`
	LastWeekRevenue         int                `json:"lastWeekRevenue"`
	WeekOverWeekPct         float64            `json:"weekOverWeekPct"`
	WeeklyAvgBars           []WeekdayBar       `json:"weeklyAvgBars"`
	TroughDayLabel          string             `json:"troughDayLabel"`
	TroughDayAvg            int                `json:"troughDayAvg"`
	EightWeekTrend          []WeeklyTrendPoint `json:"eightWeekTrend"`
	CategoryShares          []CategoryShare    `json:"categoryShares"`
	TopProducts             []TopProductStat   `json:"topProducts"`
	// Operational live counters
	PendingShip         int     `json:"pendingShip"`
	RefundCount         int     `json:"refundCount"`
	UnreadInquiries     int     `json:"unreadInquiries"`
	PendingReplyReviews int     `json:"pendingReplyReviews"`
	PositiveReviewRate  float64 `json:"positiveReviewRate"`
	UserCount           int     `json:"userCount"`
}

// ReplenishmentItem represents a single SKU row in the 图 2 smart replenishment list.
type ReplenishmentItem struct {
	ProductID          string  `json:"productId"`
	ProductName        string  `json:"productName"`
	ProductImage       string  `json:"productImage"`
	Category           string  `json:"category"`
	CategoryName       string  `json:"categoryName"`
	SKUID              string  `json:"skuId"`
	SKULabel           string  `json:"skuLabel"`
	CurrentStock       int     `json:"currentStock"`
	Price              int     `json:"price"`
	CostPrice          int     `json:"costPrice"`          // Actual cost or estimated cost in fen
	CostEstimated      bool    `json:"costEstimated"`      // true if SKU has no explicit costPrice yet
	MonthlyAvgSales    float64 `json:"monthlyAvgSales"`    // 30-day run-rate
	Cumulative180Sales int     `json:"cumulative180Sales"` // 180-day total units sold
	DailyAvgSales      float64 `json:"dailyAvgSales"`
	SafetyDays         int     `json:"safetyDays"`         // Target cover days (default 15)
	DaysUntilStockout  int     `json:"daysUntilStockout"`  // 0 = out of stock, 999 = no recent velocity
	AlertLevel         string  `json:"alertLevel"`         // "out" (缺货), "urgent" (紧急 <=7d), "low" (不足 <=15d or stock<=10), "healthy"
	HalfMonthNeedQty   int     `json:"halfMonthNeedQty"`   // Qty needed to reach 15-day cover
	SuggestedRestock   int     `json:"suggestedRestock"`   // Recommended restock qty
	RestockCost        int     `json:"restockCost"`        // fen
}

// ReplenishmentReport powers the 图 2 smart replenishment view.
type ReplenishmentReport struct {
	TargetDays          int                 `json:"targetDays"` // Default 15 (补足半月)
	HalfMonthNeedQty    int                 `json:"halfMonthNeedQty"`
	SuggestedRestockQty int                 `json:"suggestedRestockQty"`
	RestockBudget       int                 `json:"restockBudget"` // fen
	OutOfStockCount     int                 `json:"outOfStockCount"`
	UrgentCount         int                 `json:"urgentCount"`
	LowCount            int                 `json:"lowCount"`
	HealthyCount        int                 `json:"healthyCount"`
	Items               []ReplenishmentItem `json:"items"`
}

// ActualProfitPayload saves/clears manual monthly actual net profit (图 1 真实到手净利).
type ActualProfitPayload struct {
	Month  string `json:"month"`  // YYYY-MM
	Amount *int   `json:"amount"` // fen, nil clears entry
}

// QuickRestockPayload adds inventory directly from the replenishment card.
type QuickRestockPayload struct {
	SKUID     string `json:"skuId"`
	AddQty    int    `json:"addQty"`
	CostPrice *int   `json:"costPrice,omitempty"` // Optional cost update
}
