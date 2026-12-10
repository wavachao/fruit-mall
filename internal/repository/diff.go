package repository

import (
	"slices"
	"strings"
	"time"

	"fruitmall/internal/domain"
)

// UserRow combines a customer aggregate with its credential hash for relational persistence.
type UserRow struct {
	User         domain.User
	PasswordHash string
}

// IndexedReward pairs a Reward with its slice position so display order is preserved in SQL.
type IndexedReward struct {
	Reward  domain.Reward
	SortPos int
}

// StoreDiff captures the exact minimal set of row-level changes between two StoreData snapshots.
// Every slice is sorted deterministically by ID/key to avoid lock-ordering deadlocks in SQL batches.
type StoreDiff struct {
	StoreProfileChanged bool
	StoreProfile        domain.StoreProfile

	UpsertCategories []domain.Category
	DeleteCategories []string

	UpsertProducts []domain.Product
	DeleteProducts []string

	UpsertStock map[string]int
	DeleteStock []string

	UpsertCampaigns []domain.Campaign
	DeleteCampaigns []string

	UpsertRewards []IndexedReward
	DeleteRewards []string

	UpsertGroups []domain.GroupSession
	DeleteGroups []string

	UpsertMerchants []domain.MerchantAccount
	DeleteMerchants []string

	UpsertMerchantSessions map[string]domain.MerchantSession
	DeleteMerchantSessions []string

	UpsertUsers []UserRow
	DeleteUsers []string

	UpsertCustomerSessions map[string]domain.Session
	DeleteCustomerSessions []string

	UpsertOrders []*domain.Order
	DeleteOrders []string

	UpsertInquiries []domain.Inquiry
	DeleteInquiries []string

	UpsertReviews []domain.Review
	DeleteReviews []string

	UpsertMonthlyNetProfit map[string]int
	DeleteMonthlyNetProfit []string
}

// StoreSummary reports non-nil entity counts across a StoreData snapshot.
type StoreSummary struct {
	Categories       int
	Products         int
	Stock            int
	Campaigns        int
	Rewards          int
	Groups           int
	Merchants        int
	MerchantSessions int
	Users            int
	Credentials      int
	CustomerSessions int
	Orders           int
	Inquiries        int
	Reviews          int
	MonthlyNetProfit int
}

// CountSummary returns the count of all persisted entities in d.
func CountSummary(d *StoreData) StoreSummary {
	if d == nil {
		return StoreSummary{}
	}
	users := 0
	for _, u := range d.Users {
		if u != nil {
			users++
		}
	}
	orders := 0
	for _, o := range d.Orders {
		if o != nil {
			orders++
		}
	}
	return StoreSummary{
		Categories:       len(d.Categories),
		Products:         len(d.Products),
		Stock:            len(d.Stock),
		Campaigns:        len(d.Campaigns),
		Rewards:          len(d.Rewards),
		Groups:           len(d.Groups),
		Merchants:        len(d.Merchants),
		MerchantSessions: len(d.MerchantSessions),
		Users:            users,
		Credentials:      len(d.Credentials),
		CustomerSessions: len(d.Sessions),
		Orders:           orders,
		Inquiries:        len(d.Inquiries),
		Reviews:          len(d.Reviews),
		MonthlyNetProfit: len(d.MonthlyNetProfit),
	}
}

