# AGENTS.md — Fruit Mall (鲜果集 / 鲜果集)

Custom WeChat Mini Program + Go/Gin Clean Architecture API + embedded modular Web Merchant Admin console for a fresh fruit shop.

## Product Positioning & Core Boundaries
- **Customer side (WeChat Mini Program)**: Browsing (guest-friendly, no forced login on launch), split-pane category search, multi-SKU ordering, cart with ¥99 free-shipping progress, coupons, points check-in, lucky draw, flash sales, group buys, privilege pass, business card, official site, and verified-purchase product reviews (multi-dimension ratings, photo uploads, append reviews, helpful votes).
- **Merchant side (Web `/admin/` + Mini Program Workbench & Analytics)**: Retail BI ledger dashboard (monthly revenue, category share, estimated & actual net profit, today KPIs, week-over-week delta, 4-week weekday trough bar chart, 8-week trend), smart inventory replenishment list (stockout countdown, out/urgent/low alerts, restock budget, one-click quick restock), dynamic product CRUD (with multi-SKU pricing, costPrice & inventory), real image uploads, on/off-shelf toggles, order shipping & refund approval, review moderation (reply/feature/hide), campaign/coupon management, store profile editing, and multi-staff account management.
- **Visibility rule**: Never show the in-app Merchant Workbench or Merchant Analytics in public customer grids. Only surface them in the `我的` tab when `GET /api/me` returns `isMerchant: true` (bound WeChat account). Keep only discreet text links at the bottom of `login`/`settings` for initial staff binding.

## Project Directory Layout (Mainstream Clean Architecture)
```text
├── cmd/
│   ├── server/                # Canonical Go entrypoint
│   └── migrate/               # Offline JSON -> PostgreSQL migration CLI
├── internal/
│   ├── app/                   # Composition root & dependency injection
│   ├── config/                # Typed environment config loader
│   ├── domain/                # Pure entities, DTOs, validation & AppError (zero framework deps)
│   ├── pkg/security/          # PBKDF2-HMAC-SHA256 & sliding-window rate limiter
│   ├── repository/            # Persistence port (Store interface), clone/diff + postgres/ (pgx/v5) & jsonstore/ impls
│   ├── service/               # Application services & design patterns (Strategy, State, Policy)
│   └── transport/http/        # Gin router, middleware chain, handlers
├── web/admin/                 # Embedded modular Web Admin (9 domain views + uploader/charts, zero CDN, //go:embed)
├── server/                    # Thin compatibility entrypoint + HTTP integration test suite
├── miniprogram/               # Native WeChat Mini Program (5 main pages + 3 subPackages + services/ + components/)
│   ├── pages/                 # Main package: home, catalog, product, cart, reviews
│   ├── pkg-trade/             # SubPackage: checkout, orders, order-detail, addresses, address-edit
│   ├── pkg-member/            # SubPackage: marketing, benefits, account
│   ├── pkg-merchant/          # SubPackage: workbench, analytics (isolated from customers)
│   ├── services/              # Domain API layer: http, auth, catalog, trade, review, admin
│   └── components/            # Reusable components: product-grid, rating-stars, review-card
└── deploy/                    # Systemd, env template & WeChat packaging scripts
```

## Commands (Run Before Commit / Deploy)
- Go tests (race-checked): `go test -race -v ./...`
- Go static check: `go vet ./...`
- Mini Program & Web Admin JS syntax check (all 43 JS modules):
  `Get-ChildItem -Recurse miniprogram, web/admin/js -Filter *.js | ForEach-Object { node --check $_.FullName; if ($LASTEXITCODE -ne 0) { throw $_.FullName } }`
- Local full-commerce dev server + Web Admin (`http://127.0.0.1:8787/admin/`):
  `$env:MALL_DEMO='1'; go run ./cmd/server` (or `go run ./server`)
- Cross-compile Linux binary (static, zero CGO):
  `$env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./cmd/server`
- Build WeChat release package:
  `./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集' -FullCommerce` (add `-Demo` only while WeChat Pay V3 is not yet wired).

## Architecture Invariants
1. **Clean layering & single-binary deployability**: Keep `internal/domain` framework-free, route HTTP concerns through `internal/transport/http` (Gin) and business rules through `internal/service`, support dual storage backends under `internal/repository/` (pure-Go `pgx/v5` PostgreSQL 16 when `MALL_DATABASE_URL`/`DATABASE_URL` is set, falling back to `JSONStore` when unset) while keeping `CGO_ENABLED=0` static Linux builds working, keep `miniprogram/` native WeChat Mini Program (no npm runtime build), and keep `web/admin/` zero-CDN modular ES Modules embedded via `//go:embed`.
2. **Dual-track authentication**:
   - Customers use `Sessions` (WeChat `wx.login()` openid exchange via `POST /api/session` + phone/password via `/api/auth/*`).
   - Merchants use isolated `MerchantSessions` (`POST /api/admin/auth/login`, PBKDF2-HMAC-SHA256 100k iterations, rate-limited). Customer tokens must NEVER pass `/api/admin/*`.
   - Merchant-to-WeChat binding uses `POST /api/admin/auth/bind-user` and `POST /api/auth/merchant-sso`.
3. **Server-authoritative commerce & verified reviews**: All totals, freight (¥8, free ≥ ¥99), campaign prices, coupon discounts, pass deductions, stock mutations, refund restorations, BI aggregations, and verified-purchase review guards are computed and persisted atomically inside `store.Run(true, ...)` on the server.
4. **Subpath readiness**: Production runs behind Caddy under `/fruit-mall/` (`https://example.com/fruit-mall/api` & `/fruit-mall/admin/`). Never hardcode root `/` asset/API paths in Web Admin or image URL resolvers.

## Git & Security Rules
- Branch: `main`, Conventional Commits (`feat(scope): ...`, `fix(scope): ...`, `refactor(scope): ...`, `docs: ...`).
- **NEVER** commit secrets (`WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`, `MALL_DATABASE_URL`, `DATABASE_URL`, passwords), `data/`, `bin/`, or `project.private.config.json`.
- Always visually verify UI changes (WeChat DevTools simulator or browser) before shipping.

## Scoped Rules (Read When Editing Subdirectories)
- Backend & Auth rules: `server/AGENTS.md`
- Mini Program UI & WeChat Review rules: `miniprogram/AGENTS.md`
- Production Deployment & Release runbook: `deploy/AGENTS.md` (and on-demand skill `fruit-mall-release`)
