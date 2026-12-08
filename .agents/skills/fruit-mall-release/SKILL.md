---
name: fruit-mall-release
description: >-
  End-to-end release runbook for Fruit Mall (鲜果集 / 鲜果集): run Go/JS verification,
  cross-compile and deploy the Linux Go binary to the tencent server behind Caddy,
  verify live HTTPS API and Web Admin endpoints, package and upload the WeChat Mini
  Program via WeChat DevTools CLI, and push to GitHub. Use when deploying backend
  changes or releasing a new Mini Program version.
---

# Fruit Mall Release Runbook

Follow these exact steps in order whenever deploying backend changes or releasing a new Mini Program version.

## 1. Local Verification
```powershell
go test -race -v ./...
go vet ./...
node --check miniprogram/lib/mall.js miniprogram/components/product-grid/index.js miniprogram/pages/home/index.js miniprogram/pages/view/index.js
```
Never proceed if any test or syntax check fails.

## 2. Cross-Compile & Deploy Go Backend (`tencent`)
```powershell
$env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./server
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
- Check `https://example.com/fruit-mall/admin/` returns HTTP `200`.

## 4. Package & Upload WeChat Mini Program
```powershell
$pkg = ./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集' -FullCommerce -Demo
& "<path-to-wechat-devtools>\cli.bat" upload --project $pkg -v "<x.y.z>" -d "<concise Chinese release summary>"
```
(Remove `-Demo` once WeChat Pay V3 is integrated and `MALL_DEMO=0` is set on the server.)

## 5. Git Hygiene & Push
- Verify `git diff` contains ZERO secrets (`WECHAT_APP_SECRET`, `MALL_ADMIN_KEY`, raw credentials).
- Commit with Conventional Commits (`feat(...)` / `fix(...)` / `docs(...)`) and `git push origin main`.
- Remind the user to set the uploaded version as 体验版 or submit for review on `https://mp.weixin.qq.com/`.