// HasChanges reports whether any entity group in the diff has upserts or deletes.
func (d *StoreDiff) HasChanges() bool {
	if d == nil {
		return false
	}
	return d.StoreProfileChanged ||
		len(d.UpsertCategories) > 0 || len(d.DeleteCategories) > 0 ||
		len(d.UpsertProducts) > 0 || len(d.DeleteProducts) > 0 ||
		len(d.UpsertStock) > 0 || len(d.DeleteStock) > 0 ||
		len(d.UpsertCampaigns) > 0 || len(d.DeleteCampaigns) > 0 ||
		len(d.UpsertRewards) > 0 || len(d.DeleteRewards) > 0 ||
		len(d.UpsertGroups) > 0 || len(d.DeleteGroups) > 0 ||
		len(d.UpsertMerchants) > 0 || len(d.DeleteMerchants) > 0 ||
		len(d.UpsertMerchantSessions) > 0 || len(d.DeleteMerchantSessions) > 0 ||
		len(d.UpsertUsers) > 0 || len(d.DeleteUsers) > 0 ||
		len(d.UpsertCustomerSessions) > 0 || len(d.DeleteCustomerSessions) > 0 ||
		len(d.UpsertOrders) > 0 || len(d.DeleteOrders) > 0 ||
		len(d.UpsertInquiries) > 0 || len(d.DeleteInquiries) > 0 ||
		len(d.UpsertReviews) > 0 || len(d.DeleteReviews) > 0 ||
		len(d.UpsertMonthlyNetProfit) > 0 || len(d.DeleteMonthlyNetProfit) > 0
}

// DiffStoreData computes the minimal relational diff required to transform before into after.
// Nil inputs are treated as empty StoreData snapshots.
func DiffStoreData(before, after *StoreData) StoreDiff {
	if before == nil {
		before = &StoreData{}
	}
	if after == nil {
		after = &StoreData{}
	}

	var diff StoreDiff

	// 1. StoreProfile (includes Customized & DeliveryConfig)
	if !storeProfileEqual(before.Store, after.Store) {
		diff.StoreProfileChanged = true
		diff.StoreProfile = after.Store
	}

	// 2. Categories
	diff.UpsertCategories, diff.DeleteCategories = diffSliceByID(
		before.Categories, after.Categories,
		func(c domain.Category) string { return c.ID },
		func(a, b domain.Category) bool { return a == b },
	)

	// 3. Products
	diff.UpsertProducts, diff.DeleteProducts = diffSliceByID(
		before.Products, after.Products,
		func(p domain.Product) string { return p.ID },
		productEqual,
	)

	// 4. Stock
	diff.UpsertStock, diff.DeleteStock = diffIntMap(before.Stock, after.Stock)

	// 5. Campaigns
	diff.UpsertCampaigns, diff.DeleteCampaigns = diffSliceByID(
		before.Campaigns, after.Campaigns,
		func(c domain.Campaign) string { return c.ID },
		func(a, b domain.Campaign) bool { return a == b },
	)

	// 6. Rewards (with slice position preserved as SortPos)
	diff.UpsertRewards, diff.DeleteRewards = diffRewards(before.Rewards, after.Rewards)

	// 7. Groups
	diff.UpsertGroups, diff.DeleteGroups = diffSliceByID(
		before.Groups, after.Groups,
		func(g domain.GroupSession) string { return g.ID },
		groupSessionEqual,
	)

	// 8. Merchants
	diff.UpsertMerchants, diff.DeleteMerchants = diffSliceByID(
		before.Merchants, after.Merchants,
		func(m domain.MerchantAccount) string { return m.ID },
		merchantAccountEqual,
	)

	// 9. MerchantSessions
	diff.UpsertMerchantSessions, diff.DeleteMerchantSessions = diffMap(
		before.MerchantSessions, after.MerchantSessions,
		merchantSessionEqual,
	)

	// 10. Users + Credentials (+ PhoneUsers derived from User.Phone)
	diff.UpsertUsers, diff.DeleteUsers = diffUsers(before.Users, before.Credentials, after.Users, after.Credentials)

	// 11. CustomerSessions
	diff.UpsertCustomerSessions, diff.DeleteCustomerSessions = diffMap(
		before.Sessions, after.Sessions,
		sessionEqual,
	)

	// 12. Orders
	diff.UpsertOrders, diff.DeleteOrders = diffOrders(before.Orders, after.Orders)

	// 13. Inquiries
	diff.UpsertInquiries, diff.DeleteInquiries = diffSliceByID(
		before.Inquiries, after.Inquiries,
		func(inq domain.Inquiry) string { return inq.ID },
		inquiryEqual,
	)

	// 14. Reviews
	diff.UpsertReviews, diff.DeleteReviews = diffSliceByID(
		before.Reviews, after.Reviews,
		func(r domain.Review) string { return r.ID },
		reviewEqual,
	)

	// 15. MonthlyNetProfit
	diff.UpsertMonthlyNetProfit, diff.DeleteMonthlyNetProfit = diffIntMap(before.MonthlyNetProfit, after.MonthlyNetProfit)

	return diff
}

