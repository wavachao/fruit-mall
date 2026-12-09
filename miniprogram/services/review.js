const http = require('./http')

// Review service facade - expanded in feat/review-system
function listProductReviews(productId, params = {}) {
  const qs = Object.keys(params)
    .filter(k => params[k] !== undefined && params[k] !== '')
    .map(k => `${encodeURIComponent(k)}=${encodeURIComponent(params[k])}`)
    .join('&')
  const tok = http.getCustomerToken()
  return http.raw(`/products/${encodeURIComponent(productId)}/reviews${qs ? '?' + qs : ''}`, 'GET', undefined, tok || undefined)
}

function createReview(payload) {
  return http.account('/reviews', 'POST', payload)
}

function appendReview(reviewId, payload) {
  return http.account(`/reviews/${encodeURIComponent(reviewId)}/append`, 'POST', payload)
}

function toggleHelpful(reviewId) {
  return http.account(`/reviews/${encodeURIComponent(reviewId)}/helpful`, 'POST', {})
}

function listMyReviews() {
  return http.account('/reviews/mine', 'GET')
}

function getOrderReviewStatuses(orderId) {
  return http.account(`/orders/${encodeURIComponent(orderId)}/review-status`, 'GET')
}

function uploadReviewImage(filePath) {
  return http.uploadFile('/uploads', filePath, http.getCustomerToken(), '请先登录后上传晒图')
}

module.exports = {
  listProductReviews,
  createReview,
  appendReview,
  toggleHelpful,
  listMyReviews,
  getOrderReviewStatuses,
  uploadReviewImage
}
