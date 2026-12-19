---
name: fruit-mall-release
description: >-
  End-to-end multi-vertical release runbook for the Fruit Mall / Supermarket / General Retail
  platform: determine SemVer from git tags, run Go/JS/PowerShell verification, update
  README/docs when architecture or features changed, cross-compile and deploy the static
  Linux Go binary behind a subpath reverse proxy (Caddy), verify live HTTPS API and Web
  Admin endpoints, package with -Preset white-label injection and upload the WeChat Mini
  Program via WeChat DevTools CLI, push to GitHub, and create/push a matching annotated
  git tag (`vX.Y.Z`).
---

# Multi-Vertical Retail Platform Release Runbook

Follow these exact steps in order whenever deploying backend changes or releasing a new Mini Program version for any vertical preset (`fresh_fruit`, `supermarket`, or `general_retail`).

## Target Instance Profile
Parameterize `<host>`, `<service>`, `<listen>`, `<domain>`, `<subpath>`, `<preset>`, `<appid>`, `<appname>`, and `<wechat-cli>` per deployment target.

- **Local profile lookup**: If a gitignored `deploy/profile.local.md` file exists in the workspace, read the active production target values from it (never commit `*.local.md` or echo secrets). Otherwise ask the user for the target values.

| Parameter | Placeholder / Example |
| :--- | :--- |
| `<host>` (SSH alias) | `<ssh-host>` (configured in `~/.ssh/config`) |
| `<service>` / binary path | `fruit-mall` / `/opt/<service>/<service>` |
| `<listen>` | `127.0.0.1:18787` |
| `<domain>` / `<subpath>` | `https://<your-domain>` / `fruit-mall` |
| `<preset>` (`MALL_PRESET`) | `fresh_fruit` \| `supermarket` \| `general_retail` |
| `<appid>` / `<appname>` | `wx0000000000000000` / `鲜果集` |
| WeChat DevTools CLI | `<path-to-wechat-devtools>\cli.bat` |

For a new **Supermarket Edition** deployment, set `MALL_PRESET=supermarket` in `/etc/<service>/<service>.env` (see `deploy/supermarket.env.example`), pass `-Preset supermarket` to `package-wechat.ps1`, and substitute the target `<service>`, `<subpath>`, `<appid>`, and `<appname>`.

## 0. Version Determination & Docs Check (Single Source of Truth)
- Always check existing tags first so WeChat Mini Program upload version (`X.Y.Z`) and Git tag (`vX.Y.Z`) NEVER drift:
  ```powershell
  git tag --sort=-v:refname | Select-Object -First 10
  ```
- Choose the next SemVer (`vMAJOR.MINOR.PATCH`) strictly incremented from the latest tag (ask the user if unsure whether a bump is patch/minor/major).
- Verify `README.md` and `AGENTS.md` accurately reflect any newly added features, APIs, architecture, presets, or directory changes before tagging.

## 1. Local Verification
```powershell
go test -race -v ./...
go vet ./...
Get-ChildItem -Recurse miniprogram, web/admin/js -Filter *.js | ForEach-Object { node --check $_.FullName; if ($LASTEXITCODE -ne 0) { throw $_.FullName } }
$errs = $null; [void][System.Management.Automation.Language.Parser]::ParseFile((Resolve-Path deploy/package-wechat.ps1), [ref]$null, [ref]$errs); if ($errs) { throw $errs }
```
Never proceed if any test, JS check, or script syntax check fails.

## 2. Cross-Compile & Deploy Go Backend
Generic template (substitute `<host>`, `<service>`, `<listen>` from the target profile above):
```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./cmd/server
scp -o BatchMode=yes bin/fruit-mall-linux-amd64 <host>:/tmp/<service>-new
ssh -o BatchMode=yes <host> 'set -e
  sudo cp -f /opt/<service>/<service> /opt/<service>/<service>.bak 2>/dev/null || true
  sudo install -m 0755 -o root -g root /tmp/<service>-new /opt/<service>/<service>
  rm -f /tmp/<service>-new
  sudo systemctl restart <service>
  sleep 1
  sudo systemctl is-active <service>
  curl -sS http://<listen>/api/health'
```
*(Substitute `<host>`, `<service>`, and `<listen>` from your gitignored `deploy/profile.local.md`.)*

## 3. Verify Live Public Endpoints
- Check `<domain>/<subpath>/api/health` returns `ok: true` and expected `wechatLogin`/`catalogOnly`/`demo` flags.
- Check `<domain>/<subpath>/api/store` returns the expected `storefront` preset configuration and `<domain>/<subpath>/api/products` returns non-empty JSON.
- Check `<domain>/<subpath>/admin/` and modular assets (`/admin/js/main.js`, `/admin/styles/base.css`) return HTTP `200`.

## 4. Package & Upload WeChat Mini Program
Generic white-label packaging command (injects `preset` into `config.js` and rewrites `theme.json` for zero-flash cold start):
```powershell
$pkg = ./deploy/package-wechat.ps1 `
  -AppId '<appid>' `
  -ApiBase '<domain>/<subpath>/api' `
  -Preset '<preset>' `
  -AppName '<appname>' `
  -FullCommerce `
  -Demo
& "<path-to-wechat-devtools>\cli.bat" upload --project $pkg -v "<X.Y.Z>" -d "<concise Chinese release summary>"
```
Example (substitute values from `deploy/profile.local.md`):
```powershell
$pkg = ./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://<your-domain>/<subpath>/api' -Preset fresh_fruit -AppName '鲜果集' -FullCommerce -Demo
& "<path-to-wechat-devtools>\cli.bat" upload --project $pkg -v "<X.Y.Z>" -d "<concise Chinese release summary>"
```
*(Remove `-Demo` once WeChat Pay V3 is integrated and `MALL_DEMO=0` is set on the server. Omit `-AppName` to use the preset default: `优鲜生活超市` / `鲜果集` / `精选生活馆`.)*

## 5. Git Hygiene, Annotated Tag & Push
- Verify `git diff` contains ZERO secrets (`WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`, `MALL_DATABASE_URL`, raw credentials).
- Commit with Conventional Commits (`feat(...)` / `fix(...)` / `docs(...)`).
- Create a matching annotated Git tag `v<X.Y.Z>` on the release commit and push both `main` and the tag:
  ```powershell
  git tag -a "v<X.Y.Z>" -m "release v<X.Y.Z>: <summary>"
  git push origin main --follow-tags
  ```
- Remind the user to set the uploaded version as 体验版 or submit for review on `https://mp.weixin.qq.com/`.
