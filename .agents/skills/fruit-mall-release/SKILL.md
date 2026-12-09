---
name: fruit-mall-release
description: >-
  End-to-end release runbook for Fruit Mall (鲜果集 / 鲜果集): determine SemVer from
  git tags, run Go/JS verification, update README/docs when architecture or features
  changed, cross-compile and deploy the Linux Go binary to the tencent server behind
  Caddy, verify live HTTPS API and Web Admin endpoints, package and upload the WeChat
  Mini Program via WeChat DevTools CLI, push to GitHub, and create/push a matching
  annotated git tag (`vX.Y.Z`).
---

# Fruit Mall Release Runbook

Follow these exact steps in order whenever deploying backend changes or releasing a new Mini Program version.

## 0. Version Determination & Docs Check (Single Source of Truth)
- Always check existing tags first so WeChat Mini Program upload version (`X.Y.Z`) and Git tag (`vX.Y.Z`) NEVER drift:
  ```powershell
  git tag --sort=-v:refname | Select-Object -First 10
  ```
- Choose the next SemVer (`vMAJOR.MINOR.PATCH`) strictly incremented from the latest tag (ask the user if unsure whether a bump is patch/minor/major).
- Verify `README.md` and `AGENTS.md` accurately reflect any newly added features, APIs, architecture, or directory changes before tagging.

## 1. Local Verification
```powershell
go test -race -v ./...
go vet ./...
Get-ChildItem -Recurse miniprogram, web/admin/js -Filter *.js | ForEach-Object { node --check $_.FullName; if ($LASTEXITCODE -ne 0) { throw $_.FullName } }
```
Never proceed if any test or syntax check fails.

## 2. Cross-Compile & Deploy Go Backend (`tencent`)
```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./cmd/server
scp -o BatchMode=yes bin/fruit-mall-linux-amd64 <ssh-host>:/tmp/fruit-mall-new
ssh -o BatchMode=yes <ssh-host> 'set -e
  sudo cp -f /opt/fruit-mall/fruit-mall /opt/fruit-mall/fruit-mall.bak 2>/dev/null || true
  sudo install -m 0755 -o root -g root /tmp/fruit-mall-new /opt/fruit-mall/fruit-mall
  rm -f /tmp/fruit-mall-new
  sudo systemctl restart fruit-mall
  sleep 1
  sudo systemctl is-active fruit-mall
  curl -sS http://127.0.0.1:18787/api/health'
```

## 3. Verify Live Public Endpoints (`https://example.com`)
- Check `https://example.com/fruit-mall/api/health` returns `ok: true` and expected `wechatLogin`/`catalogOnly`/`demo` flags.
- Check `https://example.com/fruit-mall/api/products` returns non-empty JSON.
- Check `https://example.com/fruit-mall/admin/` and modular assets (`/admin/js/main.js`, `/admin/styles/base.css`) return HTTP `200`.

## 4. Package & Upload WeChat Mini Program
```powershell
$pkg = ./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集' -FullCommerce -Demo
& "<path-to-wechat-devtools>\cli.bat" upload --project $pkg -v "<X.Y.Z>" -d "<concise Chinese release summary>"
```
(Remove `-Demo` once WeChat Pay V3 is integrated and `MALL_DEMO=0` is set on the server.)

## 5. Git Hygiene, Annotated Tag & Push
- Verify `git diff` contains ZERO secrets (`WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`, raw credentials).
- Commit with Conventional Commits (`feat(...)` / `fix(...)` / `docs(...)`).
- Create a matching annotated Git tag `v<X.Y.Z>` on the release commit and push both `main` and the tag:
  ```powershell
  git tag -a "v<X.Y.Z>" -m "release v<X.Y.Z>: <summary>"
  git push origin main --follow-tags
  ```
- Remind the user to set the uploaded version as 体验版 or submit for review on `https://mp.weixin.qq.com/`.
