package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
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

type apiError struct {
	status int
	msg    string
}

func (e apiError) Error() string { return e.msg }

func invalid(message string) error  { return apiError{400, message} }
func missing(message string) error  { return apiError{404, message} }
func conflict(message string) error { return apiError{409, message} }

type endpoint func(http.ResponseWriter, *http.Request) (any, error)
type accountEndpoint func(*user, *data, http.ResponseWriter, *http.Request) (any, error)

func (a *api) routes() http.Handler {
	mux := http.NewServeMux()
	route := func(pattern string, handler endpoint) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			result, err := handler(w, r)
			if err != nil {
				var failure apiError
				if !errors.As(err, &failure) {
					log.Print(err)
					failure = apiError{500, "服务器暂时无法处理请求"}
				}
				w.WriteHeader(failure.status)
				result = map[string]string{"error": failure.msg}
			}
			if err := json.NewEncoder(w).Encode(result); err != nil {
				log.Printf("write response: %v", err)
			}
		})
	}
	account := func(pattern string, write bool, handler accountEndpoint) {
		route(pattern, func(w http.ResponseWriter, r *http.Request) (any, error) {
			if a.catalogOnly {
				return nil, apiError{403, "当前仅开放商品展示和咨询"}
			}
			return a.store.run(write, func(d *data) (any, error) {
				session, ok := d.Sessions[bearer(r)]
				if !ok || time.Now().After(session.Expires) || d.Users[session.UserID] == nil {
					return nil, apiError{401, "请重新登录"}
				}
				return handler(d.Users[session.UserID], d, w, r)
			})
		})
	}

	// Embedded Web Merchant Admin Console & uploaded assets
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		target := "admin/"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		w.Header().Set("Location", target)
		w.WriteHeader(http.StatusFound)
	})
	mux.Handle("GET /admin/", adminUIHandler())
	mux.HandleFunc("GET /api/uploads/{name}", a.serveUpload)

	// Public storefront APIs
	route("GET /api/health", func(_ http.ResponseWriter, _ *http.Request) (any, error) {
		return map[string]any{
			"ok":          true,
			"demo":        a.demo,
			"catalogOnly": a.catalogOnly,
			"wechatLogin": a.appID != "" && a.secret != "",
		}, nil
	})
	route("POST /api/session", a.signIn)
	route("POST /api/auth/register", a.customerRegister)
	route("POST /api/auth/login", a.customerLogin)
	route("POST /api/auth/logout", a.customerLogout)
	account("POST /api/auth/bind-phone", true, bindCustomerPhone)
	account("POST /api/auth/merchant-sso", true, merchantSSO)
	route("GET /api/categories", a.listCategories)
	route("GET /api/products", a.products)
	route("GET /api/products/{id}", a.product)
	route("GET /api/store", a.merchant)
	route("POST /api/store/like", a.likeStore)
	route("GET /api/coupons", a.rewardList)
	route("GET /api/campaigns", a.listCampaigns)
	route("GET /api/groups", a.listGroups)
	route("GET /api/benefit", func(_ http.ResponseWriter, _ *http.Request) (any, error) {
		return privilege, nil
	})

	// Customer authenticated APIs
	account("GET /api/me", false, func(u *user, d *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
		return buildUserView(u, d), nil
	})
	account("PUT /api/me", true, profile)
	account("PUT /api/history/{id}", true, history)
	account("PUT /api/favorites/{id}", true, favorite)
	account("POST /api/check-in", true, checkIn)
	account("POST /api/coupons", true, claimCoupon)
	account("POST /api/draw", true, a.draw)
	account("POST /api/groups", true, joinOrCreateGroup)
	account("PUT /api/addresses/{id}", true, editAddress)
	account("DELETE /api/addresses/{id}", true, deleteAddress)
	account("GET /api/cart", false, listCart)
	account("PUT /api/cart/{id}", true, editCart)
	account("POST /api/quote", false, quoteOrder)
	account("POST /api/orders", true, createOrder)
	account("GET /api/orders", false, listOrders)
	account("GET /api/orders/{id}", false, getOrder)
	account("POST /api/orders/{id}/{action}", true, a.changeOrder)
	if a.catalogOnly {
		route("POST /api/inquiries", a.publicInquiry)
	} else {
		account("POST /api/inquiries", true, saveInquiry)
	}

	// Merchant Admin APIs
	route("POST /api/admin/login", a.staffLogin)
	route("POST /api/admin/auth/login", a.merchantAuthLogin)
	route("GET /api/admin/auth/me", a.merchantAuthMe)
	route("POST /api/admin/auth/logout", a.merchantAuthLogout)
	route("POST /api/admin/auth/password", a.merchantChangePassword)
	route("POST /api/admin/auth/bind-user", a.merchantBindCustomer)
	route("POST /api/admin/auth/unbind-user", a.merchantUnbindCustomer)
	route("GET /api/admin/staff", a.staffListAccounts)
	route("POST /api/admin/staff", a.staffCreateAccount)
	route("DELETE /api/admin/staff/{id}", a.staffDeleteAccount)
	route("GET /api/admin/stats", a.staffStats)
	route("GET /api/admin/products", a.staffProducts)
	route("POST /api/admin/products", a.staffCreateProduct)
	route("PUT /api/admin/products/{id}", a.staffUpdateProduct)
	route("DELETE /api/admin/products/{id}", a.staffDeleteProduct)
	route("POST /api/admin/upload", a.staffUploadImage)
	route("GET /api/admin/categories", a.staffCategories)
	route("POST /api/admin/categories", a.staffSaveCategory)
	route("DELETE /api/admin/categories/{id}", a.staffDeleteCategory)
	route("GET /api/admin/store", a.staffStore)
	route("PUT /api/admin/store", a.staffUpdateStore)
	route("GET /api/admin/campaigns", a.staffCampaigns)
	route("POST /api/admin/campaigns", a.staffSaveCampaign)
	route("DELETE /api/admin/campaigns/{id}", a.staffDeleteCampaign)
	route("GET /api/admin/coupons", a.staffCoupons)
	route("POST /api/admin/coupons", a.staffSaveCoupon)
	route("DELETE /api/admin/coupons/{id}", a.staffDeleteCoupon)
	route("GET /api/admin/orders", a.staffOrders)
	route("POST /api/admin/orders/{id}/{action}", a.staffChangeOrder)
	route("GET /api/admin/inquiries", a.staffInquiries)
	route("POST /api/admin/inquiries/{id}/resolve", a.staffResolveInquiry)
	return mux
}

