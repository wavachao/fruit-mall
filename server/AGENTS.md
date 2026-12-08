# server/AGENTS.md — Go Backend & Embedded Web Admin Rules

## Coding & Data Persistence Rules
- **Stdlib only**: Do not add external modules to `go.mod`.
- **Atomic writes**: Every state mutation MUST run inside `s.run(true, func(d *data) (any, error))`, which deep-copies `data`, mutates the copy, writes via temp file + `fsync` + atomic `os.Rename`, and swaps `s.data` only on success.
- **Nil-map safety in `store.run`**: Any map field added to `data` MUST be serialized without `omitempty` (or explicitly re-initialized after `json.Unmarshal` in `store.run` and `openStore`), otherwise deep-copying an empty map causes a nil-map panic on write.
- **Dynamic catalog**: Never re-introduce hardcoded read-only product slices for runtime lookups; always query `d.Products`, `d.Categories`, `d.Campaigns`, `d.Rewards`, and `d.Store`.

## Authentication & Security
- **Password hashing**: Always use `hashPassword` / `verifyPassword` (RFC 2898 PBKDF2-HMAC-SHA256, 100k iterations, 16-byte random salt, constant-time compare). Never store plaintext passwords or expose hashes in API responses (`Credentials` lives outside `user`; merchants return `merchantAccount.public()`).
- **Rate limiting**: Protect all credential-checking endpoints via `a.limiter`.
- **Session revocation**: Password changes (`POST /api/admin/auth/password`) and staff deletion (`DELETE /api/admin/staff/{id}`) MUST revoke all existing sessions for that merchant ID.
- **Uploads**: `POST /api/admin/upload` must enforce `<= 5MB`, sniff real MIME via `http.DetectContentType` (`image/jpeg`, `image/png`, `image/webp` only), write into `s.uploadsDir()` (inside `StateDirectory`), and serve via strict `safeFilename` regex in `GET /api/uploads/{name}`.
- **Backward compatibility**: Keep `POST /api/session` returning `{"token": "..."}` and keep `MALL_ADMIN_KEY` working as an ops fallback in `resolveMerchant` so existing tests and scripts never break.

## Embedded Web Admin (`server/admin_ui/index.html`)
- Must be self-contained (zero external CDN fonts/scripts/CSS) so it works reliably in mainland China and offline.
- Derive `API_BASE` dynamically from `location.pathname` (`replace(/\/admin\/?.*$/, '') + '/api'`) so it works both locally (`/admin/`) and behind subpath proxies (`/fruit-mall/admin/`).
- Escape all interpolated strings with `esc(...)` to prevent XSS.

## Required Verification
- Add or update integration tests in `server/*_test.go` for every new endpoint or state transition.
- Always pass `go test -race -v ./...` and `go vet ./...`.
