package service

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"fruitmall/internal/domain"
	"fruitmall/internal/pkg/security"
	"fruitmall/internal/repository"
)

const (
	MerchantSessionTTL = 7 * 24 * time.Hour
	CustomerSessionTTL = 30 * 24 * time.Hour
)

type AuthService struct {
	store       repository.Store
	limiter     *security.Limiter
	httpClient  *http.Client
	demo        bool
	catalogOnly bool
	appID       string
	secret      string
	adminKey    string
}

func NewAuthService(
	store repository.Store,
	limiter *security.Limiter,
	client *http.Client,
	demo, catalogOnly bool,
	appID, secret, adminKey string,
) *AuthService {
	if client == nil {
		client = &http.Client{Timeout: 6 * time.Second}
	}
	return &AuthService{
		store:       store,
		limiter:     limiter,
		httpClient:  client,
		demo:        demo,
		catalogOnly: catalogOnly,
		appID:       appID,
		secret:      secret,
		adminKey:    adminKey,
	}
}

func (s *AuthService) Limiter() *security.Limiter { return s.limiter }

func (s *AuthService) WeChatConfigured() bool { return s.appID != "" && s.secret != "" }

func pruneExpiredCustomerSessions(d *repository.StoreData, now time.Time) {
	for k, sess := range d.Sessions {
		if now.After(sess.Expires) {
			delete(d.Sessions, k)
		}
	}
}

func pruneExpiredMerchantSessions(d *repository.StoreData, now time.Time) {
	for k, sess := range d.MerchantSessions {
		if now.After(sess.Expires) {
			delete(d.MerchantSessions, k)
		}
	}
}

func CartLines(u *domain.User, d *repository.StoreData) []domain.CartLine {
	result := make([]domain.CartLine, 0, len(u.Cart))
	for _, line := range u.Cart {
		p, sku, ok := d.FindSKU(line.SKU)
		if ok && p.OnSale {
			result = append(result, domain.CartLine{
				OrderLine: domain.OrderLine{
					CartEntry: line,
					ProductID: p.ID,
					Category:  p.Category,
					Name:      p.Name,
					Label:     sku.Label,
					Image:     p.Image,
					Price:     sku.Price,
				},
				Stock: d.Stock[sku.ID],
			})
		}
	}
	return result
}

