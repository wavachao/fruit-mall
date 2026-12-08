<div align="center">

# 🍊 Fruit Mall · 鲜果集（水果铺定制电商小程序 + 商家后台）

**面向社区水果店与生鲜商户的一体化原生微信小程序、零依赖 Go 后端与内置 Web 商家管理系统**

[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![WeChat Mini Program](https://img.shields.io/badge/WeChat-Mini%20Program-07C160?style=flat-square&logo=wechat&logoColor=white)](https://developers.weixin.qq.com/miniprogram/dev/framework/)
[![Zero Dependencies](https://img.shields.io/badge/Dependencies-0%20External-2d7a46?style=flat-square)](#项目架构)
[![Tests](https://img.shields.io/badge/Go%20Test-Race%20Verified-ff5d22?style=flat-square)](#测试与质量保障)

[功能全景](#-核心功能) • [界面预览](#-界面预览) • [快速启动](#-5-分钟快速启动) • [架构设计](#-项目架构) • [接口文档](#-api-接口速览) • [生产部署](#-生产部署与发布)

</div>

---

## ✨ 项目简介

**Fruit Mall（鲜果集）** 是一套专为水果铺、社区生鲜门店打造的全栈微信小程序解决方案。整套系统 **零第三方依赖**（后端仅使用 Go 标准库并内嵌静态管理后台，前端为原生微信小程序），单二进制即可同时提供：

- **📱 顾客端微信小程序**：涵盖鲜果首页、双栏分类检索、多规格选品、购物车凑单包邮、下单与订单全生命周期管理、优惠券 / 积分签到 / 幸运大转盘 / 鲜果特权卡 / 限时秒杀 / 超值拼团、电子名片与品牌官网。
- **🖥️ 电脑端 Web 商家管理后台（`/admin/`）**：内嵌于 Go 二进制，开箱即用。店主可随时新增/编辑商品、上传真实果品图片、配置多规格价格与库存、控制上下架、管理营销活动与优惠券、处理订单发货与售后退款、自定义店铺名片与首页公告。
- **📲 小程序内置「商家工作台」**：店主在手机端输入密钥即可直接上架商品、调价改库存、填写物流单号发货与审核售后。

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

### 1. 商家端：商品、定价、订单与店铺全自主管理
| 模块 | Web 后台 (`/admin/`) | 小程序工作台 (`我的 → 商家工作台`) | 说明 |
| :--- | :---: | :---: | :--- |
| **商家与店员账号管理** | ✅ | 改密码 / 退出 | 独立账号+PBKDF2 密码哈希、7 天会话 Token、防爆破限流、改密自动踢出旧设备、店主增删店员 |
| **经营概览 KPI** | ✅ | ✅ | 实时统计累计营收、待发货数、在售商品、低库存预警、待跟进留言 |
| **商品新增 / 编辑 / 删除** | ✅ | ✅ | 自定义商品名、分类、产地、卖点标签、自营/精选标识、详情描述 |
| **多规格定价与库存** | ✅ | ✅ | 自由增删 SKU 规格（如 `500g` / `1kg` / `礼盒`），独立定价、划线价与库存 |
| **商品图片上传** | ✅ | 预设图库 | 支持本地上传 JPG / PNG / WebP（最大 5MB，自动 MIME 校验），或选用内置高清果图 |
| **一键上架 / 下架** | ✅ | ✅ | 下架商品立即从顾客端隐藏，保留历史订单快照 |
| **订单发货与售后审核** | ✅ | ✅ | 录入快递单号发货；审核退款自动返还库存、优惠券与特权卡余额 |
| **营销活动与优惠券** | ✅ | — | 创建/删除「限时抢购」「超值拼团」与免费/积分兑换优惠券 |
| **店铺与名片实时配置** | ✅ | ✅ | 修改店名、店长姓名/头衔、电话、地址、营业时间、首页公告条与品牌介绍 |
| **客户与企采留言管理** | ✅ | — | 查看顾客商品咨询与企业团购留言，一键标记已处理 |

### 2. 顾客端：完整生鲜购物与营销闭环
- **商品浏览与检索**：首页果园风导购、公告条、自营分类、双栏分类页（支持关键词搜索、销量/价格排序、仅看自营、仅看有货筛选）、商品大图预览与规格属性表。
- **购物车与下单**：卡片一键加购、满 ¥99 自动免 ¥8 运费进度条、收货地址管理（支持微信导入与手动编辑）、优惠券 + 特权卡组合抵扣、服务端统一算价与请求幂等防重复下单。
- **订单与售后**：待付款（支付 / 取消自动释放库存与卡券）→ 待发货 → 待收货（查看物流 / 确认收货）→ 已完成 / 申请售后退款。
- **营销互动**：每日签到（+10 积分）、积分商城换券、领券中心、幸运大转盘、限时秒杀（自动按活动价结算）、超值拼团（一键开团 / 参团）、鲜果特权卡购买与抵扣、名片一键拨号/分享/存通讯录/点赞。
- **双模式部署**：支持完整电商模式（`MALL_CATALOG_ONLY=0`）与免登录展示咨询模式（`MALL_CATALOG_ONLY=1`），便于未开通微信支付商户号前先上架展示与获客。

---

## 🏗️ 项目架构

```mermaid
flowchart LR
  subgraph Client["前端与管理端"]
    MP["微信小程序<br/>顾客商城 + 手机端商家工作台"]
    ADMIN["Web 商家管理后台<br/>GET /admin/ (embed.FS)"]
  end

  subgraph Server["Go 单体服务 (零外部依赖)"]
    API["HTTP API 路由<br/>net/http (Go 1.23+)"]
    STORE["原子持久化存储<br/>data/store.json + data/uploads/"]
  end

  MP -->|HTTPS JSON / Bearer Token| API
  ADMIN -->|HTTPS JSON / Admin Key| API
  API --> STORE
```

### 目录结构

```text
Fruit_Mall/
├── miniprogram/                 # 原生微信小程序前端
│   ├── assets/                  # 高清水果/特产图与 UI 图标
│   ├── components/product-grid/ # 双列商品瀑布流卡片组件（支持一键加购）
│   ├── lib/mall.js              # 网络请求、会话续签、商家端 API 与图片路径解析
│   ├── pages/home/              # 5 Tab 首页（商城 / 特权卡 / 名片 / 官网 / 我的）
│   ├── pages/view/              # 业务子页（双栏分类 / 商品详情 / 购物车 / 结算 / 订单 / 活动 / 商家工作台）
│   └── config.js                # 本地开发接口配置
├── server/                      # 零依赖 Go 后端服务
│   ├── main.go                  # 路由注册、微信登录换取、门店接口
│   ├── catalog.go               # 动态分类、多规格商品、活动与店铺数据模型
│   ├── store.go                 # 并发安全原子 JSON 持久化（tmp + fsync + rename）
│   ├── orders.go                # 服务端报价、幂等下单、状态机与退款资源归还
│   ├── customer.go              # 用户资料、购物车、地址、收藏、足迹、留言限流
│   ├── benefits.go              # 签到、领券、抽奖、限时抢购与拼团逻辑
│   ├── admin.go                 # 商家 CRUD、图片上传校验与经营统计接口
│   ├── admin_ui.go              # //go:embed 内嵌管理后台处理器
│   ├── admin_ui/index.html      # 零外部依赖响应式 Web 商家管理后台
│   └── *_test.go                # 竞态检测集成测试（交易、展示模式、商家管理）
├── deploy/                      # 部署与打包脚本
│   ├── fruit-mall.service       # Linux systemd 服务模板
│   ├── fruit-mall.env.example   # 生产环境变量示例
│   └── package-wechat.ps1       # 微信小程序生产发布包生成脚本
└── docs/screenshots/            # 项目预览截图
```

---

## 🚀 5 分钟快速启动

### 环境要求
- **Go 1.23+**（无任何第三方 Go 模块依赖）
- **微信开发者工具**（用于预览与真机调试）

### 1. 启动后端服务与 Web 商家后台

```powershell
$env:MALL_DEMO = '1'
$env:MALL_ADMIN_KEY = 'admin123'
$env:MALL_STORE_NAME = '鲜果集'
$env:MALL_CONTACT_NAME = '林店长'
$env:MALL_CONTACT_PHONE = '13800138000'
$env:MALL_CONTACT_ADDRESS = '示范市示范区示范路88号A栋101'
go run ./server
```

启动成功后：
- **后端 API**：`http://127.0.0.1:8787/api/health`
- **Web 商家管理后台**：浏览器打开 **`http://127.0.0.1:8787/admin/`**，输入密钥 `admin123` 即可管理商品、定价、库存、订单与店铺信息。

### 2. 打开微信小程序
1. 在微信开发者工具选择 **导入项目**，目录指向本项目根目录（需配置你的 AppID 或测试号，选择「不使用云服务」）。
2. 在右上角 **详情 → 本地设置** 中勾选「不校验合法域名」（仅本地开发阶段）。
3. 即可在模拟器或手机预览完整购物下单流程，并在 **我的 → 商家工作台** 中使用密钥 `admin123` 体验手机端管理店铺。

---

## 🔌 API 接口速览

| 分组 | 方法与路径 | 说明 |
| :--- | :--- | :--- |
| **公开商城** | `GET /api/health` | 服务健康检查与运行模式 |
| | `GET /api/categories` | 获取商品分类列表 |
| | `GET /api/products` | 检索在售商品（支持 `category`/`q`/`sort`/`stock`/`self`） |
| | `GET /api/products/{id}` | 获取商品详情与实时 SKU 库存 |
| | `GET /api/store` / `POST /api/store/like` | 获取店铺名片配置 / 名片点赞 |
| | `GET /api/campaigns` / `GET /api/groups` | 获取限时抢购、拼团活动与进行中的拼单 |
| **顾客认证与交易** | `POST /api/session` | 微信 `wx.login()` 一键登录换取 `openid` 永久会话（30 天有效） |
| | `POST /api/auth/register` · `/api/auth/login` · `/api/auth/logout` | 顾客手机号 + 密码注册、登录与注销 |
| | `POST /api/auth/bind-phone` | 微信登录用户绑定手机号与密码 |
| | `GET/PUT /api/me` | 读取/修改资料与关注状态 |
| | `GET /api/cart` · `PUT /api/cart/{sku}` | 购物车查询与增删改数量 |
| | `PUT/DELETE /api/addresses/{id}` | 收货地址管理 |
| | `POST /api/quote` · `POST /api/orders` | 服务端算价与幂等下单（支持活动价/券/特权卡） |
| | `POST /api/orders/{id}/{pay\|cancel\|receive\|refund}` | 订单支付、取消、收货与售后申请 |
| | `POST /api/check-in` · `POST /api/coupons` · `POST /api/draw` · `POST /api/groups` | 签到、领券、抽奖、开团/参团 |
| **商家管理** | `POST /api/admin/auth/login` · `GET /api/admin/auth/me` · `POST /api/admin/auth/logout` | 商家账号密码登录（防爆破限流）、会话校验与安全退出 |
| (`Bearer <Merchant Token>`) | `POST /api/admin/auth/password` · `GET/POST/DELETE /api/admin/staff` | 在线改密（自动吊销旧会话）与店主管理店员子账号 |
| | `GET /api/admin/stats` | 经营统计 KPI |
| | `POST /api/admin/upload` · `GET /api/uploads/{name}` | 上传与访问真实商品图片（JPG/PNG/WebP ≤ 5MB） |
| | `GET/POST/DELETE /api/admin/categories` | 分类管理 |
| | `GET/PUT /api/admin/store` | 店铺名称、名片、地址与首页公告实时编辑 |
| | `GET/POST/DELETE /api/admin/campaigns` · `/api/admin/coupons` | 营销活动与优惠券管理 |
| | `GET /api/admin/orders` · `POST /api/admin/orders/{id}/{ship\|approve-refund\|reject-refund}` | 订单发货与售后审批 |
| | `GET /api/admin/inquiries` · `POST /api/admin/inquiries/{id}/resolve` | 客户与企业采购留言处理 |

---

## ⚙️ 环境变量说明

| 变量 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `MALL_LISTEN` | `127.0.0.1:8787` | HTTP 监听地址 |
| `MALL_DATA` | `data/store.json` | 持久化数据文件路径（上传图片存于同级 `uploads/`） |
| `MALL_BOSS_USER` / `MALL_BOSS_PASSWORD` | `boss` / `Fruit2026!` | 首次启动自动初始化的店主账号与初始密码（登录后可在后台立即修改） |
| `MALL_ADMIN_KEY` | 演示模式 `admin123` | 运维应急密钥（生产环境建议设置强随机密钥） |
| `MALL_DEMO` | `0` | 设为 `1` 开启演示登录与模拟支付（生产环境关闭） |
| `MALL_CATALOG_ONLY` | `0` | 设为 `1` 开启免登录展示与咨询模式（禁用账户与下单接口） |
| `WECHAT_APP_ID` / `WECHAT_APP_SECRET` | — | 生产环境微信小程序登录凭证 |
| `MALL_STORE_NAME` / `MALL_CONTACT_*` | — | 首次启动时的默认店铺名、联系人、电话、地址与经纬度 |

---

## 📦 生产部署与发布

### 1. 服务端部署（Linux systemd + 反向代理 HTTPS）
1. 交叉编译 Linux 二进制：
   ```powershell
   $env:GOOS = 'linux'; $env:GOARCH = 'amd64'; go build -o bin/fruit-mall-linux-amd64 ./server
   ```
2. 将二进制部署到 `/opt/fruit-mall/fruit-mall`，配置 `/etc/fruit-mall/fruit-mall.env`（权限 `0600`）与 `deploy/fruit-mall.service`（默认监听 `127.0.0.1:18787`）。
3. 通过 Caddy / Nginx 将 `https://<your-domain>/fruit-mall/` 反向代理至 `127.0.0.1:18787`，并在微信公众平台 **开发设置 → 服务器域名 → request 合法域名** 添加 `https://<your-domain>`。
4. 通过 `https://<your-domain>/fruit-mall/admin/` 即可随时登录 Web 商家管理后台。

### 2. 生成微信小程序发布包

```powershell
# 生成完整电商交易版发布包（需已在服务端配置 WECHAT_APP_ID / WECHAT_APP_SECRET）
./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集' -FullCommerce

# 或生成免登录展示与咨询版发布包（适合个人主体或尚未接入微信支付商户号时先过审）
./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集'
```

发布包会生成在 Git 忽略的 `bin/wechat-release-*` 目录下，已自动开启 `urlCheck: true`，可直接用微信开发者工具导入或通过 CLI 上传提审。

---

## ✅ 测试与质量保障

```powershell
go test -race -v ./...
go vet ./...
```

测试完整覆盖：
- `TestCommerceFlow`：订单幂等、多用户隔离、购物车结算、优惠券与特权卡算价、订单状态机、退款返还库存/卡券、重启持久化验证。
- `TestMerchantManagementAndCampaignFlow`：商家鉴权、真实 PNG 图片上传与访问、自定义新增商品与多规格定价下单、商品改价与下架隔离、限时抢购活动价结算、拼团开团、店铺名片配置与内嵌 `/admin/` 后台可用性。
- `TestPublicCatalogAcceptsInquiryWithoutCheckout`：展示与咨询模式接口隔离、留言去重与防刷限流。

---

## 🗺️ 后续扩展建议

- **微信支付 V3 接入**：在 `server/orders.go` 的 `pay` 回调处对接微信支付统一下单（JSAPI）与异步支付结果验签通知。
- **多实例数据库**：当业务规模扩大需多进程部署时，可将 `server/store.go` 的单文件原子存储平滑替换为 SQLite / PostgreSQL。
- **快递轨迹查询**：接入顺丰/快递鸟接口，在订单详情页展示实时物流节点。