func input(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil || dec.Decode(new(any)) != io.EOF {
		return invalid("请求内容无效")
	}
	return nil
}

func bearer(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token
}

func id() string {
	var raw [24]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(raw[:])
}

func (a *api) signIn(w http.ResponseWriter, r *http.Request) (any, error) {
	if a.catalogOnly {
		return nil, apiError{403, "浏览和咨询无需登录"}
	}
	var req struct{ Code string }
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	var userID, authType string
	switch {
	case a.demo && req.Code == "local-demo":
		userID = "demo-" + id()
		authType = "demo"
	case a.appID != "" && a.secret != "" && req.Code != "" && len(req.Code) <= 256:
		var err error
		userID, err = a.wechatUser(r.Context(), req.Code)
		if err != nil {
			return nil, err
		}
		authType = "wechat"
	default:
		return nil, apiError{503, "登录服务尚未配置"}
	}
	token := id()
	return a.store.run(true, func(d *data) (any, error) {
		now := time.Now()
		pruneExpiredCustomerSessions(d, now)
		if d.Users[userID] == nil {
			d.Users[userID] = &user{ID: userID, Name: "微信用户", AuthType: authType}
		} else if d.Users[userID].AuthType == "" {
			d.Users[userID].AuthType = authType
		}
		d.Sessions[token] = session{userID, now.Add(customerSessionTTL)}
		return map[string]string{"token": token}, nil
	})
}