func BuildUserView(u *domain.User, d *repository.StoreData) domain.UserProfileView {
	items := CartLines(u, d)
	cartCount := 0
	for _, item := range items {
		cartCount += item.Qty
	}
	var counts domain.OrderCounts
	for _, o := range d.Orders {
		if o == nil || o.UserID != u.ID {
			continue
		}
		counts.Total++
		switch o.Status {
		case domain.OrderUnpaid:
			counts.Unpaid++
		case domain.OrderPaid:
			counts.Paid++
		case domain.OrderShipped:
			counts.Shipped++
		case domain.OrderRefunding:
			counts.Refunding++
		}
	}
	pubUser := *u
	pubUser.WeChatOpenID = ""
	v := domain.UserProfileView{
		User:        &pubUser,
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

func (s *AuthService) ResolveCustomer(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	var uid string
	_, _ = s.store.Run(false, func(d *repository.StoreData) (any, error) {
		sess, ok := d.Sessions[token]
		if !ok || time.Now().After(sess.Expires) || d.Users[sess.UserID] == nil {
			return nil, nil
		}
		uid = sess.UserID
		return nil, nil
	})
	return uid, uid != ""
}

func (s *AuthService) ResolveMerchant(token string) (*domain.MerchantAccount, bool) {
	if token == "" {
		return nil, false
	}
	if s.adminKey != "" && subtle.ConstantTimeCompare([]byte(s.adminKey), []byte(token)) == 1 {
		return &domain.MerchantAccount{
			ID: "admin-key", Username: "admin-key", Name: "运维管理员", Role: "owner", Active: true,
		}, true
	}
	var found *domain.MerchantAccount
	_, _ = s.store.Run(false, func(d *repository.StoreData) (any, error) {
		sess, ok := d.MerchantSessions[token]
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

func (s *AuthService) SignInWeChat(ctx context.Context, code string) (map[string]string, error) {
	if s.catalogOnly {
		return nil, domain.ErrForbidden("浏览和咨询无需登录")
	}
	var userID, openID, authType string
	switch {
	case s.demo && code == "local-demo":
		userID = "demo-" + domain.RandomID()
		authType = "demo"
	case s.appID != "" && s.secret != "" && code != "" && len(code) <= 256:
		var err error
		userID, openID, err = s.wechatUser(ctx, code)
		if err != nil {
			return nil, err
		}
		authType = "wechat"
	default:
		return nil, domain.ErrUnavailable("登录服务尚未配置")
	}
	token := domain.RandomID()
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		now := time.Now()
		pruneExpiredCustomerSessions(d, now)
		if d.Users[userID] == nil {
			d.Users[userID] = &domain.User{ID: userID, Name: "微信用户", AuthType: authType, WeChatOpenID: openID}
		} else {
			if d.Users[userID].AuthType == "" {
				d.Users[userID].AuthType = authType
			}
			if openID != "" {
				d.Users[userID].WeChatOpenID = openID
			}
		}
		d.Sessions[token] = domain.Session{UserID: userID, Expires: now.Add(CustomerSessionTTL)}
		return map[string]string{"token": token}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]string), nil
}

func (s *AuthService) wechatUser(ctx context.Context, code string) (string, string, error) {
	params := url.Values{
		"appid":      {s.appID},
		"secret":     {s.secret},
		"js_code":    {code},
		"grant_type": {"authorization_code"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.weixin.qq.com/sns/jscode2session?"+params.Encode(), nil)
	if err != nil {
		return "", "", domain.ErrBadGateway("微信登录暂不可用")
	}
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", "", domain.ErrBadGateway("微信登录暂不可用")
	}
	defer resp.Body.Close()
	var reply struct {
		OpenID  string `json:"openid"`
		ErrCode int    `json:"errcode"`
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 65536)).Decode(&reply) != nil {
		return "", "", domain.ErrBadGateway("微信登录暂不可用")
	}
	if reply.ErrCode != 0 || reply.OpenID == "" {
		return "", "", domain.ErrUnauthorized("微信登录凭证无效")
	}
	sum := sha256.Sum256([]byte(s.appID + ":" + reply.OpenID))
	return hex.EncodeToString(sum[:]), reply.OpenID, nil
}

func (s *AuthService) CustomerRegister(limKey, phone, password, name string) (map[string]any, error) {
	if s.catalogOnly {
		return nil, domain.ErrForbidden("当前仅开放商品展示和咨询")
	}
	if s.limiter.Blocked(limKey) {
		return nil, domain.ErrRateLimit("操作过于频繁，请稍后再试")
	}
	domain.Trim(&phone, &password, &name)
	if !domain.MobileRegex.MatchString(phone) {
		return nil, domain.ErrInvalid("请输入有效的 11 位手机号")
	}
	if !domain.Bounded(password, 6, 64) {
		return nil, domain.ErrInvalid("密码长度需为 6–64 位")
	}
	if name != "" && !domain.Bounded(name, 1, 24) {
		return nil, domain.ErrInvalid("昵称应为 1–24 个字")
	}
	pwHash := security.HashPassword(password)
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		now := time.Now()
		pruneExpiredCustomerSessions(d, now)
		if _, exists := d.PhoneUsers[phone]; exists {
			s.limiter.RecordFailure(limKey)
			return nil, domain.ErrConflict("该手机号已注册，请直接登录")
		}
		displayName := name
		if displayName == "" {
			sf := domain.NormalizeStorefrontConfig(d.Store.Storefront.PresetID, d.Store.Storefront)
			displayName = sf.Terminology.MemberTerm + phone[7:]
		}
		uid := "u-" + domain.RandomID()[:16]
		u := &domain.User{ID: uid, Name: displayName, Phone: phone, AuthType: "phone"}
		d.Users[uid] = u
		d.PhoneUsers[phone] = uid
		d.Credentials[uid] = pwHash
		token := domain.RandomID()
		d.Sessions[token] = domain.Session{UserID: uid, Expires: now.Add(CustomerSessionTTL)}
		return map[string]any{"token": token, "user": BuildUserView(u, d)}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]any), nil
}

func (s *AuthService) CustomerLogin(limKey, phone, password string) (map[string]any, error) {
	if s.catalogOnly {
		return nil, domain.ErrForbidden("当前仅开放商品展示和咨询")
	}
	if s.limiter.Blocked(limKey) {
		return nil, domain.ErrRateLimit("登录尝试过于频繁，请 15 分钟后再试")
	}
	domain.Trim(&phone, &password)
	if !domain.MobileRegex.MatchString(phone) || !domain.Bounded(password, 6, 64) {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrInvalid("请输入正确的手机号和密码")
	}
	var uid, credHash string
	_, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		u, ok := d.PhoneUsers[phone]
		if !ok || d.Users[u] == nil {
			return nil, nil
		}
		uid = u
		credHash = d.Credentials[u]
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	if uid == "" || credHash == "" || !security.VerifyPassword(password, credHash) {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrUnauthorized("手机号或密码错误")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		now := time.Now()
		pruneExpiredCustomerSessions(d, now)
		if d.PhoneUsers[phone] != uid || d.Users[uid] == nil || d.Credentials[uid] != credHash {
			return nil, domain.ErrUnauthorized("手机号或密码错误")
		}
		token := domain.RandomID()
		d.Sessions[token] = domain.Session{UserID: uid, Expires: now.Add(CustomerSessionTTL)}
		return map[string]any{"token": token, "user": BuildUserView(d.Users[uid], d)}, nil
	})
	if err != nil {
		s.limiter.RecordFailure(limKey)
		return nil, err
	}
	s.limiter.Reset(limKey)
	return res.(map[string]any), nil
}

