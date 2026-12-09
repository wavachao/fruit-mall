package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"fruitmall/internal/app"
	"fruitmall/internal/config"
	"fruitmall/internal/repository/jsonstore"
)

func TestDualTrackAuthentication(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	s, err := openDemoStore(path)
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

func TestStrictModeNoDefaultCredentials(t *testing.T) {
	// Verify config.Load() never falls back to Fruit2026! in strict mode.
	t.Setenv("MALL_DEMO", "0")
	t.Setenv("MALL_BOSS_USER", "")
	t.Setenv("MALL_BOSS_PASSWORD", "")
	t.Setenv("MALL_ADMIN_KEY", "")
	strictCfg := config.Load()
	if strictCfg.Demo || strictCfg.BossPass != "" || strictCfg.AdminKey != "" {
		t.Fatalf("unexpected strict config defaults: %+v", strictCfg)
	}

	// (a) Fresh store in strict mode (Demo: false, BossPass: "") rejects boss / Fruit2026! (401).
	strictPath := filepath.Join(t.TempDir(), "strict-empty.json")
	strictStore, err := openStoreWithOptions(strictPath, jsonstore.OpenOptions{Demo: false})
	if err != nil {
		t.Fatal(err)
	}
	hStrict := (&api{store: strictStore, demo: false, limiter: newAuthLimiter()}).routes()
	call[any](t, hStrict, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "Fruit2026!",
	}, 401)

	// (b) Strict mode with explicit BossUser/BossPass via app.New succeeds with configured creds and rejects Fruit2026!.
	explicitPath := filepath.Join(t.TempDir(), "strict-explicit.json")
	explicitApp, err := app.NewWithLimiter(config.Config{
		DataPath: explicitPath,
		Demo:     false,
		BossUser: "ShopOwner",
		BossPass: "StrongPass2026!",
	}, nil, nil, newAuthLimiter())
	if err != nil {
		t.Fatal(err)
	}
	call[any](t, explicitApp.Handler, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "Fruit2026!",
	}, 401)
	call[any](t, explicitApp.Handler, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "shopowner", "password": "Fruit2026!",
	}, 401)
	explicitLogin := call[struct {
		Token    string         `json:"token"`
		Merchant merchantPublic `json:"merchant"`
	}](t, explicitApp.Handler, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "shopowner", "password": "StrongPass2026!",
	}, 200)
	if explicitLogin.Token == "" || explicitLogin.Merchant.Username != "shopowner" || explicitLogin.Merchant.Role != "owner" {
		t.Fatalf("unexpected explicit boss login: %+v", explicitLogin)
	}

	// (c) Strict mode with AdminKey only (no BossPass): ops key login works and can bootstrap an owner via POST /api/admin/staff.
	opsPath := filepath.Join(t.TempDir(), "strict-ops.json")
	opsApp, err := app.NewWithLimiter(config.Config{
		DataPath: opsPath,
		Demo:     false,
		AdminKey: "ops-strict-key-999",
	}, nil, nil, newAuthLimiter())
	if err != nil {
		t.Fatal(err)
	}
	call[any](t, opsApp.Handler, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "boss", "password": "Fruit2026!",
	}, 401)
	opsLogin := call[struct {
		Token    string         `json:"token"`
		Merchant merchantPublic `json:"merchant"`
	}](t, opsApp.Handler, "", "POST", "/api/admin/auth/login", map[string]string{
		"key": "ops-strict-key-999",
	}, 200)
	if opsLogin.Token != "ops-strict-key-999" || opsLogin.Merchant.Role != "owner" {
		t.Fatalf("unexpected ops key login: %+v", opsLogin)
	}
	createdOwner := call[merchantPublic](t, opsApp.Handler, opsLogin.Token, "POST", "/api/admin/staff", map[string]string{
		"username": "realboss", "name": "真店主", "password": "RealBossPassword1", "role": "owner",
	}, 200)
	if createdOwner.Username != "realboss" || createdOwner.Role != "owner" {
		t.Fatalf("unexpected created owner: %+v", createdOwner)
	}
	ownerLogin := call[struct {
		Token    string         `json:"token"`
		Merchant merchantPublic `json:"merchant"`
	}](t, opsApp.Handler, "", "POST", "/api/admin/auth/login", map[string]string{
		"username": "realboss", "password": "RealBossPassword1",
	}, 200)
	if ownerLogin.Token == "" || ownerLogin.Merchant.Username != "realboss" {
		t.Fatalf("created owner login failed: %+v", ownerLogin)
	}

	// (d) Embedded GET /admin/ and GET /admin/js/main.js must NOT expose preset credentials.
	for _, assetPath := range []string{"/admin/", "/admin/js/main.js"} {
		rec := httptest.NewRecorder()
		opsApp.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, assetPath, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: expected 200, got %d", assetPath, rec.Code)
		}
		body := rec.Body.String()
		if strings.Contains(body, "Fruit2026!") {
			t.Fatalf("GET %s exposed preset password Fruit2026!", assetPath)
		}
		if strings.Contains(body, `value="boss"`) {
			t.Fatalf("GET %s exposed hardcoded value=\"boss\"", assetPath)
		}
	}
}
