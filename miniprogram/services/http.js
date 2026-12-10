const config = require('../config')

const TOKEN_KEY = 'mall.session'
const LEGACY_TOKEN_KEY = 'fruitmall.session'
const ADMIN_TOKEN_KEY = 'mall.adminToken'
const LEGACY_ADMIN_TOKEN_KEY = 'fruitmall.adminToken'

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
          const error = new Error((response.data && response.data.error) || '请求暂时失败')
          error.status = response.statusCode
          if (response.data && response.data.code) error.code = response.data.code
          reject(error)
        }
      },
      fail() {
        const error = new Error('无法连接商城服务，请稍后重试')
        error.networkError = true
        reject(error)
      }
    })
  })
}

function getCustomerToken() {
  try {
    const val = wx.getStorageSync(TOKEN_KEY)
    if (val) return val
    const legacy = wx.getStorageSync(LEGACY_TOKEN_KEY)
    if (legacy) {
      wx.setStorageSync(TOKEN_KEY, legacy)
      return legacy
    }
  } catch {}
  return ''
}

function setCustomerToken(token) {
  try {
    if (token) wx.setStorageSync(TOKEN_KEY, token)
    else {
      wx.removeStorageSync(TOKEN_KEY)
      wx.removeStorageSync(LEGACY_TOKEN_KEY)
    }
  } catch {}
}

function getAdminToken() {
  try {
    const val = wx.getStorageSync(ADMIN_TOKEN_KEY)
    if (val) return val
    const legacy = wx.getStorageSync(LEGACY_ADMIN_TOKEN_KEY)
    if (legacy) {
      wx.setStorageSync(ADMIN_TOKEN_KEY, legacy)
      return legacy
    }
  } catch {}
  return ''
}

function setAdminToken(token) {
  try {
    if (token) wx.setStorageSync(ADMIN_TOKEN_KEY, token)
    else {
      wx.removeStorageSync(ADMIN_TOKEN_KEY)
      wx.removeStorageSync(LEGACY_ADMIN_TOKEN_KEY)
    }
  } catch {}
}

async function request(path, method = 'GET', data, privateRoute = false) {
  if (!privateRoute) return raw(path, method, data)
  const token = getCustomerToken()
  if (!token) {
    const err = new Error('请先登录后继续')
    err.authRequired = true
    throw err
  }
  try {
    return await raw(path, method, data, token)
  } catch (error) {
    if (error.status === 401) {
      if (getCustomerToken() === token) setCustomerToken('')
      error.authRequired = true
    }
    throw error
  }
}

function account(path, method = 'GET', data) {
  return request(path, method, data, true)
}

function admin(path, method = 'GET', data) {
  return raw('/admin' + path, method, data, getAdminToken())
}

function uploadFile(endpoint, filePath, token, missingMsg) {
  return new Promise((resolve, reject) => {
    if (!token) {
      const err = new Error(missingMsg || '请先登录')
      err.status = 401
      err.authRequired = true
      return reject(err)
    }
    wx.uploadFile({
      url: config.baseURL + endpoint,
      filePath,
      name: 'file',
      timeout: 30000,
      header: { Authorization: 'Bearer ' + token },
      success(response) {
        let data = {}
        try {
          data = typeof response.data === 'string' ? JSON.parse(response.data) : (response.data || {})
        } catch {
          data = {}
        }
        if (response.statusCode >= 200 && response.statusCode < 300 && data && data.url) {
          resolve({ url: data.url, name: data.name || '' })
        } else {
          const error = new Error((data && data.error) || ('图片上传失败 (' + response.statusCode + ')'))
          error.status = response.statusCode
          if (data && data.code) error.code = data.code
          if (response.statusCode === 401 || response.statusCode === 403) error.authRequired = true
          reject(error)
        }
      },
      fail(err) {
        const msg = err && err.errMsg && err.errMsg.includes('timeout')
          ? '图片上传超时，请稍后重试'
          : '图片上传失败，请检查网络'
        const error = new Error(msg)
        error.networkError = true
        reject(error)
      }
    })
  })
}

module.exports = {
  config,
  TOKEN_KEY,
  ADMIN_TOKEN_KEY,
  serverOrigin,
  raw,
  request,
  account,
  admin,
  uploadFile,
  getCustomerToken,
  setCustomerToken,
  getAdminToken,
  setAdminToken
}
