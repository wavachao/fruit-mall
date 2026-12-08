package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	pbkdf2Iterations = 100000
	pbkdf2KeyLen     = 32
	merchantSessionTTL = 7 * 24 * time.Hour
	customerSessionTTL = 30 * 24 * time.Hour
)

type merchantAccount struct {
	ID           string    `json:"id"`
	Username     string    `json:"username"`
	Name         string    `json:"name"`
	Role         string    `json:"role"` // "owner" or "staff"
	PasswordHash string    `json:"passwordHash"`
	BoundUserID  string    `json:"boundUserId,omitempty"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
}

type merchantPublic struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	Bound     bool      `json:"bound"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"createdAt"`
}

func (m merchantAccount) public() merchantPublic {
	return merchantPublic{
		ID: m.ID, Username: m.Username, Name: m.Name,
		Role: m.Role, Bound: m.BoundUserID != "", Active: m.Active, CreatedAt: m.CreatedAt,
	}
}

type merchantSession struct {
	MerchantID string    `json:"merchantId"`
	Expires    time.Time `json:"expires"`
}

// pbkdf2SHA256 implements RFC 2898 PBKDF2-HMAC-SHA256 using Go stdlib only.
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := func(key, msg []byte) []byte {
		mac := hmac.New(sha256.New, key)
		mac.Write(msg)
		return mac.Sum(nil)
	}
	hashLen := sha256.Size
	numBlocks := (keyLen + hashLen - 1) / hashLen
	dk := make([]byte, 0, numBlocks*hashLen)
	var blockBuf [4]byte
	for block := 1; block <= numBlocks; block++ {
		blockBuf[0] = byte(block >> 24)
		blockBuf[1] = byte(block >> 16)
		blockBuf[2] = byte(block >> 8)
		blockBuf[3] = byte(block)
		msg := make([]byte, len(salt)+4)
		copy(msg, salt)
		copy(msg[len(salt):], blockBuf[:])
		u := prf(password, msg)
		t := slices.Clone(u)
		for i := 1; i < iter; i++ {
			u = prf(password, u)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func hashPassword(password string) string {
	var salt [16]byte
	if _, err := rand.Read(salt[:]); err != nil {
		panic(err)
	}
	dk := pbkdf2SHA256([]byte(password), salt[:], pbkdf2Iterations, pbkdf2KeyLen)
	return fmt.Sprintf("pbkdf2$sha256$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt[:]), hex.EncodeToString(dk))
}

func verifyPassword(password, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 || parts[0] != "pbkdf2" || parts[1] != "sha256" {
		return false
	}
	iter, err := strconv.Atoi(parts[2])
	if err != nil || iter < 10000 || iter > 500000 {
		return false
	}
	salt, err := hex.DecodeString(parts[3])
	if err != nil || len(salt) < 8 {
		return false
	}
	expected, err := hex.DecodeString(parts[4])
	if err != nil || len(expected) == 0 {
		return false
	}
	actual := pbkdf2SHA256([]byte(password), salt, iter, len(expected))
	return subtle.ConstantTimeCompare(actual, expected) == 1
}

type authLimiter struct {
	mu        sync.Mutex
	failures  map[string][]time.Time
	lastPrune time.Time
}

func newAuthLimiter() *authLimiter {
	return &authLimiter{failures: map[string][]time.Time{}, lastPrune: time.Now()}
}

func (l *authLimiter) pruneLocked(now time.Time) {
	if now.Sub(l.lastPrune) < 5*time.Minute && len(l.failures) < 1000 {
		return
	}
	l.lastPrune = now
	cutoff := now.Add(-15 * time.Minute)
	for k, list := range l.failures {
		recent := list[:0]
		for _, ts := range list {
			if ts.After(cutoff) {
				recent = append(recent, ts)
			}
		}
		if len(recent) == 0 {
			delete(l.failures, k)
		} else {
			l.failures[k] = recent
		}
	}
}

func (l *authLimiter) blocked(key string) bool {
	if l == nil {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	cutoff := now.Add(-15 * time.Minute)
	recent := l.failures[key][:0]
	for _, ts := range l.failures[key] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) == 0 {
		delete(l.failures, key)
		return false
	}
	l.failures[key] = recent
	return len(recent) >= 10
}

func (l *authLimiter) allow(key string, limit int, window time.Duration) bool {
	if l == nil {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	cutoff := now.Add(-window)
	recent := l.failures[key][:0]
	for _, ts := range l.failures[key] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	if len(recent) >= limit {
		l.failures[key] = recent
		return false
	}
	l.failures[key] = append(recent, now)
	return true
}

func (l *authLimiter) recordFailure(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	l.pruneLocked(now)
	l.failures[key] = append(l.failures[key], now)
}

func (l *authLimiter) reset(key string) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.failures, key)
}

func clientKey(r *http.Request, scope string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	ip := host
	if parsed := net.ParseIP(host); parsed != nil && parsed.IsLoopback() {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			parts := strings.Split(xff, ",")
			for i := len(parts) - 1; i >= 0; i-- {
				if candidate := strings.TrimSpace(parts[i]); candidate != "" {
					ip = candidate
					break
				}
			}
		}
	}
	return scope + ":" + ip
}

func pruneExpiredCustomerSessions(d *data, now time.Time) {
	for k, s := range d.Sessions {
		if now.After(s.Expires) {
			delete(d.Sessions, k)
		}
	}
}

func pruneExpiredMerchantSessions(d *data, now time.Time) {
	for k, s := range d.MerchantSessions {
		if now.After(s.Expires) {
			delete(d.MerchantSessions, k)
		}
	}
}

func defaultBossMerchant() merchantAccount {
	username := strings.ToLower(env("MALL_BOSS_USER", "boss"))
	password := env("MALL_BOSS_PASSWORD", "Fruit2026!")
	return merchantAccount{
		ID:           "merchant-owner",
		Username:     username,
		Name:         env("MALL_CONTACT_NAME", "门店主理人"),
		Role:         "owner",
		PasswordHash: hashPassword(password),
		Active:       true,
		CreatedAt:    time.Now(),
	}
}

// resolveMerchant returns the authenticated merchant account (via merchant session token or fallback adminKey).
func (a *api) resolveMerchant(r *http.Request) (*merchantAccount, bool) {
	tok := bearer(r)
	if tok == "" {
		return nil, false
	}
	if a.adminKey != "" && subtle.ConstantTimeCompare([]byte(a.adminKey), []byte(tok)) == 1 {
		return &merchantAccount{ID: "admin-key", Username: "admin-key", Name: "运维管理员", Role: "owner", Active: true}, true
	}
	var found *merchantAccount
	_, _ = a.store.run(false, func(d *data) (any, error) {
		sess, ok := d.MerchantSessions[tok]
		if !ok || time.Now().After(sess.Expires) {
			return nil, nil
		}
		for i := range d.Merchants {
			if d.Merchants[i].ID == sess.MerchantID && d.Merchants[i].Active {
				m := d.Merchants[i]
				found = &m
				break
			}
		}
		return nil, nil
	})
	return found, found != nil
}

// --- Merchant Auth Handlers ---

func (a *api) merchantAuthLogin(w http.ResponseWriter, r *http.Request) (any, error) {
	limKey := clientKey(r, "merchant")
	if a.limiter.blocked(limKey) {
		return nil, apiError{429, "登录失败次数过多，请 15 分钟后再试"}
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Key      string `json:"key"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Username, &req.Password, &req.Key)
	if req.Key != "" {
		if a.adminKey == "" || subtle.ConstantTimeCompare([]byte(a.adminKey), []byte(req.Key)) != 1 {
			a.limiter.recordFailure(limKey)
			return nil, apiError{403, "商家密钥不正确"}
		}
		a.limiter.reset(limKey)
		return map[string]any{
			"token":    req.Key,
			"merchant": merchantPublic{ID: "admin-key", Username: "admin-key", Name: "运维管理员", Role: "owner", Active: true},
		}, nil
	}
	uname := strings.ToLower(req.Username)
	if !bounded(uname, 2, 32) || !bounded(req.Password, 6, 64) {
		a.limiter.recordFailure(limKey)
		return nil, invalid("请输入正确的商家账号和密码")
	}
	res, err := a.store.run(true, func(d *data) (any, error) {
		now := time.Now()
		pruneExpiredMerchantSessions(d, now)
		idx := slices.IndexFunc(d.Merchants, func(m merchantAccount) bool { return m.Username == uname })
		if idx < 0 || !d.Merchants[idx].Active || !verifyPassword(req.Password, d.Merchants[idx].PasswordHash) {
			return nil, apiError{401, "商家账号或密码错误"}
		}
		token := id()
		expires := now.Add(merchantSessionTTL)
		d.MerchantSessions[token] = merchantSession{MerchantID: d.Merchants[idx].ID, Expires: expires}
		return map[string]any{
			"token":     token,
			"expiresAt": expires,
			"merchant":  d.Merchants[idx].public(),
		}, nil
	})
	if err != nil {
		a.limiter.recordFailure(limKey)
		return nil, err
	}
	a.limiter.reset(limKey)
	return res, nil
}

