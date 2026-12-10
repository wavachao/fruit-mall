const http = require('../services/http')
const authService = require('../services/auth')
const catalogService = require('../services/catalog')
const tradeService = require('../services/trade')
const reviewService = require('../services/review')
const adminService = require('../services/admin')
const themeLib = require('./theme')

const {
  config, serverOrigin, raw, request, account, admin,
  getCustomerToken, setCustomerToken, getAdminToken, setAdminToken
} = http

const {
  isLoggedIn, wechatLogin, phoneLogin, phoneRegister, logout,
  merchantLogin, merchantLogout, merchantSSO,
  merchantBindCurrentWechat, merchantUnbindCurrentWechat
} = authService

const ROUTE_MAP = {
  // Main package (high-frequency shopping pages)
  home: { path: '/pages/home/index', includeMode: false },
  catalog: { path: '/pages/catalog/index', includeMode: false },
  product: { path: '/pages/product/index', includeMode: false },
  cart: { path: '/pages/cart/index', includeMode: false },
  reviews: { path: '/pages/reviews/index', includeMode: false },

  // SubPackage: pkg-trade
  checkout: { path: '/pkg-trade/pages/checkout/index', includeMode: false },
  orders: { path: '/pkg-trade/pages/orders/index', includeMode: false },
  order: { path: '/pkg-trade/pages/order-detail/index', includeMode: false },
  addresses: { path: '/pkg-trade/pages/addresses/index', includeMode: false },
  address: { path: '/pkg-trade/pages/address-edit/index', includeMode: false },

  // SubPackage: pkg-member (multi-mode pages)
  flash: { path: '/pkg-member/pages/marketing/index', includeMode: true },
  group: { path: '/pkg-member/pages/marketing/index', includeMode: true },

  checkin: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  draw: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  pass: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  points: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  coupons: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  wallet: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  prizes: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  favorites: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  history: { path: '/pkg-member/pages/benefits/index', includeMode: true },
  follow: { path: '/pkg-member/pages/benefits/index', includeMode: true },

  login: { path: '/pkg-member/pages/account/index', includeMode: true },
  settings: { path: '/pkg-member/pages/account/index', includeMode: true },
  inquiry: { path: '/pkg-member/pages/account/index', includeMode: true },

  // SubPackage: pkg-merchant
  merchant: { path: '/pkg-merchant/pages/workbench/index', includeMode: false },
  'merchant-analytics': { path: '/pkg-merchant/pages/analytics/index', includeMode: false }
}

function uploadImage(filePath) {
  return http.uploadFile('/admin/upload', filePath, getAdminToken(), '请先登录商家账号')
}

function uploadCustomerImage(filePath) {
  return reviewService.uploadReviewImage(filePath)
}

function maskPhone(phone) {
  if (!phone || phone.length < 7) return phone || ''
  return phone.slice(0, 3) + '****' + phone.slice(-4)
}

function money(cents) {
  return (Number(cents || 0) / 100).toFixed(2)
}

function splitPrice(cents) {
  const [intPart, decPart] = money(cents).split('.')
  return { intPart, decPart }
}

function date(value) {
  return value ? String(value).slice(0, 10) : ''
}

function today() {
  return new Date(Date.now() + 8 * 3600000).toISOString().slice(0, 10)
}