func diffSliceByID[T any](before, after []T, idOf func(T) string, equal func(a, b T) bool) (upserts []T, deletes []string) {
	if len(before) == 0 && len(after) == 0 {
		return nil, nil
	}
	beforeMap := make(map[string]T, len(before))
	for _, item := range before {
		beforeMap[idOf(item)] = item
	}
	afterMap := make(map[string]T, len(after))
	for _, item := range after {
		afterMap[idOf(item)] = item
	}

	for id, cur := range afterMap {
		if prev, ok := beforeMap[id]; !ok || !equal(prev, cur) {
			upserts = append(upserts, cur)
		}
	}
	for id := range beforeMap {
		if _, ok := afterMap[id]; !ok {
			deletes = append(deletes, id)
		}
	}

	if len(upserts) > 1 {
		slices.SortFunc(upserts, func(a, b T) int { return strings.Compare(idOf(a), idOf(b)) })
	}
	if len(deletes) > 1 {
		slices.Sort(deletes)
	}
	return upserts, deletes
}

func diffRewards(before, after []domain.Reward) (upserts []IndexedReward, deletes []string) {
	if len(before) == 0 && len(after) == 0 {
		return nil, nil
	}
	beforeMap := make(map[string]IndexedReward, len(before))
	for i, r := range before {
		beforeMap[r.ID] = IndexedReward{Reward: r, SortPos: i}
	}
	afterMap := make(map[string]IndexedReward, len(after))
	for i, r := range after {
		afterMap[r.ID] = IndexedReward{Reward: r, SortPos: i}
	}

	for id, cur := range afterMap {
		if prev, ok := beforeMap[id]; !ok || prev != cur {
			upserts = append(upserts, cur)
		}
	}
	for id := range beforeMap {
		if _, ok := afterMap[id]; !ok {
			deletes = append(deletes, id)
		}
	}

	if len(upserts) > 1 {
		slices.SortFunc(upserts, func(a, b IndexedReward) int { return strings.Compare(a.Reward.ID, b.Reward.ID) })
	}
	if len(deletes) > 1 {
		slices.Sort(deletes)
	}
	return upserts, deletes
}

func diffIntMap(before, after map[string]int) (upserts map[string]int, deletes []string) {
	if len(before) == 0 && len(after) == 0 {
		return nil, nil
	}
	for k, v := range after {
		if prev, ok := before[k]; !ok || prev != v {
			if upserts == nil {
				upserts = make(map[string]int)
			}
			upserts[k] = v
		}
	}
	for k := range before {
		if _, ok := after[k]; !ok {
			deletes = append(deletes, k)
		}
	}
	if len(deletes) > 1 {
		slices.Sort(deletes)
	}
	return upserts, deletes
}

func diffMap[V any](before, after map[string]V, equal func(a, b V) bool) (upserts map[string]V, deletes []string) {
	if len(before) == 0 && len(after) == 0 {
		return nil, nil
	}
	for k, v := range after {
		if prev, ok := before[k]; !ok || !equal(prev, v) {
			if upserts == nil {
				upserts = make(map[string]V)
			}
			upserts[k] = v
		}
	}
	for k := range before {
		if _, ok := after[k]; !ok {
			deletes = append(deletes, k)
		}
	}
	if len(deletes) > 1 {
		slices.Sort(deletes)
	}
	return upserts, deletes
}

