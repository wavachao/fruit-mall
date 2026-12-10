const http = require('./http')

function listCategories() {
  return http.request('/categories', 'GET')
}

function listProducts(params = {}) {
  const qs = Object.keys(params)
    .filter(k => params[k] !== undefined && params[k] !== null && params[k] !== '')
    .map(k => `${encodeURIComponent(k)}=${encodeURIComponent(params[k])}`)
    .join('&')
  return http.request('/products' + (qs ? '?' + qs : ''), 'GET')
}

function getProduct(id) {
  return http.request('/products/' + encodeURIComponent(id), 'GET')
}

async function getStore() {
  const store = await http.request('/store', 'GET')
  if (store && store.storefront) {
    try {
      const app = getApp()
      if (app && typeof app.setStorefront === 'function') {
        app.setStorefront(store.storefront)
      }
    } catch {}
  }
  return store
}

function likeStore() {
  return http.request('/store/like', 'POST', {})
}

function listCampaigns(kind = '') {
  const qs = kind ? '?kind=' + encodeURIComponent(kind) : ''
  return http.request('/campaigns' + qs, 'GET')
}

function listGroups() {
  return http.request('/groups', 'GET')
}

function createInquiry(payload, useAccount = false) {
  return useAccount
    ? http.account('/inquiries', 'POST', payload)
    : http.request('/inquiries', 'POST', payload)
}

function recordHistory(productId) {
  return http.account('/history/' + encodeURIComponent(productId), 'PUT', {})
}

function setFavorite(productId, selected) {
  return http.account('/favorites/' + encodeURIComponent(productId), 'PUT', { selected })
}

module.exports = {
  listCategories,
  listProducts,
  getProduct,
  getStore,
  likeStore,
  listCampaigns,
  listGroups,
  createInquiry,
  recordHistory,
  setFavorite
}
