const http = require('./http')
const { config, raw, account, admin, getCustomerToken, setCustomerToken, getAdminToken, setAdminToken } = http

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

function bindPhone(phone, password) {
  return account('/auth/bind-phone', 'POST', { phone, password })
}

function getProfile() {
  return account('/me', 'GET')
}

function updateProfile(payload) {
  return account('/me', 'PUT', payload)
}

function checkIn() {
  return account('/check-in', 'POST', {})
}

function draw() {
  return account('/draw', 'POST', {})
}

function listCoupons() {
  return http.request('/coupons', 'GET')
}

function claimCoupon(id) {
  return account('/coupons', 'POST', { id })
}

function getBenefitPass() {
  return http.request('/benefit', 'GET')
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

function merchantChangePassword(oldPassword, newPassword) {
  return admin('/auth/password', 'POST', { oldPassword, newPassword })
}

module.exports = {
  isLoggedIn,
  getCustomerToken,
  setCustomerToken,
  getAdminToken,
  setAdminToken,
  wxLoginCode,
  wechatLogin,
  phoneLogin,
  phoneRegister,
  logout,
  bindPhone,
  getProfile,
  updateProfile,
  checkIn,
  draw,
  listCoupons,
  claimCoupon,
  getBenefitPass,
  merchantLogin,
  merchantLogout,
  merchantSSO,
  merchantBindCurrentWechat,
  merchantUnbindCurrentWechat,
  merchantChangePassword
}