func diffUsers(beforeUsers map[string]*domain.User, beforeCreds map[string]string, afterUsers map[string]*domain.User, afterCreds map[string]string) (upserts []UserRow, deletes []string) {
	if len(beforeUsers) == 0 && len(afterUsers) == 0 {
		return nil, nil
	}
	for uid, u := range afterUsers {
		if u == nil {
			continue
		}
		prev := beforeUsers[uid]
		afterHash := afterCreds[uid]
		prevHash := beforeCreds[uid]
		if prev == nil || !userEqual(prev, u) || prevHash != afterHash {
			upserts = append(upserts, UserRow{
				User:         *u,
				PasswordHash: afterHash,
			})
		}
	}
	for uid, prev := range beforeUsers {
		if prev == nil {
			continue
		}
		if afterUsers[uid] == nil {
			deletes = append(deletes, uid)
		}
	}
	if len(upserts) > 1 {
		slices.SortFunc(upserts, func(a, b UserRow) int { return strings.Compare(a.User.ID, b.User.ID) })
	}
	if len(deletes) > 1 {
		slices.Sort(deletes)
	}
	return upserts, deletes
}

func diffOrders(before, after map[string]*domain.Order) (upserts []*domain.Order, deletes []string) {
	if len(before) == 0 && len(after) == 0 {
		return nil, nil
	}
	for oid, o := range after {
		if o == nil {
			continue
		}
		prev := before[oid]
		if prev == nil || !orderEqual(prev, o) {
			upserts = append(upserts, o)
		}
	}
	for oid, prev := range before {
		if prev == nil {
			continue
		}
		if after[oid] == nil {
			deletes = append(deletes, oid)
		}
	}
	if len(upserts) > 1 {
		slices.SortFunc(upserts, func(a, b *domain.Order) int { return strings.Compare(a.ID, b.ID) })
	}
	if len(deletes) > 1 {
		slices.Sort(deletes)
	}
	return upserts, deletes
}

func productEqual(a, b domain.Product) bool {
	return a.ID == b.ID &&
		a.Category == b.Category &&
		a.Name == b.Name &&
		a.Origin == b.Origin &&
		a.Tag == b.Tag &&
		a.Image == b.Image &&
		a.Description == b.Description &&
		a.Price == b.Price &&
		a.OriginalPrice == b.OriginalPrice &&
		a.Sold == b.Sold &&
		a.RatingAvg == b.RatingAvg &&
		a.ReviewCount == b.ReviewCount &&
		a.OnSale == b.OnSale &&
		a.SelfOperated == b.SelfOperated &&
		a.Featured == b.Featured &&
		a.Views == b.Views &&
		a.SortOrder == b.SortOrder &&
		slices.Equal(a.Images, b.Images) &&
		slices.Equal(a.Specs, b.Specs) &&
		slices.Equal(a.SKUs, b.SKUs)
}

func groupSessionEqual(a, b domain.GroupSession) bool {
	return a.ID == b.ID &&
		a.CampaignID == b.CampaignID &&
		a.ProductID == b.ProductID &&
		a.SKUID == b.SKUID &&
		a.ProductName == b.ProductName &&
		a.Image == b.Image &&
		a.Price == b.Price &&
		a.LeaderName == b.LeaderName &&
		a.TargetSize == b.TargetSize &&
		a.Status == b.Status &&
		a.CreatedAt.Equal(b.CreatedAt) &&
		slices.Equal(a.Members, b.Members) &&
		slices.Equal(a.MemberIDs, b.MemberIDs)
}

func merchantAccountEqual(a, b domain.MerchantAccount) bool {
	return a.ID == b.ID &&
		a.Username == b.Username &&
		a.Name == b.Name &&
		a.Role == b.Role &&
		a.PasswordHash == b.PasswordHash &&
		a.BoundUserID == b.BoundUserID &&
		a.Active == b.Active &&
		a.CreatedAt.Equal(b.CreatedAt)
}

