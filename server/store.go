package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type address struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Region  string `json:"region"`
	Detail  string `json:"detail"`
	Default bool   `json:"default"`
}

type cartEntry struct {
	SKU string `json:"sku"`
	Qty int    `json:"qty"`
}

type coupon struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Amount  int    `json:"amount"`
	Minimum int    `json:"minimum"`
	Used    bool   `json:"used"`
}

type pass struct {
	OrderID   string    `json:"orderId"`
	Balance   int       `json:"balance"`
	ExpiresAt time.Time `json:"expiresAt"`
	Records   []string  `json:"records"`
}

type user struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Phone     string      `json:"phone,omitempty"`
	Avatar    string      `json:"avatar,omitempty"`
	AuthType  string      `json:"authType,omitempty"`
	Cart      []cartEntry `json:"cart"`
	Addresses []address   `json:"addresses"`
	Favorites []string    `json:"favorites"`
	History   []string    `json:"history"`
	Follow    bool        `json:"follow"`
	Points    int         `json:"points"`
	CheckIn   string      `json:"checkIn"`
	Coupons   []coupon    `json:"coupons"`
	Pass      *pass       `json:"pass"`
	Prizes    []prize     `json:"prizes"`
}

type orderLine struct {
	cartEntry
	Name  string `json:"name"`
	Label string `json:"label"`
	Image string `json:"image"`
	Price int    `json:"price"`
}

type order struct {
	ID            string      `json:"id"`
	UserID        string      `json:"userId"`
	RequestID     string      `json:"requestId"`
	Status        string      `json:"status"`
	Kind          string      `json:"kind"`
	CampaignID    string      `json:"campaignId,omitempty"`
	Items         []orderLine `json:"items"`
	Address       address     `json:"address"`
	Note          string      `json:"note"`
	Subtotal      int         `json:"subtotal"`
	Freight       int         `json:"freight"`
	CouponID      string      `json:"couponId"`
	Discount      int         `json:"discount"`
	PassUsed      int         `json:"passUsed"`
	AppliedPass   string      `json:"appliedPass,omitempty"`
	Total         int         `json:"total"`
	Tracking      string      `json:"tracking"`
	RefundReason  string      `json:"refundReason"`
	PreviousState string      `json:"previousState,omitempty"`
	CreatedAt     time.Time   `json:"createdAt"`
}

type inquiry struct {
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

type session struct {
	UserID  string
	Expires time.Time
}

type data struct {
	Categories       []category                 `json:"Categories,omitempty"`
	Products         []product                  `json:"Products,omitempty"`
	Campaigns        []campaign                 `json:"Campaigns,omitempty"`
	Rewards          []reward                   `json:"Rewards,omitempty"`
	Groups           []groupSession             `json:"Groups,omitempty"`
	Store            storeProfile               `json:"Store,omitempty"`
	Merchants        []merchantAccount          `json:"Merchants,omitempty"`
	MerchantSessions map[string]merchantSession `json:"MerchantSessions"`
	Users            map[string]*user           `json:"Users"`
	Credentials      map[string]string          `json:"Credentials"`
	PhoneUsers       map[string]string          `json:"PhoneUsers"`
	Sessions         map[string]session         `json:"Sessions"`
	Stock            map[string]int             `json:"Stock"`
	Orders           map[string]*order          `json:"Orders"`
	Inquiries        []inquiry                  `json:"Inquiries"`
}

type store struct {
	mu   sync.Mutex
	path string
	data data
}

func openStore(path string) (*store, error) {
	s := &store{path: path}
	raw, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err = json.Unmarshal(raw, &s.data); err != nil {
			return nil, err
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, err
	}
	ensureMaps(&s.data)
	if len(s.data.Merchants) == 0 {
		s.data.Merchants = []merchantAccount{defaultBossMerchant()}
	}
	if len(s.data.Categories) == 0 {
		s.data.Categories = defaultCategories()
	}
	if len(s.data.Products) == 0 {
		s.data.Products = defaultCatalog()
	}
	if len(s.data.Campaigns) == 0 {
		s.data.Campaigns = defaultCampaigns()
	}
	if len(s.data.Rewards) == 0 {
		s.data.Rewards = defaultRewards()
	}
	if s.data.Store.Name == "" {
		s.data.Store = defaultStoreProfile()
	} else {
		s.data.Store.Customized = true
	}
	for i := range s.data.Products {
		s.data.Products[i] = normalizeProduct(s.data.Products[i])
		for _, sku := range s.data.Products[i].SKUs {
			if _, exists := s.data.Stock[sku.ID]; !exists {
				initial := sku.Stock
				if initial <= 0 && sku.Initial > 0 {
					initial = sku.Initial
				}
				s.data.Stock[sku.ID] = initial
			}
		}
	}
	return s, nil
}

func ensureMaps(d *data) {
	if d.Users == nil {
		d.Users = map[string]*user{}
	}
	if d.Sessions == nil {
		d.Sessions = map[string]session{}
	}
	if d.Orders == nil {
		d.Orders = map[string]*order{}
	}
	if d.Stock == nil {
		d.Stock = map[string]int{}
	}
	if d.MerchantSessions == nil {
		d.MerchantSessions = map[string]merchantSession{}
	}
	if d.Credentials == nil {
		d.Credentials = map[string]string{}
	}
	if d.PhoneUsers == nil {
		d.PhoneUsers = map[string]string{}
	}
}

func (s *store) uploadsDir() string {
	return filepath.Join(filepath.Dir(s.path), "uploads")
}

func (s *store) run(write bool, fn func(*data) (any, error)) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !write {
		return fn(&s.data)
	}
	raw, err := json.Marshal(s.data)
	if err != nil {
		return nil, err
	}
	var next data
	if err := json.Unmarshal(raw, &next); err != nil {
		return nil, err
	}
	ensureMaps(&next)
	next.Store.Customized = s.data.Store.Customized
	result, err := fn(&next)
	if err != nil {
		return nil, err
	}
	if err := s.save(next); err != nil {
		return nil, err
	}
	s.data = next
	return result, nil
}

func (s *store) save(next data) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".mall-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(next)
	if err == nil {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path)
}

func remember(list []string, id string) []string {
	list = slices.DeleteFunc(list, func(v string) bool { return v == id })
	list = append([]string{id}, list...)
	return list[:min(len(list), 100)]
}
