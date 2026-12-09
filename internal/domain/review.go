package domain

import "time"

const (
	ReviewStatusVisible = "visible"
	ReviewStatusHidden  = "hidden"
)

// ReviewAppend represents a single follow-up (追评) left by the buyer after initial review.
type ReviewAppend struct {
	Content   string    `json:"content"`
	Images    []string  `json:"images,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	DaysAfter int       `json:"daysAfter"`
}

// ReviewReply represents an official merchant reply to a customer review.
type ReviewReply struct {
	Content      string    `json:"content"`
	MerchantID   string    `json:"merchantId,omitempty"`
	MerchantName string    `json:"merchantName"`
	RepliedAt    time.Time `json:"repliedAt"`
}

// Review represents a verified-purchase product review.
type Review struct {
	ID            string        `json:"id"`
	ProductID     string        `json:"productId"`
	ProductName   string        `json:"productName"`
	ProductImage  string        `json:"productImage,omitempty"`
	SKUID         string        `json:"skuId"`
	SKULabel      string        `json:"skuLabel"`
	OrderID       string        `json:"orderId,omitempty"`
	UserID        string        `json:"userId,omitempty"`
	AuthorName    string        `json:"authorName"`
	AuthorAvatar  string        `json:"authorAvatar,omitempty"`
	IsAnonymous   bool          `json:"isAnonymous"`
	Rating        int           `json:"rating"`                 // 1..5 overall
	Freshness     int           `json:"freshness,omitempty"`    // 1..5 新鲜度
	Taste         int           `json:"taste,omitempty"`        // 1..5 口感甜度
	Packaging     int           `json:"packaging,omitempty"`    // 1..5 包装物流
	Tags          []string      `json:"tags,omitempty"`         // Quick fresh tags
	Content       string        `json:"content"`
	Images        []string      `json:"images,omitempty"`
	HelpfulUsers  []string      `json:"helpfulUsers,omitempty"` // Stored userIDs for deduplication
	HelpfulCount  int           `json:"helpfulCount"`
	LikedByMe     bool          `json:"likedByMe,omitempty"` // Computed per viewer
	Featured      bool          `json:"featured,omitempty"`
	Status        string        `json:"status"` // "visible" or "hidden"
	HideReason    string        `json:"hideReason,omitempty"`
	Append        *ReviewAppend `json:"append,omitempty"`
	Reply         *ReviewReply  `json:"reply,omitempty"`
	PurchasedAt   time.Time     `json:"purchasedAt"`
	CreatedAt     time.Time     `json:"createdAt"`
}

// ReviewSummary provides aggregated rating stats for a product.
type ReviewSummary struct {
	ProductID     string         `json:"productId"`
	TotalCount    int            `json:"totalCount"`
	AvgRating     float64        `json:"avgRating"`
	PositiveRate  float64        `json:"positiveRate"` // % of 4-5 star reviews (0..100)
	WithImageCnt  int            `json:"withImageCount"`
	WithAppendCnt int            `json:"withAppendCount"`
	PositiveCount int            `json:"positiveCount"` // 4-5 stars
	NeutralCount  int            `json:"neutralCount"`  // 3 stars
	NegativeCount int            `json:"negativeCount"` // 1-2 stars
	StarCounts    map[int]int    `json:"starCounts"`    // 1..5 -> count
	TopTags       []TagCount     `json:"topTags"`
}

type TagCount struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type ReviewListResponse struct {
	Summary ReviewSummary `json:"summary"`
	Items   []Review      `json:"items"`
	Total   int           `json:"total"`
	Page    int           `json:"page"`
	Limit   int           `json:"limit"`
}

type CreateReviewRequest struct {
	OrderID     string   `json:"orderId"`
	SKUID       string   `json:"skuId"`
	Rating      int      `json:"rating"`
	Freshness   int      `json:"freshness,omitempty"`
	Taste       int      `json:"taste,omitempty"`
	Packaging   int      `json:"packaging,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Content     string   `json:"content"`
	Images      []string `json:"images,omitempty"`
	IsAnonymous bool     `json:"isAnonymous"`
}

type AppendReviewRequest struct {
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"`
}

type MerchantReplyRequest struct {
	Content string `json:"content"`
}

type ReviewVisibilityRequest struct {
	Status string `json:"status"` // "visible" or "hidden"
	Reason string `json:"reason,omitempty"`
}

type ReviewFeatureRequest struct {
	Featured bool `json:"featured"`
}

// OrderReviewStatus lets the UI show review / append buttons per order line.
type OrderReviewStatus struct {
	OrderID   string `json:"orderId"`
	SKUID     string `json:"skuId"`
	ReviewID  string `json:"reviewId,omitempty"`
	CanReview bool   `json:"canReview"`
	CanAppend bool   `json:"canAppend"`
}
