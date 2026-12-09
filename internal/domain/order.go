package domain

import "time"

const (
	OrderUnpaid    = "unpaid"
	OrderPaid      = "paid"
	OrderShipped   = "shipped"
	OrderCompleted = "completed"
	OrderCancelled = "cancelled"
	OrderRefunding = "refunding"
	OrderRefunded  = "refunded"

	FreeShippingThreshold = 9900 // ¥99.00 in fen
	StandardFreight       = 800  // ¥8.00 in fen
)

type CartEntry struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type OrderLine struct {
	CartEntry
	ProductID string `json:"productId,omitempty"`
	Category  string `json:"category,omitempty"`
	Name      string `json:"name"`
	Label     string `json:"label"`
	Image     string `json:"image"`
	Price     int    `json:"price"`
	CostPrice int    `json:"costPrice,omitempty"`
}

type CartLine struct {
	OrderLine
	Stock int `json:"stock"`
}

type Order struct {
	ID            string      `json:"id"`
	UserID        string      `json:"userId"`
	RequestID     string      `json:"requestId"`
	Status        string      `json:"status"`
	Kind          string      `json:"kind"`
	CampaignID    string      `json:"campaignId,omitempty"`
	Items         []OrderLine `json:"items"`
	Address       Address     `json:"address"`
	Note          string      `json:"note"`
	Subtotal      int         `json:"subtotal"`
	Freight       int         `json:"freight"`
	CouponID      string      `json:"couponId"`
	Discount      int         `json:"discount"`
	PassUsed      int         `json:"passUsed"`
	AppliedPass   string      `json:"appliedPass,omitempty"`
	Total         int           `json:"total"`
	Tracking      string        `json:"tracking"`
	Delivery      *DeliveryInfo `json:"delivery,omitempty"`
	RefundReason  string        `json:"refundReason"`
	PreviousState string        `json:"previousState,omitempty"`
	CreatedAt     time.Time     `json:"createdAt"`
}

type OrderRequest struct {
	RequestID      string      `json:"requestId"`
	Kind           string      `json:"kind"`
	CampaignID     string      `json:"campaignId,omitempty"`
	FromCart       bool        `json:"fromCart"`
	Items          []CartEntry `json:"items"`
	AddressID      string      `json:"addressId"`
	DeliveryMethod string      `json:"deliveryMethod,omitempty"`
	DeliverySlot   string      `json:"deliverySlot,omitempty"`
	PickupPhone    string      `json:"pickupPhone,omitempty"`
	CouponID       string      `json:"couponId"`
	UsePass        bool        `json:"usePass"`
	Note           string      `json:"note"`
}

type OrderCounts struct {
	Unpaid    int `json:"unpaid"`
	Paid      int `json:"paid"`
	Shipped   int `json:"shipped"`
	Refunding int `json:"refunding"`
	Total     int `json:"total"`
}

// IsPaidRevenueStatus returns true when the order contributes to realized store revenue.
func IsPaidRevenueStatus(status string) bool {
	return status == OrderPaid || status == OrderShipped || status == OrderCompleted
}
