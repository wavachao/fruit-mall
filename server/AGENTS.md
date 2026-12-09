# server/AGENTS.md — Go Backend & Embedded Web Admin Rules

## Clean Architecture & Layering Rules
- **Canonical layout**: Put entrypoint wiring in `cmd/server/` & `internal/app/` (and migration CLI in `cmd/migrate/`), pure models/errors in `internal/domain/`, persistence ports & dual backends (`postgres/` and `jsonstore/`) in `internal/repository/`, business logic in `internal/service/`, and Gin middleware/handlers in `internal/transport/http/`. Keep `server/main.go` as a thin compatibility wrapper.
- **No framework leakage**: Never import `github.com/gin-gonic/gin` inside `internal/domain/` or `internal/service/`.
- **Persistence & atomic writes**: Every state mutation MUST run inside `store.Run(true, func(d *repository.StoreData) (any, error))`. Both storage backends preserve atomic copy-on-write semantics and immutable-snapshot concurrent reads:
  - **`JSONStore`** (`internal/repository/jsonstore/`): default fallback when `MALL_DATABASE_URL` is unset; serves concurrent reads from immutable snapshots and persists writes via group-commit temp file + `fsync` + atomic `os.Rename`, swapping in-memory state only on success.
  - **`PGStore`** (`internal/repository/postgres/`): enabled when `MALL_DATABASE_URL` (or `DATABASE_URL`) is set; runs embedded SQL migrations (`internal/repository/postgres/migrations/`), serves concurrent reads from immutable snapshots, and executes leader-follower group-commit differential `pgx.Batch` writes inside a transaction serialized on `store_meta FOR UPDATE` (with multi-instance revision sync).
- **Schema & clone/diff synchronization**: Whenever adding or modifying fields on `repository.StoreData`, keep `repository.EnsureMaps` (omit `omitempty` on map fields so nil maps are never serialized unexpectedly), `internal/repository/clone.go`, `internal/repository/diff.go`, and `internal/repository/postgres/migrations/` synchronized in the same change.
- **Dynamic catalog**: Never re-introduce hardcoded read-only product slices for runtime lookups; always query `d.Products`, `d.Categories`, `d.Campaigns`, `d.Rewards`, `d.Reviews`, and `d.Store`.

## Authentication, Reviews & Security
- **Password hashing**: Always use `security.HashPassword` / `security.VerifyPassword` (RFC 2898 PBKDF2-HMAC-SHA256, 100k iterations, 16-byte random salt, constant-time compare). Never store plaintext passwords or expose hashes in API responses.
- **Rate limiting**: Protect all credential-checking endpoints, store likes, and customer image uploads (`POST /api/uploads`) via `security.Limiter`.
- **Session revocation**: Password changes (`POST /api/admin/auth/password`) and staff deletion (`DELETE /api/admin/staff/{id}`) MUST revoke all existing sessions for that merchant ID.
- **Uploads**: Both `POST /api/admin/upload` (merchant) and `POST /api/uploads` (authenticated customer review photos) must enforce `<= 5MB`, sniff real MIME via `http.DetectContentType` (`image/jpeg`, `image/png`, `image/webp` only), write into `store.UploadsDir()`, and serve via strict `SafeFilenameRegex` in `GET /api/uploads/{name}`.
- **Verified reviews**: Only completed `goods` orders owned by the customer may create a review (1 review + 1 append review per `(orderId, skuId)`). Strip `userId` and `helpfulUsers` on public product review responses and mask anonymous author names.
- **Backward compatibility**: Keep `POST /api/session` returning `{"token": "..."}`, keep `GET /api/admin/stats`, and keep `MALL_ADMIN_KEY` working as an ops fallback in `AuthService.ResolveMerchant`.

## Embedded Modular Web Admin (`web/admin/`)
- Embedded via `web/admin/embed.go` (`//go:embed index.html styles js`) with zero external CDN fonts/scripts/CSS.
- Use relative `./styles/...` and `./js/...` paths and derive `API_BASE` dynamically from `location.pathname` (`replace(/\/admin\/?.*$/, '') + '/api'`) so it works both locally (`/admin/`) and behind subpath proxies (`/fruit-mall/admin/`).
- Escape all interpolated strings with `esc(...)` to prevent XSS.

## Required Verification
- Add or update unit tests in `internal/service/*_test.go` and HTTP integration tests in `server/*_test.go` for every new endpoint or state transition.
- Always pass `go test -race -v ./...` and `go vet ./...`.
