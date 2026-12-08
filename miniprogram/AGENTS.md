# miniprogram/AGENTS.md — Native WeChat Mini Program Rules

## Visual Design System (Orchard Fresh + Warm Orange)
- **Theme tokens (`app.wxss`)**:
  - Canvas `#f5f7f3`, elevated white cards `#ffffff` with soft shadow `0 6rpx 24rpx rgba(26, 52, 34, 0.06)`.
  - Orchard green top wash `#d3efb6` -> `#e6f6d4` -> `#f5f7f3` (Home `navigationBarBackgroundColor: "#d3efb6"`; subpages `"#ffffff"`).
  - Vibrant persimmon orange primary CTAs & prices (`#ff5d22` / gradient `#ff8236 -> #ff541e`).
- **Bottom tabbar legibility**: Keep `.tab` font-size at **`>= 26rpx`** (`font-weight: 600`, active `700`) and `.tab-icon image` at **`44rpx`**. Never shrink tabbar labels below `26rpx`.
- **WeChat `style: "v2"` button gotcha**: Native `<button>` defaults to `184px` width in `v2`. Always set `width: max-content !important; flex: none;` on inline pill buttons (`.checkin-pill`, `.promo-btn`, `.trade-btn`, `.share-mini`, etc.) so they never stretch awkwardly.
- **Custom components**: Whenever modifying `pages/home/index.json` or `pages/view/index.json`, preserve `"usingComponents": { "product-grid": "/components/product-grid/index" }`.

## Auth, Roles & WeChat Review Compliance
- **Guest-first browsing**: Never force login on launch or while viewing Home, Catalog, Product Detail, Business Card, Official Site, Flash Sales, or Group Buys. Prompt login (`mode=login`) only when triggering account-bound actions (cart, checkout, orders, check-in, favorites, coupons).
- **Merchant workbench visibility**: Keep `商家工作台` OUT of the public customer service grid. Show the emerald merchant banner on `我的` ONLY when `loggedIn && profile.isMerchant`.
- **Image URL resolution**: Always pass product/category images through `m.picture(name)` so local assets (`/assets/<name>.jpg`), uploaded server images (`/api/uploads/...` -> resolved against `serverOrigin()`), and full `https://` URLs all render identically.
- **Request timeout**: Keep `wx.request` timeout at `15000` ms (`miniprogram/lib/mall.js`) to tolerate cross-border Cloudflare latency.

## Verification Checklist
- Run `node --check` on all edited `.js` files.
- Note: WeChat DevTools 2.x blocks simulator boot under `touristappid`; test full flows with a real/test AppID (`wx0000000000000000`) and inspect rendered screenshots to catch layout/component regressions.
