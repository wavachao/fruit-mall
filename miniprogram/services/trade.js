const http = require('./http')

const DRAFT_KEY = 'mall.checkout'
const LEGACY_DRAFT_KEY = 'fruitmall.checkout'

function getCart() {
  return http.account('/cart', 'GET')
}

function updateCartItem(skuId, payload) {
  return http.account('/cart/' + encodeURIComponent(skuId), 'PUT', payload)
}

function quoteOrder(payload) {
  return http.account('/quote', 'POST', payload)
}

function createOrder(payload) {
  return http.account('/orders', 'POST', payload)
}

function listOrders(status = '') {
  return http.account('/orders?status=' + encodeURIComponent(status || ''), 'GET')
}

function getOrder(id) {
  return http.account('/orders/' + encodeURIComponent(id), 'GET')
}

function getOrderDelivery(id, refresh = false) {
  return http.account('/orders/' + encodeURIComponent(id) + '/delivery' + (refresh ? '?refresh=1' : ''), 'GET')
}

function orderAction(id, action, body = {}) {
  return http.account('/orders/' + encodeURIComponent(id) + '/' + encodeURIComponent(action), 'POST', body)
}

function saveAddress(id, payload) {
  return http.account('/addresses/' + encodeURIComponent(id || 'new'), 'PUT', payload)
}

function deleteAddress(id) {
  return http.account('/addresses/' + encodeURIComponent(id), 'DELETE')
}

function startGroup(campaignId) {
  return http.account('/groups', 'POST', { campaignId })
}

function joinGroup(groupId) {
  return http.account('/groups', 'POST', { groupId })
}

function getCheckoutDraft() {
  try {
    const draft = wx.getStorageSync(DRAFT_KEY)
    if (draft) return draft
    const legacy = wx.getStorageSync(LEGACY_DRAFT_KEY)
    if (legacy) {
      wx.setStorageSync(DRAFT_KEY, legacy)
      return legacy
    }
    return { kind: 'goods', items: [] }
  } catch {
    return { kind: 'goods', items: [] }
  }
}

function setCheckoutDraft(draft) {
  try {
    wx.setStorageSync(DRAFT_KEY, draft)
  } catch {}
}

function clearCheckoutDraft() {
  try {
    wx.removeStorageSync(DRAFT_KEY)
    wx.removeStorageSync(LEGACY_DRAFT_KEY)
  } catch {}
}

module.exports = {
  DRAFT_KEY,
  getCart,
  updateCartItem,
  quoteOrder,
  createOrder,
  listOrders,
  getOrder,
  getOrderDelivery,
  orderAction,
  saveAddress,
  deleteAddress,
  startGroup,
  joinGroup,
  getCheckoutDraft,
  setCheckoutDraft,
  clearCheckoutDraft
}
