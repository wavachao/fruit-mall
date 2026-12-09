# deploy/AGENTS.md — Production Deployment & WeChat Release Rules

## Production Topology (`tencent` / `https://example.com`)
- **SSH alias**: `<ssh-host>` (`<ssh-user>@<server-ip>`, configured in user `~/.ssh/config`).
- **Go service**: systemd unit `/etc/systemd/system/fruit-mall.service` running `/opt/fruit-mall/fruit-mall` on `127.0.0.1:18787` (`DynamicUser=yes`, `ProtectSystem=strict`, `StateDirectory=fruit-mall` -> `/var/lib/fruit-mall/store.json` and `/var/lib/fruit-mall/uploads/`).
- **Environment file**: `/etc/fruit-mall/fruit-mall.env` (owned by `root:root`, mode `0600`).
  - Keys: `MALL_LISTEN`, `MALL_STORE_NAME`, `MALL_CATALOG_ONLY`, `MALL_DEMO`, `WECHAT_APP_ID`, `WECHAT_APP_SECRET`, `MALL_ADMIN_KEY` (and optional `MALL_BOSS_USER` / `MALL_BOSS_PASSWORD`).
  - Optional PostgreSQL keys (omit `MALL_DATABASE_URL` to stay on `JSONStore` at `MALL_DATA`):
    - `MALL_DATABASE_URL` (or `DATABASE_URL` fallback): e.g. `postgres://fruitmall:<strong-password>@127.0.0.1:5432/fruit_mall?sslmode=disable`
    - `MALL_UPLOADS_DIR`: optional override for uploaded images directory (defaults to `<dir(MALL_DATA)>/uploads`, e.g. `/var/lib/fruit-mall/uploads`)
    - `MALL_DB_MAX_CONNS` (default `20`, range `1..200`) and `MALL_DB_MIN_CONNS` (default `2`, range `0..max`)
  - **NEVER** print secret values (including `MALL_DATABASE_URL`) to stdout or commit them to Git.
- **Optional PostgreSQL 16 container & data migration**:
  - Single-node template: `deploy/docker-compose.postgres.yml` (binds `127.0.0.1:5432` only; always override `POSTGRES_PASSWORD` via root-only env before production use).
  - Migrate existing `store.json` before switching `MALL_DATABASE_URL` on:
    `go run ./cmd/migrate -from /var/lib/fruit-mall/store.json -dsn "<postgres-url>"` (supports `-dry-run`, `-schema-only`, `-force`; or cross-compile `./cmd/migrate` with `CGO_ENABLED=0` for the server).
- **Reverse proxy**: Docker container `<caddy-container>` mounted from `/etc/caddy/Caddyfile`.
  - **Caddy directive ordering rule**: Inside `handle_path /fruit-mall/*`, ALWAYS nest `reverse_proxy` inside `handle @fruitMallAllowed { ... }` with a sibling `handle { respond 404 }` (or explicit `route { ... }`). Never put bare `respond 404` alongside `reverse_proxy`, because Caddy evaluates `respond` before `reverse_proxy` and will 404 all traffic!
  - Always back up `/etc/caddy/Caddyfile` and run `caddy validate` before `caddy reload`.

## WeChat Mini Program Packaging & Upload
- AppID: `wx0000000000000000`, Display Name: `鲜果集`, Public API Base: `https://example.com/fruit-mall/api` (`https://example.com` is whitelisted in `request` 合法域名).
- WeChat DevTools CLI location on dev machine: `<path-to-wechat-devtools>\cli.bat` (requires Service Port enabled in DevTools Settings → Security).
- Packaging modes via `./deploy/package-wechat.ps1`:
  - Full commerce (real WeChat login + simulated pay until WeChat Pay V3): `-FullCommerce -Demo`
  - Full commerce (strict production with WeChat Pay V3): `-FullCommerce`
  - Catalog & inquiry only (for personal-entity audit fallback): omit `-FullCommerce`
- Upload command:
  `cli.bat upload --project "<bin/wechat-release-...>" -v "<semver>" -d "<release notes>"`
- Final audit submission (`提交审核`) happens on `https://mp.weixin.qq.com/` (管理 → 版本管理 → 开发版本).
