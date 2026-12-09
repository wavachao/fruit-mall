const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const authService = require('../../../services/auth')
const tradeService = require('../../../services/trade')

function isCouponUnavailableError(error) {
  return Boolean(
    error &&
    !error.networkError &&
    error.status === 409 &&
    (error.code === 'COUPON_UNAVAILABLE' || String(error.message || '').includes('优惠券'))
  )
}

Page({
  data: {
    options: {},
    busy: true,
    sending: false,
    error: '',
    profile: {},
    selectedAddress: {},
    kind: 'goods',
    quote: null,
    calculating: false,
    quoteError: '',
    checkoutPieceCount: 0,
    couponSheet: false,
    couponId: '',
    couponTitle: '',
    eligibleCoupons: [],
    usePass: false,
    note: '',
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    pb.attachAppearance(this)
    const draft = options.pass
      ? { kind: 'pass', items: [] }
      : options.sku
        ? { kind: 'goods', campaignId: options.campaign || '', items: [{ sku: options.sku, qty: Number(options.qty || 1) }] }
        : tradeService.getCheckoutDraft()
    this.draft = draft
    this.requestID = Date.now().toString(36) + '-' + Math.random().toString(36).slice(2)
    this.setData({
      options,
      kind: this.draft ? this.draft.kind : 'goods'
    })
  },

  onShow() {
    pb.syncAppearance(this)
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
    return pb.currentRoute('checkout', this.data.options)
  },

  async load() {
    if (!m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      const profile = m.bindProfile(await authService.getProfile())
      const list = profile.addresses || []
      const address = list.find(a => a.id === this.data.selectedAddress.id) || list.find(a => a.default) || list[0] || {}
      show({ profile, selectedAddress: address })
      if (this.loadRevision === revision) await this.requote()
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      show({ error: (error && error.message) || '加载失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  orderRequest() {
    return {
      requestId: this.requestID,
      ...this.draft,
      addressId: this.data.selectedAddress.id || '',
      couponId: this.data.couponId || '',
      usePass: this.data.usePass,
      note: this.data.note
    }
  },

  async requote(retried = false) {
    const isRetry = retried === true
    const revision = (this.quoteRevision || 0) + 1
    this.quoteRevision = revision
    this.setData({ calculating: true, quoteError: '' })
    try {
      const quote = await tradeService.quoteOrder(this.orderRequest())
      if (revision !== this.quoteRevision || this._unloaded) return
      const boundQuote = m.bindOrder({ ...quote, id: '' })
      const savedTotal = Number(quote.discount || 0) + Number(quote.passUsed || 0)
      boundQuote.savedTotal = savedTotal
      boundQuote.savedTotalText = m.money(savedTotal)
      const checkoutPieceCount = (boundQuote.items || []).reduce((sum, i) => sum + Number(i.qty || 0), 0)
      this.setData({
        quote: boundQuote,
        checkoutPieceCount,
        eligibleCoupons: (this.data.profile.coupons || []).filter(c => !c.used && c.minimum <= quote.subtotal)
      })
    } catch (error) {
      if (revision !== this.quoteRevision || this._unloaded) return
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      if (this.data.couponId && !isRetry && isCouponUnavailableError(error)) {
        this.setData({ couponId: '', couponTitle: '' })
        m.tip('所选优惠券暂不可用，已自动取消')
        return this.requote(true)
      }
      this.setData({ quoteError: (error && error.message) || '订单试算失败', quote: null })
    } finally {
      if (revision === this.quoteRevision && !this._unloaded) this.setData({ calculating: false })
    }
  },

  chooseAddress() {
    wx.navigateTo({
      url: m.route('addresses', { choose: 1 }),
      events: { addressChosen: address => this.setData({ selectedAddress: address }) }
    })
  },

  chooseCoupon() {
    this.setData({ couponSheet: true })
  },

  closeCouponSheet() {
    this.setData({ couponSheet: false })
  },

  selectCoupon(event) {
    const { id, title } = event.currentTarget.dataset
    this.setData({ couponId: id || '', couponTitle: title || '', couponSheet: false })
    this.requote()
  },

  togglePass(event) {
    this.setData({ usePass: event.detail.value })
    this.requote()
  },

  noteInput(event) {
    this.setData({ note: event.detail.value })
  },

  createOrder() {
    if (this.data.kind !== 'pass' && !this.data.selectedAddress.id) return this.chooseAddress()
    if (this.data.calculating || this.data.quoteError) return
    pb.runSubmit(this, async () => {
      const order = await tradeService.createOrder(this.orderRequest())
      if (this.draft && this.draft.fromCart) tradeService.clearCheckoutDraft()
      wx.redirectTo({ url: m.route('order', { id: order.id }) })
    }, { redirect: this.currentRoute() })
  }
})