func (s *AuthService) CustomerLogout(token string) (map[string]bool, error) {
	if token == "" {
		return map[string]bool{"ok": true}, nil
	}
	_, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		delete(d.Sessions, token)
		return nil, nil
	})
	return map[string]bool{"ok": true}, err
}

func (s *AuthService) BindCustomerPhoneTx(token, phone, password string) (domain.UserProfileView, error) {
	if s.catalogOnly {
		return domain.UserProfileView{}, domain.ErrForbidden("当前仅开放商品展示和咨询")
	}
	if _, ok := s.ResolveCustomer(token); !ok {
		return domain.UserProfileView{}, domain.ErrUnauthorized("请重新登录")
	}
	domain.Trim(&phone, &password)
	if !domain.MobileRegex.MatchString(phone) || !domain.Bounded(password, 6, 64) {
		return domain.UserProfileView{}, domain.ErrInvalid("请填写有效的 11 位手机号和 6–64 位密码")
	}
	pwHash := security.HashPassword(password)
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		sess, ok := d.Sessions[token]
		if !ok || time.Now().After(sess.Expires) || d.Users[sess.UserID] == nil {
			return nil, domain.ErrUnauthorized("请重新登录")
		}
		return s.BindCustomerPhoneWithHash(d.Users[sess.UserID], d, phone, pwHash)
	})
	if err != nil {
		return domain.UserProfileView{}, err
	}
	return res.(domain.UserProfileView), nil
}

func (s *AuthService) BindCustomerPhone(u *domain.User, d *repository.StoreData, phone, password string) (domain.UserProfileView, error) {
	domain.Trim(&phone, &password)
	if !domain.MobileRegex.MatchString(phone) || !domain.Bounded(password, 6, 64) {
		return domain.UserProfileView{}, domain.ErrInvalid("请填写有效的 11 位手机号和 6–64 位密码")
	}
	return s.BindCustomerPhoneWithHash(u, d, phone, security.HashPassword(password))
}

