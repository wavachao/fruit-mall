# AGENTS.md — Multi-Vertical Retail Mini Program Platform (Fruit Mall / Supermarket / General Retail)

Native WeChat Mini Program + Go/Gin Clean Architecture API + embedded modular Web Merchant Admin console powering configurable retail storefronts across multiple verticals.

## Product Positioning & Core Boundaries
- **Multi-Vertical Platform & Presets**: Ships with three built-in industry presets selectable via `MALL_PRESET` at bootstrap or switched/customized live in Web Admin:
  - `supermarket` (优鲜生活超市 / 社区便利超市 — high-frequency groceries, beverages, daily essentials, local delivery)
  - `fresh_fruit` (鲜果集 — seasonal fruits, gift boxes, orchard produce)
  - `general_retail` (精选生活馆 / 通用零售 — lifestyle goods, homewares, general merchandise)
- **Customer side (WeChat Mini Program)**: Guest-friendly browsing (no forced login on launch), preset-driven & runtime-configurable visual theme/terminology, split-pane category search, multi-SKU ordering with vertical-specific `specs`, cart with dynamic free-shipping progress (driven by `StoreProfile.DeliveryConfig`), multi-mode fulfillment (local delivery, store pickup, express), coupons, points check-in, lucky draw, flash sales, group buys, privilege pass, business card, official site, and verified-purchase product reviews (multi-dimension ratings, photo uploads, append reviews, helpful votes).
- **Merchant side (Web `/admin/` + Mini Program Workbench & Analytics)**: Retail BI ledger dashboard (monthly revenue, category share, estimated & actual net profit, today KPIs, week-over-week delta, 4-week weekday trough bar chart, 8-week trend), smart inventory replenishment list (stockout countdown, out/urgent/low alerts, restock budget, one-click quick restock), Storefront Customization & Preset Studio (live theme colors, brand copy, hero banners, module toggles, preset switching), dynamic product CRUD (with multi-SKU pricing, `costPrice`, `specs` & inventory), real image uploads, on/off-shelf toggles, full-mode order fulfillment & refund approval, review moderation (reply/feature/hide), campaign/coupon management, store & delivery configuration, and multi-staff account management.
- **Visibility rule**: Never show the in-app Merchant Workbench or Merchant Analytics in public customer grids. Only surface them in the `我的` tab when `GET /api/me` returns `isMerchant: true` (bound WeChat account). Keep only discreet text links at the bottom of `login`/`settings` for initial staff binding.

## Project Directory Layout (Mainstream Clean Architecture)
```text
├── cmd/
│   ├── server/                # Canonical Go entrypoint
│   └── migrate/               # Offline JSON -> PostgreSQL migration CLI
├── internal/
│   ├── app/                   # Composition root & dependency injection
│   ├── config/                # Typed environment config loader (including MALL_PRESET)
│   ├── domain/                # Pure entities, presets, StorefrontConfig, DTOs, validation & AppError (zero framework deps)
│   ├── pkg/security/          # PBKDF2-HMAC-SHA256 & sliding-window rate limiter
│   ├── repository/            # Persistence port (Store interface), clone/diff + postgres/ (pgx/v5) & jsonstore/ impls
│   ├── service/               # Application services & design patterns (Strategy, State, Policy)
│   └── transport/http/        # Gin router, middleware chain, handlers
├── web/admin/                 # Embedded modular Web Admin (domain views + storefront studio + uploader/charts, zero CDN, //go:embed)
├── server/                    # Thin compatibility entrypoint + HTTP integration test suite
├── miniprogram/               # Native WeChat Mini Program (5 main pages + 3 subPackages + services/ + lib/ + components/)
│   ├── pages/                 # Main package: home, catalog, product, cart, reviews
│   ├── pkg-trade/             # SubPackage: checkout, orders, order-detail, addresses, address-edit
│   ├── pkg-member/            # SubPackage: marketing, benefits, account
│   ├── pkg-merchant/          # SubPackage: workbench, analytics (isolated from customers)
│   ├── services/              # Domain API layer: http, auth, catalog, trade, review, admin
│   ├── lib/                   # mall.js facade/router, theme.js runtime theming, page-base.js lifecycle helpers
│   └── components/            # Reusable components: product-grid, rating-stars, review-card
└── deploy/                    # Systemd unit, PostgreSQL Compose, preset env templates & WeChat white-label packaging scripts
```

