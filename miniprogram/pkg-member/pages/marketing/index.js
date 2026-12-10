const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const catalogService = require('../../../services/catalog')
const authService = require('../../../services/auth')
const tradeService = require('../../../services/trade')

const TITLES = {
  flash: '限时抢购',
  group: '超值拼团'
}

Page({
  data: {
    mode: 'flash',
    options: {},
    busy: true,
    sending: false,
    error: '',
    profile: {},
    campaigns: [],
    groups: [],
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    pb.attachAppearance(this)
    const mode = options.mode === 'group' ? 'group' : 'flash'
    this.setData({ mode, options })
    wx.setNavigationBarTitle({ title: TITLES[mode] })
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
    return pb.currentRoute(this.data.mode, this.data.options)
  },

  async load() {
    const { mode } = this.data
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      if (mode === 'flash') {
        const campaigns = await catalogService.listCampaigns('flash')
        show({
          campaigns: (campaigns || []).map(c => {
            const savedCents = Math.max(0, Number(c.originalPrice || 0) - Number(c.price || 0))
            const promoTag = c.badge || (savedCents > 0 ? ('立省 ¥' + m.money(savedCents)) : '限时秒杀')
            return {
              ...c,
              photo: m.picture(c.image),
              priceText: m.money(c.price),
              origText: m.money(c.originalPrice),
              savedCents,
              savedText: m.money(savedCents),
              promoTag,
              endsText: c.endsAt ? String(c.endsAt).slice(0, 16).replace('T', ' ') : ''
            }
          })
        })
      } else {
        const [campaigns, groups, me] = await Promise.all([
          catalogService.listCampaigns('group'),
          catalogService.listGroups(),
          m.isLoggedIn() ? authService.getProfile().catch(() => null) : Promise.resolve(null)
        ])
        const myId = (me && me.id) || ''
        show({
          profile: me ? m.bindProfile(me) : {},
          campaigns: (campaigns || []).map(c => ({
            ...c,
            photo: m.picture(c.image),
            priceText: m.money(c.price),
            origText: m.money(c.originalPrice)
          })),
          groups: (groups || []).map(g => ({
            ...g,
            photo: m.picture(g.image),
            priceText: m.money(g.price),
            remaining: Math.max(0, g.targetSize - (g.members || []).length),
            joinedByMe: !!(myId && Array.isArray(g.memberIds) && g.memberIds.includes(myId))
          }))
        })
      }
    } catch (error) {
      show({ error: (error && error.message) || '加载失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  go(event) {
    const { mode, id, campaign } = event.currentTarget.dataset
    if (!mode) return
    const params = {}
    if (id) params.id = id
    if (campaign) params.campaign = campaign
    m.open(mode, params)
  },

  home() {
    wx.reLaunch({ url: '/pages/home/index' })
  },

  buyCampaign(event) {
    if (!m.requireLogin(this.currentRoute())) return
    const { sku, campaign } = event.currentTarget.dataset
    m.open('checkout', { sku, qty: 1, campaign })
  },

  startGroup(event) {
    if (!m.requireLogin(this.currentRoute())) return
    const { id, sku } = event.currentTarget.dataset
    pb.runSubmit(this, async () => {
      await tradeService.startGroup(id)
      m.tip('开团成功，去锁定团购价')
      m.open('checkout', { sku, qty: 1, campaign: id })
    }, { redirect: this.currentRoute() })
  },

  joinGroup(event) {
    if (!m.requireLogin(this.currentRoute())) return
    const { id, sku, campaign } = event.currentTarget.dataset
    pb.runSubmit(this, async () => {
      const g = await tradeService.joinGroup(id)
      m.tip(g.status === 'completed' ? '拼团已成团！' : '参团成功')
      m.open('checkout', { sku, qty: 1, campaign })
    }, { redirect: this.currentRoute() })
  },

  onShareAppMessage() {
    return {
      title: (m.config.appName || '精选商城') + ' · ' + (TITLES[this.data.mode] || '限时特惠'),
      path: m.route(this.data.mode)
    }
  }
})