func (a *api) wechatUser(ctx context.Context, code string) (string, error) {
	params := url.Values{"appid": {a.appID}, "secret": {a.secret}, "js_code": {code}, "grant_type": {"authorization_code"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.weixin.qq.com/sns/jscode2session?"+params.Encode(), nil)
	if err != nil {
		return "", apiError{502, "微信登录暂不可用"}
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return "", apiError{502, "微信登录暂不可用"}
	}
	defer resp.Body.Close()
	var reply struct {
		OpenID  string `json:"openid"`
		ErrCode int    `json:"errcode"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&reply) != nil {
		return "", apiError{502, "微信登录暂不可用"}
	}
	if reply.ErrCode != 0 || reply.OpenID == "" {
		return "", apiError{401, "微信登录凭证无效"}
	}
	sum := sha256.Sum256([]byte(a.appID + ":" + reply.OpenID))
	return hex.EncodeToString(sum[:]), nil
}

func (a *api) listCategories(_ http.ResponseWriter, _ *http.Request) (any, error) {
	return a.store.run(false, func(d *data) (any, error) {
		cats := sortedCategories(d.Categories)
		if a.catalogOnly {
			return slices.DeleteFunc(cats, func(c category) bool { return c.Image == "" }), nil
		}
		return cats, nil
	})
}

func productSales(d *data) map[string]int {
	sales := map[string]int{}
	for _, o := range d.Orders {
		if o.Status == paid || o.Status == shipped || o.Status == completed {
			for _, line := range o.Items {
				sales[line.SKU] += line.Qty
			}
		}
	}
	return sales
}

func (a *api) products(_ http.ResponseWriter, r *http.Request) (any, error) {
	return a.store.run(false, func(d *data) (any, error) {
		result := make([]product, 0)
		q := r.URL.Query()
		sales := productSales(d)
		for _, p := range d.Products {
			if !p.OnSale {
				continue
			}
			if q.Get("self") == "1" && !p.SelfOperated {
				continue
			}
			if q.Get("featured") == "1" && !p.Featured {
				continue
			}
			if (q.Get("category") == "" || p.Category == q.Get("category")) && matches(p, q.Get("q")) {
				p = withStock(p, d.Stock)
				if q.Get("stock") == "1" && !slices.ContainsFunc(p.SKUs, func(s sku) bool { return s.Stock > 0 }) {
					continue
				}
				for _, s := range p.SKUs {
					p.Sold += sales[s.ID]
				}
				result = append(result, p)
			}
		}
		switch q.Get("sort") {
		case "sales":
			slices.SortStableFunc(result, func(a, b product) int { return b.Sold - a.Sold })
		case "price":
			slices.SortStableFunc(result, func(a, b product) int { return a.Price - b.Price })
		case "price-desc":
			slices.SortStableFunc(result, func(a, b product) int { return b.Price - a.Price })
		default:
			slices.SortStableFunc(result, func(a, b product) int { return a.SortOrder - b.SortOrder })
		}
		return result, nil
	})
}

func (a *api) product(_ http.ResponseWriter, r *http.Request) (any, error) {
	key := r.PathValue("id")
	return a.store.run(false, func(d *data) (any, error) {
		p, ok := d.findProduct(key)
		if !ok || !p.OnSale {
			return nil, missing("商品不存在")
		}
		sales := productSales(d)
		p = withStock(p, d.Stock)
		for _, s := range p.SKUs {
			p.Sold += sales[s.ID]
		}
		return p, nil
	})
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func (a *api) merchant(_ http.ResponseWriter, _ *http.Request) (any, error) {
	return a.store.run(false, func(d *data) (any, error) {
		st := d.Store
		if !st.Customized {
			def := defaultStoreProfile()
			if st.Likes > 0 {
				def.Likes = st.Likes
			}
			if st.Views > 0 {
				def.Views = st.Views
			}
			st = def
		}
		return st, nil
	})
}

func (a *api) likeStore(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.limiter.allow(clientKey(r, "store-like"), 20, 15*time.Minute) {
		return nil, apiError{429, "点赞过于频繁，请稍后再试"}
	}
	return a.store.run(true, func(d *data) (any, error) {
		if d.Store.Name == "" {
			d.Store = defaultStoreProfile()
		}
		d.Store.Likes++
		return map[string]int{"likes": d.Store.Likes}, nil
	})
}

func (a *api) staff(r *http.Request) bool {
	_, ok := a.resolveMerchant(r)
	return ok
}

func (a *api) staffInquiries(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		if len(d.Inquiries) == 0 {
			return []inquiry{}, nil
		}
		return slices.Clone(d.Inquiries), nil
	})
}

func bounded(value string, minLen, maxLen int) bool {
	length := utf8.RuneCountInString(value)
	return length >= minLen && length <= maxLen
}

func trim(values ...*string) {
	for _, value := range values {
		*value = strings.TrimSpace(*value)
	}
}

func main() {
	s, err := openStore(env("MALL_DATA", "data/store.json"))
	if err != nil {
		log.Fatal(err)
	}
	demo := os.Getenv("MALL_DEMO") == "1"
	adminKey := strings.TrimSpace(os.Getenv("MALL_ADMIN_KEY"))
	if adminKey == "" && demo {
		adminKey = "admin123"
	}
	a := &api{
		store: s, demo: demo, appID: os.Getenv("WECHAT_APP_ID"),
		catalogOnly: os.Getenv("MALL_CATALOG_ONLY") == "1",
		secret:      os.Getenv("WECHAT_APP_SECRET"), adminKey: adminKey,
		limiter:     newAuthLimiter(),
		client:      &http.Client{Timeout: 6 * time.Second},
	}
	httpServer := &http.Server{
		Addr: env("MALL_LISTEN", "127.0.0.1:8787"), Handler: a.routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second,
	}
	log.Printf("鲜果集 API http://%s (demo=%t, admin=%t) | 商家后台: http://%s/admin/", httpServer.Addr, a.demo, a.adminKey != "", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(fmt.Errorf("serve: %w", err))
	}
}
