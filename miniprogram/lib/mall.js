const http = require('../services/http')
const reviewService = require('../services/review')
const adminService = require('../services/admin')
const { config, serverOrigin, raw, request, account, admin, getCustomerToken, setCustomerToken, getAdminToken, setAdminToken } = http

function isLoggedIn() {
  return !!getCustomerToken()
}

function wxLoginCode() {
  return new Promise((resolve, reject) => {
    wx.login({
      success(result) {
        if (result.code) resolve(result.code)
        else reject(new Error('微信登录失败'))
      },
      fail() { reject(new Error('微信登录失败')) }
    })
  })
}

async function wechatLogin() {
  try {
    const code = await wxLoginCode()
    const result = await raw('/session', 'POST', { code })
    setCustomerToken(result.token)
    return result
  } catch (err) {
    if (!config.demo) throw err
    const result = await raw('/session', 'POST', { code: 'local-demo' })
    setCustomerToken(result.token)
    return result
  }
}

async function phoneLogin(phone, password) {
  const result = await raw('/auth/login', 'POST', { phone, password })
  setCustomerToken(result.token)
  return result
}

async function phoneRegister(phone, password, name) {
  const result = await raw('/auth/register', 'POST', { phone, password, name })
  setCustomerToken(result.token)
  return result
}

async function logout() {
  const token = getCustomerToken()
  setCustomerToken('')
  if (token) {
    try { await raw('/auth/logout', 'POST', {}, token) } catch {}
  }
}

async function merchantLogin(username, password) {
  const result = await raw('/admin/auth/login', 'POST', { username, password })
  setAdminToken(result.token)
  return result
}

async function merchantLogout() {
  const tok = getAdminToken()
  setAdminToken('')
  if (tok) {
    try { await raw('/admin/auth/logout', 'POST', {}, tok) } catch {}
  }
}

async function merchantSSO() {
  const result = await account('/auth/merchant-sso', 'POST', {})
  setAdminToken(result.token)
  return result
}

async function merchantBindCurrentWechat() {
  const customerToken = getCustomerToken()
  if (!customerToken) throw new Error('请先在小程序登录您的微信账号')
  return admin('/auth/bind-user', 'POST', { customerToken })
}

async function merchantUnbindCurrentWechat() {
  return admin('/auth/unbind-user', 'POST', {})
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

function bindOrder(order) {
  return {
    ...order,
    items: (order.items || []).map(bindLine),
    label: statuses[order.status] || order.status,
    number: (order.id || '').slice(-12).toUpperCase(),
    day: date(order.createdAt),
    totalText: money(order.total),
    subtotalText: money(order.subtotal),
    discountText: money(order.discount),
    freightText: money(order.freight),
    passText: money(order.passUsed)
  }
}

function route(mode, params = {}) {
  const query = Object.keys(params)
    .filter(key => params[key] !== undefined && params[key] !== '')
    .map(key => '&' + key + '=' + encodeURIComponent(params[key]))
    .join('')
  return '/pages/view/index?mode=' + mode + query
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

module.exports = {
  request, account, admin, uploadImage, uploadCustomerImage, isLoggedIn, getCustomerToken, requireLogin,
  wechatLogin, phoneLogin, phoneRegister, logout,
  getAdminToken, setAdminToken, merchantLogin, merchantLogout,
  merchantSSO, merchantBindCurrentWechat, merchantUnbindCurrentWechat,
  reviewService, adminService,
  maskPhone, config, money, splitPrice, date, today, picture, presentation, decorateProduct,
  attachCartState, cartCountByCategory,
  bindLine, bindOrder, route, open, tip, confirm
}
