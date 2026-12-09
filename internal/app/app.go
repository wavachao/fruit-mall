package app

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"fruitmall/internal/config"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/jsonstore"
	"fruitmall/internal/service"
	httptransport "fruitmall/internal/transport/http"
)

// App is the composition root holding wired services and HTTP handler.
type App struct {
	Config    config.Config
	Store     repository.Store
	Auth      *service.AuthService
	Catalog   *service.CatalogService
	Customer  *service.CustomerService
	Orders    *service.OrderService
	Admin     *service.AdminService
	Media     *service.MediaService
	Analytics *service.AnalyticsService
	Reviews   *service.ReviewService
	Handler   http.Handler
}

// New builds a fully wired App from a Config and optional pre-opened Store / HTTP client.
func New(cfg config.Config, store repository.Store, httpClient *http.Client) (*App, error) {
	return NewWithLimiter(cfg, store, httpClient, nil)
}

// NewWithLimiter builds an App with an explicit rate limiter (useful for deterministic tests).
func NewWithLimiter(cfg config.Config, store repository.Store, httpClient *http.Client, limiter *security.Limiter) (*App, error) {
	if store == nil {
		opened, err := jsonstore.OpenWithOptions(cfg.DataPath, jsonstore.OpenOptions{
			Demo:     cfg.Demo,
			BossUser: cfg.BossUser,
			BossPass: cfg.BossPass,
		})
		if err != nil {
			return nil, err
		}
		store = opened
	}
	if !cfg.Demo && cfg.BossPass == "" && cfg.AdminKey == "" {
		var merchantCount int
		_, _ = store.Run(false, func(d *repository.StoreData) (any, error) {
			merchantCount = len(d.Merchants)
			return nil, nil
		})
		if merchantCount == 0 {
			log.Printf("WARNING: strict mode has no merchant accounts configured; set MALL_BOSS_PASSWORD or MALL_ADMIN_KEY to enable admin login")
		}
	}
	if limiter == nil {
		limiter = security.NewLimiter()
	}
	authSvc := service.NewAuthService(store, limiter, httpClient, cfg.Demo, cfg.CatalogOnly, cfg.WeChatAppID, cfg.WeChatSecret, cfg.AdminKey)
	catalogSvc := service.NewCatalogService(store, limiter, cfg.CatalogOnly)
	customerSvc := service.NewCustomerService(store, cfg.Demo)
	orderSvc := service.NewOrderService(store, cfg.Demo)
	adminSvc := service.NewAdminService(store)
	mediaSvc := service.NewMediaService(store)
	analyticsSvc := service.NewAnalyticsService(store)
	reviewSvc := service.NewReviewService(store)

	router := httptransport.NewRouter(httptransport.RouterDeps{
		Store:       store,
		Auth:        authSvc,
		Catalog:     catalogSvc,
		Customer:    customerSvc,
		Orders:      orderSvc,
		Admin:       adminSvc,
		Media:       mediaSvc,
		Analytics:   analyticsSvc,
		Reviews:     reviewSvc,
		Demo:        cfg.Demo,
		CatalogOnly: cfg.CatalogOnly,
	})

	return &App{
		Config:    cfg,
		Store:     store,
		Auth:      authSvc,
		Catalog:   catalogSvc,
		Customer:  customerSvc,
		Orders:    orderSvc,
		Admin:     adminSvc,
		Media:     mediaSvc,
		Analytics: analyticsSvc,
		Reviews:   reviewSvc,
		Handler:   router,
	}, nil
}

// Run starts the HTTP server using environment configuration.
func Run() error {
	cfg := config.Load()
	application, err := New(cfg, nil, nil)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           application.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("鲜果集 API (Gin Clean Architecture) http://%s (demo=%t, admin=%t) | 商家后台: http://%s/admin/",
		srv.Addr, cfg.Demo, cfg.AdminKey != "", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
