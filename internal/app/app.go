package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"fruitmall/internal/config"
	"fruitmall/internal/pkg/deliveryclient"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
	"fruitmall/internal/repository/jsonstore"
	"fruitmall/internal/repository/postgres"
	"fruitmall/internal/service"
	httptransport "fruitmall/internal/transport/http"
)

// App is the composition root holding wired services and HTTP handler.
type App struct {
	Config         config.Config
	StorageBackend string
	Store          repository.Store
	Auth           *service.AuthService
	Catalog        *service.CatalogService
	Customer       *service.CustomerService
	Orders         *service.OrderService
	Delivery       *service.DeliveryService
	Admin          *service.AdminService
	Media          *service.MediaService
	Analytics      *service.AnalyticsService
	Reviews        *service.ReviewService
	Handler        http.Handler
}

// New builds a fully wired App from a Config and optional pre-opened Store / HTTP client.
func New(cfg config.Config, store repository.Store, httpClient *http.Client) (*App, error) {
	return NewWithLimiter(cfg, store, httpClient, nil)
}

// NewWithLimiter builds an App with an explicit rate limiter (useful for deterministic tests).
func NewWithLimiter(cfg config.Config, store repository.Store, httpClient *http.Client, limiter *security.Limiter) (*App, error) {
	storageBackend := "json"
	if store == nil {
		if strings.TrimSpace(cfg.DatabaseURL) != "" {
			initCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			opened, err := postgres.Open(initCtx, cfg.DatabaseURL, postgres.OpenOptions{
				Demo:       cfg.Demo,
				BossUser:   cfg.BossUser,
				BossPass:   cfg.BossPass,
				PresetID:   cfg.PresetID,
				StoreName:  cfg.StoreName,
				UploadsDir: cfg.ResolvedUploadsDir(),
				MaxConns:   cfg.DBMaxConns,
				MinConns:   cfg.DBMinConns,
			})
			cancel()
			if err != nil {
				return nil, err
			}
			store = opened
			storageBackend = "postgres"
		} else {
			opened, err := jsonstore.OpenWithOptions(cfg.DataPath, jsonstore.OpenOptions{
				Demo:      cfg.Demo,
				BossUser:  cfg.BossUser,
				BossPass:  cfg.BossPass,
				PresetID:  cfg.PresetID,
				StoreName: cfg.StoreName,
			})
			if err != nil {
				return nil, err
			}
			store = opened
			storageBackend = "json"
		}
	} else if _, ok := store.(*postgres.PGStore); ok {
		storageBackend = "postgres"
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
	catalogSvc := service.NewCatalogService(store, limiter, cfg.Demo, cfg.CatalogOnly)
	customerSvc := service.NewCustomerService(store, cfg.Demo)
	orderSvc := service.NewOrderService(store, cfg.Demo)
	lbsClient := deliveryclient.NewTencentLBSClient(cfg.TencentMapAPIBase, cfg.TencentMapKey, cfg.TencentMapSK, httpClient)
	kuaidiClient := deliveryclient.NewKuaidi100Client(cfg.Kuaidi100APIBase, cfg.Kuaidi100Key, cfg.Kuaidi100Customer, httpClient)
	wechatDeliveryClient := deliveryclient.NewWeChatDeliveryClient(deliveryclient.WeChatDeliveryOptions{
		APIBase:        cfg.WeChatAPIBase,
		AppID:          cfg.WeChatAppID,
		AppSecret:      cfg.WeChatSecret,
		ShopID:         cfg.WeChatInstantShopID,
		InstantSecret:  cfg.WeChatInstantAppSecret,
		DefaultID:      cfg.WeChatInstantDeliveryID,
		Providers:      cfg.WeChatInstantProviders,
		CallbackToken:  cfg.WeChatInstantCallbackToken,
		UploadShipping: cfg.WeChatUploadShipping,
		HTTPClient:     httpClient,
	})
	deliverySvc := service.NewDeliveryService(store, lbsClient, kuaidiClient, wechatDeliveryClient)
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
		Delivery:    deliverySvc,
		Admin:       adminSvc,
		Media:       mediaSvc,
		Analytics:   analyticsSvc,
		Reviews:     reviewSvc,
		Demo:        cfg.Demo,
		CatalogOnly: cfg.CatalogOnly,
		Storage:     storageBackend,
	})

	return &App{
		Config:         cfg,
		StorageBackend: storageBackend,
		Store:          store,
		Auth:           authSvc,
		Catalog:        catalogSvc,
		Customer:       customerSvc,
		Orders:         orderSvc,
		Delivery:       deliverySvc,
		Admin:          adminSvc,
		Media:          mediaSvc,
		Analytics:      analyticsSvc,
		Reviews:        reviewSvc,
		Handler:        router,
	}, nil
}

// Close releases resources held by the underlying repository store if it implements io.Closer.
func (a *App) Close() error {
	if a == nil || a.Store == nil {
		return nil
	}
	if closer, ok := a.Store.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

// Run starts the HTTP server using environment configuration and handles graceful shutdown.
func Run() error {
	cfg := config.Load()
	application, err := New(cfg, nil, nil)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := application.Close(); closeErr != nil {
			log.Printf("close store: %v", closeErr)
		}
	}()

	srv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           application.Handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	storeLabel := cfg.StoreName
	if st, err := application.Catalog.GetStore(); err == nil && strings.TrimSpace(st.Name) != "" {
		storeLabel = st.Name
	}
	activePreset := cfg.PresetID
	if st, err := application.Catalog.GetStore(); err == nil && st.Storefront.PresetID != "" {
		activePreset = st.Storefront.PresetID
	}
	if application.StorageBackend == "postgres" {
		log.Printf("%s Retail API (Gin Clean Architecture, preset=%s) http://%s (demo=%t, admin=%t, storage=postgres dsn=%s) | 商家后台: http://%s/admin/",
			storeLabel, activePreset, srv.Addr, cfg.Demo, cfg.AdminKey != "", config.RedactDSN(cfg.DatabaseURL), srv.Addr)
	} else {
		log.Printf("%s Retail API (Gin Clean Architecture, preset=%s) http://%s (demo=%t, admin=%t, storage=json path=%s) | 商家后台: http://%s/admin/",
			storeLabel, activePreset, srv.Addr, cfg.Demo, cfg.AdminKey != "", cfg.DataPath, srv.Addr)
	}

	errCh := make(chan error, 1)
	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	case <-sigCtx.Done():
		log.Printf("received shutdown signal, gracefully shutting down HTTP server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		if err := <-errCh; err != nil {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}
}
