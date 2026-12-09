package main

import (
	"net/http"

	"fruitmall/internal/app"
	"fruitmall/internal/config"
	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/jsonstore"
)

// Type aliases & thin test bridge allowing all legacy integration tests in server/*_test.go
// to run directly against the Gin + Clean Architecture implementation in internal/.
type (
	data            = repository.StoreData
	address         = domain.Address
	cartEntry       = domain.CartEntry
	coupon          = domain.Coupon
	reward          = domain.Reward
	pass            = domain.Pass
	prize           = domain.Prize
	drawResult      = domain.DrawResult
	user            = domain.User
	userProfileView = domain.UserProfileView
	orderLine       = domain.OrderLine
	cartLine        = domain.CartLine
	order           = domain.Order
	orderRequest    = domain.OrderRequest
	orderCounts     = domain.OrderCounts
	inquiry         = domain.Inquiry
	session         = domain.Session
	category        = domain.Category
	sku             = domain.SKU
	product         = domain.Product
	productPayload  = domain.ProductPayload
	campaign        = domain.Campaign
	campaignView    = domain.CampaignView
	groupSession    = domain.GroupSession
	storeProfile    = domain.StoreProfile
	merchantAccount = domain.MerchantAccount
	merchantPublic  = domain.MerchantPublic
	merchantSession = domain.MerchantSession
	authLimiter     = security.Limiter
)

const (
	unpaid    = domain.OrderUnpaid
	paid      = domain.OrderPaid
	shipped   = domain.OrderShipped
	completed = domain.OrderCompleted
	cancelled = domain.OrderCancelled
	refunding = domain.OrderRefunding
	refunded  = domain.OrderRefunded
)

type store struct {
	*jsonstore.JSONStore
}

func (s *store) run(write bool, fn func(*data) (any, error)) (any, error) {
	return s.JSONStore.Run(write, fn)
}

func openStore(path string) (*store, error) {
	js, err := jsonstore.Open(path)
	if err != nil {
		return nil, err
	}
	return &store{JSONStore: js}, nil
}

func openStoreWithOptions(path string, opts jsonstore.OpenOptions) (*store, error) {
	js, err := jsonstore.OpenWithOptions(path, opts)
	if err != nil {
		return nil, err
	}
	return &store{JSONStore: js}, nil
}

func openDemoStore(path string) (*store, error) {
	return openStoreWithOptions(path, jsonstore.OpenOptions{Demo: true})
}

func newAuthLimiter() *authLimiter { return security.NewLimiter() }

var (
	campaignExpired = domain.CampaignExpired
	today           = domain.TodayCST
	clientKey       = security.ClientKey
)

type api struct {
	store       *store
	demo        bool
	catalogOnly bool
	appID       string
	secret      string
	adminKey    string
	limiter     *authLimiter
	client      *http.Client
}

func (a *api) routes() http.Handler {
	application, err := app.NewWithLimiter(config.Config{
		Demo:         a.demo,
		CatalogOnly:  a.catalogOnly,
		WeChatAppID:  a.appID,
		WeChatSecret: a.secret,
		AdminKey:     a.adminKey,
	}, a.store.JSONStore, a.client, a.limiter)
	if err != nil {
		panic(err)
	}
	return application.Handler
}
