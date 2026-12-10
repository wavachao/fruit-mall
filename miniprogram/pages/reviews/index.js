const reviewService = require('../../services/review')
const m = require('../../lib/mall')
const pb = require('../../lib/page-base')

const FALLBACK_QUICK_TAGS = ['品质优良', '描述相符', '包装严实', '物流很快', '服务贴心', '回购推荐']

const FILTER_META = [
  { id: 'all', label: '全部' },
  { id: 'with_image', label: '有图' },
  { id: 'positive', label: '好评' },
  { id: 'neutral', label: '中评' },
  { id: 'negative', label: '差评' },
  { id: 'append', label: '追评' }
]

const PAGE_TITLES = {
  list: '商品评价',
  compose: '发表评价',
  append: '追加评价',
  mine: '我的评价'
}

function safeDecode(val) {
  if (!val) return ''
  try {
    return decodeURIComponent(String(val))
  } catch {
    return String(val)
  }
}

function buildStarBars(summary) {
  const total = Number((summary && summary.totalCount) || 0)
  const counts = (summary && summary.starCounts) || {}
  const bars = []
  for (let star = 5; star >= 1; star--) {
    const count = Number(counts[star] || counts[String(star)] || 0)
    const pct = total > 0 ? Math.round((count / total) * 100) : 0
    bars.push({ star, count, pct })
  }
  return bars
}

function buildFilterChips(summary) {
  const s = summary || {}
  const counts = {
    all: Number(s.totalCount || 0),
    with_image: Number(s.withImageCount || 0),
    positive: Number(s.positiveCount || 0),
    neutral: Number(s.neutralCount || 0),
    negative: Number(s.negativeCount || 0),
    append: Number(s.withAppendCount || 0)
  }
  return FILTER_META.map(f => ({
    id: f.id,
    label: f.label,
    count: counts[f.id] || 0
  }))
}

