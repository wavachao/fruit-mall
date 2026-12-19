# deploy/AGENTS.md — Multi-Vertical Production Deployment & WeChat Release Rules

## 1. Generic Multi-Vertical Server Deployment
Each retail vertical instance runs the same single static Go binary (`CGO_ENABLED=0` from `./cmd/server`) differentiated only by its environment file (`MALL_PRESET`), state directory / PostgreSQL database, systemd unit name, and reverse-proxy subpath (`/<subpath>/`).

- **Environment templates**:
  - Fresh Fruit Edition: `deploy/fruit-mall.env.example` (`MALL_PRESET=fresh_fruit`)
  - Supermarket Edition: `deploy/supermarket.env.example` (`MALL_PRESET=supermarket`)
  - General Retail Edition: copy either template and set `MALL_PRESET=general_retail`
  - Install as `/etc/<service>/<service>.env`, owned by `root:root`, mode `0600`.
  - Core keys: `MALL_PRESET`, `MALL_LISTEN`, `MALL_STORE_NAME`, `MALL_CATALOG_ONLY`, `MALL_DEMO`, `WECHAT_APP_ID`, `WECHAT_APP_SECRET`, `MALL_ADMIN_KEY` (and optional `MALL_BOSS_USER` / `MALL_BOSS_PASSWORD`).
  - Optional PostgreSQL keys (omit `MALL_DATABASE_URL` to stay on `JSONStore` at `MALL_DATA`):
    - `MALL_DATABASE_URL` (or `DATABASE_URL` fallback): e.g. `postgres://<user>:<strong-password>@127.0.0.1:5432/<dbname>?sslmode=disable`
    - `MALL_UPLOADS_DIR`: optional override for uploaded images directory (defaults to `<dir(MALL_DATA)>/uploads`)
    - `MALL_DB_MAX_CONNS` (default `20`, range `1..200`) and `MALL_DB_MIN_CONNS` (default `2`, range `0..max`)
  - **NEVER** print secret values (including `MALL_DATABASE_URL`, `WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`) to stdout or commit them to Git.
- **Systemd service**:
  - Use `deploy/fruit-mall.service` as the systemd hardening baseline (`DynamicUser=yes`, `ProtectSystem=strict`, `StateDirectory=<service>` -> `/var/lib/<service>/store.json` & `/var/lib/<service>/uploads/`).
- **Optional PostgreSQL 16 container & data migration**:
  - Single-node template: `deploy/docker-compose.postgres.yml` (binds `127.0.0.1:5432` only; always override `POSTGRES_PASSWORD` via root-only env before production use).
  - Migrate existing `store.json` before switching `MALL_DATABASE_URL` on:
    `go run ./cmd/migrate -from /var/lib/<service>/store.json -dsn "<postgres-url>"` (supports `-dry-run`, `-schema-only`, `-force`; or cross-compile `./cmd/migrate` with `CGO_ENABLED=0` for the server).
- **Reverse proxy (Caddy subpath rule)**:
  - **Caddy directive ordering rule**: Inside `handle_path /<subpath>/*`, ALWAYS nest `reverse_proxy` inside `handle @allowed { ... }` with a sibling `handle { respond 404 }` (or explicit `route { ... }`). Never put bare `respond 404` alongside `reverse_proxy`, because Caddy evaluates `respond` before `reverse_proxy` and will 404 all traffic!
  - Always back up the Caddyfile and run `caddy validate` before `caddy reload`.

## 2. Generic WeChat Mini Program White-Label Packaging & Upload
- Script: `./deploy/package-wechat.ps1`
  - Parameters:
    - `-AppId '<wx-16-hex>'` (mandatory)
    - `-ApiBase 'https://<domain>/<subpath>/api'` (mandatory, HTTPS only; `<domain>` must be whitelisted in WeChat `request` 合法域名)
    - `-Preset <fresh_fruit|supermarket|general_retail>` (default `fresh_fruit`) — injects `preset` into `miniprogram/config.js` and rewrites `miniprogram/theme.json` for zero-flash cold start
    - `-AppName '<display-name>'` (optional; defaults per preset: `鲜果集` / `优鲜生活超市` / `精选生活馆`)
    - `-OutputDir '<path>'` (optional; defaults to `bin/wechat-release-<preset>-yyyyMMdd-HHmmss`)
    - `-FullCommerce`: enables full commerce (cart, checkout, orders, reviews); omit for catalog & inquiry-only personal-entity audit fallback (strips `requiredPrivateInfos`)
    - `-Demo`: enables simulated payment/demo login (use only while WeChat Pay V3 is not yet wired)
- Examples:
  ```powershell
  # Supermarket Edition (full commerce)
  $pkg = ./deploy/package-wechat.ps1 -AppId '<wx-appid>' -ApiBase 'https://<domain>/supermarket/api' -Preset supermarket -FullCommerce

  # Fresh Fruit Edition (full commerce + demo pay)
  $pkg = ./deploy/package-wechat.ps1 -AppId '<wx-appid>' -ApiBase 'https://<domain>/fruit-mall/api' -Preset fresh_fruit -FullCommerce -Demo

  # General Retail Edition (custom name & output dir)
  $pkg = ./deploy/package-wechat.ps1 -AppId '<wx-appid>' -ApiBase 'https://<domain>/retail/api' -Preset general_retail -AppName '生活好物馆' -OutputDir 'bin/release-retail' -FullCommerce
  ```
- Upload via WeChat DevTools CLI (requires Service Port enabled in DevTools Settings → Security):
  `& "<path-to-wechat-devtools>\cli.bat" upload --project "$pkg" -v "<semver>" -d "<release notes>"`
- Final audit submission (`提交审核`) happens on `https://mp.weixin.qq.com/` (管理 → 版本管理 → 开发版本).

## 3. Local Production Instance Profiles (Gitignored)
Keep real server IPs, SSH aliases, domains, reverse-proxy container paths, WeChat AppIDs, and local WeChat DevTools CLI paths OUT of Git. Store them in the gitignored file `deploy/profile.local.md` (matched by `*.local.md` in `.gitignore`) using the structure below:
- **SSH alias / host**: `<host>` (configured in `~/.ssh/config`)
- **Go service**: systemd unit `/etc/systemd/system/<service>.service` running `/opt/<service>/<service>` on `127.0.0.1:18787` (or container bridge IP if proxied from Docker) with `StateDirectory=<service>` -> `/var/lib/<service>/store.json` & `/var/lib/<service>/uploads/`
- **Environment file**: `/etc/<service>/<service>.env` (owned by `root:root`, mode `0600`)
- **Reverse proxy**: Caddy `handle_path /<subpath>/*` (`handle @allowed { reverse_proxy ... }` + `handle { respond 404 }`)
- **WeChat Mini Program**: AppID `<wx-appid>`, Display Name `<appname>`, Preset `<fresh_fruit|supermarket|general_retail>`, Public API Base `https://<your-domain>/<subpath>/api` (`https://<your-domain>` whitelisted in WeChat `request` 合法域名)
- **Local WeChat DevTools CLI**: `<path-to-wechat-devtools>\cli.bat`
