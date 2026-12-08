package main

import (
	"path/filepath"
	"testing"
)

func TestDualTrackAuthentication(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	s, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	h := (&api{store: s, demo: true, adminKey: "ops-secret", limiter: newAuthLimiter()}).routes()

	// 1. Default boss merchant login with username + password
	call[any](t, h, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "wrong-password",
	}, 401)
	bossLogin := call[struct {
		Token    string         `json:"token"`
		Merchant merchantPublic `json:"merchant"`
	}](t, h, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "Fruit2026!",
	}, 200)
	if bossLogin.Token == "" || bossLogin.Merchant.Role != "owner" {
		t.Fatalf("unexpected boss login: %+v", bossLogin)
	}

	// Boss can access admin stats & create a staff account
	call[map[string]any](t, h, bossLogin.Token, "GET", "/api/admin/stats", nil, 200)
	staffAcc := call[merchantPublic](t, h, bossLogin.Token, "POST", "/api/admin/staff", map[string]string{
		"username": "clerk1", "name": "小李", "password": "StaffPassword1", "role": "staff",
	}, 200)
	staffLogin := call[struct {
		Token string `json:"token"`
	}](t, h, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "clerk1", "password": "StaffPassword1",
	}, 200)

	// Staff can view orders/products, but cannot manage staff accounts
	call[[]product](t, h, staffLogin.Token, "GET", "/api/admin/products", nil, 200)
	call[any](t, h, staffLogin.Token, "GET", "/api/admin/staff", nil, 403)

	// Boss changes password -> old token invalidated, new token works
	changed := call[map[string]any](t, h, bossLogin.Token, "POST", "/api/admin/auth/password", map[string]string{
		"oldPassword": "Fruit2026!", "newPassword": "NewBossPassword99",
	}, 200)
	newBossToken := changed["token"].(string)
	call[any](t, h, bossLogin.Token, "GET", "/api/admin/stats", nil, 403)
	call[map[string]any](t, h, newBossToken, "GET", "/api/admin/stats", nil, 200)

	// Deleting staff account also revokes their active session
	call[map[string]bool](t, h, newBossToken, "DELETE", "/api/admin/staff/"+staffAcc.ID, nil, 200)
	call[any](t, h, staffLogin.Token, "GET", "/api/admin/products", nil, 403)

	// 2. Customer phone registration, login, isolation from admin, and logout
	reg := call[struct {
		Token string `json:"token"`
		User  user   `json:"user"`
	}](t, h, "", "POST", "/api/auth/register", map[string]string{
		"phone": "13912345678", "password": "CustomerPass1", "name": "张果友",
	}, 200)
	if reg.Token == "" || reg.User.Phone != "13912345678" || reg.User.Name != "张果友" {
		t.Fatalf("unexpected registration: %+v", reg)
	}
	// Customer token MUST NEVER access merchant endpoints
	call[any](t, h, reg.Token, "GET", "/api/admin/stats", nil, 403)
	call[any](t, h, reg.Token, "GET", "/api/admin/auth/me", nil, 401)
	// Customer can access /api/me and logout invalidates token
	me := call[user](t, h, reg.Token, "GET", "/api/me", nil, 200)
	if me.Phone != "13912345678" {
		t.Fatalf("unexpected profile: %+v", me)
	}
	call[map[string]bool](t, h, reg.Token, "POST", "/api/auth/logout", nil, 200)
	call[any](t, h, reg.Token, "GET", "/api/me", nil, 401)

	// Customer re-login with phone + password
	login := call[struct {
		Token string `json:"token"`
		User  user   `json:"user"`
	}](t, h, "", "POST", "/api/auth/login", map[string]string{
		"phone": "13912345678", "password": "CustomerPass1",
	}, 200)
	if login.User.ID != reg.User.ID {
		t.Fatal("login did not return original customer account")
	}

	// 3. Demo/WeChat user binding phone + password
	demoTok := call[map[string]any](t, h, "", "POST", "/api/session", map[string]string{"code": "local-demo"}, 200)["token"].(string)
	bound := call[user](t, h, demoTok, "POST", "/api/auth/bind-phone", map[string]string{
		"phone": "13888889999", "password": "BoundPass123",
	}, 200)
	if bound.Phone != "13888889999" {
		t.Fatalf("bind phone failed: %+v", bound)
	}
	relogin := call[struct {
		User user `json:"user"`
	}](t, h, "", "POST", "/api/auth/login", map[string]string{
		"phone": "13888889999", "password": "BoundPass123",
	}, 200)
	if relogin.User.ID != bound.ID {
		t.Fatal("bound phone did not log into same user")
	}

	// 4. Customer-Merchant binding & SSO: ordinary user sees isMerchant=false; bound boss sees isMerchant=true
	before := call[map[string]any](t, h, demoTok, "GET", "/api/me", nil, 200)
	if before["isMerchant"] != false {
		t.Fatalf("ordinary customer should not have isMerchant=true: %+v", before)
	}
	call[any](t, h, demoTok, "POST", "/api/auth/merchant-sso", nil, 403)

	// Boss binds this customer/WeChat session to the owner merchant account
	call[merchantPublic](t, h, newBossToken, "POST", "/api/admin/auth/bind-user", map[string]string{
		"customerToken": demoTok,
	}, 200)
	after := call[map[string]any](t, h, demoTok, "GET", "/api/me", nil, 200)
	if after["isMerchant"] != true || after["merchantRole"] != "owner" {
		t.Fatalf("bound boss should see isMerchant=true: %+v", after)
	}
	sso := call[struct {
		Token    string         `json:"token"`
		Merchant merchantPublic `json:"merchant"`
	}](t, h, demoTok, "POST", "/api/auth/merchant-sso", nil, 200)
	if sso.Token == "" || !sso.Merchant.Bound {
		t.Fatalf("merchant SSO failed: %+v", sso)
	}
	call[map[string]any](t, h, sso.Token, "GET", "/api/admin/stats", nil, 200)
}