Page({
  data: {
    mode: 'list',
    themeClass: 'theme-light',
    glassClass: 'glass-on',
    busy: true,
    loadingMore: false,
    submitting: false,
    uploading: false,
    error: '',

    // List mode state
    productId: '',
    productName: '',
    filter: 'all',
    sort: 'default',
    page: 1,
    limit: 20,
    total: 0,
    hasMore: false,
    summary: {
      totalCount: 0,
      avgRating: 0,
      positiveRate: 0,
      topTags: []
    },
    avgRatingText: '0.0',
    positiveRateText: '0%',
    starBars: buildStarBars(null),
    filterChips: buildFilterChips(null),
    items: [],

    // Compose mode state
    orderId: '',
    skuId: '',
    skuLabel: '',
    productPhoto: m.picture('gift'),
    quickTags: FALLBACK_QUICK_TAGS.map(t => ({ label: t, active: false })),
    reviewDimensions: ['商品品质', '使用体验', '包装与物流'],
    form: {
      rating: 5,
      freshness: 5,
      taste: 5,
      packaging: 5,
      tags: [],
      content: '',
      isAnonymous: false
    },
    composePhotos: [], // [{ url, preview }]

    // Append mode state
    reviewId: '',
    appendContent: '',
    appendPhotos: [], // [{ url, preview }]

    // Mine mode state
    myReviews: []
  },

  onStorefrontChange(sf) {
    const term = (sf && sf.terminology) || {}
    const dims = Array.isArray(term.reviewDimensions) && term.reviewDimensions.length >= 3
      ? term.reviewDimensions
      : ['商品品质', '使用体验', '包装与物流']
    const rawTags = Array.isArray(term.reviewQuickTags) && term.reviewQuickTags.length
      ? term.reviewQuickTags
      : FALLBACK_QUICK_TAGS
    const selectedSet = new Set((this.data.form && this.data.form.tags) || [])
    const quickTags = rawTags.map(t => ({ label: t, active: selectedSet.has(t) }))
    this.setData({ reviewDimensions: dims, quickTags })
  },

  onLoad(options) {
    this._unloaded = false
    pb.attachAppearance(this)

    const rawMode = String((options && options.mode) || 'list')
    const mode = PAGE_TITLES[rawMode] ? rawMode : 'list'
    const productId = safeDecode(options && options.productId)
    const productName = safeDecode(options && options.productName)
    const orderId = safeDecode(options && options.orderId)
    const skuId = safeDecode(options && options.skuId)
    const skuLabel = safeDecode(options && options.skuLabel)
    const image = safeDecode(options && options.image)
    const reviewId = safeDecode(options && options.reviewId)

    wx.setNavigationBarTitle({ title: PAGE_TITLES[mode] })

    this.setData({
      mode,
      productId,
      productName,
      orderId,
      skuId,
      skuLabel,
      productPhoto: m.picture(image || 'gift'),
      reviewId,
      busy: mode === 'list' || mode === 'mine'
    })
  },

  onShow() {
    pb.syncAppearance(this)
    const { mode } = this.data
    if (mode === 'compose' || mode === 'append' || mode === 'mine') {
      if (!m.isLoggedIn()) {
        m.requireLogin()
        return
      }
    }
    if (mode === 'list') {
      this.loadProductReviews(true)
    } else if (mode === 'mine') {
      this.loadMyReviews()
    }
  },

  onUnload() {
    this._unloaded = true
    pb.detachAppearance(this)
  },

  async onPullDownRefresh() {
    try {
      if (this.data.mode === 'list') {
        await this.loadProductReviews(true)
      } else if (this.data.mode === 'mine') {
        await this.loadMyReviews()
      }
    } finally {
      wx.stopPullDownRefresh()
    }
  },

  onReachBottom() {
    if (this.data.mode === 'list' && this.data.hasMore && !this.data.loadingMore && !this.data.busy) {
      this.loadProductReviews(false)
    }
  },

  /* ================= LIST MODE ================= */
  async loadProductReviews(reset = true) {
    const { productId, filter, sort, limit } = this.data
    if (!productId) {
      this.setData({ busy: false, error: '缺少商品信息' })
      return
    }
    const nextPage = reset ? 1 : (this.data.page + 1)
    this.setData({
      busy: reset && !this.data.items.length,
      loadingMore: !reset,
      error: ''
    })
    try {
      const res = await reviewService.listProductReviews(productId, {
        filter,
        sort,
        page: nextPage,
        limit
      })
      if (this._unloaded) return
      const summary = (res && res.summary) || { totalCount: 0, avgRating: 0, positiveRate: 0, topTags: [] }
      const incoming = Array.isArray(res && res.items) ? res.items : []
      const items = reset ? incoming : this.data.items.concat(incoming)
      const total = Number((res && res.total) || items.length)
      this.setData({
        busy: false,
        loadingMore: false,
        summary,
        avgRatingText: summary.totalCount > 0 ? Number(summary.avgRating || 0).toFixed(1) : '—',
        positiveRateText: summary.totalCount > 0 ? (Number(summary.positiveRate || 0) + '%') : '暂无',
        starBars: buildStarBars(summary),
        filterChips: buildFilterChips(summary),
        items,
        total,
        page: nextPage,
        hasMore: items.length < total
      })
    } catch (err) {
      if (this._unloaded) return
      this.setData({
        busy: false,
        loadingMore: false,
        error: err.message || '加载商品评价失败'
      })
    }
  },

  onSelectFilter(e) {
    const id = e.currentTarget.dataset.id || 'all'
    if (id === this.data.filter) return
    this.setData({ filter: id })
    this.loadProductReviews(true)
  },

  onToggleSort(e) {
    const nextSort = e.currentTarget.dataset.sort || 'default'
    if (nextSort === this.data.sort) return
    this.setData({ sort: nextSort })
    this.loadProductReviews(true)
  },

  async onToggleHelpful(e) {
    const id = e && e.detail && e.detail.id
    if (!id) return
    if (!m.requireLogin()) return
    try {
      const res = await reviewService.toggleHelpful(id)
      const count = Number(res && res.helpfulCount || 0)
      const liked = !!(res && res.likedByMe)
      if (this.data.mode === 'list') {
        const idx = this.data.items.findIndex(item => item.id === id)
        if (idx >= 0) {
          this.setData({
            [`items[${idx}].helpfulCount`]: count,
            [`items[${idx}].likedByMe`]: liked
          })
        }
      } else if (this.data.mode === 'mine') {
        const idx = this.data.myReviews.findIndex(item => item.id === id)
        if (idx >= 0) {
          this.setData({
            [`myReviews[${idx}].helpfulCount`]: count,
            [`myReviews[${idx}].likedByMe`]: liked
          })
        }
      }
    } catch (err) {
      if (err && err.authRequired) {
        m.requireLogin()
        return
      }
      m.tip(err.message || '操作失败')
    }
  },

  /* ================= COMPOSE MODE ================= */
  onRateOverall(e) {
    const val = Number((e.detail && e.detail.value) || 5)
    this.setData({ 'form.rating': val })
  },

  onRateSub(e) {
    const field = e.currentTarget.dataset.field
    const val = Number((e.detail && e.detail.value) || 5)
    if (field === 'freshness' || field === 'taste' || field === 'packaging') {
      this.setData({ [`form.${field}`]: val })
    }
  },

  onToggleTag(e) {
    const idx = Number(e.currentTarget.dataset.idx)
    const list = this.data.quickTags.slice()
    if (!list[idx]) return
    const nextActive = !list[idx].active
    const activeCount = list.filter(t => t.active).length
    if (nextActive && activeCount >= 5) {
      m.tip('最多选择 5 个标签')
      return
    }
    list[idx] = { ...list[idx], active: nextActive }
    const tags = list.filter(t => t.active).map(t => t.label)
    this.setData({
      quickTags: list,
      'form.tags': tags
    })
  },

  onComposeInput(e) {
    this.setData({ 'form.content': e.detail.value || '' })
  },

  onToggleAnonymous(e) {
    this.setData({ 'form.isAnonymous': !!(e.detail && e.detail.value) })
  },

  async chooseAndUploadPhotos(targetKey, maxCount) {
    if (this.data.uploading) return
    const current = this.data[targetKey] || []
    const remaining = maxCount - current.length
    if (remaining <= 0) {
      m.tip(`最多上传 ${maxCount} 张图片`)
      return
    }
    if (!m.requireLogin()) return

    try {
      const picked = await new Promise((resolve, reject) => {
        wx.chooseMedia({
          count: remaining,
          mediaType: ['image'],
          sourceType: ['album', 'camera'],
          sizeType: ['compressed'],
          success: resolve,
          fail: reject
        })
      })
      const files = (picked && picked.tempFiles) || []
      if (!files.length) return

      this.setData({ uploading: true })
      wx.showLoading({ title: '上传图片中…', mask: true })
      const next = current.slice()
      for (const file of files) {
        if (!file || !file.tempFilePath) continue
        const res = await reviewService.uploadReviewImage(file.tempFilePath)
        if (res && res.url) {
          next.push({
            url: res.url,
            preview: m.picture(res.url)
          })
        }
      }
      if (!this._unloaded) {
        this.setData({ [targetKey]: next })
      }
    } catch (err) {
      if (err && err.errMsg && err.errMsg.includes('cancel')) return
      if (err && err.authRequired) {
        m.requireLogin()
        return
      }
      m.tip((err && err.message) || '图片上传失败')
    } finally {
      wx.hideLoading()
      if (!this._unloaded) this.setData({ uploading: false })
    }
  },

  onAddComposePhoto() {
    this.chooseAndUploadPhotos('composePhotos', 6)
  },

  onRemoveComposePhoto(e) {
    const idx = Number(e.currentTarget.dataset.idx)
    const next = this.data.composePhotos.filter((_, i) => i !== idx)
    this.setData({ composePhotos: next })
  },

  onPreviewComposePhoto(e) {
    const idx = Number(e.currentTarget.dataset.idx || 0)
    const urls = this.data.composePhotos.map(p => p.preview)
    if (!urls.length) return
    wx.previewImage({ current: urls[idx] || urls[0], urls })
  },

  async onSubmitCompose() {
    if (this.data.submitting || this.data.uploading) return
    if (!m.requireLogin()) return
    const { orderId, skuId, form, composePhotos } = this.data
    const content = String(form.content || '').trim()
    if (!orderId || !skuId) {
      m.tip('订单商品参数缺失')
      return
    }
    if (form.rating < 1 || form.rating > 5) {
      m.tip('请先为商品打分')
      return
    }
    if (content.length < 5) {
      m.tip('评价内容至少输入 5 个字')
      return
    }
    if (content.length > 500) {
      m.tip('评价内容不能超过 500 字')
      return
    }

    this.setData({ submitting: true })
    try {
      await reviewService.createReview({
        orderId,
        skuId,
        rating: form.rating,
        freshness: form.freshness,
        taste: form.taste,
        packaging: form.packaging,
        tags: form.tags,
        content,
        images: composePhotos.map(p => p.url),
        isAnonymous: !!form.isAnonymous
      })
      wx.showToast({ title: '评价发布成功', icon: 'success', duration: 1500 })
      setTimeout(() => {
        if (!this._unloaded) wx.navigateBack({ fail: () => wx.reLaunch({ url: '/pages/home/index' }) })
      }, 900)
    } catch (err) {
      if (err && err.authRequired) {
        m.requireLogin()
        return
      }
      m.tip((err && err.message) || '提交评价失败')
    } finally {
      if (!this._unloaded) this.setData({ submitting: false })
    }
  },

  /* ================= APPEND MODE ================= */
  onAppendInput(e) {
    this.setData({ appendContent: e.detail.value || '' })
  },

  onAddAppendPhoto() {
    this.chooseAndUploadPhotos('appendPhotos', 4)
  },

  onRemoveAppendPhoto(e) {
    const idx = Number(e.currentTarget.dataset.idx)
    const next = this.data.appendPhotos.filter((_, i) => i !== idx)
    this.setData({ appendPhotos: next })
  },

  onPreviewAppendPhoto(e) {
    const idx = Number(e.currentTarget.dataset.idx || 0)
    const urls = this.data.appendPhotos.map(p => p.preview)
    if (!urls.length) return
    wx.previewImage({ current: urls[idx] || urls[0], urls })
  },

  async onSubmitAppend() {
    if (this.data.submitting || this.data.uploading) return
    if (!m.requireLogin()) return
    const { reviewId, appendContent, appendPhotos } = this.data
    const content = String(appendContent || '').trim()
    if (!reviewId) {
      m.tip('评价参数缺失')
      return
    }
    if (content.length < 3) {
      m.tip('追评内容至少输入 3 个字')
      return
    }
    if (content.length > 300) {
      m.tip('追评内容不能超过 300 字')
      return
    }

    this.setData({ submitting: true })
    try {
      await reviewService.appendReview(reviewId, {
        content,
        images: appendPhotos.map(p => p.url)
      })
      wx.showToast({ title: '追评发布成功', icon: 'success', duration: 1500 })
      setTimeout(() => {
        if (!this._unloaded) wx.navigateBack({ fail: () => wx.reLaunch({ url: '/pages/home/index' }) })
      }, 900)
    } catch (err) {
      if (err && err.authRequired) {
        m.requireLogin()
        return
      }
      m.tip((err && err.message) || '提交追评失败')
    } finally {
      if (!this._unloaded) this.setData({ submitting: false })
    }
  },

  /* ================= MINE MODE ================= */
  async loadMyReviews() {
    this.setData({ busy: !this.data.myReviews.length, error: '' })
    try {
      const list = await reviewService.listMyReviews()
      if (this._unloaded) return
      this.setData({
        busy: false,
        myReviews: Array.isArray(list) ? list : []
      })
    } catch (err) {
      if (this._unloaded) return
      if (err && err.authRequired) {
        m.requireLogin()
        return
      }
      this.setData({
        busy: false,
        error: err.message || '加载我的评价失败'
      })
    }
  },

  onGoAppend(e) {
    const rev = (e.detail && e.detail.review) || {}
    if (!rev.id) return
    const q = [
      'mode=append',
      'reviewId=' + encodeURIComponent(rev.id),
      'productName=' + encodeURIComponent(rev.productName || ''),
      'skuLabel=' + encodeURIComponent(rev.skuLabel || '')
    ].join('&')
    wx.navigateTo({ url: '/pages/reviews/index?' + q })
  },

  onGoProduct(e) {
    const productId = e.detail && e.detail.productId
    if (!productId) return
    m.open('product', { id: productId })
  },

  onGoShop() {
    wx.reLaunch({ url: '/pages/home/index' })
  },

  onRetry() {
    if (this.data.mode === 'list') this.loadProductReviews(true)
    else if (this.data.mode === 'mine') this.loadMyReviews()
  }
})
