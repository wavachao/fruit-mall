# 鲜果集

参考「社区生鲜零售电商小程序」在手机上可访问的功能，使用独立界面和演示商品实现的原生微信小程序。目录包含小程序前端和 Go API。

## 本地运行

需要 Go 1.23 或更高版本和微信开发者工具。项目没有需要安装的前端或 Go 依赖。

在项目根目录启动服务。

```powershell
$env:MALL_DEMO = '1'
go run ./server
```

在微信开发者工具选择「导入项目」，打开当前目录。若此版本提示游客 AppID 不可用，在导入窗口选择你的小程序测试号，并选择「不使用云服务」。默认 API 地址为 `http://127.0.0.1:8787/api`，健康检查地址为 `/api/health`。本地数据保存在 `data/store.json`，也可以用 `MALL_DATA` 指定演示文件。

## 验收流程

1. 在商城按分类、商品名或产地选购，切换销量、价格排序和库存筛选。
2. 打开商品详情，选择规格和数量。可收藏、加购，也可直接结算。
3. 购物车勾选商品结算，新增收货地址，选择优惠券或使用特权卡余额。运费和优惠金额由后端计算。
4. 提交订单并模拟付款。可在「我的订单」查看状态、取消待付款订单、确认收货和申请售后。
5. 在「我的」检查足迹、收藏、签到、积分换券、券包和抽奖记录。名片可分享，官网和商城支持向门店提交留言。
6. 在特权卡页购买演示卡。模拟付款后可在结算抵扣余额，在卡券详情查看使用记录。

```powershell
go test -race ./...
go vet ./...
```

测试覆盖订单幂等、用户间数据隔离、购物车结算、价格与优惠、状态流转、退款归还库存和优惠、重启后读取数据。

## 商家操作

启动服务前设置 `MALL_ADMIN_KEY`。使用该密钥作为 `Authorization: Bearer …` 的值调用商家 API。订单 ID 取自查询结果的完整 `id` 字段。

| 方法和路径 | 用途 |
| --- | --- |
| `GET /api/admin/orders` | 查询订单。可用 `?status=paid` 筛选待发货订单。 |
| `POST /api/admin/orders/{id}/ship` | 发货。请求体为 `{"tracking":"物流单号"}`。 |
| `POST /api/admin/orders/{id}/approve-refund` | 审核通过，返还库存和占用的优惠。 |
| `POST /api/admin/orders/{id}/reject-refund` | 驳回申请，将订单恢复到申请前的状态。 |
| `GET /api/admin/inquiries` | 查看客服和团购采购留言。 |

可通过 `MALL_STORE_NAME`、`MALL_CONTACT_NAME`、`MALL_CONTACT_PHONE`、`MALL_CONTACT_ADDRESS`、`MALL_CONTACT_LATITUDE` 和 `MALL_CONTACT_LONGITUDE` 配置名片的门店信息。

## 实现范围

- 常规交易使用演示商品、演示账户和模拟付款。运费默认 ¥8，商品小计满 ¥99 免运费。示例优惠与特权卡均使用本项目规则。
- 已实现签到、积分兑换、新人券、会员券、幸运抽奖和特权卡抵扣。参考端的拼团、砍价、限时抢购、分享大赛、储值卡等入口，在检查时未取得可运行的活动规则，本地保留页面和无活动状态。非食品分类提供导航，演示目录主要覆盖水果、干货、湖南特产和礼盒。
- 已提供微信登录代码交换入口，需配置 `WECHAT_APP_ID`、`WECHAT_APP_SECRET` 和小程序端 `miniprogram/config.js`。微信支付、真实退款、物流查询及活动分佣待接入外部服务。当前数据层为单进程本地存储。
- 商品图和首页照片由内置 ImageGen 生成并保存在 `miniprogram/assets/`。首页使用浅奶油色背景的橙子、青提和草莓静物照片，左侧留白排标题。界面图标使用 `miniprogram/assets/ui/` 中的 PNG。
- 面向真实用户发布时，需要配置小程序 AppID 和 HTTPS 请求域名，关闭演示模式并开启域名校验。[微信小程序网络文档](https://developers.weixin.qq.com/miniprogram/dev/framework/ability/network.html)

## Git

使用 `main` 分支和 Conventional Commits。业务提交格式为 `feat(scope): description`、`fix(scope): description` 或 `test(scope): description`。本地数据、日志和开发者工具私有配置已忽略。

## 服务器部署

`deploy/fruit-mall.service` 适用于 Linux systemd。将 Linux 版 Go 程序安装至 `/opt/fruit-mall/fruit-mall`，将服务文件安装至 `/etc/systemd/system/fruit-mall.service`。服务默认只监听 `127.0.0.1:18787`，营业数据由 systemd 保存在 `/var/lib/fruit-mall`。`GET /api/health` 用于检查进程。

服务器环境文件 `/etc/fruit-mall/fruit-mall.env` 由 root 持有，权限设为 `0600`。设置 `MALL_CATALOG_ONLY=1` 启用免登录的商品展示与咨询，禁用客户端账户和交易接口。商家通过服务器本地的 `GET /api/admin/inquiries` 查看留言。应用主机和反向代理可使用私有网络地址通信。

使用以下命令生成展示与咨询发布包。发布包开启域名校验，保存在 Git 忽略的 `bin/` 下。

```powershell
./deploy/package-wechat.ps1 -AppId 'wx0000000000000000' -ApiBase 'https://example.com/fruit-mall/api' -AppName '鲜果集'
```
