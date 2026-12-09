<div align="center">

# 🍊 Fruit Mall · 鲜果集（水果铺定制电商小程序 + 商家后台）

**面向社区水果店与生鲜商户的一体化原生微信小程序（主包+分包）、Go/Gin Clean Architecture 后端与模块化嵌入式 Web 商家管理系统**

[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Gin Framework](https://img.shields.io/badge/Gin-Clean%20Architecture-008ECF?style=flat-square)](https://gin-gonic.com/)
[![WeChat Mini Program](https://img.shields.io/badge/WeChat-Mini%20Program%20SubPackages-07C160?style=flat-square&logo=wechat&logoColor=white)](https://developers.weixin.qq.com/miniprogram/dev/framework/)
[![Tests](https://img.shields.io/badge/Go%20Test-Race%20Verified-ff5d22?style=flat-square)](#测试与质量保障)

[功能全景](#-核心功能) • [界面预览](#-界面预览) • [快速启动](#-5-分钟快速启动) • [架构设计](#-项目架构) • [接口文档](#-api-接口速览) • [生产部署](#-生产部署与发布)

</div>

---

## ✨ 项目简介

**Fruit Mall（鲜果集 / 鲜果集）** 是一套专为水果铺、社区生鲜门店打造的全栈微信小程序解决方案。后端基于 **Go + Gin Clean Architecture**（静态编译单二进制零 CGO 运维），Web 管理后台采用 **原生 ES Modules 零 CDN 嵌入式部署**，小程序采用 **微信原生主包 + 3 独立分包（`subPackages`）** 架构，一套部署同时提供：

- **📱 顾客端微信小程序**：涵盖鲜果首页、双栏分类检索、多规格选品、购物车凑单包邮、下单与订单全生命周期管理、**购后真实评论系统（多维星级/生鲜标签/晒图/追评/有用点赞/商家回复）**、优惠券 / 积分签到 / 幸运大转盘 / 鲜果特权卡 / 限时秒杀 / 超值拼团、电子名片与品牌官网，支持自适应深浅色与液态玻璃视效。
- **🖥️ 电脑端 Web 商家管理后台（`/admin/`）**：9 大领域模块内嵌于 Go 二进制，开箱即用。支持 **经营记账 BI 看板**（月营收、主力品类占比、预估/真实净利润、今日三联、周环比、近 4 周低谷日柱图、8 周趋势）、**智能补货清单**（预计断货天数、缺货/紧急/不足分级预警、补货资金核算、一键快速补货）、商品多图与 SKU 售价/成本/库存管理、订单发货与售后审批、评价治理回复、营销活动与店员权限管理。
- **📲 小程序商家隔离分包（`pkg-merchant`）**：仅对已绑定商家账号的微信在「我的」页展示入口（普通顾客不下载商家分包代码），手机端即可管理商品定价、订单发货，并查看移动版经营记账报表与智能补货清单。

---

## 📸 界面预览

### 顾客端小程序

| 鲜果首页 | 精选瀑布流与福利 | 双栏分类选购 | 商品详情与规格 |
| :---: | :---: | :---: | :---: |
| <img src="docs/screenshots/01-shop-home.png" width="190" alt="鲜果首页"/> | <img src="docs/screenshots/01b-shop-products.png" width="190" alt="精选商品"/> | <img src="docs/screenshots/06-catalog.png" width="190" alt="分类选购"/> | <img src="docs/screenshots/07-product.png" width="190" alt="商品详情"/> |

| 购物车凑单包邮 | 限时抢购活动 | 鲜果特权卡 | 店主电子名片 |
| :---: | :---: | :---: | :---: |
| <img src="docs/screenshots/08-cart.png" width="190" alt="购物车"/> | <img src="docs/screenshots/09-flash.png" width="190" alt="限时抢购"/> | <img src="docs/screenshots/02-pass.png" width="190" alt="特权卡"/> | <img src="docs/screenshots/03-card.png" width="190" alt="电子名片"/> |

| 品牌官网 | 个人中心 | 手机端商家工作台 |
| :---: | :---: | :---: |
| <img src="docs/screenshots/04-site.png" width="190" alt="品牌官网"/> | <img src="docs/screenshots/05-me.png" width="190" alt="个人中心"/> | <img src="docs/screenshots/10-merchant-app.png" width="190" alt="手机端商家工作台"/> |

### 电脑端 Web 商家管理后台（`/admin/`）

<div align="center">
  <img src="docs/screenshots/11-web-admin.png" width="92%" alt="Web 商家管理后台"/>
</div>

---

## 🧩 核心功能

### 1. 商家端：经营 BI、智能补货、评价治理与全自主管理
| 模块 | Web 后台 (`/admin/`) | 小程序商家分包 (`pkg-merchant`) | 说明 |
| :--- | :---: | :---: | :--- |
| **经营记账 BI 看板** | ✅ | ✅ | 按月切换统计营收、主力品类占比、客单价、退款率、预估/真实净利润（支持在线录入）、今日三联 KPI、周环比、近 4 周星期均值低谷柱图、8 周趋势与热销 TOP |
| **智能补货清单** | ✅ | ✅ | 基于近 30/180 天动销速度预测断货天数（DOS），按「缺货 / 紧急 / 不足」分级预警，自动汇总半月缺口与预计补货资金，支持一键快速补货入库 |
| **评价审核与回复** | ✅ | — | 待回复提醒、中差评预警筛选、官方回复、精选置顶、违规评价软隐藏（保留审计记录） |
| **商品、成本与多图画廊** | ✅ | ✅ | 多图拖拽/粘贴上传（JPG/PNG/WebP ≤ 5MB）、SKU 多规格售价/原价/进货成本(`costPrice`)/库存配置、一键上下架与分类管理 |
| **全形态配送与履约管理** | ✅ | ✅ | 支持**同城配送（门店自配 / 微信即时配送呼叫骑手）**、**到店自提（6 位核销码）**、**全国快递（结构化承运商 + 快递100 实时轨迹）**；后台可配起送价、配送半径、阶梯运费、满额包邮与预约时段 |
| **订单发货与售后审核** | ✅ | ✅ | 快递发货、同城派单/标记送达/取消外部骑手、到店自提核销、查看实时轨迹；审核退款自动返还库存、优惠券与特权卡余额 |
| **营销活动与优惠券** | ✅ | — | 配置首页「限时抢购」「超值拼团」与免费/积分兑换门店满减券 |
| **店铺与名片实时配置** | ✅ | ✅ | 修改店名、店长姓名/头衔、电话、地址、经纬度、营业时间、首页公告条与品牌介绍 |
| **商家与店员权限管理** | ✅ | 改密码 / 微信绑定 | 双轨隔离鉴权、PBKDF2-HMAC-SHA256 哈希、限流防爆破、改密踢出旧设备、店主管理店员子账号 |
| **客户与企采留言管理** | ✅ | — | 查看顾客咨询与企业团购留言，一键标记已跟进 |

### 2. 顾客端：完整生鲜购物、评论与营销闭环
- **商品浏览与检索**：果园风导购首页、公告条、自营分类、双栏分类页（支持搜索、销量/价格排序、仅看自营、仅看有货）、商品多图与规格表。
- **购后真实评论系统**：仅限本人已签收实物订单的已购 SKU 发表评价（防刷防重），支持 1–5 星总评 + 新鲜度/甜度口感/包装物流子评分、快捷生鲜标签、顾客安全晒图上传（最多 6 张）、匿名脱敏、1 次追评（「购买 N 天后追评」）、「有用」去重点赞，以及商品详情页好评率/标签/星级筛选。
- **购物车与多形态下单**：内联步进器一键加购、动态包邮进度条、收货地址管理（支持微信导入与地图选点）、结算页自由切换**同城配送（腾讯位置服务真实骑行算距 + 预约时段） / 到店自提（0 运费 + 门店导航） / 全国快递**、优惠券 + 特权卡组合抵扣、服务端统一算价与请求幂等防重下单。
- **订单履约与售后**：待付款（支付 / 取消自动释放库存与卡券）→ 待发货 / 待自提（自动生成 6 位自提核销码）→ 配送中（同城骑手一键拨号 / 实时快递轨迹刷新 / 完整时间轴）→ 已完成（去评价 / 追加评价 / 申请售后）。
- **营销互动**：每日签到（+10 积分）、积分换券、领券中心、幸运大转盘、限时秒杀、超值拼团、鲜果特权卡、电子名片一键拨号/分享/存通讯录/点赞。
- **双模式部署**：支持完整电商模式（`MALL_CATALOG_ONLY=0`）与免登录展示咨询模式（`MALL_CATALOG_ONLY=1`）。

---

## 🏗️ 项目架构

```mermaid
flowchart LR
  subgraph Client["前端与管理端"]
    MP["微信小程序<br/>5 主包核心页 + 3 独立分包<br/>(pkg-trade / pkg-member / pkg-merchant)"]
    ADMIN["模块化 Web 商家后台<br/>9 领域 ES Modules (//go:embed)"]
  end

  subgraph Server["Go + Gin Clean Architecture 单二进制服务"]
    HTTP["Transport Layer<br/>Gin Router + 中间件链 + Handlers"]
    SVC["Service Layer<br/>Auth / Catalog / Order(Strategy) / Analytics / Review / Admin"]
    REPO["Repository Port (Store 接口)<br/>PostgreSQL 16 (pgx/v5) / Atomic JSON Store"]
  end

  MP -->|HTTPS JSON / Bearer Token| HTTP
  ADMIN -->|HTTPS JSON / Merchant Token| HTTP
  HTTP --> SVC --> REPO
```

### 双存储后端设计（`internal/repository/`）

业务层仅依赖 `repository.Store` 接口，运行时按环境变量自动选择存储后端，同时保持 `CGO_ENABLED=0` 单二进制静态编译：

- **PostgreSQL 16（`internal/repository/postgres/`）**：设置 `MALL_DATABASE_URL`（或 `DATABASE_URL`）后自动启用。基于纯 Go `pgx/v5` 驱动（零 CGO），包含 16 张规范化表 + JSONB 扩展字段、内嵌 `001_init.sql` 自动建表迁移、不可变快照并发无锁读、Leader-Follower 组提交差异化 `pgx.Batch` 写入，以及基于 `store_meta FOR UPDATE` 的多实例修订号同步。
- **Atomic JSON Store（`internal/repository/jsonstore/`）**：未配置 `MALL_DATABASE_URL` 时的默认回退后端。基于 `RWMutex` 不可变快照读与组提交原子写入（`tmp + fsync + rename`），适合零外部依赖的本地开发、单机轻量部署与单元测试。

### 目录结构

```text
Fruit_Mall/
├── cmd/
│   ├── server/                   # 规范 Go 主入口（CGO_ENABLED=0 静态编译）
│   └── migrate/                  # store.json → PostgreSQL 离线数据迁移 CLI
├── internal/
│   ├── app/                      # Composition Root（依赖注入装配与服务启动）
│   ├── config/                   # 环境变量强类型配置加载
│   ├── domain/                   # 纯领域模型、DTO、校验规则与 AppError（零框架依赖）
│   ├── pkg/security/             # PBKDF2-HMAC-SHA256 哈希与滑动窗口限流器
│   ├── repository/               # Store 接口、clone/diff 引擎 + postgres/（pgx/v5）与 jsonstore/ 双实现
│   ├── service/                  # 领域业务服务（Auth / Catalog / Customer / Order / Admin / Analytics / Review / Media）
│   └── transport/http/           # Gin 路由组、认证/限流中间件链与 HTTP Handlers
├── web/admin/                    # 零 CDN 模块化嵌入式 Web 商家后台（//go:embed）
│   ├── index.html                # 语义化壳层页面
│   ├── styles/                   # base.css / analytics.css / reviews.css（深浅色 + 液态玻璃）
│   └── js/
│       ├── main.js               # 启动引导、主题切换与事件分发
│       ├── api.js / store.js / utils.js
│       ├── components/           # charts.js（纯 SVG 图表）/ uploader.js（图片上传）
│       └── views/                # 9 大单一职责视图：overview / replenishment / products / orders / reviews / marketing / store / inquiries / account
├── server/                       # 兼容入口（go run ./server）与全链路 HTTP 集成测试套件
├── miniprogram/                  # 原生微信小程序（主包 + 3 独立分包 + 服务层 + 组件库）
│   ├── app.json                  # 主包与 subPackages 声明
│   ├── services/                 # 6 大领域 API 服务：http / auth / catalog / trade / review / admin
│   ├── lib/                      # mall.js（集中路由表 ROUTE_MAP 与门面）/ page-base.js（页面生命周期与视效）
│   ├── components/               # product-grid / rating-stars / review-card
│   ├── pages/                    # 主包（高频购物）：home / catalog / product / cart / reviews
│   ├── pkg-trade/                # 交易分包：checkout / orders / order-detail / addresses / address-edit
│   ├── pkg-member/               # 会员营销分包：marketing / benefits / account
│   └── pkg-merchant/             # 商家隔离分包：workbench / analytics
├── deploy/                       # systemd 单元、PostgreSQL Compose、环境模板与微信打包脚本
└── docs/screenshots/             # 项目预览截图
```

---

## 🚀 5 分钟快速启动

### 环境要求
- **Go 1.25+**
- **Node.js 18+**（仅用于本地 JS 语法检查，运行时零前端构建依赖）
- **微信开发者工具**（用于预览与真机调试）

### 1. 启动后端服务与 Web 商家后台

```powershell
$env:MALL_DEMO = '1'
$env:MALL_ADMIN_KEY = 'admin123'
$env:MALL_STORE_NAME = '鲜果集'
$env:MALL_CONTACT_NAME = '林店长'
$env:MALL_CONTACT_PHONE = '13800138000'
$env:MALL_CONTACT_ADDRESS = '示范市示范区示范路88号A栋101'
go run ./cmd/server
```

启动成功后：
- **后端 API**：`http://127.0.0.1:8787/api/health`
- **Web 商家管理后台**：浏览器打开 **`http://127.0.0.1:8787/admin/`**，在 `MALL_DEMO=1` 本地演示模式下可使用默认店主账号 `boss` / `Fruit2026!`（或运维密钥 `admin123`）登录（严格模式 `MALL_DEMO=0` 下不再自动生成预设凭据，需显式配置 `MALL_BOSS_PASSWORD` 或 `MALL_ADMIN_KEY`）。

### 2. 打开微信小程序
1. 在微信开发者工具选择 **导入项目**，目录指向本项目根目录（配置你的 AppID 或测试号，选择「不使用云服务」）。
2. 在右上角 **详情 → 本地设置** 中勾选「不校验合法域名」（仅本地开发阶段）。
3. 即可预览完整购物、晒图评价流程，并在绑定商家账号后体验独立商家分包工作台与移动端经营统计报表。

### 3. PostgreSQL 快速启动与数据迁移

未设置 `MALL_DATABASE_URL` 时后端默认使用本地 `data/store.json`（零依赖）；如需启用 PostgreSQL 16：

```powershell
# 1) 启动本地 PostgreSQL 16（仅监听 127.0.0.1:5432，生产部署请务必覆盖 POSTGRES_PASSWORD）
docker compose -f deploy/docker-compose.postgres.yml up -d

# 2) 连接 PostgreSQL 启动服务（启动时自动执行内嵌 001_init.sql 迁移）
$env:MALL_DATABASE_URL = 'postgres://fruitmall:fruitmall_dev_only@127.0.0.1:5432/fruit_mall?sslmode=disable'
go run ./cmd/server

# 3) 将既有 data/store.json 迁移导入至 PostgreSQL
go run ./cmd/migrate -from data/store.json -dsn "postgres://fruitmall:fruitmall_dev_only@127.0.0.1:5432/fruit_mall?sslmode=disable"
```

迁移 CLI（`cmd/migrate`）支持以下常用参数：
- `-dry-run`：仅校验源 `store.json` 并统计待导入记录数，不写入数据库。
- `-schema-only`：仅执行内嵌 SQL 建表/迁移，不导入 JSON 数据。
- `-force`：允许覆盖目标库中已存在的数据（默认拒绝向非空库写入以防误覆盖）。

PostgreSQL 相关环境变量：

| 变量 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `MALL_DATABASE_URL`（回退 `DATABASE_URL`） | 空（使用 JSON Store） | PostgreSQL 连接串；设置后自动切换至 `PGStore`（切勿提交至 Git） |
| `MALL_UPLOADS_DIR` | `<dir(MALL_DATA)>/uploads` | 上传图片存储目录覆盖项（启用 PostgreSQL 时建议显式指定） |
| `MALL_DB_MAX_CONNS` | `20`（范围 `1..200`） | `pgxpool` 最大连接数 |
| `MALL_DB_MIN_CONNS` | `2`（范围 `0..max`） | `pgxpool` 最小空闲连接数 |

---

## 🔌 API 接口速览

| 分组 | 方法与路径 | 说明 |
| :--- | :--- | :--- |
| **公开商城** | `GET /api/health` | 服务健康检查与运行模式 |
| | `GET /api/categories` · `GET /api/products` · `GET /api/products/:id` | 分类列表、商品检索与商品详情（含均分与评价数） |
| | `GET /api/products/:id/reviews` | 商品评价汇总（好评率/均分/星级/标签）与分页筛选列表 |
| | `GET /api/store` · `POST /api/store/like` | 店铺名片配置 / 名片点赞 |
| | `GET /api/campaigns` · `GET /api/groups` · `GET /api/coupons` · `GET /api/benefit` | 秒杀、拼团、可领优惠券与特权卡说明 |
| **顾客认证与交易** | `POST /api/session` · `/api/auth/{register\|login\|logout\|bind-phone\|merchant-sso}` | 微信登录、手机号登录注册、绑定与商家免密单点 |
| (`Bearer <Customer Token>`) | `GET/PUT /api/me` · `GET /api/cart` · `PUT /api/cart/:id` · `PUT/DELETE /api/addresses/:id` | 资料、购物车与收货地址 |
| | `POST /api/quote` · `POST /api/orders` · `GET /api/orders` · `GET /api/orders/:id` · `POST /api/orders/:id/:action` | 算价、幂等下单、订单流转（pay/cancel/receive/refund） |
| | `POST /api/uploads` · `GET /api/uploads/:name` | 顾客评价晒图安全上传（限流 + MIME 嗅探 ≤ 5MB）与图片访问 |
| | `POST /api/reviews` · `POST /api/reviews/:id/append` · `POST /api/reviews/:id/helpful` · `GET /api/reviews/mine` · `GET /api/orders/:id/review-status` | 购后核验评价、追评、有用点赞、我的评价与订单待评状态 |
| | `POST /api/check-in` · `POST /api/coupons` · `POST /api/draw` · `POST /api/groups` · `POST /api/inquiries` | 签到、领券、抽奖、拼团与咨询留言 |
| | `GET /api/orders/:id/delivery` · `GET /api/delivery/couriers` | 顾客实时物流/同城骑手轨迹查询与承运商列表 |
| | `POST /api/webhooks/wechat/instant-delivery` | 微信即时配送骑手状态异步回调（SHA1 验签 + 幂等落库） |
| **商家管理与 BI** | `POST /api/admin/auth/login` · `GET /api/admin/auth/me` · `POST /api/admin/auth/{logout\|password\|bind-user\|unbind-user}` | 商家鉴权、改密吊销旧会话与绑定微信 |
| (`Bearer <Merchant Token>`) | `GET/POST/DELETE /api/admin/staff` | 店主管理店员子账号 |
| | `GET /api/admin/stats` | 实时核心 KPI 概览 |
| | `GET /api/admin/analytics/overview` · `PUT /api/admin/analytics/actual-profit` | 经营记账 BI 看板（月营收/毛利/今日/周环比/4周低谷/8周趋势）与真实净利录入 |
| | `GET /api/admin/analytics/replenishment` · `POST /api/admin/analytics/restock` | 智能补货预测清单（缺货/紧急/不足）与一键快速补货入库 |
| | `GET /api/admin/reviews` · `POST /api/admin/reviews/:id/reply` · `PUT /api/admin/reviews/:id/{feature\|visibility}` | 评价管理、商家官方回复、精选置顶与软隐藏 |
| | `GET/POST/PUT/DELETE /api/admin/products` · `/api/admin/categories` · `POST /api/admin/upload` | 商品（含 `costPrice`）、分类与图片管理 |
| | `GET/POST/DELETE /api/admin/campaigns` · `/api/admin/coupons` · `GET/PUT /api/admin/store` | 营销活动、优惠券与店铺配置 |
| | `GET /api/admin/orders` · `POST /api/admin/orders/:id/{ship\|deliver\|verify-pickup\|cancel-delivery\|approve-refund\|reject-refund}` · `GET /api/admin/orders/:id/delivery` · `POST /api/admin/orders/:id/delivery/quote` · `GET /api/admin/delivery/capabilities` | 全形态履约派单、即时配询价/取消、自提核销、实时轨迹、售后审批与运力能力自检 |
| | `GET/POST /api/admin/inquiries` | 客户与企采留言跟进 |

---

## ⚙️ 环境变量说明

| 变量 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `MALL_LISTEN` | `127.0.0.1:8787` | HTTP 监听地址 |
| `MALL_DATA` | `data/store.json` | JSON Store 持久化数据文件路径（未设置 `MALL_DATABASE_URL` 时生效；默认上传目录为其同级 `uploads/`） |
| `MALL_DATABASE_URL` | 空（回退 `DATABASE_URL`） | PostgreSQL 连接串；设置后自动启用 PostgreSQL 16 存储后端 |
| `MALL_UPLOADS_DIR` | `<dir(MALL_DATA)>/uploads` | 上传图片存储目录路径覆盖项 |
| `MALL_DB_MAX_CONNS` / `MALL_DB_MIN_CONNS` | `20` / `2` | PostgreSQL 连接池最大/最小连接数 |
| `MALL_BOSS_USER` / `MALL_BOSS_PASSWORD` | 仅演示模式默认 `boss` / `Fruit2026!` | 首次启动初始化的店主账号与密码（严格模式 `MALL_DEMO=0` 不会生成默认密码，需显式配置或用 `MALL_ADMIN_KEY` 初始化） |
| `MALL_ADMIN_KEY` | 演示模式 `admin123` | 运维应急密钥（生产环境建议设置强随机密钥） |
| `MALL_DEMO` | `0` | 设为 `1` 开启演示登录与模拟支付（接入微信支付 V3 后关闭） |
| `MALL_CATALOG_ONLY` | `0` | 设为 `1` 开启免登录展示与咨询模式（禁用账户与下单接口） |
| `WECHAT_APP_ID` / `WECHAT_APP_SECRET` | — | 生产环境微信小程序登录凭证 |
| `MALL_STORE_NAME` / `MALL_CONTACT_*` | — | 首次启动时的默认店铺名、联系人、电话、地址与经纬度 |
| `TENCENT_MAP_KEY` / `TENCENT_MAP_SK` | — | 腾讯位置服务 WebService Key 与可选签名校验 SK（用于地址解析与骑行算距，未配自动降级 Haversine 球面距离） |
| `KUAIDI100_KEY` / `KUAIDI100_CUSTOMER` | — | 快递100 实时物流查询 API 密钥与客户编号（可选，内置 5 分钟缓存） |
| `WECHAT_INSTANT_*` / `WECHAT_UPLOAD_SHIPPING` | — | 微信即时配送商户配置（`SHOP_ID` / `APP_SECRET` / `DELIVERY_ID` / `PROVIDERS` / `CALLBACK_TOKEN`）与微信发货信息管理合规上报开关 |

---

## 📦 生产部署与版本发布规范

### 1. 服务端部署（Linux systemd + Caddy 反向代理）
1. 静态交叉编译 Linux 二进制：
   ```powershell
   $env:GOOS = 'linux'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'
   go build -ldflags="-s -w" -o bin/fruit-mall-linux-amd64 ./cmd/server
   ```
2. 部署至 `/opt/fruit-mall/fruit-mall`，配置 `/etc/fruit-mall/fruit-mall.env`（权限 `0600`）与 `deploy/fruit-mall.service`（默认监听 `127.0.0.1:18787`）。
3. 通过 Caddy / Nginx 将 `https://<your-domain>/fruit-mall/` 下的 `/admin*` 与 `/api/*` 反向代理至后端，并在微信公众平台配置 `request` 合法域名。

### 2. 生成并上传微信小程序发布包

```powershell
# 完整电商版（未接入微信支付 V3 前携带 -Demo）
$pkg = ./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集' -FullCommerce -Demo

# 免登录展示咨询版（个人主体过审兜底）
$pkg = ./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集'
```

### 3. 版本号与 Git Tag 规范（SemVer）
- 每次正式发版均以最新 `git tag` 为唯一基线递增语义化版本号（`vMAJOR.MINOR.PATCH`），微信小程序上传版本（`X.Y.Z`）与 Git Tag（`vX.Y.Z`）严格一一对应：
  ```powershell
  git tag --sort=-v:refname | Select-Object -First 5   # 查看当前最新版本号
  git tag -a v2.0.0 -m "release v2.0.0: ..."          # 打带注释的版本标签
  git push origin main --follow-tags                   # 推送代码与标签
  ```

---

## ✅ 测试与质量保障

```powershell
# Go 全量竞态测试与静态检查
go test -race -v ./...
go vet ./...

# 小程序与 Web 后台全部 43 个 JS 模块语法检查
Get-ChildItem -Recurse miniprogram, web/admin/js -Filter *.js | ForEach-Object { node --check $_.FullName; if ($LASTEXITCODE -ne 0) { throw $_.FullName } }
```

测试覆盖范围：
- `internal/service/analytics_service_test.go`：月度营收/毛利/实际净利、近 4 周低谷日识别、周环比、8 周趋势、智能补货分级/排序/筛选与一键补货。
- `internal/service/review_service_test.go`：真购防刷校验、防重评、1 次追评、有用去重点赞、好评率与多维筛选、匿名脱敏、商家回复/精选/软隐藏。
- `server/*_test.go`：全链路 HTTP 集成测试（双轨认证与权限隔离、交易状态机与幂等、多图上传与安全校验、评论/BI 全端点、内嵌模块化 Web 后台资源可用性）。

---

## 🗺️ 后续扩展建议

- **微信支付 V3 接入**：在 `internal/service/order_service.go` 对接微信支付 JSAPI 统一下单与异步验签通知回调。
- **对象存储与 CDN 加速**：将商品与评价上传图片（`MALL_UPLOADS_DIR`）进一步对接对象存储（COS / OSS）与 CDN 加速分发。
- **快递轨迹多通道冗余**：当前已集成快递100 实时轨迹查询（配置 `KUAIDI100_KEY` / `KUAIDI100_CUSTOMER` 即生效），后续可扩展接入顺丰官方直连、快递鸟或菜鸟物流作为多通道兜底。