func merchantSessionEqual(a, b domain.MerchantSession) bool {
	return a.MerchantID == b.MerchantID && a.Expires.Equal(b.Expires)
}

func sessionEqual(a, b domain.Session) bool {
	return a.UserID == b.UserID && a.Expires.Equal(b.Expires)
}

func prizeEqual(a, b domain.Prize) bool {
	return a.Title == b.Title &&
		a.Day == b.Day &&
		a.Slot == b.Slot &&
		a.Date.Equal(b.Date)
}

func passEqual(a, b *domain.Pass) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.OrderID == b.OrderID &&
		a.Balance == b.Balance &&
		a.ExpiresAt.Equal(b.ExpiresAt) &&
		slices.Equal(a.Records, b.Records)
}

func userEqual(a, b *domain.User) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Phone == b.Phone &&
		a.Avatar == b.Avatar &&
		a.AuthType == b.AuthType &&
		a.WeChatOpenID == b.WeChatOpenID &&
		a.Follow == b.Follow &&
		a.Points == b.Points &&
		a.CheckIn == b.CheckIn &&
		slices.Equal(a.Cart, b.Cart) &&
		slices.Equal(a.Addresses, b.Addresses) &&
		slices.Equal(a.Favorites, b.Favorites) &&
		slices.Equal(a.History, b.History) &&
		slices.Equal(a.Coupons, b.Coupons) &&
		passEqual(a.Pass, b.Pass) &&
		slices.EqualFunc(a.Prizes, b.Prizes, prizeEqual)
}

func deliveryConfigEqual(a, b domain.DeliveryConfig) bool {
	return a.Configured == b.Configured &&
		a.LocalEnabled == b.LocalEnabled &&
		a.LocalMinOrder == b.LocalMinOrder &&
		a.LocalBaseFee == b.LocalBaseFee &&
		a.LocalFreeThreshold == b.LocalFreeThreshold &&
		a.LocalMaxRadiusKM == b.LocalMaxRadiusKM &&
		a.LocalBaseDistanceKM == b.LocalBaseDistanceKM &&
		a.LocalExtraFeePerKM == b.LocalExtraFeePerKM &&
		a.PickupEnabled == b.PickupEnabled &&
		a.PickupNote == b.PickupNote &&
		a.ExpressEnabled == b.ExpressEnabled &&
		a.ExpressBaseFee == b.ExpressBaseFee &&
		a.ExpressFreeThreshold == b.ExpressFreeThreshold &&
		slices.Equal(a.TimeSlots, b.TimeSlots)
}