func (s *AuthService) BindCustomerPhoneWithHash(u *domain.User, d *repository.StoreData, phone, pwHash string) (domain.UserProfileView, error) {
	if existingUID, exists := d.PhoneUsers[phone]; exists && existingUID != u.ID {
		return domain.UserProfileView{}, domain.ErrConflict("该手机号已被其他账号绑定")
	}
	if u.Phone != "" && u.Phone != phone {
		delete(d.PhoneUsers, u.Phone)
	}
	u.Phone = phone
	d.PhoneUsers[phone] = u.ID
	d.Credentials[u.ID] = pwHash
	return BuildUserView(u, d), nil
}

func (s *AuthService) MerchantSSO(u *domain.User, d *repository.StoreData) (map[string]any, error) {
	idx := slices.IndexFunc(d.Merchants, func(acc domain.MerchantAccount) bool {
		return acc.Active && acc.BoundUserID != "" && acc.BoundUserID == u.ID
	})
	if idx < 0 {
		return nil, domain.ErrForbidden("当前微信未绑定商家权限")
	}
	now := time.Now()
	pruneExpiredMerchantSessions(d, now)
	token := domain.RandomID()
	expires := now.Add(MerchantSessionTTL)
	d.MerchantSessions[token] = domain.MerchantSession{MerchantID: d.Merchants[idx].ID, Expires: expires}
	return map[string]any{
		"token":     token,
		"expiresAt": expires,
		"merchant":  d.Merchants[idx].Public(),
	}, nil
}

func (s *AuthService) StaffKeyLogin(limKey, key string) (map[string]any, error) {
	if s.adminKey == "" {
		return nil, domain.ErrUnavailable("商家后台密钥未配置（请设置 MALL_ADMIN_KEY）")
	}
	if s.limiter.Blocked(limKey) {
		return nil, domain.ErrRateLimit("登录失败次数过多，请 15 分钟后再试")
	}
	key = strings.TrimSpace(key)
	if subtle.ConstantTimeCompare([]byte(key), []byte(s.adminKey)) != 1 {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrForbidden("商家密钥不正确")
	}
	s.limiter.Reset(limKey)
	return map[string]any{"ok": true, "demo": s.demo}, nil
}

func (s *AuthService) MerchantAuthLogin(limKey, username, password, key string) (map[string]any, error) {
	if s.limiter.Blocked(limKey) {
		return nil, domain.ErrRateLimit("登录失败次数过多，请 15 分钟后再试")
	}
	domain.Trim(&username, &password, &key)
	if key != "" {
		if s.adminKey == "" || subtle.ConstantTimeCompare([]byte(s.adminKey), []byte(key)) != 1 {
			s.limiter.RecordFailure(limKey)
			return nil, domain.ErrForbidden("商家密钥不正确")
		}
		s.limiter.Reset(limKey)
		return map[string]any{
			"token":    key,
			"merchant": domain.MerchantPublic{ID: "admin-key", Username: "admin-key", Name: "运维管理员", Role: "owner", Active: true},
		}, nil
	}
	uname := strings.ToLower(username)
	if !domain.Bounded(uname, 2, 32) || !domain.Bounded(password, 6, 64) {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrInvalid("请输入正确的商家账号和密码")
	}
	var merchantID, pwHash string
	var active bool
	_, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(m domain.MerchantAccount) bool { return m.Username == uname })
		if idx >= 0 {
			merchantID = d.Merchants[idx].ID
			pwHash = d.Merchants[idx].PasswordHash
			active = d.Merchants[idx].Active
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	if merchantID == "" || !active || !security.VerifyPassword(password, pwHash) {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrUnauthorized("商家账号或密码错误")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		now := time.Now()
		pruneExpiredMerchantSessions(d, now)
		idx := slices.IndexFunc(d.Merchants, func(m domain.MerchantAccount) bool { return m.ID == merchantID })
		if idx < 0 || !d.Merchants[idx].Active || d.Merchants[idx].PasswordHash != pwHash {
			return nil, domain.ErrUnauthorized("商家账号或密码错误")
		}
		token := domain.RandomID()
		expires := now.Add(MerchantSessionTTL)
		d.MerchantSessions[token] = domain.MerchantSession{MerchantID: d.Merchants[idx].ID, Expires: expires}
		return map[string]any{
			"token":     token,
			"expiresAt": expires,
			"merchant":  d.Merchants[idx].Public(),
		}, nil
	})
	if err != nil {
		s.limiter.RecordFailure(limKey)
		return nil, err
	}
	s.limiter.Reset(limKey)
	return res.(map[string]any), nil
}