func (a *api) merchantAuthMe(_ http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok {
		return nil, apiError{401, "请先登录商家账号"}
	}
	return m.public(), nil
}

func (a *api) merchantAuthLogout(_ http.ResponseWriter, r *http.Request) (any, error) {
	tok := bearer(r)
	if tok == "" {
		return map[string]bool{"ok": true}, nil
	}
	return a.store.run(true, func(d *data) (any, error) {
		delete(d.MerchantSessions, tok)
		return map[string]bool{"ok": true}, nil
	})
}

func (a *api) merchantChangePassword(w http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok {
		return nil, apiError{401, "请先登录商家账号"}
	}
	if m.ID == "admin-key" {
		return nil, invalid("运维密钥登录不可在线修改密码，请使用商家账号登录")
	}
	limKey := clientKey(r, "merchant-pwd")
	if a.limiter.blocked(limKey) {
		return nil, apiError{429, "密码验证失败次数过多，请 15 分钟后再试"}
	}
	var req struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.OldPassword, &req.NewPassword)
	if !bounded(req.NewPassword, 6, 64) {
		return nil, invalid("新密码长度需为 6–64 位")
	}
	res, err := a.store.run(true, func(d *data) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc merchantAccount) bool { return acc.ID == m.ID })
		if idx < 0 {
			return nil, missing("账号不存在")
		}
		if !verifyPassword(req.OldPassword, d.Merchants[idx].PasswordHash) {
			return nil, apiError{403, "当前密码不正确"}
		}
		d.Merchants[idx].PasswordHash = hashPassword(req.NewPassword)
		// Revoke all previous sessions for this merchant and issue a fresh token.
		for k, s := range d.MerchantSessions {
			if s.MerchantID == m.ID {
				delete(d.MerchantSessions, k)
			}
		}
		newToken := id()
		expires := time.Now().Add(merchantSessionTTL)
		d.MerchantSessions[newToken] = merchantSession{MerchantID: m.ID, Expires: expires}
		return map[string]any{"ok": true, "token": newToken, "expiresAt": expires}, nil
	})
	if err != nil {
		a.limiter.recordFailure(limKey)
		return nil, err
	}
	a.limiter.reset(limKey)
	return res, nil
}