func storefrontConfigEqual(a, b domain.StorefrontConfig) bool {
	return a.PresetID == b.PresetID &&
		a.Theme.Primary == b.Theme.Primary &&
		a.Theme.PrimaryDark == b.Theme.PrimaryDark &&
		a.Theme.Accent == b.Theme.Accent &&
		a.Theme.HeaderBgLight == b.Theme.HeaderBgLight &&
		a.Theme.HeaderBgDark == b.Theme.HeaderBgDark &&
		a.Theme.MeHeaderLight == b.Theme.MeHeaderLight &&
		a.Theme.MeHeaderDark == b.Theme.MeHeaderDark &&
		a.Theme.BrandBadgeText == b.Theme.BrandBadgeText &&
		a.Theme.LogoURL == b.Theme.LogoURL &&
		a.Theme.HeroImage == b.Theme.HeroImage &&
		a.Theme.HeroBadge == b.Theme.HeroBadge &&
		a.Theme.HeroTitle == b.Theme.HeroTitle &&
		a.Theme.HeroSubtitle == b.Theme.HeroSubtitle &&
		a.Theme.SiteHeroImage == b.Theme.SiteHeroImage &&
		a.Theme.SiteTagline == b.Theme.SiteTagline &&
		slices.Equal(a.Theme.Promises, b.Theme.Promises) &&
		a.Terminology.MemberTerm == b.Terminology.MemberTerm &&
		a.Terminology.AnonymousAuthor == b.Terminology.AnonymousAuthor &&
		a.Terminology.OriginLabel == b.Terminology.OriginLabel &&
		a.Terminology.OriginFallback == b.Terminology.OriginFallback &&
		a.Terminology.SearchPlaceholder == b.Terminology.SearchPlaceholder &&
		slices.Equal(a.Terminology.HotKeywords, b.Terminology.HotKeywords) &&
		a.Terminology.HomeRecommendTitle == b.Terminology.HomeRecommendTitle &&
		a.Terminology.EmptyShippingTip == b.Terminology.EmptyShippingTip &&
		a.Terminology.B2BBannerText == b.Terminology.B2BBannerText &&
		a.Terminology.ReferralTitle == b.Terminology.ReferralTitle &&
		a.Terminology.ReferralSubtitle == b.Terminology.ReferralSubtitle &&
		a.Terminology.OrderNotePlaceholder == b.Terminology.OrderNotePlaceholder &&
		a.Terminology.DefaultGoodsDesc == b.Terminology.DefaultGoodsDesc &&
		a.Terminology.DeliveredNote == b.Terminology.DeliveredNote &&
		a.Terminology.DefaultCity == b.Terminology.DefaultCity &&
		slices.Equal(a.Terminology.ReviewDimensions, b.Terminology.ReviewDimensions) &&
		slices.Equal(a.Terminology.ReviewQuickTags, b.Terminology.ReviewQuickTags) &&
		slices.Equal(a.Terminology.MerchantQuickReplies, b.Terminology.MerchantQuickReplies) &&
		a.Terminology.ReviewPlaceholder == b.Terminology.ReviewPlaceholder &&
		slices.Equal(a.Terminology.SKUUnitTemplates, b.Terminology.SKUUnitTemplates) &&
		a.Terminology.CargoFirstClass == b.Terminology.CargoFirstClass &&
		a.Terminology.CargoSecondClass == b.Terminology.CargoSecondClass &&
		a.Modules == b.Modules &&
		a.Privilege == b.Privilege &&
		a.AnalyticsDefaults == b.AnalyticsDefaults
}

func storeProfileEqual(a, b domain.StoreProfile) bool {
	return a.Name == b.Name &&
		a.BossName == b.BossName &&
		a.BossTitle == b.BossTitle &&
		a.Contact == b.Contact &&
		a.Phone == b.Phone &&
		a.WeChat == b.WeChat &&
		a.Address == b.Address &&
		a.Latitude == b.Latitude &&
		a.Longitude == b.Longitude &&
		a.Notice == b.Notice &&
		a.Hours == b.Hours &&
		a.Description == b.Description &&
		a.Views == b.Views &&
		a.Likes == b.Likes &&
		a.Customized == b.Customized &&
		deliveryConfigEqual(a.DeliveryConfig, b.DeliveryConfig) &&
		storefrontConfigEqual(a.Storefront, b.Storefront)
}

func timePtrEqual(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Equal(*b)
}

func deliveryEventEqual(a, b domain.DeliveryEvent) bool {
	return a.Time.Equal(b.Time) &&
		a.Status == b.Status &&
		a.Title == b.Title &&
		a.Detail == b.Detail &&
		a.Location == b.Location
}

