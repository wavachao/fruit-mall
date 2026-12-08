const config = require('../config')
const tokenKey = 'fruitmall.session'
const adminStorageKey = 'fruitmall.adminToken'

function serverOrigin() {
  return String(config.baseURL || '').replace(/\/api\/?$/, '')
}

function raw(path, method, data, token) {
  return new Promise((resolve, reject) => {
    wx.request({
      url: config.baseURL + path,
      method,
      data,
      timeout: 15000,
      header: token ? { Authorization: 'Bearer ' + token } : {},
      success(response) {
        if (response.statusCode >= 200 && response.statusCode < 300) {
          resolve(response.data)
        } else {
          const error = new Error(response.data && response.data.error || '请求暂时失败')
          error.status = response.statusCode
          reject(error)
        }
      },
      fail() {
        reject(new Error('无法连接商城服务，请稍后重试'))
      }
    })
  })
}

function getCustomerToken() {
  return wx.getStorageSync(tokenKey) || ''
}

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
    wx.setStorageSync(tokenKey, result.token)
    return result
  } catch (err) {
    if (!config.demo) throw err
    const result = await raw('/session', 'POST', { code: 'local-demo' })
    wx.setStorageSync(tokenKey, result.token)
    return result
  }
}

async function phoneLogin(phone, password) {
  const result = await raw('/auth/login', 'POST', { phone, password })
  wx.setStorageSync(tokenKey, result.token)
  return result
}

async function phoneRegister(phone, password, name) {
  const result = await raw('/auth/register', 'POST', { phone, password, name })
  wx.setStorageSync(tokenKey, result.token)
  return result
}

async function logout() {
  const token = wx.getStorageSync(tokenKey)
  wx.removeStorageSync(tokenKey)
  if (token) {
    try { await raw('/auth/logout', 'POST', {}, token) } catch {}
  }
}

async function request(path, method = 'GET', data, privateRoute = false) {
  if (!privateRoute) return raw(path, method, data)
  const token = wx.getStorageSync(tokenKey)
  if (!token) {
    const err = new Error('请先登录后继续')
    err.authRequired = true
    throw err
  }
  try {
    return await raw(path, method, data, token)
  } catch (error) {
    if (error.status === 401) {
      if (wx.getStorageSync(tokenKey) === token) wx.removeStorageSync(tokenKey)
      error.authRequired = true
    }
    throw error
  }
}

function account(path, method, data) {
  return request(path, method, data, true)
}

function getAdminToken() {
  return wx.getStorageSync(adminStorageKey) || ''
}

function setAdminToken(token) {
  if (token) wx.setStorageSync(adminStorageKey, token)
  else wx.removeStorageSync(adminStorageKey)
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

function admin(path, method = 'GET', data) {
  return raw('/admin' + path, method, data, getAdminToken())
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

function presentation(product) {
  const parts = splitPrice(product.price)
  const defaultSku = (product.skus || []).find(s => s.stock > 0) || (product.skus || [])[0]
  return {
    ...product,
    photo: picture(product.image),
    shownPrice: money(product.price),
    priceInt: parts.intPart,
    priceDec: parts.decPart,
    origPrice: product.originalPrice && product.originalPrice > product.price ? money(product.originalPrice) : '',
    defaultSkuId: defaultSku ? defaultSku.id : ''
  }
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

function requireLogin() {
  if (isLoggedIn()) return true
  open('login')
  return false
}

function tip(title) {
  wx.showToast({ title: String(title || ''), icon: 'none', duration: 2200 })
}

function confirm(title, content, editable = false) {
  return new Promise(resolve => {
    wx.showModal({
      title, content, editable,
      placeholderText: editable ? content : '',
      success: result => resolve(result.confirm ? (editable ? result.content : true) : false),
      fail: () => resolve(false)
    })
  })
}

module.exports = {
  request, account, admin, isLoggedIn, getCustomerToken, requireLogin,
  wechatLogin, phoneLogin, phoneRegister, logout,
  getAdminToken, setAdminToken, merchantLogin, merchantLogout,
  merchantSSO, merchantBindCurrentWechat, merchantUnbindCurrentWechat,
  maskPhone, config, money, splitPrice, date, today, picture, presentation,
  bindLine, bindOrder, route, open, tip, confirm
}
