const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const authService = require('../../../services/auth')
const catalogService = require('../../../services/catalog')
const tradeService = require('../../../services/trade')

const TITLES = {
  checkin: '每日签到',
  draw: '幸运大转盘',
  pass: '特权卡详情',
  points: '积分商城',
  coupons: '领券中心',
  wallet: '我的券包',
  prizes: '中奖记录',
  favorites: '我的收藏',
  history: '浏览足迹',
  follow: '我的关注'
}

const drawSlots = [
  { title: '10 积分', sub: '每日幸运奖' },
  { title: '满59减5', sub: '新人礼券' },
  { title: '20 积分', sub: '会员福利' },
  { title: '满99减10', sub: '全场满减' },
  { title: '30 积分', sub: '超级好运' },
  { title: '满59减5', sub: '会员专享券' }
]
const DRAW_ORDER = [0, 1, 2, 5, 4, 3]

function resolveDrawSlot(res) {
  if (res && typeof res.slot === 'number' && res.slot >= 0 && res.slot < 6) return res.slot
  if (res && res.prize && typeof res.prize.slot === 'number' && res.prize.slot >= 0 && res.prize.slot < 6) return res.prize.slot
  const title = String((res && (res.title || (res.prize && res.prize.title))) || '')
  if (title.includes('30')) return 4
  if (title.includes('20')) return 2
  if (title.includes('99') || title.includes('减10')) return 3
  if (title.includes('会员专享')) return 5
  if (title.includes('59') || title.includes('新人')) return 1
  return 0
}

