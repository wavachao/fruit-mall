package repository

import (
	"slices"
	"strings"

	"fruitmall/internal/domain"
)

// StoreData is the serialized root aggregate persisted by the repository.
// All map fields omit `omitempty` and are initialized in EnsureMaps to prevent nil-map panics.
type StoreData struct {
	Categories       []domain.Category                 `json:"Categories,omitempty"`
	Products         []domain.Product                  `json:"Products,omitempty"`
	Campaigns        []domain.Campaign                 `json:"Campaigns,omitempty"`
	Rewards          []domain.Reward                   `json:"Rewards,omitempty"`
	Groups           []domain.GroupSession             `json:"Groups,omitempty"`
	Store            domain.StoreProfile               `json:"Store,omitempty"`
	Merchants        []domain.MerchantAccount          `json:"Merchants,omitempty"`
	MerchantSessions map[string]domain.MerchantSession `json:"MerchantSessions"`
	Users            map[string]*domain.User           `json:"Users"`
	Credentials      map[string]string                 `json:"Credentials"`
	PhoneUsers       map[string]string                 `json:"PhoneUsers"`
	Sessions         map[string]domain.Session         `json:"Sessions"`
	Stock            map[string]int                    `json:"Stock"`
	Orders           map[string]*domain.Order          `json:"Orders"`
	Inquiries        []domain.Inquiry                  `json:"Inquiries"`
	Reviews          []domain.Review                   `json:"Reviews"`
	MonthlyNetProfit map[string]int                    `json:"MonthlyNetProfit"`
}

// Store is the persistence port (Repository + Unit-of-Work pattern).
// Concrete backends (JSON atomic file store, SQLite, PostgreSQL) implement this interface.
type Store interface {
	Run(write bool, fn func(*StoreData) (any, error)) (any, error)
	UploadsDir() string
}

// EnsureMaps initializes all map fields to non-nil maps after deserialization.
func EnsureMaps(d *StoreData) {
	if d.Users == nil {
		d.Users = map[string]*domain.User{}
	}
	if d.Sessions == nil {
		d.Sessions = map[string]domain.Session{}
	}
	if d.Orders == nil {
		d.Orders = map[string]*domain.Order{}
	}
	if d.Stock == nil {
		d.Stock = map[string]int{}
	}
	if d.MerchantSessions == nil {
		d.MerchantSessions = map[string]domain.MerchantSession{}
	}
	if d.Credentials == nil {
		d.Credentials = map[string]string{}
	}
	if d.PhoneUsers == nil {
		d.PhoneUsers = map[string]string{}
	}
	if d.MonthlyNetProfit == nil {
		d.MonthlyNetProfit = map[string]int{}
	}
}

func (d *StoreData) FindProduct(id string) (domain.Product, bool) {
	for _, p := range d.Products {
		if p.ID == id {
			return p, true
		}
	}
	return domain.Product{}, false
}

func (d *StoreData) FindSKU(id string) (domain.Product, domain.SKU, bool) {
	for _, p := range d.Products {
		for _, s := range p.SKUs {
			if s.ID == id {
				return p, s, true
			}
		}
	}
	return domain.Product{}, domain.SKU{}, false
}

func (d *StoreData) FindCampaign(id string) (domain.Campaign, bool) {
	for _, c := range d.Campaigns {
		if c.ID == id {
			return c, true
		}
	}
	return domain.Campaign{}, false
}

func (d *StoreData) ProductSales() map[string]int {
	sales := map[string]int{}
	for _, o := range d.Orders {
		if domain.IsPaidRevenueStatus(o.Status) {
			for _, line := range o.Items {
				sales[line.SKU] += line.Qty
			}
		}
	}
	return sales
}

func (d *StoreData) ProductReviewStats() map[string]struct {
	Sum   int
	Count int
} {
	stats := map[string]struct {
		Sum   int
		Count int
	}{}
	for _, r := range d.Reviews {
		if r.Status == domain.ReviewStatusHidden {
			continue
		}
		cur := stats[r.ProductID]
		cur.Sum += r.Rating
		cur.Count++
		stats[r.ProductID] = cur
	}
	return stats
}

func NormalizeProduct(p domain.Product) domain.Product {
	if len(p.SKUs) > 0 {
		minPrice := p.SKUs[0].Price
		minOrig := p.SKUs[0].OriginalPrice
		for _, s := range p.SKUs {
			if s.Price < minPrice {
				minPrice = s.Price
				minOrig = s.OriginalPrice
			}
		}
		p.Price = minPrice
		if minOrig > minPrice {
			p.OriginalPrice = minOrig
		}
	}
	return p
}

func WithStock(p domain.Product, stock map[string]int) domain.Product {
	p.SKUs = append([]domain.SKU(nil), p.SKUs...)
	if len(p.Images) > 0 {
		p.Images = slices.Clone(p.Images)
	}
	if len(p.Specs) > 0 {
		p.Specs = slices.Clone(p.Specs)
	}
	for i := range p.SKUs {
		if v, ok := stock[p.SKUs[i].ID]; ok {
			p.SKUs[i].Stock = v
		}
	}
	return NormalizeProduct(p)
}

func MatchesProduct(p domain.Product, query string) bool {
	for _, word := range strings.Fields(strings.ToLower(query)) {
		if !strings.Contains(strings.ToLower(p.Name+" "+p.Origin+" "+p.Tag+" "+p.Description), word) {
			return false
		}
	}
	return true
}

func SortedCategories(list []domain.Category) []domain.Category {
	out := slices.Clone(list)
	slices.SortStableFunc(out, func(a, b domain.Category) int { return a.SortOrder - b.SortOrder })
	return out
}

func RememberID(list []string, id string) []string {
	list = slices.DeleteFunc(list, func(v string) bool { return v == id })
	list = append([]string{id}, list...)
	return list[:min(len(list), 100)]
}
