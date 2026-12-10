# server/AGENTS.md — Go Backend & Embedded Web Admin Rules

## Clean Architecture & Layering Rules
- **Canonical layout**: Put entrypoint wiring in `cmd/server/` & `internal/app/` (and migration CLI in `cmd/migrate/`), pure models/presets/errors in `internal/domain/`, persistence ports & dual backends (`postgres/` and `jsonstore/`) in `internal/repository/`, business logic in `internal/service/`, and Gin middleware/handlers in `internal/transport/http/`. Keep `server/main.go` as a thin compatibility wrapper.
- **No framework leakage**: Never import `github.com/gin-gonic/gin` inside `internal/domain/` or `internal/service/`.
- **Persistence & atomic writes**: Every state mutation MUST run inside `store.Run(true, func(d *repository.StoreData) (any, error))`. Both storage backends preserve atomic copy-on-write semantics and immutable-snapshot concurrent reads:
  - **`JSONStore`** (`internal/repository/jsonstore/`): default fallback when `MALL_DATABASE_URL` is unset; serves concurrent reads from immutable snapshots and persists writes via group-commit temp file + `fsync` + atomic `os.Rename`, swapping in-memory state only on success.
  - **`PGStore`** (`internal/repository/postgres/`): enabled when `MALL_DATABASE_URL` (or `DATABASE_URL`) is set; runs embedded SQL migrations (`internal/repository/postgres/migrations/`), serves concurrent reads from immutable snapshots, and executes leader-follower group-commit differential `pgx.Batch` writes inside a transaction serialized on `store_meta FOR UPDATE` (with multi-instance revision sync).
- **5-Touchpoint Persistence Synchronization Rule**: Whenever adding or modifying fields on `StorefrontConfig`, `StoreProfile`, `Product` (including `Product.Specs`), or `repository.StoreData`, you MUST synchronize ALL 5 touchpoints in the same change so JSON snapshots, immutable copy-on-write clones, differential writes, and PostgreSQL persistence never drift:
  1. `internal/domain/` (pure entity structs, defaults, preset definitions, DTOs & validation)
  2. `internal/repository/store.go` (`StoreData` & `EnsureMaps` — omit `omitempty` on map fields so nil maps are never serialized unexpectedly)
  3. `internal/repository/clone.go` (deep copy for immutable snapshot isolation and safe rollbacks)
  4. `internal/repository/diff.go` (change detection for differential persistence)
  5. `internal/repository/postgres/migrations/` & `internal/repository/postgres/codec.go` (embedded SQL schema migrations + row/JSONB marshaling)
- **Dynamic catalog**: Never re-introduce hardcoded read-only product slices or hardcoded vertical delivery fees for runtime lookups; always read `d.Products`, `d.Categories`, `d.Campaigns`, `d.Rewards`, `d.Reviews`, and `d.Store` (including `d.Store.DeliveryConfig` and `d.Store.Storefront`).

## Multi-Vertical Presets & Runtime Storefront Configuration
- **`MALL_PRESET`**: Environment variable (`fresh_fruit` | `supermarket` | `general_retail`, default `fresh_fruit`) parsed in `internal/config/`. On first boot with an empty store, it selects the vertical's seed categories, products (with vertical-appropriate `Product.Specs`), `DeliveryConfig` (起送价/运费/包邮门槛/履约模式), `StorefrontConfig` (theme palette, terminology, hero banners, module toggles, review dimensions/tags), campaigns, and coupons.
- **`StorefrontConfig` (embedded on `StoreProfile.Storefront`)**: Server-authoritative runtime customization object served publicly via `GET /api/store` and updated live by merchants via `PUT /api/admin/store`. Changes take effect immediately for Mini Program clients without recompiling or re-uploading.
- **`Product.Specs`**: Structured per-product specification pairs (e.g., origin/sweetness/storage for `fresh_fruit`, brand/net weight/shelf life for `supermarket`, material/dimensions/warranty for `general_retail`) stored alongside product attributes and persisted across both JSON and PostgreSQL backends.
- **Preset Admin Endpoints**:
  - `GET /api/admin/presets`: Returns available industry presets, metadata, preview palettes, and default storefront descriptors.
  - `POST /api/admin/presets/apply`: Applies a chosen preset inside `store.Run(true, ...)` (supporting storefront/theme/terminology apply and optional catalog/delivery re-seeding as defined by the request payload).

## Authentication, Reviews & Security
- **Password hashing**: Always use `security.HashPassword` / `security.VerifyPassword` (RFC 2898 PBKDF2-HMAC-SHA256, 100k iterations, 16-byte random salt, constant-time compare). Never store plaintext passwords or expose hashes in API responses.
- **Rate limiting**: Protect all credential-checking endpoints, store likes, and customer image uploads (`POST /api/uploads`) via `security.Limiter`.
- **Session revocation**: Password changes (`POST /api/admin/auth/password`) and staff deletion (`DELETE /api/admin/staff/{id}`) MUST revoke all existing sessions for that merchant ID.
- **Uploads**: Both `POST /api/admin/upload` (merchant) and `POST /api/uploads` (authenticated customer review photos) must enforce `<= 5MB`, sniff real MIME via `http.DetectContentType` (`image/jpeg`, `image/png`, `image/webp` only), write into `store.UploadsDir()`, and serve via strict `SafeFilenameRegex` in `GET /api/uploads/{name}`.
- **Verified reviews**: Only completed `goods` orders owned by the customer may create a review (1 review + 1 append review per `(orderId, skuId)`). Strip `userId` and `helpfulUsers` on public product review responses and mask anonymous author names.
- **Backward compatibility**: Keep `POST /api/session` returning `{"token": "..."}`, keep `GET /api/admin/stats`, and keep `MALL_ADMIN_KEY` working as an ops fallback in `AuthService.ResolveMerchant`.

## Embedded Modular Web Admin (`web/admin/`)
- Embedded via `web/admin/embed.go` (`//go:embed index.html styles js`) with zero external CDN fonts/scripts/CSS.
- Use relative `./styles/...` and `./js/...` paths and derive `API_BASE` dynamically from `location.pathname` (`replace(/\/admin\/?.*$/, '') + '/api'`) so it works both locally (`/admin/`) and behind any subpath proxy (e.g. `/fruit-mall/admin/`, `/supermarket/admin/`).
- Escape all interpolated strings with `esc(...)` to prevent XSS.

## Required Verification
- Add or update unit tests in `internal/service/*_test.go` and HTTP integration tests in `server/*_test.go` for every new endpoint, preset behavior, or state transition.
- Always pass `go test -race -v ./...` and `go vet ./...`.
