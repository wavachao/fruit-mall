const m = require('../../lib/mall')

const tabs = [
  { id: 'shop', name: '商城', icon: 'shop' },
  { id: 'pass', name: '特权卡', icon: 'ticket' },
  { id: 'card', name: '名片', icon: 'card' },
  { id: 'site', name: '官网', icon: 'globe' },
  { id: 'me', name: '我的', icon: 'me' }
]
const orderLinks = [
  { id: 'unpaid', name: '待付款', icon: 'wallet' },
  { id: 'paid', name: '待发货', icon: 'box' },
  { id: 'shipped', name: '待收货', icon: 'truck' },
  { id: 'after-sale', name: '退换货', icon: 'undo' }
]
const apps = [
  { id: 'flash', name: '限时抢购', icon: 'clock', bg: 'c-orange' },
  { id: 'group', name: '拼团活动', icon: 'group', bg: 'c-rose' },
  { id: 'checkin', name: '每日签到', icon: 'calendar', bg: 'c-amber' },
  { id: 'points', name: '积分商城', icon: 'star', bg: 'c-gold' },
  { id: 'coupons', name: '领券中心', icon: 'ticket', bg: 'c-mint' },
  { id: 'draw', name: '幸运大转盘', icon: 'gift', bg: 'c-purple' },
  { id: 'pass', name: '特权卡', icon: 'ticket', bg: 'c-blue' },
  { id: 'wallet', name: '我的券包', icon: 'wallet', bg: 'c-teal' },
  { id: 'prizes', name: '中奖记录', icon: 'gift', bg: 'c-pink' },
  { id: 'addresses', name: '收货地址', icon: 'location', bg: 'c-indigo' },
  { id: 'inquiry', name: '联系客服', icon: 'chat', bg: 'c-green' },
  { id: 'settings', name: '账号设置', icon: 'settings', bg: 'c-emerald' }
]
const promises = [
  { title: '产地直采', desc: '源头果园每日现摘', icon: 'shop' },
  { title: '新鲜直达', desc: '冷链保鲜当日发货', icon: 'truck' },
  { title: '坏果包赔', desc: '签收24h极速售后', icon: 'check' },
  { title: '企采定制', desc: '礼盒团购专属报价', icon: 'gift' }
]
const merchantFallback = { name: m.config.appName || '鲜果集', bossName: '门店主理人', bossTitle: '店长', contact: '门店客服', views: 411, likes: 86 }
const initialOf = name => Array.from(String(name || '').trim())[0] || '鲜'

