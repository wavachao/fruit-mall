const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const deliveryHelper = require('../../../lib/delivery')
const authService = require('../../../services/auth')
const catalogService = require('../../../services/catalog')
const tradeService = require('../../../services/trade')

function isCouponUnavailableError(error) {
  return Boolean(
    error &&
    !error.networkError &&
    error.status === 409 &&
    (error.code === 'COUPON_UNAVAILABLE' || String(error.message || '').includes('优惠券'))
  )
}

function buildDeliveryModes(cfg) {
  const c = cfg || {}
  const modes = []
  if (c.localEnabled !== false) {
    const minTxt = c.localMinOrder ? '满¥' + m.money(c.localMinOrder) + '起送' : '支持同城配送'
    modes.push({ id: 'local', name: '同城配送', sub: minTxt })
  }
  if (c.pickupEnabled !== false) {
    modes.push({ id: 'pickup', name: '到店自提', sub: '免配送费' })
  }
  if (c.expressEnabled !== false) {
    const freeTxt = c.expressFreeThreshold ? '满¥' + m.money(c.expressFreeThreshold) + '包邮' : '全国直发'
    modes.push({ id: 'express', name: '全国快递', sub: freeTxt })
  }
  return modes
}

function computeFreightHint(method, cfg, quote) {
  if (!quote) return ''
  if (method === 'pickup') return '到店自提免配送费'
  const c = cfg || {}
  if (method === 'local') {
    const threshold = Number(c.localFreeThreshold || 0)
    if (!quote.freight) {
      return threshold > 0 ? '已满 ¥' + m.money(threshold) + ' 免同城配送费' : '免同城配送费'
    }
    return threshold > 0 ? '满 ¥' + m.money(threshold) + ' 免同城配送费' : ''
  }
  const threshold = Number(c.expressFreeThreshold || 0)
  if (!quote.freight) {
    return threshold > 0 ? '已满 ¥' + m.money(threshold) + ' 包邮' : '免运费'
  }
  return threshold > 0 ? '满 ¥' + m.money(threshold) + ' 包邮' : ''
}

Page({
  data: {
    options: {},
    busy: true,
    sending: false,
    error: '',
    profile: {},
    store: {},
    paymentAvailable: true,
    paymentNotice: '在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服',
    deliveryConfig: {},
    deliveryModes: [],
    deliveryMethod: 'local',
    timeSlots: [],
    slotIndex: 0,
    deliverySlot: '',
    pickupPhone: '',
    selectedAddress: {},
    kind: 'goods',
    quote: null,
    freightHint: '',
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
      const [rawProfile, store] = await Promise.all([
        authService.getProfile(),
        catalogService.getStore().catch(() => ({}))
      ])
      const profile = m.bindProfile(rawProfile)
      const list = profile.addresses || []
      const address = list.find(a => a.id === this.data.selectedAddress.id) || list.find(a => a.default) || list[0] || {}
      const deliveryConfig = (store && store.deliveryConfig) || {}
      const payState = m.resolvePaymentState(store)
      const deliveryModes = buildDeliveryModes(deliveryConfig)
      const curMethod = this.data.deliveryMethod
      const deliveryMethod = deliveryModes.some(x => x.id === curMethod)
        ? curMethod
        : (deliveryModes[0] ? deliveryModes[0].id : 'express')
      const rawSlots = Array.isArray(deliveryConfig.timeSlots) && deliveryConfig.timeSlots.length
        ? deliveryConfig.timeSlots
        : ['尽快送达（约 30–60 分钟）', '今日下午 14:00–18:00', '明日上午 09:00–12:00']
      const timeSlots = deliveryHelper.filterAvailableTimeSlots(rawSlots)
      const prevSlot = this.data.deliverySlot
      const prevIdx = prevSlot ? timeSlots.indexOf(prevSlot) : -1
      const slotIndex = prevIdx >= 0 ? prevIdx : 0
      const deliverySlot = timeSlots[slotIndex] || ''
      const pickupPhone = this.data.pickupPhone || profile.phone || (address && address.phone) || ''

      show({
        profile,
        store: store || {},
        paymentAvailable: payState.paymentAvailable,
        paymentNotice: payState.paymentNotice,
        deliveryConfig,
        deliveryModes,
        deliveryMethod,
        timeSlots,
        slotIndex,
        deliverySlot,
        pickupPhone,
        selectedAddress: address
      })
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
    const method = this.data.deliveryMethod || 'express'
    return {
      requestId: this.requestID,
      ...this.draft,
      addressId: method === 'pickup' ? '' : (this.data.selectedAddress.id || ''),
      deliveryMethod: method,
      deliverySlot: method === 'express' ? '' : (this.data.deliverySlot || ''),
      pickupPhone: method === 'pickup' ? String(this.data.pickupPhone || '').trim() : '',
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
        freightHint: computeFreightHint(this.data.deliveryMethod, this.data.deliveryConfig, boundQuote),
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

  selectDeliveryMethod(event) {
    const id = event.currentTarget.dataset.id
    if (!id || id === this.data.deliveryMethod) return
    this.setData({ deliveryMethod: id })
    this.requote()
  },

  pickTimeSlot(event) {
    const idx = Number(event.detail.value || 0)
    const slot = (this.data.timeSlots || [])[idx] || ''
    this.setData({ slotIndex: idx, deliverySlot: slot })
  },

  pickupPhoneInput(event) {
    this.setData({ pickupPhone: event.detail.value })
  },

  openStoreMap() {
    const st = this.data.store || {}
    const lat = Number(st.latitude)
    const lng = Number(st.longitude)
    if (!lat || !lng) return m.tip('门店暂未配置地图坐标')
    wx.openLocation({
      latitude: lat,
      longitude: lng,
      name: st.name || '门店位置',
      address: st.address || ''
    })
  },

  chooseAddress() {
    wx.navigateTo({
      url: m.route('addresses', { choose: 1 }),
      events: {
        addressChosen: address => {
          this.setData({ selectedAddress: address })
          this.requote()
        }
      }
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

  contactStore() {
    if (this.data.sf && this.data.sf.modules && this.data.sf.modules.enableInquiries !== false) {
      return m.open('inquiry')
    }
    const phone = this.data.store && this.data.store.phone
    if (phone) wx.makePhoneCall({ phoneNumber: String(phone) })
    else m.tip(this.data.paymentNotice)
  },

  createOrder() {
    if (!this.data.paymentAvailable && (!this.data.quote || Number(this.data.quote.total || 0) > 0)) {
      return m.tip(this.data.paymentNotice)
    }
    const isPickup = this.data.deliveryMethod === 'pickup'
    if (this.data.kind !== 'pass' && !isPickup && !this.data.selectedAddress.id) return this.chooseAddress()
    if (isPickup && this.data.pickupPhone && !/^1\d{10}$/.test(String(this.data.pickupPhone).trim())) {
      return m.tip('请填写正确的 11 位自提联系电话')
    }
    if (this.data.calculating || this.data.quoteError) return
    pb.runSubmit(this, async () => {
      const order = await tradeService.createOrder(this.orderRequest())
      if (this.draft && this.draft.fromCart) tradeService.clearCheckoutDraft()
      wx.redirectTo({ url: m.route('order', { id: order.id }) })
    }, { redirect: this.currentRoute() })
  }
})
