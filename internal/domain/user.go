package domain

import "time"

type Address struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Phone     string  `json:"phone"`
	Region    string  `json:"region"`
	Detail    string  `json:"detail"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Default   bool    `json:"default"`
}

type Coupon struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Amount  int    `json:"amount"`
	Minimum int    `json:"minimum"`
	Used    bool   `json:"used"`
}

type Reward struct {
	Coupon
	Points int `json:"points"`
}

type Pass struct {
	OrderID   string    `json:"orderId"`
	Balance   int       `json:"balance"`
	ExpiresAt time.Time `json:"expiresAt"`
	Records   []string  `json:"records"`
}

type Prize struct {
	Title string    `json:"title"`
	Day   string    `json:"day,omitempty"`
	Date  time.Time `json:"date"`
	Slot  int       `json:"slot,omitempty"`
}

type DrawResult struct {
	Prize
	AlreadyDrawn bool  `json:"alreadyDrawn"`
	PrizeObj     Prize `json:"prize"`
}

type User struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Phone        string      `json:"phone,omitempty"`
	Avatar       string      `json:"avatar,omitempty"`
	AuthType     string      `json:"authType,omitempty"`
	WeChatOpenID string      `json:"wechatOpenId,omitempty"`
	Cart         []CartEntry `json:"cart"`
	Addresses []Address   `json:"addresses"`
	Favorites []string    `json:"favorites"`
	History   []string    `json:"history"`
	Follow    bool        `json:"follow"`
	Points    int         `json:"points"`
	CheckIn   string      `json:"checkIn"`
	Coupons   []Coupon    `json:"coupons"`
	Pass      *Pass       `json:"pass"`
	Prizes    []Prize     `json:"prizes"`
}

type UserProfileView struct {
	*User
	IsMerchant   bool        `json:"isMerchant"`
	MerchantRole string      `json:"merchantRole,omitempty"`
	MerchantName string      `json:"merchantName,omitempty"`
	OrderCounts  OrderCounts `json:"orderCounts"`
	CartCount    int         `json:"cartCount"`
	CartItems    []CartLine  `json:"cartItems"`
}

type Session struct {
	UserID  string
	Expires time.Time
}

type MerchantAccount struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Name         string    `json:"name"`
	Role         string    `json:"role"` // "owner" or "staff"
	PasswordHash string    `json:"passwordHash"`
	BoundUserID  string    `json:"boundUserId,omitempty"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
}

type MerchantPublic struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Bound     bool      `json:"bound"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
}

func (m MerchantAccount) Public() MerchantPublic {
	return MerchantPublic{
		ID:        m.ID,
		Username:  m.Username,
		Name:      m.Name,
		Role:      m.Role,
		Bound:     m.BoundUserID != "",
		Active:    m.Active,
		CreatedAt: m.CreatedAt,
	}
}

type MerchantSession struct {
	MerchantID string    `json:"merchantId"`
	Expires    time.Time `json:"expires"`
}

type Inquiry struct {
	ID       string    `json:"id"`
	UserID   string    `json:"userId"`
	Type     string    `json:"type"`
	Product  string    `json:"product,omitempty"`
	Name     string    `json:"name"`
	Phone    string    `json:"phone"`
	Message  string    `json:"message"`
	Resolved bool      `json:"resolved,omitempty"`
	Created  time.Time `json:"created"`
}
