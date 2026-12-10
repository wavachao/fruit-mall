package httptransport

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"fruitmall/internal/domain"
	"fruitmall/internal/repository"
	"fruitmall/internal/service"
	"fruitmall/internal/transport/http/handler"
	"fruitmall/internal/transport/http/middleware"
	adminui "fruitmall/web/admin"
)

type RouterDeps struct {
	Store       repository.Store
	Auth        *service.AuthService
	Catalog     *service.CatalogService
	Customer    *service.CustomerService
	Orders      *service.OrderService
	Delivery    *service.DeliveryService
	Admin       *service.AdminService
	Media       *service.MediaService
	Analytics   *service.AnalyticsService
	Reviews     *service.ReviewService
	Demo        bool
	CatalogOnly bool
	Storage     string
}

func NewRouter(deps RouterDeps) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.Use(gin.Recovery())

	authH := handler.NewAuthHandler(deps.Auth, deps.Store, deps.CatalogOnly)
	catalogH := handler.NewCatalogHandler(deps.Catalog, deps.Store, deps.CatalogOnly)
	customerH := handler.NewCustomerHandler(deps.Customer, deps.Delivery, deps.Media, deps.Auth.Limiter(), deps.Store, deps.CatalogOnly)
	orderH := handler.NewOrderHandler(deps.Orders, deps.Delivery, deps.Store, deps.CatalogOnly)
	deliveryH := handler.NewDeliveryHandler(deps.Delivery, deps.CatalogOnly)
	adminH := handler.NewAdminHandler(deps.Admin, deps.Media)
	analyticsH := handler.NewAnalyticsHandler(deps.Analytics)
	reviewH := handler.NewReviewHandler(deps.Reviews, deps.Store, deps.CatalogOnly)

	// Embedded Web Admin Console (relative subpath-safe redirect)
	r.GET("/admin", func(c *gin.Context) {
		target := "admin/"
		if c.Request.URL.RawQuery != "" {
			target += "?" + c.Request.URL.RawQuery
		}
		c.Header("Location", target)
		c.Status(http.StatusFound)
	})
	r.GET("/admin/*filepath", gin.WrapH(adminui.Handler()))

	// Uploaded images (public, cacheable)
	r.GET("/api/uploads/:name", adminH.ServeUpload)

	api := r.Group("/api")
	api.Use(middleware.APIDefaultHeaders())
	{
		// Health & Public Storefront
		storage := deps.Storage
		if storage == "" {
			storage = "json"
		}
		api.GET("/health", func(c *gin.Context) {
			presetID := domain.PresetFreshFruit
			luckyDrawAvailable := false
			if deps.Catalog != nil {
				if st, err := deps.Catalog.GetStore(); err == nil {
					presetID = domain.NormalizePresetID(st.Storefront.PresetID)
					luckyDrawAvailable = deps.Demo && st.Storefront.Modules.EnableLuckyDraw
				}
			}
			resp := gin.H{
				"ok":                 true,
				"demo":               deps.Demo,
				"paymentAvailable":   deps.Demo,
				"luckyDrawAvailable": luckyDrawAvailable,
				"catalogOnly":        deps.CatalogOnly,
				"wechatLogin":        deps.Auth.WeChatConfigured(),
				"storage":            storage,
				"preset":             presetID,
			}
			if deps.Delivery != nil {
				caps := deps.Delivery.Capabilities()
				resp["delivery"] = gin.H{
					"wechatInstant":  caps.WeChatInstantReady,
					"kuaidi100":      caps.Kuaidi100Ready,
					"tencentLbs":     caps.TencentLBSReady,
					"distanceEngine": caps.DistanceEngine,
				}
			}
			c.JSON(http.StatusOK, resp)
		})
		api.GET("/delivery/couriers", deliveryH.PublicCouriers)
		api.GET("/webhooks/wechat/instant-delivery", deliveryH.WeChatInstantCallbackVerify)
		api.POST("/webhooks/wechat/instant-delivery", deliveryH.WeChatInstantCallback)
		api.POST("/session", authH.SignInWeChat)
		api.POST("/auth/register", authH.CustomerRegister)
		api.POST("/auth/login", authH.CustomerLogin)
		api.POST("/auth/logout", authH.CustomerLogout)

		api.GET("/categories", catalogH.ListCategories)
		api.GET("/products", catalogH.ListProducts)
		api.GET("/products/:id", catalogH.GetProduct)
		api.GET("/products/:id/reviews", middleware.OptionalCustomer(deps.Auth), reviewH.ListProductReviews)
		api.GET("/store", catalogH.GetStore)
		api.POST("/store/like", catalogH.LikeStore)
		api.GET("/coupons", catalogH.ListRewards)
		api.GET("/campaigns", catalogH.ListCampaigns)
		api.GET("/groups", catalogH.ListGroups)
		api.GET("/benefit", catalogH.GetBenefit)

		if deps.CatalogOnly {
			api.POST("/inquiries", customerH.SaveInquiry)
		}

		// Customer Authenticated Group
		cust := api.Group("")
		cust.Use(middleware.RequireNotCatalogOnly(deps.CatalogOnly), middleware.RequireCustomer(deps.Auth))
		{
			cust.POST("/auth/bind-phone", authH.BindPhone)
			cust.POST("/auth/merchant-sso", authH.MerchantSSO)
			cust.GET("/me", customerH.Me)
			cust.PUT("/me", customerH.UpdateProfile)
			cust.PUT("/history/:id", customerH.RecordHistory)
			cust.PUT("/favorites/:id", customerH.ToggleFavorite)
			cust.POST("/check-in", customerH.CheckIn)
			cust.POST("/coupons", customerH.ClaimCoupon)
			cust.POST("/draw", customerH.Draw)
			cust.POST("/groups", catalogH.JoinOrCreateGroup)
			cust.PUT("/addresses/:id", customerH.EditAddress)
			cust.DELETE("/addresses/:id", customerH.DeleteAddress)
			cust.GET("/cart", customerH.ListCart)
			cust.PUT("/cart/:id", customerH.EditCart)
			cust.POST("/quote", orderH.Quote)
			cust.POST("/orders", orderH.Create)
			cust.GET("/orders", orderH.List)
			cust.GET("/orders/:id", orderH.Get)
			cust.GET("/orders/:id/delivery", deliveryH.CustomerTrack)
			cust.GET("/orders/:id/review-status", reviewH.OrderReviewStatuses)
			cust.POST("/orders/:id/:action", orderH.Action)
			cust.POST("/uploads", customerH.CustomerUploadImage)

			// Customer Reviews
			cust.GET("/reviews/mine", reviewH.ListMyReviews)
			cust.POST("/reviews", reviewH.CreateReview)
			cust.POST("/reviews/:id/append", reviewH.AppendReview)
			cust.POST("/reviews/:id/helpful", reviewH.ToggleHelpful)

			if !deps.CatalogOnly {
				cust.POST("/inquiries", customerH.SaveInquiry)
			}
		}

		// Merchant Admin Public Auth
		api.POST("/admin/login", authH.StaffKeyLogin)
		api.POST("/admin/auth/login", authH.MerchantLogin)
		api.POST("/admin/auth/logout", authH.MerchantLogout)

		// Merchant Admin Self Auth (returns 401 on missing/expired token)
		adminSelf := api.Group("/admin/auth")
		adminSelf.Use(middleware.RequireMerchant(deps.Auth, http.StatusUnauthorized, "请先登录商家账号"))
		{
			adminSelf.GET("/me", authH.MerchantMe)
			adminSelf.POST("/password", authH.MerchantChangePassword)
			adminSelf.POST("/bind-user", authH.MerchantBindCustomer)
			adminSelf.POST("/unbind-user", authH.MerchantUnbindCustomer)
		}

		// Merchant Owner Staff Management (returns 403 when non-owner or unauthenticated)
		adminStaff := api.Group("/admin/staff")
		adminStaff.Use(
			middleware.RequireMerchant(deps.Auth, http.StatusForbidden, "仅店主账号可管理员工账号"),
			middleware.RequireOwner("仅店主账号可管理员工账号"),
		)
		{
			adminStaff.GET("", authH.ListStaff)
			adminStaff.POST("", authH.CreateStaff)
			adminStaff.DELETE("/:id", authH.DeleteStaff)
		}

		// Merchant Admin Operational Group (returns 403 when unauthorized)
		adminOps := api.Group("/admin")
		adminOps.Use(middleware.RequireMerchant(deps.Auth, http.StatusForbidden, "无权访问"))
		{
			adminOps.GET("/stats", adminH.Stats)

			// Analytics BI (图 1) & Smart Replenishment (图 2)
			adminOps.GET("/analytics/overview", analyticsH.Overview)
			adminOps.PUT("/analytics/actual-profit", analyticsH.SaveActualProfit)
			adminOps.GET("/analytics/replenishment", analyticsH.Replenishment)
			adminOps.POST("/analytics/restock", analyticsH.QuickRestock)

			// Reviews Moderation
			adminOps.GET("/reviews", reviewH.AdminListReviews)
			adminOps.POST("/reviews/:id/reply", reviewH.AdminReply)
			adminOps.PUT("/reviews/:id/visibility", reviewH.AdminSetVisibility)
			adminOps.PUT("/reviews/:id/feature", reviewH.AdminSetFeatured)

			// Catalog & Operations CRUD
			adminOps.GET("/products", adminH.ListProducts)
			adminOps.POST("/products", adminH.CreateProduct)
			adminOps.PUT("/products/:id", adminH.UpdateProduct)
			adminOps.DELETE("/products/:id", adminH.DeleteProduct)
			adminOps.POST("/upload", adminH.UploadImage)
			adminOps.GET("/categories", adminH.ListCategories)
			adminOps.POST("/categories", adminH.SaveCategory)
			adminOps.DELETE("/categories/:id", adminH.DeleteCategory)
			adminOps.GET("/store", adminH.GetStore)
			adminOps.PUT("/store", adminH.UpdateStore)
			adminOps.GET("/presets", adminH.ListPresets)
			adminOps.POST("/presets/apply", adminH.ApplyPreset)
			adminOps.GET("/campaigns", adminH.ListCampaigns)
			adminOps.POST("/campaigns", adminH.SaveCampaign)
			adminOps.DELETE("/campaigns/:id", adminH.DeleteCampaign)
			adminOps.GET("/coupons", adminH.ListCoupons)
			adminOps.POST("/coupons", adminH.SaveCoupon)
			adminOps.DELETE("/coupons/:id", adminH.DeleteCoupon)
			adminOps.GET("/orders", orderH.StaffList)
			adminOps.GET("/orders/:id/delivery", deliveryH.AdminTrack)
			adminOps.POST("/orders/:id/delivery/quote", deliveryH.AdminPreQuoteInstant)
			adminOps.POST("/orders/:id/:action", orderH.StaffAction)
			adminOps.GET("/delivery/capabilities", deliveryH.AdminCapabilities)
			adminOps.GET("/inquiries", adminH.ListInquiries)
			adminOps.POST("/inquiries/:id/resolve", adminH.ResolveInquiry)
		}
	}

	return r
}
