const m = require('../../lib/mall')
const pb = require('../../lib/page-base')
const deliveryHelper = require('../../lib/delivery')
const catalogService = require('../../services/catalog')
const tradeService = require('../../services/trade')

Page({
  data: {
    busy: true,
    sending: false,
    error: '',
    items: [],
    selected: {},
    allSelected: false,
    selectedCount: 0,
    selectedPieceCount: 0,
    selectedTotal: '0.00',
    deliveryConfig: {},
    store: {},
    paymentAvailable: true,
    paymentNotice: '在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服',
    showShipBar: false,
    freeShipBarText: '',
    freeShipReady: false,
    freeShipPercent: 0,
    freeShipJustReady: false,
    cartShipSub: '请选择结算商品',
    emptyShippingTip: deliveryHelper.buildEmptyShippingTip(null),
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad() {
    pb.initTimers(this)
    this._seenCartSkus = {}
    this.cartLoaded = false
    pb.attachAppearance(this)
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

  cartState(items, selected, deliveryConfig) {
    const cfg = deliveryConfig !== undefined ? deliveryConfig : this.data.deliveryConfig
    const active = items.filter(item => selected[item.sku])
    const selectedPieceCount = active.reduce((sum, item) => sum + Number(item.qty || 0), 0)
    const totalCents = active.reduce((sum, item) => sum + item.price * item.qty, 0)
    const ship = deliveryHelper.buildCartShippingState(cfg, totalCents, selectedPieceCount)
    return {
      items,
      selected,
      allSelected: !!items.length && active.length === items.length,
      selectedCount: active.length,
      selectedPieceCount,
      selectedTotal: m.money(totalCents),
      showShipBar: ship.showBar,
      freeShipBarText: ship.barText,
      freeShipReady: ship.ready,
      freeShipPercent: ship.percent,
      cartShipSub: ship.bottomSub
    }
  },

  applyCartState(items, selected) {
    const wasReady = !!this.data.freeShipReady
    const next = this.cartState(items, selected)
    if (!wasReady && next.freeShipReady) {
      pb.clearTimer(this, this._shipReadyTimer)
      pb.haptic('light')
      this.setData({ ...next, freeShipJustReady: true })
      this._shipReadyTimer = pb.schedule(this, () => {
        this.setData({ freeShipJustReady: false })
      }, 680)
    } else if (!next.freeShipReady && this.data.freeShipJustReady) {
      this.setData({ ...next, freeShipJustReady: false })
    } else {
      this.setData(next)
    }
  },

  async load() {
    if (!m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login', { redirect: m.route('cart') }) })
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      const [rawItems, store] = await Promise.all([
        tradeService.getCart(),
        catalogService.getStore().catch(() => ({}))
      ])
      const items = (rawItems || []).map(m.bindLine)
      const deliveryConfig = (store && store.deliveryConfig) || {}
      const payState = m.resolvePaymentState(store)
      const emptyShippingTip = deliveryHelper.buildEmptyShippingTip(deliveryConfig, this.data.sf)
      const seen = this._seenCartSkus || {}
      const selected = this.cartLoaded ? { ...this.data.selected } : {}
      for (const item of items) {
        if (!this.cartLoaded || !seen[item.sku]) {
          selected[item.sku] = true
        }
        seen[item.sku] = true
      }
      this._seenCartSkus = seen
      this.cartLoaded = true
      show({
        store: store || {},
        deliveryConfig,
        paymentAvailable: payState.paymentAvailable,
        paymentNotice: payState.paymentNotice,
        emptyShippingTip,
        ...this.cartState(items, selected, deliveryConfig)
      })
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: m.route('cart') }) })
      }
      show({ error: (error && error.message) || '加载购物车失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  home() {
    wx.reLaunch({ url: '/pages/home/index' })
  },

  contactStore() {
    if (this.data.sf && this.data.sf.modules && this.data.sf.modules.enableInquiries !== false) {
      return m.open('inquiry')
    }
    const phone = this.data.store && this.data.store.phone
    if (phone) wx.makePhoneCall({ phoneNumber: String(phone) })
    else m.tip(this.data.paymentNotice)
  },

  openCartProduct(event) {
    const id = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.id
    if (id) m.open('product', { id })
  },

  toggleLine(event) {
    const id = event.currentTarget.dataset.id
    const selected = { ...this.data.selected, [id]: !this.data.selected[id] }
    this.applyCartState(this.data.items, selected)
  },

  toggleAll() {
    const selected = {}
    for (const item of this.data.items) selected[item.sku] = !this.data.allSelected
    this.applyCartState(this.data.items, selected)
  },

  async editCart(event) {
    const { id, delta } = event.currentTarget.dataset
    const item = this.data.items.find(i => i.sku === id)
    if (!item) return
    const qty = Number(delta) === 0 ? 0 : item.qty + Number(delta)
    if (qty <= 0 && !await m.confirm('移除商品', '从购物车移除此规格？')) return
    pb.runSubmit(this, async () => {
      const items = (await tradeService.updateCartItem(id, { qty })).map(m.bindLine)
      const selected = { ...this.data.selected }
      if (qty <= 0) {
        delete selected[id]
        if (this._seenCartSkus) delete this._seenCartSkus[id]
      }
      this.applyCartState(items, selected)
    }, { redirect: m.route('cart') })
  },

  checkoutCart() {
    const active = this.data.items.filter(i => this.data.selected[i.sku])
    if (!active.length) return m.tip('请选择要结算的商品')
    const overStock = active.find(i => i.qty > i.stock)
    if (overStock) {
      return m.tip(overStock.stock > 0
        ? ('「' + overStock.name + '」库存仅剩 ' + overStock.stock + ' 件，请调整数量')
        : ('「' + overStock.name + '」已售罄，请取消勾选或移除'))
    }
    const items = active.map(i => ({ sku: i.sku, qty: i.qty }))
    tradeService.setCheckoutDraft({ kind: 'goods', items, fromCart: true })
    m.open('checkout')
  }
})