func (a *api) staffListAccounts(_ http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok || m.Role != "owner" {
		return nil, apiError{403, "仅店主账号可管理员工账号"}
	}
	return a.store.run(false, func(d *data) (any, error) {
		out := make([]merchantPublic, 0, len(d.Merchants))
		for _, acc := range d.Merchants {
			out = append(out, acc.public())
		}
		return out, nil
	})
}

func (a *api) staffCreateAccount(w http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok || m.Role != "owner" {
		return nil, apiError{403, "仅店主账号可创建员工账号"}
	}
	var req struct {
		Username string `json:"username"`
		Name     string `json:"name"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Username, &req.Name, &req.Password, &req.Role)
	req.Username = strings.ToLower(req.Username)
	if !bounded(req.Username, 3, 24) || !bounded(req.Name, 1, 24) || !bounded(req.Password, 6, 64) {
		return nil, invalid("账号需 3–24 位，密码需 6–64 位，姓名不能为空")
	}
	if req.Role != "owner" && req.Role != "staff" {
		req.Role = "staff"
	}
	return a.store.run(true, func(d *data) (any, error) {
		if slices.ContainsFunc(d.Merchants, func(acc merchantAccount) bool { return acc.Username == req.Username }) {
			return nil, conflict("该商家账号已存在")
		}
		acc := merchantAccount{
			ID:           "m-" + id()[:10],
			Username:     req.Username,
			Name:         req.Name,
			Role:         req.Role,
			PasswordHash: hashPassword(req.Password),
			Active:       true,
			CreatedAt:    time.Now(),
		}
		d.Merchants = append(d.Merchants, acc)
		return acc.public(), nil
	})
}

func (a *api) staffDeleteAccount(_ http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok || m.Role != "owner" {
		return nil, apiError{403, "仅店主账号可删除员工账号"}
	}
	targetID := r.PathValue("id")
	if targetID == m.ID {
		return nil, conflict("不能删除当前登录的账号")
	}
	return a.store.run(true, func(d *data) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc merchantAccount) bool { return acc.ID == targetID })
		if idx < 0 {
			return nil, missing("账号不存在")
		}
		if d.Merchants[idx].Role == "owner" {
			owners := 0
			for _, acc := range d.Merchants {
				if acc.Role == "owner" && acc.Active {
					owners++
				}
			}
			if owners <= 1 {
				return nil, conflict("至少保留一个店主账号")
			}
		}
		d.Merchants = slices.Delete(d.Merchants, idx, idx+1)
		for k, s := range d.MerchantSessions {
			if s.MerchantID == targetID {
				delete(d.MerchantSessions, k)
			}
		}
		return map[string]bool{"deleted": true}, nil
	})
}

// --- Customer Auth Handlers (Phone Register / Login / Logout / Bind) ---

func (a *api) customerRegister(w http.ResponseWriter, r *http.Request) (any, error) {
	if a.catalogOnly {
		return nil, apiError{403, "当前仅开放商品展示和咨询"}
	}
	limKey := clientKey(r, "cust-reg")
	if a.limiter.blocked(limKey) {
		return nil, apiError{429, "操作过于频繁，请稍后再试"}
	}
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
		Name     string `json:"name"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Phone, &req.Password, &req.Name)
	if !mobile.MatchString(req.Phone) {
		return nil, invalid("请输入有效的 11 位手机号")
	}
	if !bounded(req.Password, 6, 64) {
		return nil, invalid("密码长度需为 6–64 位")
	}
	if req.Name == "" {
		req.Name = "果友" + req.Phone[7:]
	} else if !bounded(req.Name, 1, 24) {
		return nil, invalid("昵称应为 1–24 个字")
	}
	return a.store.run(true, func(d *data) (any, error) {
		now := time.Now()
		pruneExpiredCustomerSessions(d, now)
		if _, exists := d.PhoneUsers[req.Phone]; exists {
			a.limiter.recordFailure(limKey)
			return nil, conflict("该手机号已注册，请直接登录")
		}
		uid := "u-" + id()[:16]
		u := &user{ID: uid, Name: req.Name, Phone: req.Phone, AuthType: "phone"}
		d.Users[uid] = u
		d.PhoneUsers[req.Phone] = uid
		d.Credentials[uid] = hashPassword(req.Password)
		token := id()
		d.Sessions[token] = session{UserID: uid, Expires: now.Add(customerSessionTTL)}
		return map[string]any{"token": token, "user": buildUserView(u, d)}, nil
	})
}

