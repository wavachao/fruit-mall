const m = require('../../lib/mall')
const pb = require('../../lib/page-base')
const deliveryHelper = require('../../lib/delivery')
const catalogService = require('../../services/catalog')
const authService = require('../../services/auth')
const tradeService = require('../../services/trade')
const reviewService = require('../../services/review')

Page({
  data: {
    options: {},
    busy: true,
    sending: false,
    error: '',
    product: null,
    specs: [],
    sku: {},
    qty: 1,
    sheet: '',
    detailTab: 'details',
    cartCount: 0,
    productCartQty: 0,
    favorite: false,
    shippingGuarantee: deliveryHelper.buildShippingGuaranteeText(null),
    paymentAvailable: true,
    paymentNotice: '在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服',
    activeCampaign: null,
    productReviews: [],
    reviewSummary: { totalCount: 0, positiveRate: 0, topTags: [] },
    catalogOnly: m.config.catalogOnly,
    themeClass: 'theme-light',
    glassClass: 'glass-on',
    flyOrbs: [],
    cartBump: false,
    favBurst: false
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    this._skipNextShow = false
    this._cartLines = []
    this.recorded = false
    pb.attachAppearance(this)
    this.setData({ options })
  },

  onShow() {
    pb.syncAppearance(this)
    if (this._skipNextShow) {
      this._skipNextShow = false
      return
    }
    this.load()
  },

  onUnload() {
    pb.cleanupTimers(this)
    pb.detachAppearance(this)
  },

  async onPullDownRefresh() {
    try {
      await this.load()
    } finally {
      wx.stopPullDownRefresh()
    }
  },

  currentRoute() {
    return pb.currentRoute('product', this.data.options)
  },

  applyProductCartState(specs, cartLines) {
    const skuQtyMap = {}
    for (const line of (cartLines || [])) {
      if (!line) continue
      const skuId = line.sku || line.skuId || ''
      const qty = Number(line.qty || 0)
      if (skuId && qty > 0) skuQtyMap[skuId] = (skuQtyMap[skuId] || 0) + qty
    }
    const annotated = (specs || []).map(s => ({ ...s, inCartQty: skuQtyMap[s.id] || 0 }))
    const productCartQty = annotated.reduce((sum, s) => sum + s.inCartQty, 0)
    return { specs: annotated, productCartQty }
  },

  async load() {
    const id = this.data.options && this.data.options.id
    if (!id) {
      this.setData({ busy: false, error: '商品参数缺失' })
      return
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      const campaignId = this.data.options && this.data.options.campaign
      const [rawProduct, store, campaigns] = await Promise.all([
        catalogService.getProduct(id),
        catalogService.getStore().catch(() => ({})),
        (!m.config.catalogOnly && campaignId)
          ? catalogService.listCampaigns().catch(() => [])
          : Promise.resolve([])
      ])
      const p = m.presentation(rawProduct)
      const shippingGuarantee = deliveryHelper.buildShippingGuaranteeText(store && store.deliveryConfig)
      const payState = m.resolvePaymentState(store)
      let activeCampaign = null
      if (!m.config.catalogOnly && campaignId && Array.isArray(campaigns)) {
        const found = campaigns.find(c => c && c.id === campaignId && c.productId === p.id)
        if (found) {
          activeCampaign = {
            ...found,
            priceText: m.money(found.price),
            origText: m.money(found.originalPrice)
          }
        }
      }
      const baseSpecs = (p.skus || []).map(s => ({
        ...s,
        inCartQty: 0,
        shownPrice: m.money(s.price),
        origText: s.originalPrice && s.originalPrice > s.price ? m.money(s.originalPrice) : ''
      }))
      const sku = baseSpecs.find(s => this.data.sku && s.id === this.data.sku.id && s.stock > 0) || baseSpecs.find(s => s.stock > 0) || baseSpecs[0] || {}
      show({
        product: p,
        specs: baseSpecs,
        sku,
        shippingGuarantee,
        paymentAvailable: payState.paymentAvailable,
        paymentNotice: payState.paymentNotice,
        activeCampaign,
        productCartQty: 0,
        qty: Math.max(1, Math.min(this.data.qty, (sku && sku.stock) || 1)),
        productReviews: [],
        reviewSummary: { totalCount: 0, positiveRate: 0, topTags: [] }
      })
      wx.setNavigationBarTitle({ title: p.name })
      const reviewsEnabled = !(this.data.sf && this.data.sf.modules && this.data.sf.modules.enableReviews === false)
      if (!m.config.catalogOnly && reviewsEnabled) {
        reviewService.listProductReviews(p.id, { limit: 2 }).then(revData => {
          const items = ((revData && revData.items) || []).map(r => ({
            ...r,
            images: (r.images || []).map(m.picture),
            append: r.append ? { ...r.append, images: (r.append.images || []).map(m.picture) } : null
          }))
          show({
            productReviews: items,
            reviewSummary: (revData && revData.summary) || { totalCount: 0, positiveRate: 0, topTags: [] }
          })
        }).catch(() => {})
      }
      if (m.config.catalogOnly || !m.isLoggedIn()) {
        this._cartLines = []
        show({ favorite: false, cartCount: 0, productCartQty: 0 })
        return
      }
      try {
        const profile = await authService.getProfile()
        this._cartLines = Array.isArray(profile.cartItems) ? profile.cartItems : (profile.cart || [])
        const { specs, productCartQty } = this.applyProductCartState(baseSpecs, this._cartLines)
        const currentSkuId = (this.data.sku && this.data.sku.id) || (sku && sku.id)
        const updatedSku = specs.find(s => s.id === currentSkuId) || sku
        show({
          specs,
          sku: updatedSku,
          productCartQty,
          favorite: (profile.favorites || []).includes(p.id),
          cartCount: this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
        })
        if (!this.recorded) {
          this.recorded = true
          await catalogService.recordHistory(p.id)
        }
      } catch {
        this.recorded = false
        this._cartLines = []
        show({ favorite: false, cartCount: 0, productCartQty: 0 })
      }
    } catch (error) {
      show({ error: (error && error.message) || '加载失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  go(event) {
    const { mode, id } = event.currentTarget.dataset
    if (!mode) return
    m.open(mode, id ? { id } : {})
  },

  home() {
    wx.reLaunch({ url: '/pages/home/index' })
  },

  detailTab(event) {
    this.setData({ detailTab: event.currentTarget.dataset.id })
  },

  productInquiry() {
    if (!this.data.product) return
    m.open('inquiry', { product: this.data.product.id })
  },

  buyActiveCampaign() {
    const c = this.data.activeCampaign
    if (!c || !c.id || !c.skuId) return
    if (Number(c.stock || 0) <= 0) return m.tip('活动库存已抢光')
    if (!m.requireLogin(this.currentRoute())) return
    m.open('checkout', { sku: c.skuId, qty: 1, campaign: c.id })
  },

  zoom(event) {
    const product = this.data.product || {}
    const all = (product.photos && product.photos.length ? product.photos : [product.photo]).filter(Boolean)
    const remoteUrls = all.filter(u => /^https?:\/\//i.test(u))
    if (!remoteUrls.length) {
      return m.tip('本地演示图暂不支持放大预览')
    }
    const clicked = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.url
    const current = clicked && /^https?:\/\//i.test(clicked) ? clicked : remoteUrls[0]
    this._skipNextShow = true
    wx.previewImage({
      current,
      urls: remoteUrls,
      complete: () => { setTimeout(() => { this._skipNextShow = false }, 1000) }
    })
  },

  async favorite() {
    if (!m.requireLogin(this.currentRoute())) return
    if (this.savingFavorite || !this.data.product) return
    this.savingFavorite = true
    try {
      const value = !this.data.favorite
      await catalogService.setFavorite(this.data.product.id, value)
      pb.clearTimer(this, this._favBurstTimer)
      if (value) {
        pb.haptic('medium')
        this.setData({ favorite: true, favBurst: true })
        this._favBurstTimer = pb.schedule(this, () => {
          this.setData({ favBurst: false })
        }, 520)
      } else {
        this.setData({ favorite: false, favBurst: false })
      }
      m.tip(value ? '已收藏' : '已取消收藏')
    } catch (error) {
      if (error && error.authRequired) return m.open('login', { redirect: this.currentRoute() })
      m.tip((error && error.message) || '操作失败')
    } finally {
      this.savingFavorite = false
    }
  },

  openSheet(event) {
    this.setData({ sheet: event.currentTarget.dataset.id })
  },

  closeSheet() {
    if (!this.data.sending) this.setData({ sheet: '' })
  },

  chooseSKU(event) {
    const sku = this.data.specs.find(s => s.id === event.currentTarget.dataset.id)
    if (sku && sku.stock > 0) this.setData({ sku, qty: Math.min(this.data.qty, sku.stock) })
  },

  quantity(event) {
    if (!this.data.sku) return
    const qty = this.data.qty + Number(event.currentTarget.dataset.delta)
    if (qty >= 1 && qty <= this.data.sku.stock) this.setData({ qty })
  },

  confirmSKU(event) {
    const { sku, qty, sheet } = this.data
    const action = (event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.action) || sheet
    const { x, y } = pb.extractTapPoint(event)
    if (!sku || !sku.stock) return m.tip('当前规格已售罄')
    if (!m.requireLogin(this.currentRoute())) {
      this.setData({ sheet: '' })
      return
    }
    if (action === 'buy') {
      this.setData({ sheet: '' })
      return m.open('checkout', { sku: sku.id, qty })
    }
    pb.runSubmit(this, async () => {
      const lines = await tradeService.updateCartItem(sku.id, { delta: qty })
      this._cartLines = Array.isArray(lines) ? lines : []
      const { specs, productCartQty } = this.applyProductCartState(this.data.specs, this._cartLines)
      const updatedSku = specs.find(s => s.id === sku.id) || sku
      this.setData({
        sheet: '',
        specs,
        sku: updatedSku,
        productCartQty,
        cartCount: this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
      })
      pb.launchFlyOrb(this, x, y, '.cart-compact')
      m.tip('已加入购物车')
    }, { redirect: this.currentRoute() })
  },

  openProductReviews() {
    const p = this.data.product
    if (!p || !p.id) return
    m.open('reviews', { mode: 'list', productId: p.id, productName: p.name || '' })
  },

  async onProductReviewHelpful(e) {
    const id = e && e.detail && e.detail.id
    if (!id) return
    if (!m.requireLogin(this.currentRoute())) return
    try {
      const res = await reviewService.toggleHelpful(id)
      const list = (this.data.productReviews || []).map(item =>
        item.id === id ? { ...item, helpfulCount: res.helpfulCount, likedByMe: res.likedByMe } : item
      )
      this.setData({ productReviews: list })
    } catch (err) {
      if (err && err.authRequired) return m.open('login', { redirect: this.currentRoute() })
      m.tip((err && err.message) || '点赞失败')
    }
  },

  onShareAppMessage() {
    if (this.data.product) {
      return {
        title: this.data.product.name + ' · ¥' + this.data.product.shownPrice,
        path: m.route('product', { id: this.data.product.id })
      }
    }
    const sf = this.data.sf || {}
    return {
      title: (m.config.appName || '精选商城') + ' · ' + ((sf.theme && sf.theme.heroTitle) || '品质好物'),
      path: '/pages/home/index'
    }
  }
})