function picture(name) {
  if (!name) return '/assets/gift.jpg'
  if (/^https?:\/\//i.test(name)) return name
  if (name.startsWith('/api/')) return serverOrigin() + name
  if (name.startsWith('/assets/')) return name
  return '/assets/' + name + '.jpg'
}

function decorateProduct(product) {
  const parts = splitPrice(product.price)
  const skus = product.skus || []
  const inStockSku = skus.find(s => s.stock > 0) || null
  const rawList = []
  const seenRaw = new Set()
  const pushRaw = val => {
    const s = String(val || '').trim()
    if (!s || seenRaw.has(s)) return
    seenRaw.add(s)
    rawList.push(s)
  }
  pushRaw(product.image)
  if (Array.isArray(product.images)) {
    for (const img of product.images) pushRaw(img)
  }
  const photos = []
  const seenUrl = new Set()
  for (const item of rawList) {
    const url = picture(item)
    if (!seenUrl.has(url)) {
      seenUrl.add(url)
      photos.push(url)
    }
  }
  if (!photos.length) photos.push(picture(product.image))
  return {
    ...product,
    photos,
    photo: photos[0] || picture(product.image),
    shownPrice: money(product.price),
    priceInt: parts.intPart,
    priceDec: parts.decPart,
    origPrice: product.originalPrice && product.originalPrice > product.price ? money(product.originalPrice) : '',
    defaultSkuId: inStockSku ? inStockSku.id : '',
    soldOut: !inStockSku
  }
}

const presentation = decorateProduct

function attachCartState(products, cartLines) {
  const skuQtyMap = {}
  for (const line of (cartLines || [])) {
    if (!line) continue
    const skuId = line.sku || line.skuId || ''
    const qty = Number(line.qty || 0)
    if (skuId && qty > 0) {
      skuQtyMap[skuId] = (skuQtyMap[skuId] || 0) + qty
    }
  }
  return (products || []).map(product => {
    const skus = product.skus || []
    const cartBySku = {}
    const inCartSkuIds = []
    let cartQty = 0
    for (const s of skus) {
      const q = skuQtyMap[s.id] || 0
      if (q > 0) {
        cartBySku[s.id] = q
        inCartSkuIds.push(s.id)
        cartQty += q
      }
    }
    const cartSkuCount = inCartSkuIds.length
    const activeCartSkuId = cartSkuCount === 1
      ? inCartSkuIds[0]
      : (product.defaultSkuId || (skus[0] ? skus[0].id : ''))
    const activeSkuObj = skus.find(s => s.id === activeCartSkuId) || null
    const activeCartSkuStock = activeSkuObj ? Number(activeSkuObj.stock || 0) : 0
    const multiSku = skus.length > 1
    const firstPrice = skus[0] ? skus[0].price : 0
    const priceVaries = skus.length > 1 && skus.some(s => s.price !== firstPrice)
    return {
      ...product,
      cartQty,
      cartSkuCount,
      activeCartSkuId,
      activeCartSkuStock,
      multiSku,
      priceVaries,
      cartBySku
    }
  })
}

function cartCountByCategory(cartLines, allProducts) {
  const skuToCat = {}
  const prodToCat = {}
  for (const p of (allProducts || [])) {
    if (!p || !p.category) continue
    if (p.id) prodToCat[p.id] = p.category
    for (const s of (p.skus || [])) {
      if (s && s.id) skuToCat[s.id] = p.category
    }
  }
  const counts = {}
  for (const line of (cartLines || [])) {
    if (!line) continue
    const qty = Number(line.qty || 0)
    if (qty <= 0) continue
    const skuId = line.sku || line.skuId || ''
    const cat = line.category || (line.productId && prodToCat[line.productId]) || (skuId && skuToCat[skuId]) || ''
    if (cat) counts[cat] = (counts[cat] || 0) + qty
  }
  return counts
}

function bindLine(line) {
  return {
    ...line,
    photo: picture(line.image),
    shownPrice: money(line.price),
    lineTotal: money(line.price * line.qty)
  }
}

const statuses = {
  unpaid: '待付款', paid: '待发货', shipped: '待收货', completed: '已完成',
  cancelled: '已取消', refunding: '售后审核中', refunded: '已退款'
}

const deliveryMethodLabels = {
  local: '同城配送',
  pickup: '到店自提',
  express: '全国快递'
}

const deliveryStatusLabels = {
  pending: '待备货',
  ready: '待取货 / 待接单',
  assigned: '骑手已接单',
  picked_up: '已取货 / 揽收',
  delivering: '配送中',
  delivered: '已送达 / 已核销',
  cancelled: '已取消'
}

function formatDateTime(value) {
  if (!value) return ''
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value).slice(0, 16).replace('T', ' ')
  const pad = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function bindOrder(order) {
  const del = order.delivery || null
  const method = (del && del.method) || (order.kind === 'goods' ? 'express' : '')
  const events = ((del && del.events) || []).map(ev => ({
    ...ev,
    timeText: formatDateTime(ev.time)
  })).reverse()
  const distanceText = del && del.distanceM > 0
    ? (del.distanceM >= 1000 ? (del.distanceM / 1000).toFixed(1) + ' km' : del.distanceM + ' m')
    : ''
  return {
    ...order,
    items: (order.items || []).map(bindLine),
    label: order.status === 'shipped' && method === 'pickup' ? '待到店自提' : (statuses[order.status] || order.status),
    number: (order.id || '').slice(-12).toUpperCase(),
    day: date(order.createdAt),
    totalText: money(order.total),
    subtotalText: money(order.subtotal),
    discountText: money(order.discount),
    freightText: money(order.freight),
    passText: money(order.passUsed),
    deliveryMethod: method,
    deliveryMethodLabel: deliveryMethodLabels[method] || '',
    deliveryStatusLabel: (del && deliveryStatusLabels[del.status]) || '',
    deliverySlot: (del && del.slot) || '',
    distanceText,
    pickupCode: (del && del.pickupCode) || '',
    pickupPhone: (del && del.pickupPhone) || '',
    riderName: (del && del.riderName) || '',
    riderPhone: (del && del.riderPhone) || '',
    carrierName: (del && del.carrierName) || '',
    trackingNo: (del && del.trackingNo) || '',
    deliveryEvents: events
  }
}

function bindProfile(profile) {
  const p = profile || {}
  const pass = p.pass
  const prizes = (p.prizes || []).map(item => ({ ...item, day: item.day || date(item.date) }))
  const todayStr = today()
  return {
    ...p,
    maskedPhone: maskPhone(p.phone),
    checked: p.checkIn === todayStr,
    drawnToday: prizes.some(item => item.day === todayStr),
    coupons: (p.coupons || []).map(c => ({ ...c, amountText: money(c.amount), minimumText: money(c.minimum) })),
    prizes,
    pass: pass && {
      ...pass,
      balanceText: money(pass.balance),
      day: date(pass.expiresAt),
      active: !pass.expiresAt || new Date(pass.expiresAt).getTime() > Date.now()
    }
  }
}

function route(mode, params = {}) {
  const entry = ROUTE_MAP[mode] || ROUTE_MAP.catalog
  const parts = []
  if (entry.includeMode) {
    parts.push('mode=' + encodeURIComponent(mode))
  }
  const safeParams = params || {}
  Object.keys(safeParams).forEach(key => {
    if (entry.includeMode && key === 'mode') return
    const val = safeParams[key]
    if (val !== undefined && val !== null && val !== '') {
      parts.push(encodeURIComponent(key) + '=' + encodeURIComponent(val))
    }
  })
  return entry.path + (parts.length ? '?' + parts.join('&') : '')
}

function isSafeRoute(url) {
  return typeof url === 'string' && /^\/(pages|pkg-trade|pkg-member|pkg-merchant)\//.test(url)
}

function open(mode, params) {
  wx.navigateTo({ url: route(mode, params) })
}

function requireLogin(redirect) {
  if (isLoggedIn()) return true
  open('login', redirect ? { redirect } : {})
  return false
}

function tip(title) {
  wx.showToast({ title: String(title || ''), icon: 'none', duration: 2200 })
}

function confirm(title, content, editable = false, defaultValue = '') {
  return new Promise(resolve => {
    const modal = {
      title,
      content: editable ? String(defaultValue || '') : String(content || ''),
      editable,
      success: result => resolve(result.confirm ? (editable ? String(result.content || '').trim() : true) : false),
      fail: () => resolve(false)
    }
    if (editable) modal.placeholderText = String(content || '')
    wx.showModal(modal)
  })
}

function resolvePaymentState(store) {
  const s = store && typeof store === 'object' ? store : {}
  const paymentAvailable = s.paymentAvailable !== false
  const paymentNotice = String(s.paymentNotice || '').trim() || '在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服'
  const demoMode = typeof s.demoMode === 'boolean' ? s.demoMode : !!config.demo
  return { paymentAvailable, paymentNotice, demoMode }
}

function resolveLuckyDrawState(store, storefront) {
  const s = store && typeof store === 'object' ? store : {}
  const mods = (storefront && storefront.modules) || {}
  const luckyDrawAvailable = mods.enableLuckyDraw !== false && s.luckyDrawAvailable !== false
  const luckyDrawNotice = String(s.luckyDrawNotice || '').trim() || '当前暂未开放幸运抽奖活动'
  return { luckyDrawAvailable, luckyDrawNotice }
}

module.exports = {
  ROUTE_MAP,
  request, account, admin, raw,
  uploadImage, uploadCustomerImage, isLoggedIn, getCustomerToken, setCustomerToken, requireLogin,
  wechatLogin, phoneLogin, phoneRegister, logout,
  getAdminToken, setAdminToken, merchantLogin, merchantLogout,
  merchantSSO, merchantBindCurrentWechat, merchantUnbindCurrentWechat,
  authService, catalogService, tradeService, reviewService, adminService, themeLib,
  maskPhone, config, money, splitPrice, date, today, picture, presentation, decorateProduct,
  attachCartState, cartCountByCategory,
  bindLine, bindOrder, bindProfile, route, isSafeRoute, open, tip, confirm,
  resolvePaymentState, resolveLuckyDrawState
}