func (a *api) customerLogin(w http.ResponseWriter, r *http.Request) (any, error) {
	if a.catalogOnly {
		return nil, apiError{403, "当前仅开放商品展示和咨询"}
	}
	limKey := clientKey(r, "cust-login")
	if a.limiter.blocked(limKey) {
		return nil, apiError{429, "登录尝试过于频繁，请 15 分钟后再试"}
	}
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Phone, &req.Password)
	if !mobile.MatchString(req.Phone) || !bounded(req.Password, 6, 64) {
		a.limiter.recordFailure(limKey)
		return nil, invalid("请输入正确的手机号和密码")
	}
	res, err := a.store.run(true, func(d *data) (any, error) {
		now := time.Now()
		pruneExpiredCustomerSessions(d, now)
		uid, ok := d.PhoneUsers[req.Phone]
		if !ok || d.Users[uid] == nil || !verifyPassword(req.Password, d.Credentials[uid]) {
			return nil, apiError{401, "手机号或密码错误"}
		}
		token := id()
		d.Sessions[token] = session{UserID: uid, Expires: now.Add(customerSessionTTL)}
		return map[string]any{"token": token, "user": buildUserView(d.Users[uid], d)}, nil
	})
	if err != nil {
		a.limiter.recordFailure(limKey)
		return nil, err
	}
	a.limiter.reset(limKey)
	return res, nil
}

func (a *api) customerLogout(_ http.ResponseWriter, r *http.Request) (any, error) {
	tok := bearer(r)
	if tok == "" {
		return map[string]bool{"ok": true}, nil
	}
	return a.store.run(true, func(d *data) (any, error) {
		delete(d.Sessions, tok)
		return map[string]bool{"ok": true}, nil
	})
}