func deliveryInfoEqual(a, b *domain.DeliveryInfo) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Method == b.Method &&
		a.Status == b.Status &&
		a.Provider == b.Provider &&
		a.DeliveryID == b.DeliveryID &&
		a.Slot == b.Slot &&
		a.DistanceM == b.DistanceM &&
		a.DistanceSource == b.DistanceSource &&
		a.CarrierCode == b.CarrierCode &&
		a.CarrierName == b.CarrierName &&
		a.TrackingNo == b.TrackingNo &&
		a.RiderName == b.RiderName &&
		a.RiderPhone == b.RiderPhone &&
		a.PickupCode == b.PickupCode &&
		a.PickupPhone == b.PickupPhone &&
		a.ExternalOrderID == b.ExternalOrderID &&
		a.ExternalFee == b.ExternalFee &&
		a.WeChatUploaded == b.WeChatUploaded &&
		timePtrEqual(a.ShippedAt, b.ShippedAt) &&
		timePtrEqual(a.DeliveredAt, b.DeliveredAt) &&
		timePtrEqual(a.UpdatedAt, b.UpdatedAt) &&
		slices.EqualFunc(a.Events, b.Events, deliveryEventEqual)
}

func orderEqual(a, b *domain.Order) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.ID == b.ID &&
		a.UserID == b.UserID &&
		a.RequestID == b.RequestID &&
		a.Status == b.Status &&
		a.Kind == b.Kind &&
		a.CampaignID == b.CampaignID &&
		a.Address == b.Address &&
		a.Note == b.Note &&
		a.Subtotal == b.Subtotal &&
		a.Freight == b.Freight &&
		a.CouponID == b.CouponID &&
		a.Discount == b.Discount &&
		a.PassUsed == b.PassUsed &&
		a.AppliedPass == b.AppliedPass &&
		a.Total == b.Total &&
		a.Tracking == b.Tracking &&
		deliveryInfoEqual(a.Delivery, b.Delivery) &&
		a.RefundReason == b.RefundReason &&
		a.PreviousState == b.PreviousState &&
		a.CreatedAt.Equal(b.CreatedAt) &&
		slices.Equal(a.Items, b.Items)
}

func inquiryEqual(a, b domain.Inquiry) bool {
	return a.ID == b.ID &&
		a.UserID == b.UserID &&
		a.Type == b.Type &&
		a.Product == b.Product &&
		a.Name == b.Name &&
		a.Phone == b.Phone &&
		a.Message == b.Message &&
		a.Resolved == b.Resolved &&
		a.Created.Equal(b.Created)
}

func reviewAppendEqual(a, b *domain.ReviewAppend) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Content == b.Content &&
		a.DaysAfter == b.DaysAfter &&
		a.CreatedAt.Equal(b.CreatedAt) &&
		slices.Equal(a.Images, b.Images)
}

func reviewReplyEqual(a, b *domain.ReviewReply) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Content == b.Content &&
		a.MerchantID == b.MerchantID &&
		a.MerchantName == b.MerchantName &&
		a.RepliedAt.Equal(b.RepliedAt)
}

func reviewEqual(a, b domain.Review) bool {
	return a.ID == b.ID &&
		a.ProductID == b.ProductID &&
		a.ProductName == b.ProductName &&
		a.ProductImage == b.ProductImage &&
		a.SKUID == b.SKUID &&
		a.SKULabel == b.SKULabel &&
		a.OrderID == b.OrderID &&
		a.UserID == b.UserID &&
		a.AuthorName == b.AuthorName &&
		a.AuthorAvatar == b.AuthorAvatar &&
		a.IsAnonymous == b.IsAnonymous &&
		a.Rating == b.Rating &&
		a.Freshness == b.Freshness &&
		a.Taste == b.Taste &&
		a.Packaging == b.Packaging &&
		a.Content == b.Content &&
		a.HelpfulCount == b.HelpfulCount &&
		a.LikedByMe == b.LikedByMe &&
		a.Featured == b.Featured &&
		a.Status == b.Status &&
		a.HideReason == b.HideReason &&
		a.PurchasedAt.Equal(b.PurchasedAt) &&
		a.CreatedAt.Equal(b.CreatedAt) &&
		slices.Equal(a.Tags, b.Tags) &&
		slices.Equal(a.Images, b.Images) &&
		slices.Equal(a.HelpfulUsers, b.HelpfulUsers) &&
		reviewAppendEqual(a.Append, b.Append) &&
		reviewReplyEqual(a.Reply, b.Reply)
}