Page({
  data: {
    titles: TITLES,
    drawSlots,
    mode: 'checkin',
    options: {},
    busy: true,
    sending: false,
    error: '',
    profile: {},
    pass: {},
    store: {},
    paymentAvailable: true,
    paymentNotice: '在线微信支付尚未开通，暂不支持线上付款，如需购买请联系门店客服',
    luckyDrawAvailable: true,
    luckyDrawNotice: '当前暂未开放幸运抽奖活动',
    rewards: [],
    items: [],
    cartCount: 0,
    catalogOnly: m.config.catalogOnly,
    themeClass: 'theme-light',
    glassClass: 'glass-on',
    flyOrbs: [],
    cartBump: false,
    drawActiveIndex: -1,
    drawWinIndex: -1,
    drawSpinning: false,
    fxToast: '',
    fxToastKey: 0
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    this._cartLines = []
    this._rawGridItems = []
    pb.attachAppearance(this)
    const mode = TITLES[options.mode] ? options.mode : 'checkin'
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

  formatRewards(rewards, profile, mode) {
    const myCoupons = (profile && profile.coupons) || []
    const claimedIds = myCoupons.map(c => c.id)
    const usedIds = myCoupons.filter(c => c.used).map(c => c.id)
    const points = Number((profile && profile.points) || 0)
    return (rewards || [])
      .filter(c => mode !== 'points' || c.points > 0)
      .map(c => ({
        ...c,
        amountText: m.money(c.amount),
        minimumText: m.money(c.minimum),
        claimed: claimedIds.includes(c.id),
        used: usedIds.includes(c.id),
        insufficientPoints: mode === 'points' && Number(c.points || 0) > points
      }))
  },

  async load() {
    const { mode } = this.data
    if (!m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      switch (mode) {
        case 'favorites':
        case 'history': {
          const [profile, products] = await Promise.all([authService.getProfile(), catalogService.listProducts()])
          const list = mode === 'history' ? profile.history : profile.favorites
          this._cartLines = Array.isArray(profile.cartItems) ? profile.cartItems : (profile.cart || [])
          this._rawGridItems = (list || []).map(id => (products || []).find(p => p.id === id)).filter(Boolean).map(m.presentation)
          show({
            items: m.attachCartState(this._rawGridItems, this._cartLines),
            cartCount: this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
          })
          break
        }
        case 'checkin':
        case 'wallet':
        case 'prizes':
          show({ profile: m.bindProfile(await authService.getProfile()) })
          break
        case 'draw': {
          const [profile, store] = await Promise.all([
            authService.getProfile(),
            catalogService.getStore().catch(() => ({}))
          ])
          const drawState = m.resolveLuckyDrawState(store, this.data.sf)
          show({
            profile: m.bindProfile(profile),
            store: store || {},
            luckyDrawAvailable: drawState.luckyDrawAvailable,
            luckyDrawNotice: drawState.luckyDrawNotice
          })
          break
        }
        case 'points':
        case 'coupons': {
          const [profile, rewards] = await Promise.all([authService.getProfile(), authService.listCoupons()])
          show({
            profile: m.bindProfile(profile),
            rewards: this.formatRewards(rewards, profile, mode)
          })
          break
        }
        case 'pass': {
          const [profile, pass, store] = await Promise.all([
            authService.getProfile(),
            authService.getBenefitPass(),
            catalogService.getStore().catch(() => ({}))
          ])
          const payState = m.resolvePaymentState(store)
          show({
            profile: m.bindProfile(profile),
            store: store || {},
            paymentAvailable: payState.paymentAvailable,
            paymentNotice: payState.paymentNotice,
            pass: pass ? { ...pass, priceText: m.money(pass.price), valueText: m.money(pass.value) } : {}
          })
          break
        }
        case 'follow': {
          const [profile, store] = await Promise.all([authService.getProfile(), catalogService.getStore()])
          show({ profile, store })
          break
        }
      }
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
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

  goShop() { m.open('catalog') },
  goCard() { wx.reLaunch({ url: '/pages/home/index?tab=card' }) },
  home() { wx.reLaunch({ url: '/pages/home/index' }) },

  contactStore() {
    if (this.data.sf && this.data.sf.modules && this.data.sf.modules.enableInquiries !== false) {
      return m.open('inquiry')
    }
    const phone = this.data.store && this.data.store.phone
    if (phone) wx.makePhoneCall({ phoneNumber: String(phone) })
    else m.tip(this.data.paymentNotice)
  },

  buyPass() {
    if (!this.data.paymentAvailable && Number((this.data.pass && this.data.pass.price) || 0) > 0) {
      return m.tip(this.data.paymentNotice)
    }
    if (m.requireLogin(this.currentRoute())) m.open('checkout', { pass: '1' })
  },

  checkIn() {
    const wasChecked = !!(this.data.profile && this.data.profile.checked)
    pb.runSubmit(this, async () => {
      const profile = await authService.checkIn()
      this.setData({ profile: m.bindProfile(profile) })
      if (wasChecked) {
        m.tip('今天已经签到')
      } else {
        pb.showFxToast(this, '+10 积分 ✨')
      }
    }, { redirect: this.currentRoute() })
  },

  claimCoupon(event) {
    const id = event.currentTarget.dataset.id
    pb.runSubmit(this, async () => {
      await authService.claimCoupon(id)
      const [profile, rewards] = await Promise.all([authService.getProfile(), authService.listCoupons()])
      this.setData({
        profile: m.bindProfile(profile),
        rewards: this.formatRewards(rewards, profile, this.data.mode)
      })
      pb.showFxToast(this, '领券成功 🎉')
    }, { redirect: this.currentRoute() })
  },

  draw() {
    if (!this.data.luckyDrawAvailable) {
      return m.tip(this.data.luckyDrawNotice || '当前暂未开放幸运抽奖活动')
    }
    if (this.data.drawSpinning || this.data.sending) return
    if (this.data.profile && this.data.profile.drawnToday) {
      return m.tip('今天已经抽过奖啦，明天再来吧')
    }
    this.setData({ drawSpinning: true, drawWinIndex: -1, drawActiveIndex: DRAW_ORDER[0] })
    pb.haptic('light')

    let apiDone = false
    let apiResult = null
    let apiError = null

    authService.draw().then(res => {
      apiResult = res
      apiDone = true
    }).catch(err => {
      apiError = err
      apiDone = true
    })

    let orderPos = 0
    let steps = 0
    let decelTotal = 0
    let decelLeft = -1
    let targetSlot = 0

    const finishError = err => {
      this.setData({ drawSpinning: false, drawActiveIndex: -1 })
      if (err && err.authRequired) {
        m.tip(err.message || '请先登录后继续')
        m.open('login', { redirect: this.currentRoute() })
      } else {
        m.tip((err && err.message) || '抽奖失败，请稍后重试')
      }
    }

    const finishWin = res => {
      this.setData({ drawActiveIndex: targetSlot, drawWinIndex: targetSlot, drawSpinning: false })
      pb.showFxToast(this, '🎉 ' + ((res && res.title) || '恭喜中奖'))
      authService.getProfile().then(profile => {
        if (!this._unloaded) this.setData({ profile: m.bindProfile(profile) })
      }).catch(() => {})
      pb.schedule(this, () => {
        m.confirm('恭喜中奖', (res && res.title) || '获得幸运奖励')
      }, 720)
    }

    const tick = () => {
      if (this._unloaded) return
      if (apiError) return finishError(apiError)

      if (apiDone && decelLeft < 0) {
        if (apiResult && apiResult.alreadyDrawn) {
          this.setData({ drawSpinning: false, drawActiveIndex: -1 })
          authService.getProfile().then(profile => {
            if (!this._unloaded) this.setData({ profile: m.bindProfile(profile) })
          }).catch(() => {})
          return m.tip('今日已抽奖：' + (apiResult.title || '已领取今日奖励'))
        }
        if (steps >= 12) {
          targetSlot = resolveDrawSlot(apiResult)
          const targetPos = Math.max(0, DRAW_ORDER.indexOf(targetSlot))
          decelTotal = 6 + ((targetPos - orderPos + 6) % 6)
          decelLeft = decelTotal
        }
      }

      if (decelLeft === 0) {
        return finishWin(apiResult)
      }

      orderPos = (orderPos + 1) % DRAW_ORDER.length
      steps++
      this.setData({ drawActiveIndex: DRAW_ORDER[orderPos] })

      let delay = 75
      if (decelLeft > 0) {
        const done = decelTotal - decelLeft + 1
        const progress = done / Math.max(1, decelTotal)
        delay = 75 + Math.round(185 * progress * progress)
        if (decelLeft <= 3) pb.haptic('light')
        decelLeft--
      }
      pb.schedule(this, tick, delay)
    }

    pb.schedule(this, tick, 75)
  },

  unfollow() {
    pb.runSubmit(this, async () => {
      const profile = await authService.updateProfile({ follow: false })
      this.setData({ profile })
      m.tip('已取消关注')
    }, { redirect: this.currentRoute() })
  },

  quickAddFromGrid(event) {
    const { sku, name, x, y } = event.detail || {}
    if (!sku || !m.requireLogin(this.currentRoute())) return
    pb.runSubmit(this, async () => {
      const lines = await tradeService.updateCartItem(sku, { delta: 1 })
      if (Array.isArray(lines)) {
        this._cartLines = lines
        const raw = this._rawGridItems && this._rawGridItems.length ? this._rawGridItems : this.data.items
        this.setData({
          cartCount: lines.reduce((n, l) => n + Number(l.qty || 0), 0),
          items: m.attachCartState(raw, this._cartLines)
        })
      }
      pb.launchFlyOrb(this, x, y, '.view-cart-target')
      m.tip('已加入购物车：' + (name || '商品'))
    }, { redirect: this.currentRoute() })
  },

  async quickSubFromGrid(event) {
    const { sku, multiSkuInCart } = event.detail || {}
    if (!sku || !m.requireLogin(this.currentRoute())) return
    if (multiSkuInCart) {
      const goCart = await m.confirm('多规格商品', '该商品有多个规格在购物车中，前往购物车调整？')
      if (goCart) m.open('cart')
      return
    }
    pb.runSubmit(this, async () => {
      const lines = await tradeService.updateCartItem(sku, { delta: -1 })
      pb.haptic('light')
      if (Array.isArray(lines)) {
        this._cartLines = lines
        const raw = this._rawGridItems && this._rawGridItems.length ? this._rawGridItems : this.data.items
        this.setData({
          cartCount: lines.reduce((n, l) => n + Number(l.qty || 0), 0),
          items: m.attachCartState(raw, this._cartLines)
        })
      }
    }, { redirect: this.currentRoute() })
  }
})