func (a *api) merchantBindCustomer(w http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok {
		return nil, apiError{401, "请先登录商家账号"}
	}
	if m.ID == "admin-key" {
		return nil, invalid("请使用商家账号登录后再绑定微信")
	}
	var req struct {
		CustomerToken string `json:"customerToken"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.CustomerToken)
	if req.CustomerToken == "" {
		return nil, invalid("请先在小程序登录您的微信或顾客账号")
	}
	return a.store.run(true, func(d *data) (any, error) {
		sess, ok := d.Sessions[req.CustomerToken]
		if !ok || time.Now().After(sess.Expires) || d.Users[sess.UserID] == nil {
			return nil, apiError{401, "当前微信登录状态已过期，请重新登录"}
		}
		// Unbind this customer from any other merchant first to keep 1:1 mapping clean.
		for i := range d.Merchants {
			if d.Merchants[i].BoundUserID == sess.UserID && d.Merchants[i].ID != m.ID {
				d.Merchants[i].BoundUserID = ""
			}
		}
		idx := slices.IndexFunc(d.Merchants, func(acc merchantAccount) bool { return acc.ID == m.ID })
		if idx < 0 {
			return nil, missing("商家账号不存在")
		}
		d.Merchants[idx].BoundUserID = sess.UserID
		return d.Merchants[idx].public(), nil
	})
}

func (a *api) merchantUnbindCustomer(_ http.ResponseWriter, r *http.Request) (any, error) {
	m, ok := a.resolveMerchant(r)
	if !ok {
		return nil, apiError{401, "请先登录商家账号"}
	}
	return a.store.run(true, func(d *data) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc merchantAccount) bool { return acc.ID == m.ID })
		if idx < 0 {
			return nil, missing("商家账号不存在")
		}
		d.Merchants[idx].BoundUserID = ""
		return d.Merchants[idx].public(), nil
	})
}

func merchantSSO(u *user, d *data, _ http.ResponseWriter, _ *http.Request) (any, error) {
	idx := slices.IndexFunc(d.Merchants, func(acc merchantAccount) bool {
		return acc.Active && acc.BoundUserID != "" && acc.BoundUserID == u.ID
	})
	if idx < 0 {
		return nil, apiError{403, "当前微信未绑定商家权限"}
	}
	now := time.Now()
	pruneExpiredMerchantSessions(d, now)
	token := id()
	expires := now.Add(merchantSessionTTL)
	d.MerchantSessions[token] = merchantSession{MerchantID: d.Merchants[idx].ID, Expires: expires}
	return map[string]any{
		"token":     token,
		"expiresAt": expires,
		"merchant":  d.Merchants[idx].public(),
	}, nil
}

type orderCounts struct {
	Unpaid    int `json:"unpaid"`
	Paid      int `json:"paid"`
	Shipped   int `json:"shipped"`
	Refunding int `json:"refunding"`
	Total     int `json:"total"`
}

type userProfileView struct {
	*user
	IsMerchant   bool        `json:"isMerchant"`
	MerchantRole string      `json:"merchantRole,omitempty"`
	MerchantName string      `json:"merchantName,omitempty"`
	OrderCounts  orderCounts `json:"orderCounts"`
	CartCount    int         `json:"cartCount"`
	CartItems    []cartLine  `json:"cartItems"`
}

func buildUserView(u *user, d *data) userProfileView {
	items := cartLines(u, d)
	cartCount := 0
	for _, item := range items {
		cartCount += item.Qty
	}
	var counts orderCounts
	for _, o := range d.Orders {
		if o == nil || o.UserID != u.ID {
			continue
		}
		counts.Total++
		switch o.Status {
		case unpaid:
			counts.Unpaid++
		case paid:
			counts.Paid++
		case shipped:
			counts.Shipped++
		case refunding:
			counts.Refunding++
		}
	}
	v := userProfileView{
		user:        u,
		OrderCounts: counts,
		CartCount:   cartCount,
		CartItems:   items,
	}
	for _, acc := range d.Merchants {
		if acc.Active && acc.BoundUserID != "" && acc.BoundUserID == u.ID {
			v.IsMerchant = true
			v.MerchantRole = acc.Role
			v.MerchantName = acc.Name
			break
		}
	}
	return v
}

func bindCustomerPhone(u *user, d *data, w http.ResponseWriter, r *http.Request) (any, error) {
	var req struct {
		Phone    string `json:"phone"`
		Password string `json:"password"`
	}
	if err := input(w, r, &req); err != nil {
		return nil, err
	}
	trim(&req.Phone, &req.Password)
	if !mobile.MatchString(req.Phone) || !bounded(req.Password, 6, 64) {
		return nil, invalid("请填写有效的 11 位手机号和 6–64 位密码")
	}
	if existingUID, exists := d.PhoneUsers[req.Phone]; exists && existingUID != u.ID {
		return nil, conflict("该手机号已被其他账号绑定")
	}
	if u.Phone != "" && u.Phone != req.Phone {
		delete(d.PhoneUsers, u.Phone)
	}
	u.Phone = req.Phone
	d.PhoneUsers[req.Phone] = u.ID
	d.Credentials[u.ID] = hashPassword(req.Password)
	return buildUserView(u, d), nil
}
