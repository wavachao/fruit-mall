const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const tradeService = require('../../../services/trade')
const reviewService = require('../../../services/review')

Page({
  data: {
    options: {},
    busy: true,
    sending: false,
    error: '',
    order: null,
    demo: m.config.demo,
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
      const ord = m.bindOrder(await tradeService.getOrder(id))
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
      show({ order: ord })
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      show({ error: (error && error.message) || '加载订单详情失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  copyText(event) {
    const text = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.text
    if (!text) return
    wx.setClipboardData({ data: String(text) })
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
    if (action === 'pay' && this.data.demo && !await m.confirm('模拟微信支付', '当前为演示环境，确认后立即完成模拟付款。')) return
    pb.runSubmit(this, async () => {
      const order = await tradeService.orderAction(this.data.order.id, action, body)
      this.setData({ order: m.bindOrder(order) })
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
