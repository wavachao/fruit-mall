const m = require('../../lib/mall')
const deliveryHelper = require('../../lib/delivery')

const tabs = [
  { id: 'shop', name: '商城', icon: 'shop' },
  { id: 'pass', name: '特权卡', icon: 'ticket' },
  { id: 'card', name: '名片', icon: 'card' },
  { id: 'site', name: '官网', icon: 'globe' },
  { id: 'me', name: '我的', icon: 'me' }
]
const orderLinks = [
  { id: 'unpaid', name: '待付款', icon: 'wallet', count: 0 },
  { id: 'paid', name: '待发货', icon: 'box', count: 0 },
  { id: 'shipped', name: '待收货', icon: 'truck', count: 0 },
  { id: 'after-sale', name: '退换货', icon: 'undo', count: 0 }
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

function haptic(type = 'light') {
  try {
    if (typeof wx.vibrateShort === 'function') wx.vibrateShort({ type, fail: () => {} })
  } catch {}
}

function getWindowMetrics() {
  try {
    if (typeof wx.getWindowInfo === 'function') {
      const info = wx.getWindowInfo()
      if (info && info.windowWidth) return info
    }
  } catch {}
  try {
    if (typeof wx.getSystemInfoSync === 'function') {
      const info = wx.getSystemInfoSync()
      if (info && info.windowWidth) return info
    }
  } catch {}
  return { windowWidth: 375, windowHeight: 667 }
}

Page({
  data: {
    tabs: m.config.catalogOnly ? tabs.filter(t => t.id !== 'pass' && t.id !== 'me') : tabs,
    orderLinks, apps, promises, tab: 'shop', activeTabIndex: 0,
    categories: [], products: [], campaigns: [],
    catalogOnly: m.config.catalogOnly, merchant: merchantFallback,
    defaultNotice: deliveryHelper.buildDefaultNotice(null, m.config.catalogOnly),
    merchantInitial: initialOf(merchantFallback.name), loggedIn: m.isLoggedIn(),
    cartCount: 0, usableCoupons: 0, historyCount: 0, favoritesCount: 0, profile: {}, maskedPhone: '',
    memberCode: '800001', pass: {}, passBalance: '', passExpiry: '', passActive: false,
    checked: false, busy: true, error: '', liked: false,
    siteCategoriesText: '时令水果 · 南北干货 · 湖南特产 · 鲜果礼盒',
    showFloatTools: false,
    themeClass: 'theme-light', glassClass: 'glass-on',
    // Motion & micro-interaction state
    flyOrbs: [], cartBump: false, likePop: false,
    fxToast: '', fxToastKey: 0
  },
  schedule(fn, delay) {
    if (!this._timers) this._timers = new Set()
    const id = setTimeout(() => {
      if (this._timers) this._timers.delete(id)
      if (!this._unloaded) fn()
    }, delay)
    this._timers.add(id)
    return id
  },
  clearTimer(id) {
    if (!id) return
    clearTimeout(id)
    if (this._timers) this._timers.delete(id)
  },
  tabIndexOf(tabId) {
    const idx = (this.data.tabs || []).findIndex(t => t.id === tabId)
    return idx >= 0 ? idx : 0
  },
  applyAppearance(ap) {
    const app = getApp()
    const info = ap || (app && app.getAppearance ? app.getAppearance() : { themeClass: 'theme-light', glassClass: 'glass-on' })
    this.setData({ themeClass: info.themeClass, glassClass: info.glassClass })
    if (app && app.syncNavBar) app.syncNavBar('home', this.data.tab)
  },
  onLoad(options) {
    this._unloaded = false
    this._timers = new Set()
    this._orbSeq = 0
    this._cartLines = []
    this._rawProducts = []
    const tab = this.data.tabs.some(t => t.id === options.tab) ? options.tab : 'shop'
    this.setData({ tab, activeTabIndex: this.tabIndexOf(tab) })
    const app = getApp()
    if (app && app.getAppearance) {
      this.applyAppearance(app.getAppearance())
      this._unsubAppearance = app.subscribeAppearance(ap => this.applyAppearance(ap))
    }
    this.load()
  },
  onShow() {
    this.applyAppearance()
    this.refreshAccount()
    if (!this.data.busy && this.data.products.length) this.load(true)
  },
  onUnload() {
    this._unloaded = true
    if (this._timers) {
      this._timers.forEach(id => clearTimeout(id))
      this._timers.clear()
    }
    if (this._unsubAppearance) {
      this._unsubAppearance()
      this._unsubAppearance = null
    }
  },
  bumpCart() {
    this.clearTimer(this._cartBumpTimer)
    this.clearTimer(this._cartBumpKickTimer)
    haptic('light')
    const trigger = () => {
      this.setData({ cartBump: true })
      this._cartBumpTimer = this.schedule(() => {
        this.setData({ cartBump: false })
      }, 440)
    }
    if (this.data.cartBump) {
      this.setData({ cartBump: false })
      this._cartBumpKickTimer = this.schedule(trigger, 20)
    } else {
      trigger()
    }
  },
  launchFlyOrb(startX, startY) {
    if (this.data.glassClass === 'glass-off') {
      this.bumpCart()
      return
    }
    const win = getWindowMetrics()
    const sx = typeof startX === 'number' && Number.isFinite(startX) ? startX : win.windowWidth * 0.5
    const sy = typeof startY === 'number' && Number.isFinite(startY) ? startY : win.windowHeight * 0.55
    const query = wx.createSelectorQuery().in(this)
    query.select('.cart-chip').boundingClientRect()
    query.select('.float-cart-btn').boundingClientRect()
    query.exec(rects => {
      if (this._unloaded) return
      const chip = rects && rects[0]
      const fab = rects && rects[1]
      let target = null
      if (chip && chip.width > 0 && chip.top >= 0 && chip.top < 200) {
        target = chip
      } else if (fab && fab.width > 0) {
        target = fab
      } else if (chip && chip.width > 0) {
        target = chip
      }
      const tx = target ? (target.left + target.width / 2) : (win.windowWidth - 34)
      const ty = target ? (target.top + target.height / 2) : (win.windowHeight - 120)
      const orbId = ++this._orbSeq
      const orb = {
        id: orbId,
        sx: Math.round(sx),
        sy: Math.round(sy),
        dx: Math.round(tx - sx),
        dy: Math.round(ty - sy),
        active: false
      }
      const next = (this.data.flyOrbs || []).slice(-7).concat(orb)
      this.setData({ flyOrbs: next }, () => {
        this.schedule(() => {
          const list = this.data.flyOrbs || []
          const idx = list.findIndex(o => o.id === orbId)
          if (idx >= 0) this.setData({ ['flyOrbs[' + idx + '].active']: true })
          this.schedule(() => this.bumpCart(), 510)
          this.schedule(() => {
            const cur = this.data.flyOrbs || []
            if (cur.some(o => o.id === orbId)) {
              this.setData({ flyOrbs: cur.filter(o => o.id !== orbId) })
            }
          }, 560)
        }, 24)
      })
    })
  },
  showFxToast(text) {
    this.clearTimer(this._fxToastTimer)
    this.clearTimer(this._fxToastKickTimer)
    haptic('medium')
    const key = (this.data.fxToastKey || 0) + 1
    const show = () => {
      this.setData({ fxToast: text, fxToastKey: key })
      this._fxToastTimer = this.schedule(() => {
        this.setData({ fxToast: '' })
      }, 1350)
    }
    if (this.data.fxToast) {
      this.setData({ fxToast: '' })
      this._fxToastKickTimer = this.schedule(show, 24)
    } else {
      show()
    }
  },
  onPageScroll(e) {
    if (this.data.tab !== 'shop') return
    const shouldShow = !!(e && e.scrollTop > 180)
    if (shouldShow !== this.data.showFloatTools) {
      this.setData({ showFloatTools: shouldShow })
    }
  },
  buildOrderLinks(counts) {
    const c = counts || {}
    return orderLinks.map(link => {
      let count = 0
      if (link.id === 'unpaid') count = Number(c.unpaid || 0)
      else if (link.id === 'paid') count = Number(c.paid || 0)
      else if (link.id === 'shipped') count = Number(c.shipped || 0)
      else if (link.id === 'after-sale') count = Number(c.refunding || c.afterSale || 0)
      return { ...link, count }
    })
  },
  reload() {
    this.load(false)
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
      this._rawProducts = products.map(m.presentation)
      const catNames = (categories || []).map(c => c.name).filter(Boolean)
      const siteCategoriesText = catNames.length ? catNames.join(' · ') : '时令水果 · 南北干货 · 湖南特产 · 鲜果礼盒'
      this.setData({
        categories: categories.filter(c => c.image).map(c => ({ ...c, photo: m.picture(c.image) })),
        products: m.attachCartState(this._rawProducts, this._cartLines || []),
        campaigns: formattedCampaigns,
        merchant: { ...merchantFallback, ...merchant },
        defaultNotice: deliveryHelper.buildDefaultNotice(merchant && merchant.deliveryConfig, m.config.catalogOnly),
        merchantInitial: initialOf(merchant.name || merchantFallback.name),
        siteCategoriesText,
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
    const cleared = {
      loggedIn: false, profile: {}, maskedPhone: '', usableCoupons: 0,
      historyCount: 0, favoritesCount: 0, orderLinks: this.buildOrderLinks({}),
      cartCount: 0, passBalance: '', passExpiry: '', passActive: false, checked: false
    }
    if (!m.isLoggedIn()) {
      this._cartLines = []
      const patch = this._rawProducts && this._rawProducts.length
        ? { ...cleared, products: m.attachCartState(this._rawProducts, []) }
        : cleared
      this.setData(patch)
      return
    }
    try {
      const profile = await m.account('/me')
      const passActive = !!(profile.pass && (!profile.pass.expiresAt || new Date(profile.pass.expiresAt).getTime() > Date.now()))
      this._cartLines = Array.isArray(profile.cartItems) ? profile.cartItems : (profile.cart || [])
      const patch = {
        loggedIn: true,
        profile,
        maskedPhone: m.maskPhone(profile.phone),
        memberCode: (profile.id || '800001').replace(/[^0-9a-f]/gi, '').slice(-6).toUpperCase() || '800001',
        usableCoupons: (profile.coupons || []).filter(c => !c.used).length,
        historyCount: (profile.history || []).length,
        favoritesCount: (profile.favorites || []).length,
        orderLinks: this.buildOrderLinks(profile.orderCounts),
        cartCount: this._cartLines.reduce((count, line) => count + Number(line.qty || 0), 0),
        passActive,
        passBalance: passActive ? m.money(profile.pass.balance) : '',
        passExpiry: passActive ? m.date(profile.pass.expiresAt) : '',
        checked: profile.checkIn === m.today()
      }
      if (this._rawProducts && this._rawProducts.length) {
        patch.products = m.attachCartState(this._rawProducts, this._cartLines)
      }
      this.setData(patch)
    } catch (error) {
      if (error.authRequired) {
        this._cartLines = []
        const patch = this._rawProducts && this._rawProducts.length
          ? { ...cleared, products: m.attachCartState(this._rawProducts, []) }
          : cleared
        this.setData(patch)
      } else if (this.data.tab === 'me' || this.data.tab === 'pass') {
        m.tip(error.message)
      }
    }
  },
  switchTab(event) {
    const tab = event.currentTarget.dataset.id
    if (tab !== this.data.tab) haptic('light')
    this.setData({ tab, activeTabIndex: this.tabIndexOf(tab), showFloatTools: false })
    const app = getApp()
    if (app && app.syncNavBar) app.syncNavBar('home', tab)
    wx.pageScrollTo({ scrollTop: 0, duration: 0 })
    if (tab === 'me' || tab === 'pass') this.refreshAccount()
  },
  go(event) {
    const { mode, id } = event.currentTarget.dataset
    const app = getApp()
    if (mode === 'passTab') {
      haptic('light')
      this.setData({ tab: 'pass', activeTabIndex: this.tabIndexOf('pass'), showFloatTools: false })
      if (app && app.syncNavBar) app.syncNavBar('home', 'pass')
      wx.pageScrollTo({ scrollTop: 0, duration: 0 })
      this.refreshAccount()
    } else if (mode === 'shopTab') {
      haptic('light')
      this.setData({ tab: 'shop', activeTabIndex: this.tabIndexOf('shop'), showFloatTools: false })
      if (app && app.syncNavBar) app.syncNavBar('home', 'shop')
      wx.pageScrollTo({ scrollTop: 0, duration: 0 })
    } else m.open(mode, id ? { id } : {})
  },
  openCampaign(event) {
    const { kind } = event.currentTarget.dataset
    m.open(kind === 'group' ? 'group' : 'flash')
  },
  async quickAdd(event) {
    const { sku, name, x, y } = event.detail || {}
    if (!sku) return
    if (!m.requireLogin()) return
    try {
      const lines = await m.account('/cart/' + sku, 'PUT', { delta: 1 })
      if (Array.isArray(lines)) {
        this._cartLines = lines
        this.setData({
          cartCount: lines.reduce((count, line) => count + Number(line.qty || 0), 0),
          products: m.attachCartState(this._rawProducts && this._rawProducts.length ? this._rawProducts : this.data.products, this._cartLines)
        })
      } else {
        await this.refreshAccount()
      }
      this.launchFlyOrb(x, y)
      m.tip('已加入购物车：' + (name || '商品'))
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
  },
  async quickSub(event) {
    const { sku, multiSkuInCart } = event.detail || {}
    if (!sku) return
    if (!m.requireLogin()) return
    if (multiSkuInCart) {
      const goCart = await m.confirm('多规格商品', '该商品有多个规格在购物车中，前往购物车调整？')
      if (goCart) m.open('cart')
      return
    }
    try {
      const lines = await m.account('/cart/' + sku, 'PUT', { delta: -1 })
      haptic('light')
      if (Array.isArray(lines)) {
        this._cartLines = lines
        this.setData({
          cartCount: lines.reduce((count, line) => count + Number(line.qty || 0), 0),
          products: m.attachCartState(this._rawProducts && this._rawProducts.length ? this._rawProducts : this.data.products, this._cartLines)
        })
      } else {
        await this.refreshAccount()
      }
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
  },
  filter(event) {
    const { id, focus } = (event && event.currentTarget && event.currentTarget.dataset) || {}
    const params = { category: id || '' }
    if (focus === '1') params.focus = '1'
    m.open('catalog', params)
  },
  orders(event) {
    const status = event.currentTarget.dataset.id || ''
    if (!m.requireLogin(m.route('orders', { status }))) return
    m.open('orders', { status })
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
      if (previous) {
        m.tip('今天已经签到')
      } else {
        this.showFxToast('+10 积分 ✨')
      }
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
  },
  async likeCard() {
    if (this.data.liked) return m.tip('已经点赞过啦')
    try {
      const res = await m.request('/store/like', 'POST', {})
      this.clearTimer(this._likePopTimer)
      haptic('light')
      this.setData({ liked: true, likePop: true, 'merchant.likes': res.likes })
      this._likePopTimer = this.schedule(() => {
        this.setData({ likePop: false })
      }, 650)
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
  openMyReviews() {
    if (!m.requireLogin()) return
    wx.navigateTo({ url: '/pages/reviews/index?mode=mine' })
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