func (s *AuthService) MerchantAuthLogout(token string) (map[string]bool, error) {
	if token == "" {
		return map[string]bool{"ok": true}, nil
	}
	_, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		delete(d.MerchantSessions, token)
		return nil, nil
	})
	return map[string]bool{"ok": true}, err
}

func (s *AuthService) MerchantChangePassword(m *domain.MerchantAccount, limKey, oldPwd, newPwd string) (map[string]any, error) {
	if m.ID == "admin-key" {
		return nil, domain.ErrInvalid("运维密钥登录不可在线修改密码，请使用商家账号登录")
	}
	if s.limiter.Blocked(limKey) {
		return nil, domain.ErrRateLimit("密码验证失败次数过多，请 15 分钟后再试")
	}
	domain.Trim(&oldPwd, &newPwd)
	if !domain.Bounded(newPwd, 6, 64) {
		return nil, domain.ErrInvalid("新密码长度需为 6–64 位")
	}
	var curHash string
	var found bool
	_, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc domain.MerchantAccount) bool { return acc.ID == m.ID })
		if idx >= 0 {
			found = true
			curHash = d.Merchants[idx].PasswordHash
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	if !found {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrNotFound("账号不存在")
	}
	if !security.VerifyPassword(oldPwd, curHash) {
		s.limiter.RecordFailure(limKey)
		return nil, domain.ErrForbidden("当前密码不正确")
	}
	newHash := security.HashPassword(newPwd)
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc domain.MerchantAccount) bool { return acc.ID == m.ID })
		if idx < 0 {
			return nil, domain.ErrNotFound("账号不存在")
		}
		if d.Merchants[idx].PasswordHash != curHash {
			return nil, domain.ErrForbidden("当前密码不正确")
		}
		d.Merchants[idx].PasswordHash = newHash
		for k, sess := range d.MerchantSessions {
			if sess.MerchantID == m.ID {
				delete(d.MerchantSessions, k)
			}
		}
		newToken := domain.RandomID()
		expires := time.Now().Add(MerchantSessionTTL)
		d.MerchantSessions[newToken] = domain.MerchantSession{MerchantID: m.ID, Expires: expires}
		return map[string]any{"ok": true, "token": newToken, "expiresAt": expires}, nil
	})
	if err != nil {
		s.limiter.RecordFailure(limKey)
		return nil, err
	}
	s.limiter.Reset(limKey)
	return res.(map[string]any), nil
}

func (s *AuthService) MerchantBindCustomer(m *domain.MerchantAccount, customerToken string) (domain.MerchantPublic, error) {
	if m.ID == "admin-key" {
		return domain.MerchantPublic{}, domain.ErrInvalid("请使用商家账号登录后再绑定微信")
	}
	customerToken = strings.TrimSpace(customerToken)
	if customerToken == "" {
		return domain.MerchantPublic{}, domain.ErrInvalid("请先在小程序登录您的微信或顾客账号")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		sess, ok := d.Sessions[customerToken]
		if !ok || time.Now().After(sess.Expires) || d.Users[sess.UserID] == nil {
			return nil, domain.ErrUnauthorized("当前微信登录状态已过期，请重新登录")
		}
		for i := range d.Merchants {
			if d.Merchants[i].BoundUserID == sess.UserID && d.Merchants[i].ID != m.ID {
				d.Merchants[i].BoundUserID = ""
			}
		}
		idx := slices.IndexFunc(d.Merchants, func(acc domain.MerchantAccount) bool { return acc.ID == m.ID })
		if idx < 0 {
			return nil, domain.ErrNotFound("商家账号不存在")
		}
		d.Merchants[idx].BoundUserID = sess.UserID
		return d.Merchants[idx].Public(), nil
	})
	if err != nil {
		return domain.MerchantPublic{}, err
	}
	return res.(domain.MerchantPublic), nil
}

