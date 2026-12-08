package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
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

	route("GET /api/health", func(_ http.ResponseWriter, _ *http.Request) (any, error) {
		return map[string]any{"ok": true, "demo": a.demo, "catalogOnly": a.catalogOnly}, nil
	})
	route("POST /api/session", a.signIn)
	route("GET /api/categories", func(_ http.ResponseWriter, _ *http.Request) (any, error) {
		if a.catalogOnly {
			return slices.DeleteFunc(slices.Clone(categories), func(c category) bool { return c.Image == "" }), nil
		}
		return categories, nil
	})
	route("GET /api/products", a.products)
	route("GET /api/products/{id}", a.product)
	route("GET /api/store", a.merchant)
	route("GET /api/coupons", rewardList)
	route("GET /api/benefit", func(_ http.ResponseWriter, _ *http.Request) (any, error) {
		return privilege, nil
	})
	account("GET /api/me", false, func(u *user, _ *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
		return u, nil
	})
	account("PUT /api/me", true, profile)
	account("PUT /api/history/{id}", true, history)
	account("PUT /api/favorites/{id}", true, favorite)
	account("POST /api/check-in", true, checkIn)
	account("POST /api/coupons", true, claimCoupon)
	account("POST /api/draw", true, a.draw)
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
	route("GET /api/admin/orders", a.staffOrders)
	route("POST /api/admin/orders/{id}/{action}", a.staffChangeOrder)
	route("GET /api/admin/inquiries", a.staffInquiries)
	return mux
}

func input(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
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
	var userID string
	switch {
	case a.demo && req.Code == "local-demo":
		userID = "demo-" + id()
	case a.appID != "" && a.secret != "" && req.Code != "" && len(req.Code) <= 256:
		var err error
		userID, err = a.wechatUser(r.Context(), req.Code)
		if err != nil {
			return nil, err
		}
	default:
		return nil, apiError{503, "登录服务尚未配置"}
	}
	token := id()
	return a.store.run(true, func(d *data) (any, error) {
		now := time.Now()
		for key, existing := range d.Sessions {
			if now.After(existing.Expires) {
				delete(d.Sessions, key)
			}
		}
		if d.Users[userID] == nil {
			d.Users[userID] = &user{ID: userID, Name: "微信用户"}
		}
		d.Sessions[token] = session{userID, now.Add(30 * 24 * time.Hour)}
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

func (a *api) products(_ http.ResponseWriter, r *http.Request) (any, error) {
	return a.store.run(false, func(d *data) (any, error) {
		result := make([]product, 0)
		q := r.URL.Query()
		sales := map[string]int{}
		for _, o := range d.Orders {
			if o.Status == paid || o.Status == shipped || o.Status == completed {
				for _, line := range o.Items {
					sales[line.SKU] += line.Qty
				}
			}
		}
		for _, p := range catalog {
			if (q.Get("category") == "" || p.Category == q.Get("category")) && matches(p, q.Get("q")) {
				p = withStock(p, d.Stock)
				if q.Get("stock") == "1" && !slices.ContainsFunc(p.SKUs, func(s sku) bool { return s.Stock > 0 }) {
					continue
				}
				for _, sku := range p.SKUs {
					p.Sold += sales[sku.ID]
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
		}
		return result, nil
	})
}

func (a *api) product(_ http.ResponseWriter, r *http.Request) (any, error) {
	p, ok := findProduct(r.PathValue("id"))
	if !ok {
		return nil, missing("商品不存在")
	}
	return a.store.run(false, func(d *data) (any, error) {
		return withStock(p, d.Stock), nil
	})
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func (a *api) merchant(_ http.ResponseWriter, _ *http.Request) (any, error) {
	name := env("MALL_STORE_NAME", "鲜果集")
	return map[string]string{
		"name":        name,
		"contact":     env("MALL_CONTACT_NAME", "门店客服"),
		"address":     os.Getenv("MALL_CONTACT_ADDRESS"),
		"phone":       os.Getenv("MALL_CONTACT_PHONE"),
		"latitude":    os.Getenv("MALL_CONTACT_LATITUDE"),
		"longitude":   os.Getenv("MALL_CONTACT_LONGITUDE"),
		"description": name + "提供时令水果、南北干货、湖南特产与鲜果礼盒的商品展示和采购咨询。",
	}, nil
}

func (a *api) staff(r *http.Request) bool {
	return a.adminKey != "" && subtle.ConstantTimeCompare([]byte(a.adminKey), []byte(bearer(r))) == 1
}

func (a *api) staffInquiries(_ http.ResponseWriter, r *http.Request) (any, error) {
	if !a.staff(r) {
		return nil, apiError{403, "无权访问"}
	}
	return a.store.run(false, func(d *data) (any, error) { return d.Inquiries, nil })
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
	a := &api{
		store: s, demo: os.Getenv("MALL_DEMO") == "1", appID: os.Getenv("WECHAT_APP_ID"),
		catalogOnly: os.Getenv("MALL_CATALOG_ONLY") == "1",
		secret:      os.Getenv("WECHAT_APP_SECRET"), adminKey: os.Getenv("MALL_ADMIN_KEY"),
		client: &http.Client{Timeout: 6 * time.Second},
	}
	httpServer := &http.Server{
		Addr: env("MALL_LISTEN", "127.0.0.1:8787"), Handler: a.routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 30 * time.Second,
	}
	log.Printf("鲜果集 API http://%s (demo=%t)", httpServer.Addr, a.demo)
	if err := httpServer.ListenAndServe(); err != nil {
		log.Fatal(fmt.Errorf("serve: %w", err))
	}
}
