const http = require('./http')

// Merchant Analytics & Replenishment service - expanded in feat/admin-analytics
function getAnalyticsOverview(month = '') {
  const qs = month ? '?month=' + encodeURIComponent(month) : ''
  return http.admin('/analytics/overview' + qs, 'GET')
}

function saveActualProfit(month, amount) {
  return http.admin('/analytics/actual-profit', 'PUT', { month, amount })
}

function getReplenishment(params = {}) {
  const qs = Object.keys(params)
    .filter(k => params[k] !== undefined && params[k] !== '')
    .map(k => `${encodeURIComponent(k)}=${encodeURIComponent(params[k])}`)
    .join('&')
  return http.admin('/analytics/replenishment' + (qs ? '?' + qs : ''), 'GET')
}

function quickRestock(skuId, addQty, costPrice) {
  const body = { skuId, addQty }
  if (costPrice !== undefined && costPrice !== null) body.costPrice = costPrice
  return http.admin('/analytics/restock', 'POST', body)
}

module.exports = {
  getAnalyticsOverview,
  saveActualProfit,
  getReplenishment,
  quickRestock
}