Page({
  data: {
    tabs: m.config.catalogOnly ? tabs.filter(t => t.id !== 'pass' && t.id !== 'me') : tabs,
    orderLinks, apps, promises, tab: 'shop', categories: [], products: [], campaigns: [],
    catalogOnly: m.config.catalogOnly, merchant: merchantFallback,
    merchantInitial: initialOf(merchantFallback.name), loggedIn: m.isLoggedIn(),
    cartCount: 0, profile: {}, maskedPhone: '',
    memberCode: '800001', pass: {}, busy: true, error: '', liked: false
  },
  onLoad(options) {
    this.setData({ tab: this.data.tabs.some(t => t.id === options.tab) ? options.tab : 'shop' })
    this.load()
  },
  onShow() {
    this.refreshAccount()
    if (!this.data.busy && this.data.products.length) this.load(true)
  },
  async load(silent = false) {
    if (!silent) this.setData({ busy: true, error: '' })
    try {
      const [categories, products, merchant, pass, campaigns] = await Promise.all([
        m.request('/categories'),
        m.request('/products'),
        m.request('/store'),
        m.config.catalogOnly ? null : m.request('/benefit'),
        m.config.catalogOnly ? [] : m.request('/campaigns').catch(() => [])
      ])
      const formattedCampaigns = (campaigns || []).map(c => ({
        ...c,
        photo: m.picture(c.image),
        priceText: m.money(c.price),
        origText: m.money(c.originalPrice)
      }))
      this.setData({
        categories: categories.filter(c => c.image).map(c => ({ ...c, photo: m.picture(c.image) })),
        products: products.map(m.presentation),
        campaigns: formattedCampaigns,
        merchant: { ...merchantFallback, ...merchant },
        merchantInitial: initialOf(merchant.name || merchantFallback.name),
        pass: pass ? { ...pass, priceText: m.money(pass.price), valueText: m.money(pass.value) } : {},
        error: ''
      })
      wx.setNavigationBarTitle({ title: merchant.name || merchantFallback.name })
    } catch (error) {
      if (!silent) this.setData({ error: error.message })
    } finally {
      if (!silent) this.setData({ busy: false })
    }
  },
  async refreshAccount() {
    if (m.config.catalogOnly) return
    if (!m.isLoggedIn()) {
      this.setData({ loggedIn: false, profile: {}, maskedPhone: '', usableCoupons: 0, cartCount: 0, passBalance: '', passExpiry: '', checked: false })
      return
    }
    try {
      const profile = await m.account('/me')
      this.setData({
        loggedIn: true,
        profile,
        maskedPhone: m.maskPhone(profile.phone),
        memberCode: (profile.id || '800001').replace(/[^0-9a-f]/gi, '').slice(-6).toUpperCase() || '800001',
        usableCoupons: (profile.coupons || []).filter(c => !c.used).length,
        cartCount: (profile.cart || []).reduce((count, line) => count + line.qty, 0),
        passBalance: profile.pass ? m.money(profile.pass.balance) : '',
        passExpiry: profile.pass ? m.date(profile.pass.expiresAt) : '',
        checked: profile.checkIn === m.today()
      })
    } catch (error) {
      if (error.authRequired) {
        this.setData({ loggedIn: false, profile: {}, maskedPhone: '', cartCount: 0 })
      } else if (this.data.tab === 'me' || this.data.tab === 'pass') {
        m.tip(error.message)
      }
    }
  },
  switchTab(event) {
    const tab = event.currentTarget.dataset.id
    this.setData({ tab })
    wx.pageScrollTo({ scrollTop: 0, duration: 0 })
    if (tab === 'me' || tab === 'pass') this.refreshAccount()
  },
  go(event) {
    const { mode, id } = event.currentTarget.dataset
    if (mode === 'passTab') {
      this.setData({ tab: 'pass' })
      wx.pageScrollTo({ scrollTop: 0, duration: 0 })
      this.refreshAccount()
    } else if (mode === 'shopTab') {
      this.setData({ tab: 'shop' })
      wx.pageScrollTo({ scrollTop: 0, duration: 0 })
    } else m.open(mode, id ? { id } : {})
  },
  openCampaign(event) {
    const { kind } = event.currentTarget.dataset
    m.open(kind === 'group' ? 'group' : 'flash')
  },
  async quickAdd(event) {
    const { sku, name } = event.detail || {}
    if (!sku) return
    if (!m.requireLogin()) return
    try {
      await m.account('/cart/' + sku, 'PUT', { delta: 1 })
      await this.refreshAccount()
      m.tip('已加入购物车：' + (name || '商品'))
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
  },
  filter(event) {
    m.open('catalog', { category: event.currentTarget.dataset.id || '' })
  },
  orders(event) {
    if (!m.requireLogin()) return
    m.open('orders', { status: event.currentTarget.dataset.id || '' })
  },
  openLogin() {
    m.open('login')
  },
  async openMerchantWorkbench() {
    if (this.data.profile && this.data.profile.isMerchant && !m.getAdminToken()) {
      try { await m.merchantSSO() } catch {}
    }
    m.open('merchant')
  },
  async checkIn() {
    if (!m.requireLogin()) return
    try {
      const previous = this.data.checked
      await m.account('/check-in', 'POST', {})
      await this.refreshAccount()
      m.tip(previous ? '今天已经签到' : '签到成功，获得 10 积分')
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
  },
  async likeCard() {
    if (this.data.liked) return m.tip('已经点赞过啦')
    try {
      const res = await m.request('/store/like', 'POST', {})
      this.setData({ liked: true, 'merchant.likes': res.likes })
      m.tip('感谢点赞支持')
    } catch (error) { m.tip(error.message) }
  },
  call() {
    if (this.data.merchant.phone) wx.makePhoneCall({ phoneNumber: this.data.merchant.phone })
    else m.open('inquiry')
  },
  copyAddress() {
    const { address } = this.data.merchant
    if (address) wx.setClipboardData({ data: address })
    else m.tip('门店地址待商家配置')
  },
  copyWeChat() {
    const { wechat } = this.data.merchant
    if (wechat) wx.setClipboardData({ data: wechat })
    else m.open('inquiry')
  },
  saveContact() {
    const merchant = this.data.merchant
    if (!merchant.phone) return m.tip('门店电话待配置，请先在线留言')
    wx.addPhoneContact({
      firstName: merchant.bossName || merchant.contact,
      organization: merchant.name,
      mobilePhoneNumber: merchant.phone,
      addressStreet: merchant.address
    })
  },
  map() {
    const { latitude, longitude, name, address } = this.data.merchant
    if (!latitude || !longitude || !Number.isFinite(+latitude) || !Number.isFinite(+longitude)) return this.copyAddress()
    wx.openLocation({ latitude: +latitude, longitude: +longitude, name, address })
  },
  async follow() {
    if (!m.requireLogin()) return
    try {
      await m.account('/me', 'PUT', { follow: !this.data.profile.follow })
      await this.refreshAccount()
      m.tip(this.data.profile.follow ? '已关注门店' : '已取消关注')
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
  },
  onShareAppMessage(event) {
    const tab = event.target && event.target.dataset.tab || this.data.tab
    return {
      title: this.data.merchant.name + (tab === 'card' ? ' · 门店名片' : ' · 当季鲜果直采'),
      path: '/pages/home/index?tab=' + tab
    }
  },
  async onPullDownRefresh() {
    await Promise.all([this.load(), this.refreshAccount()])
    wx.stopPullDownRefresh()
  }
})
