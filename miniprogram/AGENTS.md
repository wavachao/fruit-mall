# miniprogram/AGENTS.md — Native WeChat Mini Program Rules

## Module & Page Organization
- **Native Mini Program (zero npm runtime build)**: Keep `miniprogram/` pure WeChat Mini Program WXML/WXSS/JS/JSON without requiring an npm/bundler build step.
- **Service & Library layer (`miniprogram/services/`, `miniprogram/lib/`)**:
  - Centralize HTTP/token/upload logic in `services/http.js`, customer & merchant auth in `services/auth.js`, product/store/campaign APIs in `services/catalog.js`, cart/order/address/group APIs in `services/trade.js`, review endpoints in `services/review.js`, and merchant BI/replenishment endpoints in `services/admin.js`.
  - Keep `lib/mall.js` as a facade + centralized Router Map (`ROUTE_MAP`, `route()`, `open()`) for backward compatibility.
  - Keep `lib/theme.js` as the semantic theme & runtime storefront resolver, `app.js` for startup hydration, and `lib/page-base.js` for shared page appearance, theme injection, timer, and submit helpers.
- **Main package (`miniprogram/pages/`)**: Keep lightweight with only the 5 high-frequency shopping pages (`home`, `catalog`, `product`, `cart`, `reviews`).
- **Official `subPackages`**:
  - `pkg-trade`: `pages/checkout/index`, `pages/orders/index`, `pages/order-detail/index`, `pages/addresses/index`, `pages/address-edit/index`
  - `pkg-member`: `pages/marketing/index` (`flash|group`), `pages/benefits/index` (`checkin|draw|pass|points|coupons|wallet|prizes|favorites|history|follow`), `pages/account/index` (`login|settings|inquiry`)
  - `pkg-merchant`: `pages/workbench/index`, `pages/analytics/index`
- **Reusable components (`miniprogram/components/`)**: `product-grid`, `rating-stars`, `review-card`. Never duplicate star pickers or review cards inline in page templates. Always declare components with leading `/` paths in page `.json` files (`pages/home/index.json`, `pages/catalog/index.json`, `pages/product/index.json`, `pages/reviews/index.json`, `pkg-member/pages/benefits/index.json`).
- **Shared styles (`miniprogram/styles/subpage.wxss`)**: Shared subpage primitives imported via relative `@import` (`../../styles/subpage.wxss` in main package, `../../../styles/subpage.wxss` in subPackages).

## Visual Architecture: Semantic Tokens + Runtime Theming + Build-Time Cold-Start Injection
- **No vertical color hardcoding**: Never lock page WXSS or copy to a single industry palette (such as orchard green or fruit-only terms). All visual surfaces, navigation washes, primary CTAs, prices, badges, and merchant analytics accents MUST consume semantic CSS custom properties defined in `app.wxss` and overridden dynamically at runtime.
- **Two-stage zero-flash theming pipeline**:
  1. **Build-time cold-start injection (`deploy/package-wechat.ps1 -Preset <preset>`)**: Injects `preset` (`fresh_fruit` | `supermarket` | `general_retail`) into `miniprogram/config.js` and rewrites `miniprogram/theme.json` (both `light` and `dark` `navBgColor`, `homeNavBgColor`, `bgColor`, `navTxtStyle`, `bgTxtStyle`, `cardBgColor`) + `app.json` (`window.navigationBarTitleText`) so the very first rendered frame matches the target vertical with zero color flash.
  2. **Runtime theming & storefront hydration (`lib/theme.js` + `app.js` + `lib/page-base.js`)**: Resolves the active preset fallback from `config.js`, merges server-authoritative `StoreProfile.Storefront` fetched from `GET /api/store` (theme tokens, dark/light variants, brand title, hero banners, terminology, enabled modules, review dimensions/tags), and applies inline CSS variables & navigation bar styling cleanly across every page via `page-base.js`.
- **Built-in preset cold-start palettes (`theme.json`)**:
  - `supermarket`: Light canvas `#f3f7fc` / Home nav `#d6ecff`; Dark canvas `#0b111c` / nav `#0e1624` / Home nav `#0f223a`.
  - `fresh_fruit`: Light canvas `#f4f7f2` / Home nav `#d3efb6`; Dark canvas `#0e1511` / nav `#111914` / Home nav `#14241a`.
  - `general_retail`: Light canvas `#f5f6f8` / Home nav `#e2e8f0`; Dark canvas `#0d1018` / nav `#111520` / Home nav `#161e2e`.
- **Bottom tabbar legibility**: Keep `.tab` font-size at **`>= 26rpx`** (`font-weight: 600`, active `700`) and `.tab-icon image` at **`44rpx`**. Never shrink tabbar labels below `26rpx`.
- **WeChat `style: "v2"` button gotcha**: Native `<button>` defaults to `184px` width in `v2`. Always set `width: max-content !important; flex: none;` on inline pill buttons (`.checkin-pill`, `.promo-btn`, `.trade-btn`, `.share-mini`, etc.) so they never stretch awkwardly.

## Auth, Roles & WeChat Review Compliance
- **Guest-first browsing**: Never force login on launch or while viewing Home, Catalog, Product Detail (including public Product Reviews), Business Card, Official Site, Flash Sales, or Group Buys. Prompt login (`mode=login`) only when triggering account-bound actions (cart, checkout, orders, posting/upvoting reviews, check-in, favorites, coupons).
- **Merchant workbench & analytics visibility**: Keep `商家工作台` and `经营统计` OUT of the public customer service grid. Show the merchant entry banner on `我的` ONLY when `loggedIn && profile.isMerchant`.
- **Image URL resolution**: Always pass product/category/review images through `m.picture(name)` so local assets (`/assets/<name>.jpg`), uploaded server images (`/api/uploads/...` -> resolved against `serverOrigin()`), and full `https://` URLs all render identically.
- **Request timeout**: Keep `wx.request` timeout at `15000` ms (`miniprogram/services/http.js`) to tolerate cross-border proxy latency.

## Verification Checklist
- Run `node --check` on all `.js` files across `miniprogram/`.
- Verify every page declared in `app.json` (`pages` & `subPackages`) exists on disk with `.js`, `.json`, `.wxml`, `.wxss` and all `require(...)` / `@import` paths resolve cleanly.
- Visually verify both light and dark modes (and preset cold-start + runtime hydration) in WeChat DevTools. Note: WeChat DevTools 2.x blocks simulator boot under `touristappid`; test full flows with a valid AppID or test account AppID and inspect rendered screenshots to catch layout/component regressions.