func (s *AuthService) MerchantUnbindCustomer(m *domain.MerchantAccount) (domain.MerchantPublic, error) {
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc domain.MerchantAccount) bool { return acc.ID == m.ID })
		if idx < 0 {
			return nil, domain.ErrNotFound("商家账号不存在")
		}
		d.Merchants[idx].BoundUserID = ""
		return d.Merchants[idx].Public(), nil
	})
	if err != nil {
		return domain.MerchantPublic{}, err
	}
	return res.(domain.MerchantPublic), nil
}

func (s *AuthService) ListStaff() ([]domain.MerchantPublic, error) {
	res, err := s.store.Run(false, func(d *repository.StoreData) (any, error) {
		out := make([]domain.MerchantPublic, 0, len(d.Merchants))
		for _, acc := range d.Merchants {
			out = append(out, acc.Public())
		}
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	return res.([]domain.MerchantPublic), nil
}

func (s *AuthService) CreateStaff(username, name, password, role string) (domain.MerchantPublic, error) {
	domain.Trim(&username, &name, &password, &role)
	username = strings.ToLower(username)
	if !domain.Bounded(username, 3, 24) || !domain.Bounded(name, 1, 24) || !domain.Bounded(password, 6, 64) {
		return domain.MerchantPublic{}, domain.ErrInvalid("账号需 3–24 位，密码需 6–64 位，姓名不能为空")
	}
	if role != "owner" && role != "staff" {
		role = "staff"
	}
	pwHash := security.HashPassword(password)
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		if slices.ContainsFunc(d.Merchants, func(acc domain.MerchantAccount) bool { return acc.Username == username }) {
			return nil, domain.ErrConflict("该商家账号已存在")
		}
		acc := domain.MerchantAccount{
			ID:           "m-" + domain.RandomID()[:10],
			Username:     username,
			Name:         name,
			Role:         role,
			PasswordHash: pwHash,
			Active:       true,
			CreatedAt:    time.Now(),
		}
		d.Merchants = append(d.Merchants, acc)
		return acc.Public(), nil
	})
	if err != nil {
		return domain.MerchantPublic{}, err
	}
	return res.(domain.MerchantPublic), nil
}

func (s *AuthService) DeleteStaff(currentID, targetID string) (map[string]bool, error) {
	if targetID == currentID {
		return nil, domain.ErrConflict("不能删除当前登录的账号")
	}
	res, err := s.store.Run(true, func(d *repository.StoreData) (any, error) {
		idx := slices.IndexFunc(d.Merchants, func(acc domain.MerchantAccount) bool { return acc.ID == targetID })
		if idx < 0 {
			return nil, domain.ErrNotFound("账号不存在")
		}
		if d.Merchants[idx].Role == "owner" {
			owners := 0
			for _, acc := range d.Merchants {
				if acc.Role == "owner" && acc.Active {
					owners++
				}
			}
			if owners <= 1 {
				return nil, domain.ErrConflict("至少保留一个店主账号")
			}
		}
		d.Merchants = slices.Delete(d.Merchants, idx, idx+1)
		for k, sess := range d.MerchantSessions {
			if sess.MerchantID == targetID {
				delete(d.MerchantSessions, k)
			}
		}
		return map[string]bool{"deleted": true}, nil
	})
	if err != nil {
		return nil, err
	}
	return res.(map[string]bool), nil
}
