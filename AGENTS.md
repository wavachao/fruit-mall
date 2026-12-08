# AGENTS.md — Fruit Mall (鲜果集 / 鲜果集)

Custom WeChat Mini Program + zero-dependency Go API + embedded Web Merchant Admin console for a fresh fruit shop.

## Product Positioning & Core Boundaries
- **Customer side (WeChat Mini Program)**: Browsing (guest-friendly, no forced login on launch), split-pane category search, multi-SKU ordering, cart with ¥99 free-shipping progress, coupons, points check-in, lucky draw, flash sales, group buys, privilege pass, business card, official site.
- **Merchant side (Web `/admin/` + Mini Program Workbench)**: Dynamic product CRUD, multi-SKU pricing & inventory, real image uploads, on/off-shelf toggles, order shipping & refund approval, campaign/coupon management, store profile editing, and multi-staff account management.
- **Visibility rule**: Never show the in-app Merchant Workbench in public customer grids. Only surface it in the `我的` tab when `GET /api/me` returns `isMerchant: true` (bound WeChat account). Keep only discreet text links at the bottom of `login`/`settings` for initial staff binding.

## Commands (Run Before Commit / Deploy)
- Go tests (race-checked): `go test -race -v ./...`
- Go static check: `go vet ./...`
- Mini Program JS syntax check:
  `node --check miniprogram/lib/mall.js miniprogram/components/product-grid/index.js miniprogram/pages/home/index.js miniprogram/pages/view/index.js`
- Local full-commerce dev server + Web Admin (`http://127.0.0.1:8787/admin/`):
  `$env:MALL_DEMO='1'; go run ./server`
- Cross-compile Linux binary:
  `$env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./server`
- Build WeChat release package:
  `./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集' -FullCommerce` (add `-Demo` only while WeChat Pay V3 is not yet wired).

## Architecture Invariants
1. **Zero external dependencies**: Keep `go.mod` dependency-free (Go 1.23+ stdlib only) and `miniprogram/` native WeChat Mini Program (no npm runtime build required). Web Admin (`server/admin_ui/index.html`) must remain zero-CDN and embedded via `//go:embed`.
2. **Dual-track authentication**:
   - Customers use `Sessions` (WeChat `wx.login()` openid exchange via `POST /api/session` + phone/password via `/api/auth/*`).
   - Merchants use isolated `MerchantSessions` (`POST /api/admin/auth/login`, PBKDF2-HMAC-SHA256 100k iterations, rate-limited). Customer tokens must NEVER pass `/api/admin/*`.
   - Merchant-to-WeChat binding uses `POST /api/admin/auth/bind-user` and `POST /api/auth/merchant-sso`.
3. **Server-authoritative commerce**: All totals, freight (¥8, free ≥ ¥99), campaign prices, coupon discounts, pass deductions, stock mutations, and refund restorations are computed and persisted atomically inside `store.run(true, ...)` on the server.
4. **Subpath readiness**: Production runs behind Caddy under `/fruit-mall/` (`https://example.com/fruit-mall/api` & `/fruit-mall/admin/`). Never hardcode root `/` asset/API paths in Web Admin or image URL resolvers.

## Git & Security Rules
- Branch: `main`, Conventional Commits (`feat(scope): ...`, `fix(scope): ...`, `docs: ...`).
- **NEVER** commit secrets (`WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`, passwords), `data/`, `bin/`, or `project.private.config.json`.
- Always visually verify UI changes (WeChat DevTools simulator or browser) before shipping.

## Scoped Rules (Read When Editing Subdirectories)
- Backend & Auth rules: `server/AGENTS.md`
- Mini Program UI & WeChat Review rules: `miniprogram/AGENTS.md`
- Production Deployment & Release runbook: `deploy/AGENTS.md` (and on-demand skill `fruit-mall-release`)
