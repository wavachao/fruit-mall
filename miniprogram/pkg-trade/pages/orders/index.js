const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const deliveryHelper = require('../../../lib/delivery')
const catalogService = require('../../../services/catalog')
const tradeService = require('../../../services/trade')

const states = [
  { id: '', name: '全部' },
  { id: 'unpaid', name: '待付款' },
  { id: 'paid', name: '待发货' },
  { id: 'shipped', name: '待收货' },
  { id: 'after-sale', name: '售后/退款' }
]

Page({
  data: {
    states,
    options: {},
    status: '',
    busy: true,
    error: '',
    items: [],
    emptyShippingTip: deliveryHelper.buildEmptyShippingTip(null),
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    pb.attachAppearance(this)
    this.setData({ options, status: options.status || '' })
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
    return pb.currentRoute('orders', { status: this.data.status })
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
      const [items, store] = await Promise.all([
        tradeService.listOrders(this.data.status),
        catalogService.getStore().catch(() => ({}))
      ])
      show({
        items: (items || []).map(m.bindOrder),
        emptyShippingTip: deliveryHelper.buildEmptyShippingTip(store && store.deliveryConfig, this.data.sf)
      })
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      show({ error: (error && error.message) || '加载订单失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  orderTab(event) {
    this.setData({ status: event.currentTarget.dataset.id })
    this.load()
  },

  resetOrdersFilter() {
    this.setData({ status: '' })
    this.load()
  },

  go(event) {
    const { mode, id } = event.currentTarget.dataset
    if (!mode) return
    m.open(mode, id ? { id } : {})
  },

  home() {
    wx.reLaunch({ url: '/pages/home/index' })
  }
})
