# miniprogram/AGENTS.md — Native WeChat Mini Program Rules

## Module & Page Organization
- **Service layer (`miniprogram/services/`)**: Centralize HTTP/token/upload logic in `services/http.js`, customer & merchant auth in `services/auth.js`, product/store/campaign APIs in `services/catalog.js`, cart/order/address/group APIs in `services/trade.js`, review endpoints in `services/review.js`, and merchant BI/replenishment endpoints in `services/admin.js`. Keep `lib/mall.js` as a facade + centralized Router Map (`ROUTE_MAP`, `route()`, `open()`) for backward compatibility, and `lib/page-base.js` for shared appearance/timer/submit helpers.
- **Main package (`miniprogram/pages/`)**: Keep lightweight with only the 5 high-frequency shopping pages (`home`, `catalog`, `product`, `cart`, `reviews`).
- **Official `subPackages`**:
  - `pkg-trade`: `pages/checkout/index`, `pages/orders/index`, `pages/order-detail/index`, `pages/addresses/index`, `pages/address-edit/index`
  - `pkg-member`: `pages/marketing/index` (`flash|group`), `pages/benefits/index` (`checkin|draw|pass|points|coupons|wallet|prizes|favorites|history|follow`), `pages/account/index` (`login|settings|inquiry`)
  - `pkg-merchant`: `pages/workbench/index`, `pages/analytics/index`
- **Reusable components (`miniprogram/components/`)**: `product-grid`, `rating-stars`, `review-card`. Never duplicate star pickers or review cards inline in page templates. Always declare components with leading `/` paths in page `.json` files.
- **Shared styles (`miniprogram/styles/subpage.wxss`)**: Shared subpage primitives imported via relative `@import` (`../../styles/subpage.wxss` in main package, `../../../styles/subpage.wxss` in subPackages).

## Visual Design System (Orchard Fresh + Warm Orange)
- **Theme tokens (`app.wxss`)**:
  - Canvas `#f5f7f3`, elevated white cards `#ffffff` with soft shadow `0 6rpx 24rpx rgba(26, 52, 34, 0.06)`.
  - Orchard green top wash `#d3efb6` -> `#e6f6d4` -> `#f5f7f3` (Home `navigationBarBackgroundColor: "#d3efb6"`; subpages `"#ffffff"`).
  - Vibrant persimmon orange primary CTAs & prices (`#ff5d22` / gradient `#ff8236 -> #ff541e`).
  - Merchant analytics accent: Emerald/Teal `#0d8a72 -> #0f766e` matching mobile ledger & replenishment design.
- **Bottom tabbar legibility**: Keep `.tab` font-size at **`>= 26rpx`** (`font-weight: 600`, active `700`) and `.tab-icon image` at **`44rpx`**. Never shrink tabbar labels below `26rpx`.
- **WeChat `style: "v2"` button gotcha**: Native `<button>` defaults to `184px` width in `v2`. Always set `width: max-content !important; flex: none;` on inline pill buttons (`.checkin-pill`, `.promo-btn`, `.trade-btn`, `.share-mini`, etc.) so they never stretch awkwardly.
- **Custom components**: Preserve `"product-grid"`, `"rating-stars"`, and `"review-card"` declarations in `pages/home/index.json`, `pages/catalog/index.json`, `pages/product/index.json`, `pages/reviews/index.json`, and `pkg-member/pages/benefits/index.json`.

## Auth, Roles & WeChat Review Compliance
- **Guest-first browsing**: Never force login on launch or while viewing Home, Catalog, Product Detail (including public Product Reviews), Business Card, Official Site, Flash Sales, or Group Buys. Prompt login (`mode=login`) only when triggering account-bound actions (cart, checkout, orders, posting/upvoting reviews, check-in, favorites, coupons).
- **Merchant workbench & analytics visibility**: Keep `商家工作台` and `经营统计` OUT of the public customer service grid. Show the emerald merchant banner on `我的` ONLY when `loggedIn && profile.isMerchant`.
- **Image URL resolution**: Always pass product/category/review images through `m.picture(name)` so local assets (`/assets/<name>.jpg`), uploaded server images (`/api/uploads/...` -> resolved against `serverOrigin()`), and full `https://` URLs all render identically.
- **Request timeout**: Keep `wx.request` timeout at `15000` ms (`miniprogram/services/http.js`) to tolerate cross-border Cloudflare latency.

## Verification Checklist
- Run `node --check` on all `.js` files across `miniprogram/`.
- Verify every page declared in `app.json` (`pages` & `subPackages`) exists on disk with `.js`, `.json`, `.wxml`, `.wxss` and all `require(...)` / `@import` paths resolve cleanly.
- Note: WeChat DevTools 2.x blocks simulator boot under `touristappid`; test full flows with a real/test AppID (`wx0000000000000000`) and inspect rendered screenshots to catch layout/component regressions.
