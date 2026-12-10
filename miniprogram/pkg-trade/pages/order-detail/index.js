const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const catalogService = require('../../../services/catalog')
const tradeService = require('../../../services/trade')
const reviewService = require('../../../services/review')

const TRACK_SOURCES = {
  kuaidi100: '快递100 实时物流',
  wechat_instant: '微信即时配送实时状态',
  local_events: '门店履约时间轴'
}

function formatTraces(list) {
  return (list || []).map(ev => {
    const d = ev.time ? new Date(ev.time) : null
    const timeText = d && !Number.isNaN(d.getTime())
      ? `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')} ${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`
      : String(ev.time || '').slice(0, 16).replace('T', ' ')
    return { ...ev, timeText }
  })
}

Page({
  data: {
    options: {},
    busy: true,
    sending: false,
    error: '',
    order: null,
    store: {},
    liveTraces: [],
    displayTraces: [],
    trackSourceText: '',
    trackNotice: '',
    trackLoading: false,
    demoMode: m.config.demo,
    paymentAvailable: true,
    paymentNotice: '在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服',
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    pb.attachAppearance(this)
    this.setData({ options })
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
    return pb.currentRoute('order', this.data.options)
  },

  async load() {
    if (!m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
    }
    const id = this.data.options && this.data.options.id
    if (!id) {
      this.setData({ busy: false, error: '订单参数缺失' })
      return
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      const [rawOrder, store] = await Promise.all([
        tradeService.getOrder(id),
        catalogService.getStore().catch(() => ({}))
      ])
      const ord = m.bindOrder(rawOrder)
      if (ord.status === 'completed' && ord.kind === 'goods') {
        try {
          const statuses = await reviewService.getOrderReviewStatuses(ord.id)
          const map = {}
          for (const st of (statuses || [])) map[st.skuId] = st
          ord.items = (ord.items || []).map(it => ({
            ...it,
            canReview: !!(map[it.sku] && map[it.sku].canReview),
            canAppend: !!(map[it.sku] && map[it.sku].canAppend),
            reviewId: (map[it.sku] && map[it.sku].reviewId) || ''
          }))
        } catch {}
      }
      const payState = m.resolvePaymentState(store)
      show({
        order: ord,
        store: store || {},
        paymentAvailable: payState.paymentAvailable,
        paymentNotice: payState.paymentNotice,
        demoMode: payState.demoMode,
        displayTraces: ord.deliveryEvents || [],
        trackSourceText: '门店履约时间轴',
        trackNotice: ''
      })
      if (ord.kind === 'goods' && (ord.status === 'shipped' || ord.status === 'completed')) {
        this.fetchTrack(ord.id, false)
      }
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      show({ error: (error && error.message) || '加载订单详情失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  async fetchTrack(orderId, refresh = false) {
    if (!orderId || this.data.trackLoading) return
    this.setData({ trackLoading: true })
    try {
      const view = await tradeService.getOrderDelivery(orderId, refresh)
      if (this._unloaded) return
      const traces = view && view.liveTraces && view.liveTraces.length
        ? (view.source === 'kuaidi100' ? formatTraces(view.liveTraces) : formatTraces(view.liveTraces).reverse())
        : (this.data.order && this.data.order.deliveryEvents) || []
      this.setData({
        liveTraces: traces,
        displayTraces: traces,
        trackSourceText: TRACK_SOURCES[view.source] || '履约进度追踪',
        trackNotice: view.notice || ''
      })
      if (refresh) m.tip('轨迹已刷新')
    } catch (err) {
      if (refresh) m.tip((err && err.message) || '刷新轨迹失败')
    } finally {
      if (!this._unloaded) this.setData({ trackLoading: false })
    }
  },

  refreshTrack() {
    const ord = this.data.order
    if (!ord || !ord.id) return
    this.fetchTrack(ord.id, true)
  },

  callRider() {
    const phone = this.data.order && this.data.order.riderPhone
    if (!phone) return
    wx.makePhoneCall({ phoneNumber: String(phone) })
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

  copyText(event) {
    const text = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.text
    if (!text) return
    wx.setClipboardData({ data: String(text) })
  },

  contactStore() {
    if (this.data.sf && this.data.sf.modules && this.data.sf.modules.enableInquiries !== false) {
      return m.open('inquiry')
    }
    const phone = this.data.store && this.data.store.phone
    if (phone) wx.makePhoneCall({ phoneNumber: String(phone) })
    else m.tip(this.data.paymentNotice)
  },

  async orderAction(event) {
    const action = event.currentTarget.dataset.id
    const body = {}
    if (action === 'refund') {
      const reason = await m.confirm('申请售后', '请填写售后原因', true)
      if (!reason) return
      body.reason = reason
    }
    if (action === 'cancel' && !await m.confirm('取消订单', '确定取消这笔订单？')) return
    if (action === 'receive' && !await m.confirm('确认收货', '请确认您已收到商品。')) return
    if (action === 'pay' && !this.data.paymentAvailable && this.data.order && Number(this.data.order.total || 0) > 0) {
      return m.tip(this.data.paymentNotice)
    }
    if (action === 'pay' && this.data.demoMode && this.data.order && Number(this.data.order.total || 0) > 0 && !await m.confirm('模拟微信支付', '当前为演示环境，确认后立即完成模拟付款。')) return
    pb.runSubmit(this, async () => {
      const order = await tradeService.orderAction(this.data.order.id, action, body)
      const bound = m.bindOrder(order)
      this.setData({ order: bound, displayTraces: bound.deliveryEvents || [] })
      if (action === 'pay') m.tip('付款成功')
      if (action === 'refund') m.tip('已提交售后申请')
      if (action === 'receive') await this.load()
    }, { redirect: this.currentRoute() })
  },

  openOrderReview(e) {
    const { sku, name, label, image } = e.currentTarget.dataset
    const ord = this.data.order
    if (!ord || !ord.id || !sku) return
    m.open('reviews', {
      mode: 'compose',
      orderId: ord.id,
      skuId: sku,
      productName: name || '',
      skuLabel: label || '',
      image: image || ''
    })
  },

  openOrderAppendReview(e) {
    const { reviewId, name, label } = e.currentTarget.dataset
    if (!reviewId) return
    m.open('reviews', {
      mode: 'append',
      reviewId,
      productName: name || '',
      skuLabel: label || ''
    })
  }
})