## Commands (Run Before Commit / Deploy)
- Go tests (race-checked): `go test -race -v ./...`
- Go static check: `go vet ./...`
- Mini Program & Web Admin JS syntax check (all JS modules):
  `Get-ChildItem -Recurse miniprogram, web/admin/js -Filter *.js | ForEach-Object { node --check $_.FullName; if ($LASTEXITCODE -ne 0) { throw $_.FullName } }`
- Local Supermarket dev server + Web Admin (`http://127.0.0.1:8787/admin/`):
  `$env:MALL_PRESET='supermarket'; $env:MALL_DEMO='1'; go run ./cmd/server`
- Local Fresh Fruit / General Retail dev server:
  `$env:MALL_PRESET='fresh_fruit'; $env:MALL_DEMO='1'; go run ./cmd/server` (or `MALL_PRESET='general_retail'`)
- Cross-compile Linux binary (static, zero CGO):
  `$env:GOOS='linux'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'; go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./cmd/server`
- Build WeChat white-label release package (parameterized by preset):
  `./deploy/package-wechat.ps1 -AppId '<wx-appid>' -ApiBase 'https://<your-domain>/<subpath>/api' -Preset supermarket -FullCommerce`
  (Switch `-Preset` to `fresh_fruit` or `general_retail`, override `-AppName` or `-OutputDir` as needed, and add `-Demo` only while WeChat Pay V3 is not yet wired.)

## Architecture Invariants
1. **Clean layering & single-binary deployability**: Keep `internal/domain` framework-free, route HTTP concerns through `internal/transport/http` (Gin) and business rules through `internal/service`, support dual storage backends under `internal/repository/` (pure-Go `pgx/v5` PostgreSQL 16 when `MALL_DATABASE_URL`/`DATABASE_URL` is set, falling back to `JSONStore` when unset) while keeping `CGO_ENABLED=0` static Linux builds working, keep `miniprogram/` native WeChat Mini Program (no npm runtime build), and keep `web/admin/` zero-CDN modular ES Modules embedded via `//go:embed`.
2. **Dual-track authentication**:
   - Customers use `Sessions` (WeChat `wx.login()` openid exchange via `POST /api/session` + phone/password via `/api/auth/*`).
   - Merchants use isolated `MerchantSessions` (`POST /api/admin/auth/login`, PBKDF2-HMAC-SHA256 100k iterations, rate-limited). Customer tokens must NEVER pass `/api/admin/*`.
   - Merchant-to-WeChat binding uses `POST /api/admin/auth/bind-user` and `POST /api/auth/merchant-sso`.
3. **Server-authoritative commerce, dynamic configuration & verified reviews**: All order totals, delivery fees, free-shipping thresholds, delivery modes, campaign prices, coupon discounts, privilege pass deductions, stock mutations, refund restorations, BI defaults/aggregations, storefront theme/terminology/module configs, and verified-purchase review guards are server-authoritative, dynamically configured via `StoreProfile.DeliveryConfig` and `StoreProfile.Storefront`, and persisted atomically inside `store.Run(true, ...)`. Never hardcode vertical-specific freight rules, prices, or brand copy in client or handler code.
4. **Subpath readiness**: Deployments commonly run behind a reverse proxy under a configurable subpath (`https://<your-domain>/<subpath>/api` & `/<subpath>/admin/`, e.g. `/fruit-mall/` or `/supermarket/`). Never hardcode root `/` asset/API paths in Web Admin or image URL resolvers.

## Git & Security Rules
- Branch: `main`, Conventional Commits (`feat(scope): ...`, `fix(scope): ...`, `refactor(scope): ...`, `docs: ...`).
- **NEVER** commit secrets (`WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`, `MALL_DATABASE_URL`, `DATABASE_URL`, passwords), `data/`, `bin/`, or `project.private.config.json`.
- Always visually verify UI changes (WeChat DevTools simulator or browser) before shipping.

## Scoped Rules (Read When Editing Subdirectories)
- Backend, Presets & Persistence rules: `server/AGENTS.md`
- Mini Program Theming, UI & WeChat Review rules: `miniprogram/AGENTS.md`
- Production Deployment & Multi-Vertical Release runbook: `deploy/AGENTS.md` (and on-demand skill `fruit-mall-release`)
