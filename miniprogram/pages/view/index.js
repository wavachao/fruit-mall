const m = require('../../lib/mall')

const titles = {
  catalog: '分类选购', product: '商品详情', cart: '购物车', checkout: '确认订单', orders: '我的订单',
  order: '订单详情', addresses: '收货地址', address: '编辑收货地址', favorites: '我的收藏',
  history: '浏览足迹', follow: '我的关注', pass: '特权卡详情', checkin: '每日签到', points: '积分商城',
  coupons: '领券中心', wallet: '我的券包', settings: '账号与设置', inquiry: '在线留言', draw: '幸运大转盘',
  prizes: '中奖记录', group: '超值拼团', flash: '限时抢购', merchant: '商家工作台', login: '登录 / 注册'
}
const authModes = ['cart', 'checkout', 'orders', 'order', 'addresses', 'address', 'favorites', 'history', 'follow', 'pass', 'checkin', 'points', 'coupons', 'wallet', 'settings', 'draw', 'prizes']
const states = [
  { id: '', name: '全部' }, { id: 'unpaid', name: '待付款' }, { id: 'paid', name: '待发货' },
  { id: 'shipped', name: '待收货' }, { id: 'after-sale', name: '退换货' }
]
const merchantOrderTabs = [
  { id: 'all', name: '全部' }, { id: 'paid', name: '待发货' }, { id: 'shipped', name: '已发货' },
  { id: 'refund_requested', name: '售后审核' }, { id: 'completed', name: '已完成' }, { id: 'refunded', name: '已退款' }
]
const sorting = [
  { id: '', name: '综合' }, { id: 'sales', name: '销量' }, { id: 'price', name: '价格' }
]
const drawSlots = [
  { title: '10 积分', sub: '每日幸运奖' }, { title: '满59减5', sub: '新人礼券' },
  { title: '20 积分', sub: '果粉福利' }, { title: '满99减10', sub: '鲜果满减' },
  { title: '30 积分', sub: '超级好运' }, { title: '特权体验', sub: '会员专享' }
]
const DRAW_ORDER = [0, 1, 2, 5, 4, 3]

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

function extractTapPoint(event) {
  const touch = (event && event.changedTouches && event.changedTouches[0]) || (event && event.touches && event.touches[0]) || null
  const x = (event && event.detail && typeof event.detail.x === 'number')
    ? event.detail.x
    : (touch && typeof touch.clientX === 'number' ? touch.clientX : null)
  const y = (event && event.detail && typeof event.detail.y === 'number')
    ? event.detail.y
    : (touch && typeof touch.clientY === 'number' ? touch.clientY : null)
  return { x, y }
}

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
const photoPresets = [
  { id: 'strawberry', name: '草莓' }, { id: 'grape', name: '青提' }, { id: 'orange', name: '脐橙' },
  { id: 'blueberry', name: '蓝莓' }, { id: 'apple', name: '苹果' }, { id: 'mango', name: '芒果' },
  { id: 'mushroom', name: '香菇' }, { id: 'date', name: '红枣' }, { id: 'chili', name: '剁椒' },
  { id: 'bacon', name: '腊肉' }, { id: 'gift', name: '礼盒' }
]
const draftKey = 'fruitmall.checkout'
const blankAddress = { name: '', phone: '', region: '', detail: '', default: false }
function makeBlankSku() {
  return { id: '', label: '500g', priceYuan: '29.90', origYuan: '', stock: '50' }
}
function makeBlankProdForm() {
  return {
    name: '', category: 'fruit', origin: '', tag: '当季直发',
    image: 'strawberry', coverUrl: m.picture('strawberry'), images: [],
    skus: [makeBlankSku()], selfOperated: true, featured: true, onSale: true,
    description: ''
  }
}
const catalogModes = ['catalog', 'product', 'inquiry']

Page({
  data: {
    titles, sorting: m.config.catalogOnly ? [] : sorting, states, merchantOrderTabs, drawSlots, photoPresets,
    hotKeywords: ['草莓', '芒果', '礼盒', '脐橙'],
    mode: '', options: {}, busy: true, sending: false, error: '',
    items: [], categories: [], query: '', category: '', sort: '', selfOnly: false, inStock: false,
    searchFocus: false, catScrollTop: 0, catCartCounts: {},
    status: '', selected: {}, detailTab: 'details', cartCount: 0, productCartQty: 0, favorite: false,
    profile: {}, address: blankAddress, addrRegion: [], addressList: [], selectedAddress: {}, qty: 1, specs: [],
    sheet: '', couponSheet: false, couponId: '', couponTitle: '', eligibleCoupons: [],
    form: {}, selectedTotal: '0.00', selectedPieceCount: 0, checkoutPieceCount: 0,
    freeShipGap: '99.00', freeShipReady: false, freeShipPercent: 0, freeShipJustReady: false,
    note: '', kind: 'goods', usePass: false, demo: m.config.demo, catalogOnly: m.config.catalogOnly,
    campaigns: [], groups: [],
    // Customer auth state
    loginTab: 'phone', loginForm: { phone: '', password: '', name: '' }, storeName: m.config.appName || '鲜果集',
    // Merchant workbench state
    merchantAuthed: false, merchantInfo: {}, merchantUser: '', merchantPass: '',
    merchantTab: 'products', merchantStats: {}, merchantProducts: [], merchantOrders: [],
    merchantOrderStatus: 'all', filteredMerchantOrders: [],
    merchantStore: {}, prodEditorOpen: false, prodUploading: false, editingProdId: '',
    prodForm: makeBlankProdForm(), catIndex: 0,
    // Appearance state
    themeClass: 'theme-light', glassClass: 'glass-on',
    themePref: 'auto', glassPref: 'auto', autoGlass: true,
    // Motion & micro-interaction state
    flyOrbs: [], cartBump: false, favBurst: false,
    drawActiveIndex: -1, drawWinIndex: -1, drawSpinning: false,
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

  launchFlyOrb(startX, startY, targetSelector) {
    if (this.data.glassClass === 'glass-off') {
      this.bumpCart()
      return
    }
    const win = getWindowMetrics()
    const isProduct = targetSelector === '.cart-compact'
    const sx = typeof startX === 'number' && Number.isFinite(startX) ? startX : win.windowWidth * 0.5
    const sy = typeof startY === 'number' && Number.isFinite(startY) ? startY : (isProduct ? win.windowHeight - 80 : win.windowHeight * 0.5)
    const query = wx.createSelectorQuery().in(this)
    query.select(targetSelector || '.view-cart-target').boundingClientRect()
    query.exec(rects => {
      if (this._unloaded) return
      const rect = rects && rects[0]
      const fallbackX = isProduct ? win.windowWidth * 0.42 : (win.windowWidth - 36)
      const fallbackY = isProduct ? (win.windowHeight - 40) : 36
      const tx = rect && rect.width > 0 ? (rect.left + rect.width / 2) : fallbackX
      const ty = rect && rect.height > 0 ? (rect.top + rect.height / 2) : fallbackY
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

  applyAppearance(ap) {
    const app = getApp()
    const info = ap || (app && app.getAppearance ? app.getAppearance() : {
      themeClass: 'theme-light', glassClass: 'glass-on', themePref: 'auto', glassPref: 'auto', autoGlass: true
    })
    this.setData({
      themeClass: info.themeClass,
      glassClass: info.glassClass,
      themePref: info.themePref,
      glassPref: info.glassPref,
      autoGlass: info.autoGlass
    })
    if (app && app.syncNavBar) app.syncNavBar('view')
  },

  onLoad(options) {
    this._unloaded = false
    this._timers = new Set()
    this._orbSeq = 0
    this._skipNextShow = false
    this._loadedOnce = false
    this._cartLines = []
    this._rawCatalogItems = []
    this._rawGridItems = []
    this._allProducts = null
    this._seenCartSkus = {}
    const app = getApp()
    if (app && app.getAppearance) {
      this.applyAppearance(app.getAppearance())
      this._unsubAppearance = app.subscribeAppearance(ap => this.applyAppearance(ap))
    }
    const allowed = titles[options.mode] && (!m.config.catalogOnly || catalogModes.includes(options.mode))
    const mode = allowed ? options.mode : 'catalog'
    if (mode === 'checkout') {
      const draft = options.pass
        ? { kind: 'pass', items: [] }
        : options.sku
          ? { kind: 'goods', campaignId: options.campaign || '', items: [{ sku: options.sku, qty: Number(options.qty || 1) }] }
          : (wx.getStorageSync(draftKey) || { kind: 'goods', items: [] })
      this.draft = draft
      this.requestID = Date.now().toString(36) + '-' + Math.random().toString(36).slice(2)
    }
    this.setData({
      mode, options, category: options.category || '', status: options.status || '',
      searchFocus: options.focus === '1',
      editing: !!options.id, choose: options.choose === '1', business: options.id === 'business',
      kind: this.draft ? this.draft.kind : 'goods'
    })
    wx.setNavigationBarTitle({ title: titles[mode] })
  },

  async onPullDownRefresh() {
    const { mode, prodEditorOpen } = this.data
    if (mode === 'address' || mode === 'inquiry' || mode === 'login' || (mode === 'merchant' && prodEditorOpen)) {
      wx.stopPullDownRefresh()
      return
    }
    try {
      await this.load()
    } finally {
      wx.stopPullDownRefresh()
    }
  },

  onShow() {
    this.applyAppearance()
    if (this._skipNextShow) {
      this._skipNextShow = false
      return
    }
    const { mode, prodEditorOpen } = this.data
    if (this._loadedOnce && (mode === 'address' || mode === 'inquiry' || mode === 'login' || (mode === 'merchant' && prodEditorOpen))) {
      return
    }
    this._loadedOnce = true
    this.load()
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

  setThemePref(event) {
    const pref = event.currentTarget.dataset.id
    const app = getApp()
    if (app && app.setThemePref) app.setThemePref(pref)
  },

  setGlassPref(event) {
    const pref = event.currentTarget.dataset.id
    const app = getApp()
    if (app && app.setGlassPref) app.setGlassPref(pref)
  },

  currentRoute() {
    const { mode, options } = this.data
    if (!mode || mode === 'login') return ''
    const params = {}
    Object.keys(options || {}).forEach(k => {
      if (k !== 'mode' && options[k] !== undefined && options[k] !== '') params[k] = options[k]
    })
    return m.route(mode, params)
  },

  requireLogin() {
    if (m.isLoggedIn()) return true
    m.open('login')
    return false
  },

  syncCatalogCart(lines, setter) {
    const apply = setter || (data => this.setData(data))
    this._cartLines = Array.isArray(lines) ? lines : []
    const cartCount = this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
    const rawItems = this._rawCatalogItems && this._rawCatalogItems.length ? this._rawCatalogItems : this.data.items
    const items = m.attachCartState(rawItems || [], this._cartLines)
    const catCartCounts = m.cartCountByCategory(this._cartLines, this._allProducts || rawItems || [])
    apply({ cartCount, items, catCartCounts })
  },

  applyProductCartState(specs, cartLines) {
    const skuQtyMap = {}
    for (const line of (cartLines || [])) {
      if (!line) continue
      const skuId = line.sku || line.skuId || ''
      const qty = Number(line.qty || 0)
      if (skuId && qty > 0) skuQtyMap[skuId] = (skuQtyMap[skuId] || 0) + qty
    }
    const annotated = (specs || []).map(s => ({ ...s, inCartQty: skuQtyMap[s.id] || 0 }))
    const productCartQty = annotated.reduce((sum, s) => sum + s.inCartQty, 0)
    return { specs: annotated, productCartQty }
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
    const { mode, options } = this.data
    if (authModes.includes(mode) && !m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      const redirect = this.currentRoute()
      return wx.redirectTo({ url: m.route('login', redirect ? { redirect } : {}) })
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      switch (mode) {
        case 'catalog': {
          const { category, query, sort, inStock, selfOnly } = this.data
          const url = '/products?category=' + encodeURIComponent(category) +
            '&q=' + encodeURIComponent(query) + '&sort=' + sort +
            '&stock=' + (inStock ? '1' : '0') + '&self=' + (selfOnly ? '1' : '0')
          const isFiltered = !!(category || query || selfOnly || inStock)
          const needAllProducts = !this._allProducts && isFiltered && !m.config.catalogOnly && m.isLoggedIn()
          const [products, categories, allProducts] = await Promise.all([
            m.request(url),
            m.request('/categories'),
            needAllProducts ? m.request('/products').catch(() => null) : Promise.resolve(null)
          ])
          if (!isFiltered) this._allProducts = products
          else if (Array.isArray(allProducts)) this._allProducts = allProducts
          this._rawCatalogItems = products.map(m.presentation)
          show({
            items: m.attachCartState(this._rawCatalogItems, this._cartLines || []),
            categories: [{ id: '', name: '全部商品' }, ...categories],
            catCartCounts: m.cartCountByCategory(this._cartLines || [], this._allProducts || this._rawCatalogItems)
          })
          if (!m.config.catalogOnly && m.isLoggedIn()) {
            m.account('/cart').then(lines => {
              if (Array.isArray(lines)) this.syncCatalogCart(lines, show)
            }).catch(() => {})
          } else {
            this._cartLines = []
            show({ cartCount: 0, catCartCounts: {}, items: m.attachCartState(this._rawCatalogItems, []) })
          }
          break
        }
        case 'product': {
          const p = m.presentation(await m.request('/products/' + options.id))
          const baseSpecs = (p.skus || []).map(s => ({
            ...s,
            inCartQty: 0,
            shownPrice: m.money(s.price),
            origText: s.originalPrice && s.originalPrice > s.price ? m.money(s.originalPrice) : ''
          }))
          const sku = baseSpecs.find(s => this.data.sku && s.id === this.data.sku.id && s.stock > 0) || baseSpecs.find(s => s.stock > 0) || baseSpecs[0]
          show({ product: p, specs: baseSpecs, sku, productCartQty: 0, qty: Math.max(1, Math.min(this.data.qty, (sku && sku.stock) || 1)), productReviews: [], reviewSummary: { totalCount: 0, positiveRate: 0, topTags: [] } })
          wx.setNavigationBarTitle({ title: p.name })
          if (!m.config.catalogOnly) {
            m.reviewService.listProductReviews(p.id, { limit: 2 }).then(revData => {
              const items = (revData && revData.items || []).map(r => ({
                ...r,
                images: (r.images || []).map(m.picture),
                append: r.append ? { ...r.append, images: (r.append.images || []).map(m.picture) } : null
              }))
              show({
                productReviews: items,
                reviewSummary: (revData && revData.summary) || { totalCount: 0, positiveRate: 0, topTags: [] }
              })
            }).catch(() => {})
          }
          if (m.config.catalogOnly || !m.isLoggedIn()) {
            this._cartLines = []
            show({ favorite: false, cartCount: 0, productCartQty: 0 })
            break
          }
          try {
            const profile = await m.account('/me')
            this._cartLines = Array.isArray(profile.cartItems) ? profile.cartItems : (profile.cart || [])
            const { specs, productCartQty } = this.applyProductCartState(baseSpecs, this._cartLines)
            const currentSkuId = (this.data.sku && this.data.sku.id) || (sku && sku.id)
            const updatedSku = specs.find(s => s.id === currentSkuId) || sku
            show({
              specs,
              sku: updatedSku,
              productCartQty,
              favorite: (profile.favorites || []).includes(p.id),
              cartCount: this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
            })
            if (!this.recorded) {
              this.recorded = true
              await m.account('/history/' + p.id, 'PUT', {})
            }
          } catch {
            this.recorded = false
            this._cartLines = []
            show({ favorite: false, cartCount: 0, productCartQty: 0 })
          }
          break
        }
        case 'cart': {
          const items = (await m.account('/cart')).map(m.bindLine)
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
          show(this.cartState(items, selected))
          break
        }
        case 'checkout': {
          const profile = this.bindProfile(await m.account('/me'))
          const list = profile.addresses || []
          const address = list.find(a => a.id === this.data.selectedAddress.id) || list.find(a => a.default) || list[0] || {}
          show({ profile, selectedAddress: address })
          if (this.loadRevision === revision) await this.requote()
          break
        }
        case 'orders': {
          const items = await m.account('/orders?status=' + this.data.status)
          show({ items: items.map(m.bindOrder) })
          break
        }
        case 'order': {
          const ord = m.bindOrder(await m.account('/orders/' + options.id))
          if (ord.status === 'completed' && ord.kind === 'goods') {
            try {
              const statuses = await m.reviewService.getOrderReviewStatuses(ord.id)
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
          break
        }
        case 'addresses': {
          const profile = await m.account('/me')
          show({ addressList: profile.addresses || [] })
          break
        }
        case 'address': {
          const profile = await m.account('/me')
          const address = (profile.addresses || []).find(a => a.id === options.id)
          const addrRegion = address && address.region
            ? String(address.region).split(/\s+/).filter(Boolean).slice(0, 3)
            : []
          show({ address: address || { ...blankAddress }, addrRegion, editing: !!address })
          break
        }
        case 'favorites':
        case 'history': {
          const [profile, products] = await Promise.all([m.account('/me'), m.request('/products')])
          const list = mode === 'history' ? profile.history : profile.favorites
          this._cartLines = Array.isArray(profile.cartItems) ? profile.cartItems : (profile.cart || [])
          this._rawGridItems = (list || []).map(id => products.find(p => p.id === id)).filter(Boolean).map(m.presentation)
          show({
            items: m.attachCartState(this._rawGridItems, this._cartLines),
            cartCount: this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
          })
          break
        }
        case 'checkin':
        case 'wallet':
        case 'prizes':
        case 'settings':
        case 'draw':
          show({ profile: this.bindProfile(await m.account('/me')) })
          break
        case 'points':
        case 'coupons': {
          const [profile, rewards] = await Promise.all([m.account('/me'), m.request('/coupons')])
          show({
            profile: this.bindProfile(profile),
            rewards: this.formatRewards(rewards, profile, mode)
          })
          break
        }
        case 'pass': {
          const [profile, pass] = await Promise.all([m.account('/me'), m.request('/benefit')])
          show({ profile: this.bindProfile(profile), pass: { ...pass, priceText: m.money(pass.price), valueText: m.money(pass.value) } })
          break
        }
        case 'follow': {
          const [profile, store] = await Promise.all([m.account('/me'), m.request('/store')])
          show({ profile, store })
          break
        }
        case 'flash': {
          const campaigns = await m.request('/campaigns?kind=flash')
          show({
            campaigns: (campaigns || []).map(c => {
              const savedCents = Math.max(0, Number(c.originalPrice || 0) - Number(c.price || 0))
              return {
                ...c,
                photo: m.picture(c.image),
                priceText: m.money(c.price),
                origText: m.money(c.originalPrice),
                savedCents,
                savedText: m.money(savedCents),
                endsText: c.endsAt ? String(c.endsAt).slice(0, 16).replace('T', ' ') : ''
              }
            })
          })
          break
        }
        case 'group': {
          const [campaigns, groups, me] = await Promise.all([
            m.request('/campaigns?kind=group'),
            m.request('/groups'),
            m.isLoggedIn() ? m.account('/me').catch(() => null) : Promise.resolve(null)
          ])
          const myId = (me && me.id) || ''
          show({
            profile: me ? this.bindProfile(me) : {},
            campaigns: (campaigns || []).map(c => ({
              ...c, photo: m.picture(c.image), priceText: m.money(c.price), origText: m.money(c.originalPrice)
            })),
            groups: (groups || []).map(g => ({
              ...g, photo: m.picture(g.image), priceText: m.money(g.price),
              remaining: Math.max(0, g.targetSize - (g.members || []).length),
              joinedByMe: !!(myId && Array.isArray(g.memberIds) && g.memberIds.includes(myId))
            }))
          })
          break
        }
        case 'inquiry':
          if (options.product) {
            const p = await m.request('/products/' + encodeURIComponent(options.product))
            show({ inquiryProduct: { ...p, photo: m.picture(p.image) } })
          }
          break
        case 'login': {
          const st = await m.request('/store').catch(() => ({}))
          show({ storeName: st.name || m.config.appName || '鲜果集' })
          break
        }
        case 'merchant': {
          if (!m.getAdminToken() && m.isLoggedIn()) {
            try { await m.merchantSSO() } catch {}
          }
          if (m.getAdminToken()) {
            try {
              await this.loadMerchantData(show)
            } catch (err) {
              if (err && (err.status === 401 || err.status === 403)) {
                m.setAdminToken('')
                show({ merchantAuthed: false, merchantInfo: {} })
              } else {
                throw err
              }
            }
          } else {
            show({ merchantAuthed: false, merchantInfo: {} })
          }
          break
        }
      }
    } catch (error) {
      if (error && error.authRequired) {
        if (mode === 'merchant') {
          m.setAdminToken('')
          show({ merchantAuthed: false, merchantInfo: {} })
          return
        }
        const redirect = this.currentRoute()
        return wx.redirectTo({ url: m.route('login', redirect ? { redirect } : {}) })
      }
      show({ error: (error && error.message) || '加载失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  filterMerchantOrders(orders, status) {
    const list = orders || []
    if (!status || status === 'all') return list
    if (status === 'refund_requested') {
      return list.filter(o => o.status === 'refunding' || o.status === 'refund_requested')
    }
    return list.filter(o => o.status === status)
  },

  async loadMerchantData(show) {
    const [me, stats, products, orders, store, categories] = await Promise.all([
      m.admin('/auth/me'), m.admin('/stats'), m.admin('/products'), m.admin('/orders'), m.admin('/store'), m.admin('/categories')
    ])
    const boundOrders = orders.map(m.bindOrder)
    this._merchantStoreCoords = {
      latitude: store && store.latitude ? store.latitude : '',
      longitude: store && store.longitude ? store.longitude : ''
    }
    show({
      merchantAuthed: true,
      merchantInfo: me,
      merchantStats: { ...stats, revenueText: m.money(stats.revenue) },
      merchantProducts: products.map(m.presentation),
      merchantOrders: boundOrders,
      filteredMerchantOrders: this.filterMerchantOrders(boundOrders, this.data.merchantOrderStatus),
      merchantStore: store,
      categories
    })
  },

  bindProfile(profile) {
    const pass = profile.pass
    const prizes = (profile.prizes || []).map(p => ({ ...p, day: p.day || m.date(p.date) }))
    const todayStr = m.today()
    return {
      ...profile,
      maskedPhone: m.maskPhone(profile.phone),
      checked: profile.checkIn === todayStr,
      drawnToday: prizes.some(p => p.day === todayStr),
      coupons: (profile.coupons || []).map(c => ({ ...c, amountText: m.money(c.amount), minimumText: m.money(c.minimum) })),
      prizes,
      pass: pass && {
        ...pass,
        balanceText: m.money(pass.balance),
        day: m.date(pass.expiresAt),
        active: !pass.expiresAt || new Date(pass.expiresAt).getTime() > Date.now()
      }
    }
  },

  go(event) {
    const { mode, id } = event.currentTarget.dataset
    if (!mode) return
    m.open(mode, id ? { id } : {})
  },
  goShop() { m.open('catalog') },
  goCard() { wx.reLaunch({ url: '/pages/home/index?tab=card' }) },
  openCartProduct(event) {
    const id = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.id
    if (id) m.open('product', { id })
  },
  copyText(event) {
    const text = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.text
    if (!text) return
    wx.setClipboardData({ data: String(text) })
  },
  home() { wx.reLaunch({ url: '/pages/home/index' }) },
  queryInput(event) { this.setData({ query: event.detail.value }) },
  search() { this.setData({ searchFocus: false, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 }); this.load() },
  clear() { this.setData({ query: '', searchFocus: false, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 }); this.load() },
  pickHotKeyword(event) {
    const kw = (event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.kw) || ''
    this.setData({ query: kw, searchFocus: false, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },
  resetCatalogFilters() {
    this.setData({
      query: '', category: '', selfOnly: false, inStock: false, sort: '', searchFocus: false,
      catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0
    })
    this.load()
  },
  resetOrdersFilter() {
    this.setData({ status: '' })
    this.load()
  },
  resetMerchantOrdersFilter() {
    this.setData({
      merchantOrderStatus: 'all',
      filteredMerchantOrders: this.filterMerchantOrders(this.data.merchantOrders, 'all')
    })
  },
  chooseCategory(event) {
    this.setData({
      category: event.currentTarget.dataset.id,
      catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0
    })
    this.load()
  },
  toggleSelf() { this.setData({ selfOnly: !this.data.selfOnly, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 }); this.load() },
  toggleStock() { this.setData({ inStock: !this.data.inStock, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 }); this.load() },
  orderTab(event) { this.setData({ status: event.currentTarget.dataset.id }); this.load() },
  changeSort(event) {
    let id = event.currentTarget.dataset.id
    if (id === 'price' && this.data.sort === 'price') id = 'price-desc'
    this.setData({ sort: id, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },
  detailTab(event) { this.setData({ detailTab: event.currentTarget.dataset.id }) },

  async quickAddCatalog(event) {
    const { sku, name, maxed } = event.currentTarget.dataset
    if (maxed === 1 || maxed === '1' || maxed === true) return m.tip('已达当前规格库存上限')
    const { x, y } = extractTapPoint(event)
    if (!sku || !this.requireLogin()) return
    this.submit(async () => {
      const lines = await m.account('/cart/' + sku, 'PUT', { delta: 1 })
      if (Array.isArray(lines)) {
        this.syncCatalogCart(lines)
      }
      this.launchFlyOrb(x, y, '.view-cart-target')
      m.tip('已加入购物车：' + (name || ''))
    })
  },
  async quickSubCatalog(event) {
    const { sku, multi } = event.currentTarget.dataset
    if (!sku || !this.requireLogin()) return
    if (multi === 1 || multi === '1' || multi === true) {
      const goCart = await m.confirm('多规格商品', '该商品有多个规格在购物车中，前往购物车调整？')
      if (goCart) m.open('cart')
      return
    }
    this.submit(async () => {
      const lines = await m.account('/cart/' + sku, 'PUT', { delta: -1 })
      haptic('light')
      if (Array.isArray(lines)) {
        this.syncCatalogCart(lines)
      }
    })
  },
  quickAddFromGrid(event) {
    const { sku, name, x, y } = event.detail || {}
    if (!sku || !this.requireLogin()) return
    this.submit(async () => {
      const lines = await m.account('/cart/' + sku, 'PUT', { delta: 1 })
      if (Array.isArray(lines)) {
        this._cartLines = lines
        const raw = this._rawGridItems && this._rawGridItems.length ? this._rawGridItems : this.data.items
        this.setData({
          cartCount: lines.reduce((n, l) => n + Number(l.qty || 0), 0),
          items: m.attachCartState(raw, this._cartLines)
        })
      }
      this.launchFlyOrb(x, y, '.view-cart-target')
      m.tip('已加入购物车：' + (name || '商品'))
    })
  },
  async quickSubFromGrid(event) {
    const { sku, multiSkuInCart } = event.detail || {}
    if (!sku || !this.requireLogin()) return
    if (multiSkuInCart) {
      const goCart = await m.confirm('多规格商品', '该商品有多个规格在购物车中，前往购物车调整？')
      if (goCart) m.open('cart')
      return
    }
    this.submit(async () => {
      const lines = await m.account('/cart/' + sku, 'PUT', { delta: -1 })
      haptic('light')
      if (Array.isArray(lines)) {
        this._cartLines = lines
        const raw = this._rawGridItems && this._rawGridItems.length ? this._rawGridItems : this.data.items
        this.setData({
          cartCount: lines.reduce((n, l) => n + Number(l.qty || 0), 0),
          items: m.attachCartState(raw, this._cartLines)
        })
      }
    })
  },

  zoom(event) {
    const product = this.data.product || {}
    const all = (product.photos && product.photos.length ? product.photos : [product.photo]).filter(Boolean)
    const remoteUrls = all.filter(u => /^https?:\/\//i.test(u))
    if (!remoteUrls.length) {
      return m.tip('本地演示图暂不支持放大预览')
    }
    const clicked = event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.url
    const current = clicked && /^https?:\/\//i.test(clicked) ? clicked : remoteUrls[0]
    this._skipNextShow = true
    wx.previewImage({
      current,
      urls: remoteUrls,
      complete: () => { setTimeout(() => { this._skipNextShow = false }, 1000) }
    })
  },
  async favorite() {
    if (!m.requireLogin()) return
    if (this.savingFavorite) return
    this.savingFavorite = true
    try {
      const value = !this.data.favorite
      await m.account('/favorites/' + this.data.product.id, 'PUT', { selected: value })
      this.clearTimer(this._favBurstTimer)
      if (value) {
        haptic('medium')
        this.setData({ favorite: true, favBurst: true })
        this._favBurstTimer = this.schedule(() => {
          this.setData({ favBurst: false })
        }, 520)
      } else {
        this.setData({ favorite: false, favBurst: false })
      }
      m.tip(value ? '已收藏' : '已取消收藏')
    } catch (error) {
      if (error.authRequired) return m.open('login')
      m.tip(error.message)
    }
    finally { this.savingFavorite = false }
  },
  openSheet(event) { this.setData({ sheet: event.currentTarget.dataset.id }) },
  closeSheet() { if (!this.data.sending) this.setData({ sheet: '' }) },
  chooseSKU(event) {
    const sku = this.data.specs.find(s => s.id === event.currentTarget.dataset.id)
    if (sku && sku.stock > 0) this.setData({ sku, qty: Math.min(this.data.qty, sku.stock) })
  },
  quantity(event) {
    if (!this.data.sku) return
    const qty = this.data.qty + Number(event.currentTarget.dataset.delta)
    if (qty >= 1 && qty <= this.data.sku.stock) this.setData({ qty })
  },
  confirmSKU(event) {
    const { sku, qty, sheet } = this.data
    const action = (event && event.currentTarget && event.currentTarget.dataset && event.currentTarget.dataset.action) || sheet
    const { x, y } = extractTapPoint(event)
    if (!sku || !sku.stock) return m.tip('当前规格已售罄')
    if (!m.requireLogin()) {
      this.setData({ sheet: '' })
      return
    }
    if (action === 'buy') {
      this.setData({ sheet: '' })
      return m.open('checkout', { sku: sku.id, qty })
    }
    this.submit(async () => {
      const lines = await m.account('/cart/' + sku.id, 'PUT', { delta: qty })
      this._cartLines = Array.isArray(lines) ? lines : []
      const { specs, productCartQty } = this.applyProductCartState(this.data.specs, this._cartLines)
      const updatedSku = specs.find(s => s.id === sku.id) || sku
      this.setData({
        sheet: '',
        specs,
        sku: updatedSku,
        productCartQty,
        cartCount: this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
      })
      this.launchFlyOrb(x, y, '.cart-compact')
      m.tip('已加入购物车')
    })
  },
  buyPass() { if (m.requireLogin()) m.open('checkout', { pass: '1' }) },

  buyCampaign(event) {
    if (!m.requireLogin()) return
    const { sku, campaign } = event.currentTarget.dataset
    m.open('checkout', { sku, qty: 1, campaign })
  },
  async startGroup(event) {
    if (!m.requireLogin()) return
    const { id, sku } = event.currentTarget.dataset
    this.submit(async () => {
      await m.account('/groups', 'POST', { campaignId: id })
      m.tip('开团成功，去锁定团购价')
      m.open('checkout', { sku, qty: 1, campaign: id })
    })
  },
  async joinGroup(event) {
    if (!m.requireLogin()) return
    const { id, sku, campaign } = event.currentTarget.dataset
    this.submit(async () => {
      const g = await m.account('/groups', 'POST', { groupId: id })
      m.tip(g.status === 'completed' ? '拼团已成团！' : '参团成功')
      m.open('checkout', { sku, qty: 1, campaign })
    })
  },

  cartState(items, selected) {
    const active = items.filter(item => selected[item.sku])
    const selectedPieceCount = active.reduce((sum, item) => sum + Number(item.qty || 0), 0)
    const totalCents = active.reduce((sum, item) => sum + item.price * item.qty, 0)
    const gap = Math.max(0, 9900 - totalCents)
    const freeShipPercent = Math.min(100, Math.round((totalCents / 9900) * 100))
    return {
      items, selected,
      allSelected: !!items.length && active.length === items.length,
      selectedCount: active.length,
      selectedPieceCount,
      selectedTotal: m.money(totalCents),
      freeShipReady: totalCents >= 9900,
      freeShipGap: m.money(gap),
      freeShipPercent
    }
  },
  applyCartState(items, selected) {
    const wasReady = !!this.data.freeShipReady
    const next = this.cartState(items, selected)
    if (!wasReady && next.freeShipReady) {
      this.clearTimer(this._shipReadyTimer)
      haptic('light')
      this.setData({ ...next, freeShipJustReady: true })
      this._shipReadyTimer = this.schedule(() => {
        this.setData({ freeShipJustReady: false })
      }, 680)
    } else if (!next.freeShipReady && this.data.freeShipJustReady) {
      this.setData({ ...next, freeShipJustReady: false })
    } else {
      this.setData(next)
    }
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
    this.submit(async () => {
      const items = (await m.account('/cart/' + id, 'PUT', { qty })).map(m.bindLine)
      const selected = { ...this.data.selected }
      if (qty <= 0) {
        delete selected[id]
        if (this._seenCartSkus) delete this._seenCartSkus[id]
      }
      this.applyCartState(items, selected)
    })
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
    wx.setStorageSync(draftKey, { kind: 'goods', items, fromCart: true })
    m.open('checkout')
  },

  orderRequest() {
    return {
      requestId: this.requestID, ...this.draft,
      addressId: this.data.selectedAddress.id || '',
      couponId: this.data.couponId || '',
      usePass: this.data.usePass,
      note: this.data.note
    }
  },
  async requote(retried = false) {
    const revision = (this.quoteRevision || 0) + 1
    this.quoteRevision = revision
    this.setData({ calculating: true, quoteError: '' })
    try {
      const quote = await m.account('/quote', 'POST', this.orderRequest())
      if (revision !== this.quoteRevision) return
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
      if (revision !== this.quoteRevision) return
      if (this.data.couponId && !retried) {
        this.setData({ couponId: '', couponTitle: '' })
        m.tip('所选优惠券暂不可用，已自动取消')
        return this.requote(true)
      }
      this.setData({ quoteError: error.message, quote: null })
    } finally {
      if (revision === this.quoteRevision) this.setData({ calculating: false })
    }
  },
  chooseAddress() {
    wx.navigateTo({
      url: m.route('addresses', { choose: 1 }),
      events: { addressChosen: address => this.setData({ selectedAddress: address }) }
    })
  },
  pickAddress(event) {
    if (!this.data.choose) return
    const address = this.data.addressList.find(a => a.id === event.currentTarget.dataset.id)
    if (!address) return
    this.getOpenerEventChannel().emit('addressChosen', address)
    wx.navigateBack()
  },
  addressInput(event) {
    this.setData({ address: { ...this.data.address, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  regionInput(event) {
    const regionArr = event.detail.value || []
    this.setData({
      addrRegion: regionArr,
      address: { ...this.data.address, region: regionArr.join(' ') }
    })
  },
  async importAddress() {
    this._skipNextShow = true
    wx.chooseAddress({
      success: a => {
        const regionArr = [a.provinceName, a.cityName, a.countyName].filter(Boolean)
        this.setData({
          addrRegion: regionArr,
          address: {
            ...this.data.address, name: a.userName, phone: a.telNumber,
            region: regionArr.join(' '), detail: a.detailInfo
          }
        })
      },
      fail: () => m.tip('也可以手动填写地址'),
      complete: () => { setTimeout(() => { this._skipNextShow = false }, 1000) }
    })
  },
  saveAddress() {
    const address = this.data.address || {}
    const name = String(address.name || '').trim()
    const phone = String(address.phone || '').trim()
    const detail = String(address.detail || '').trim()
    if (!name) return m.tip('请填写收货人姓名')
    if (!/^1\d{10}$/.test(phone)) return m.tip('请填写正确的 11 位手机号')
    if (!detail) return m.tip('请填写详细地址')
    this.submit(async () => {
      await m.account('/addresses/' + (address.id || 'new'), 'PUT', { ...address, name, phone, detail })
      wx.navigateBack()
    })
  },
  async deleteAddress(event) {
    const id = event.currentTarget.dataset.id
    if (!await m.confirm('删除地址', '删除后下单时将无法选择该地址。')) return
    this.submit(async () => {
      await m.account('/addresses/' + id, 'DELETE')
      await this.load()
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
  togglePass(event) { this.setData({ usePass: event.detail.value }); this.requote() },
  noteInput(event) { this.setData({ note: event.detail.value }) },
  createOrder() {
    if (this.data.kind !== 'pass' && !this.data.selectedAddress.id) return this.chooseAddress()
    if (this.data.calculating || this.data.quoteError) return
    this.submit(async () => {
      const order = await m.account('/orders', 'POST', this.orderRequest())
      if (this.draft.fromCart) wx.removeStorageSync(draftKey)
      wx.redirectTo({ url: m.route('order', { id: order.id }) })
    })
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
    this.submit(async () => {
      const order = await m.account('/orders/' + this.data.order.id + '/' + action, 'POST', body)
      this.setData({ order: m.bindOrder(order) })
      if (action === 'pay') m.tip('付款成功')
      if (action === 'refund') m.tip('已提交售后申请')
    })
  },
  checkIn() {
    const wasChecked = !!(this.data.profile && this.data.profile.checked)
    this.submit(async () => {
      const profile = await m.account('/check-in', 'POST', {})
      this.setData({ profile: this.bindProfile(profile) })
      if (wasChecked) {
        m.tip('今天已经签到')
      } else {
        this.showFxToast('+10 积分 ✨')
      }
    })
  },
  claimCoupon(event) {
    const id = event.currentTarget.dataset.id
    this.submit(async () => {
      await m.account('/coupons', 'POST', { id })
      const [profile, rewards] = await Promise.all([m.account('/me'), m.request('/coupons')])
      this.setData({
        profile: this.bindProfile(profile),
        rewards: this.formatRewards(rewards, profile, this.data.mode)
      })
      this.showFxToast('领券成功 🎉')
    })
  },
  draw() {
    if (this.data.drawSpinning || this.data.sending) return
    if (this.data.profile && this.data.profile.drawnToday) {
      return m.tip('今天已经抽过奖啦，明天再来吧')
    }
    this.setData({ drawSpinning: true, drawWinIndex: -1, drawActiveIndex: DRAW_ORDER[0] })
    haptic('light')

    let apiDone = false
    let apiResult = null
    let apiError = null

    m.account('/draw', 'POST', {}).then(res => {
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
        this.requireLogin()
      } else {
        m.tip((err && err.message) || '抽奖失败，请稍后重试')
      }
    }

    const finishWin = res => {
      this.setData({ drawActiveIndex: targetSlot, drawWinIndex: targetSlot, drawSpinning: false })
      this.showFxToast('🎉 ' + ((res && res.title) || '恭喜中奖'))
      m.account('/me').then(profile => {
        if (!this._unloaded) this.setData({ profile: this.bindProfile(profile) })
      }).catch(() => {})
      this.schedule(() => {
        m.confirm('恭喜中奖', (res && res.title) || '获得幸运奖励')
      }, 720)
    }

    const tick = () => {
      if (this._unloaded) return
      if (apiError) return finishError(apiError)

      if (apiDone && decelLeft < 0) {
        if (apiResult && apiResult.alreadyDrawn) {
          this.setData({ drawSpinning: false, drawActiveIndex: -1 })
          m.account('/me').then(profile => {
            if (!this._unloaded) this.setData({ profile: this.bindProfile(profile) })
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
        if (decelLeft <= 3) haptic('light')
        decelLeft--
      }
      this.schedule(tick, delay)
    }

    this.schedule(tick, 75)
  },
  async editNickname() {
    const name = await m.confirm('修改昵称', '请输入新昵称', true, this.data.profile.name || '')
    if (!name) return
    this.submit(async () => {
      const profile = await m.account('/me', 'PUT', { name })
      this.setData({ profile: this.bindProfile(profile) })
      m.tip('昵称已更新')
    })
  },
  unfollow() {
    this.submit(async () => {
      const profile = await m.account('/me', 'PUT', { follow: false })
      this.setData({ profile })
      m.tip('已取消关注')
    })
  },
  formInput(event) {
    this.setData({ form: { ...this.data.form, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  sendInquiry() {
    const f = this.data.form || {}
    const name = String(f.name || '').trim()
    const phone = String(f.phone || '').trim()
    const message = String(f.message || '').trim()
    if (!name) return m.tip('请填写您的称呼')
    if (!/^1\d{10}$/.test(phone)) return m.tip('请填写正确的 11 位联系电话')
    if (!message) return m.tip('请填写留言内容')
    if (!m.config.catalogOnly && !this.requireLogin()) return
    this.submit(async () => {
      const send = m.config.catalogOnly ? m.request : m.account
      await send('/inquiries', 'POST', {
        name, phone, message,
        type: this.data.business ? 'business' : 'customer',
        product: this.data.inquiryProduct ? this.data.inquiryProduct.id : ''
      })
      this.setData({ sent: true })
    })
  },
  productInquiry() { m.open('inquiry', { product: this.data.product.id }) },

  // --- CUSTOMER AUTH ACTIONS ---
  switchLoginTab(event) { this.setData({ loginTab: event.currentTarget.dataset.id }) },
  loginInput(event) {
    this.setData({ loginForm: { ...this.data.loginForm, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  finishLogin() {
    m.tip('登录成功')
    setTimeout(() => {
      let target = (this.data.options && this.data.options.redirect) || ''
      if (target && target.startsWith('%2F')) {
        try { target = decodeURIComponent(target) } catch {}
      }
      if (target && target.startsWith('/pages/')) {
        wx.redirectTo({ url: target })
      } else if (getCurrentPages().length > 1) {
        wx.navigateBack()
      } else {
        wx.reLaunch({ url: '/pages/home/index?tab=me' })
      }
    }, 350)
  },
  doWechatLogin() {
    this.submit(async () => {
      await m.wechatLogin()
      this.finishLogin()
    })
  },
  doPhoneAuth() {
    const f = this.data.loginForm || {}
    const phone = String(f.phone || '').trim()
    const password = String(f.password || '')
    const name = String(f.name || '').trim()
    if (!phone) return m.tip('请输入手机号')
    if (!/^1\d{10}$/.test(phone)) return m.tip('请输入正确的 11 位手机号')
    if (!password || password.length < 6) return m.tip('请输入至少 6 位登录密码')
    this.submit(async () => {
      if (this.data.loginTab === 'register') await m.phoneRegister(phone, password, name)
      else await m.phoneLogin(phone, password)
      this.finishLogin()
    })
  },
  async bindPhoneAction() {
    const phone = await m.confirm('绑定手机号', '请输入 11 位手机号', true)
    if (!phone) return
    if (!/^1\d{10}$/.test(phone)) return m.tip('请输入正确的 11 位手机号')
    const password = await m.confirm('设置登录密码', '请设置 6 位以上登录密码', true)
    if (!password) return
    if (password.length < 6) return m.tip('密码长度需至少 6 位')
    this.submit(async () => {
      const profile = await m.account('/auth/bind-phone', 'POST', { phone, password })
      this.setData({ profile: this.bindProfile(profile) })
      m.tip('手机号已绑定，可用于密码登录')
    })
  },
  async customerLogout() {
    if (!await m.confirm('退出登录', '确定退出当前顾客账号？')) return
    await m.logout()
    m.setAdminToken('')
    m.tip('已退出登录')
    setTimeout(() => wx.reLaunch({ url: '/pages/home/index?tab=me' }), 350)
  },

  // --- MERCHANT WORKBENCH ACTIONS ---
  merchantUserInput(event) { this.setData({ merchantUser: event.detail.value }) },
  merchantPassInput(event) { this.setData({ merchantPass: event.detail.value }) },
  merchantLogin() {
    const username = String(this.data.merchantUser || '').trim()
    const password = String(this.data.merchantPass || '').trim()
    if (!username || !password) return m.tip('请输入商家账号和密码')
    this.submit(async () => {
      await m.merchantLogin(username, password)
      this.setData({ merchantPass: '' })
      await this.load()
      m.tip('已进入商家工作台')
    })
  },
  async merchantChangePwd() {
    const oldPassword = await m.confirm('修改商家密码', '请输入当前密码', true)
    if (!oldPassword) return
    const newPassword = await m.confirm('设置新密码', '请输入 6–64 位新密码', true)
    if (!newPassword) return
    this.submit(async () => {
      const res = await m.admin('/auth/password', 'POST', { oldPassword, newPassword })
      if (res.token) m.setAdminToken(res.token)
      m.tip('密码已修改，其他设备已自动下线')
    })
  },
  async merchantBindWechat() {
    if (!m.isLoggedIn()) {
      m.tip('请先完成顾客微信登录，再绑定商家权限')
      return m.open('login')
    }
    this.submit(async () => {
      const info = await m.merchantBindCurrentWechat()
      this.setData({ merchantInfo: info })
      m.tip('已绑定当前微信，今后「我的」页将专属显示商家入口')
    })
  },
  async merchantUnbindWechat() {
    if (!await m.confirm('解绑微信', '解绑后「我的」页将隐藏商家工作台快捷入口。')) return
    this.submit(async () => {
      const info = await m.merchantUnbindCurrentWechat()
      this.setData({ merchantInfo: info })
      m.tip('已解绑当前微信')
    })
  },
  async merchantLogout() {
    await m.merchantLogout()
    this.setData({ merchantAuthed: false, merchantInfo: {} })
    m.tip('已安全退出商家端')
  },
  switchMerchantTab(event) { this.setData({ merchantTab: event.currentTarget.dataset.id }) },
  switchMerchantOrderStatus(event) {
    const status = event.currentTarget.dataset.id || 'all'
    this.setData({
      merchantOrderStatus: status,
      filteredMerchantOrders: this.filterMerchantOrders(this.data.merchantOrders, status)
    })
  },
  openProdEditor(event) {
    const id = event.currentTarget.dataset.id || ''
    const existing = id ? this.data.merchantProducts.find(p => p.id === id) : null
    const catIdx = existing ? Math.max(0, this.data.categories.findIndex(c => c.id === existing.category)) : 0
    if (existing) {
      const gallery = []
      const seen = new Set()
      const addImg = raw => {
        const s = String(raw || '').trim()
        if (!s || seen.has(s) || gallery.length >= 6) return
        seen.add(s)
        gallery.push({ raw: s, url: m.picture(s) })
      }
      addImg(existing.image)
      if (Array.isArray(existing.images)) {
        for (const img of existing.images) addImg(img)
      }
      const coverRaw = existing.image || (gallery[0] && gallery[0].raw) || 'strawberry'
      const skus = existing.skus && existing.skus.length
        ? existing.skus.map(s => ({
          id: s.id || '',
          label: s.label || '',
          priceYuan: m.money(s.price),
          origYuan: s.originalPrice ? m.money(s.originalPrice) : '',
          stock: String(s.stock != null ? s.stock : 0)
        }))
        : [makeBlankSku()]
      this.setData({
        prodEditorOpen: true,
        editingProdId: id,
        catIndex: catIdx,
        prodForm: {
          name: existing.name || '',
          category: existing.category || 'fruit',
          origin: existing.origin || '',
          tag: existing.tag || '',
          image: coverRaw,
          coverUrl: m.picture(coverRaw),
          images: gallery,
          skus,
          selfOperated: existing.selfOperated !== false,
          featured: !!existing.featured,
          onSale: existing.onSale !== false,
          description: existing.description || ''
        }
      })
    } else {
      this.setData({
        prodEditorOpen: true,
        editingProdId: '',
        catIndex: 0,
        prodForm: makeBlankProdForm()
      })
    }
  },
  closeProdEditor() { this.setData({ prodEditorOpen: false, editingProdId: '' }) },
  prodFormInput(event) {
    this.setData({ prodForm: { ...this.data.prodForm, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  prodSwitchChange(event) {
    const field = event.currentTarget.dataset.id
    this.setData({ ['prodForm.' + field]: !!event.detail.value })
  },
  pickProdCat(event) {
    const idx = Number(event.detail.value)
    const cat = this.data.categories[idx]
    if (cat) this.setData({ catIndex: idx, 'prodForm.category': cat.id })
  },
  pickProdPhoto(event) {
    const id = event.currentTarget.dataset.id
    if (!id) return
    this.setData({ 'prodForm.image': id, 'prodForm.coverUrl': m.picture(id) })
  },
  chooseLocalImages(count = 1) {
    return new Promise((resolve, reject) => {
      this._skipNextShow = true
      const resetFlag = () => { setTimeout(() => { this._skipNextShow = false }, 1000) }
      if (typeof wx.chooseMedia === 'function') {
        wx.chooseMedia({
          count,
          mediaType: ['image'],
          sourceType: ['album', 'camera'],
          sizeType: ['compressed'],
          success: res => resolve((res.tempFiles || []).map(f => f.tempFilePath).filter(Boolean)),
          fail: err => {
            if (err && err.errMsg && err.errMsg.includes('cancel')) resolve([])
            else reject(new Error('选择图片失败'))
          },
          complete: resetFlag
        })
      } else {
        wx.chooseImage({
          count,
          sizeType: ['compressed'],
          sourceType: ['album', 'camera'],
          success: res => resolve(res.tempFilePaths || []),
          fail: err => {
            if (err && err.errMsg && err.errMsg.includes('cancel')) resolve([])
            else reject(new Error('选择图片失败'))
          },
          complete: resetFlag
        })
      }
    })
  },
  async uploadProdImage() {
    if (this.data.prodUploading) return
    let paths = []
    try {
      paths = await this.chooseLocalImages(1)
    } catch (err) {
      return m.tip(err.message)
    }
    if (!paths.length) return
    this.setData({ prodUploading: true })
    try {
      const uploaded = await m.uploadImage(paths[0])
      const url = m.picture(uploaded.url)
      const existing = (this.data.prodForm.images || []).filter(item => item.raw !== uploaded.url)
      const images = [{ raw: uploaded.url, url }, ...existing].slice(0, 6)
      this.setData({
        'prodForm.image': uploaded.url,
        'prodForm.coverUrl': url,
        'prodForm.images': images
      })
      m.tip('封面图已上传')
    } catch (error) {
      if (error && error.authRequired) {
        m.setAdminToken('')
        this.setData({ merchantAuthed: false, merchantInfo: {} })
        m.tip('商家登录已过期，请重新登录')
      } else {
        m.tip((error && error.message) || '上传失败')
      }
    } finally {
      this.setData({ prodUploading: false })
    }
  },
  async uploadProdGallery() {
    if (this.data.prodUploading) return
    const current = this.data.prodForm.images || []
    const remaining = 6 - current.length
    if (remaining <= 0) return m.tip('最多上传 6 张商品图')
    let paths = []
    try {
      paths = await this.chooseLocalImages(remaining)
    } catch (err) {
      return m.tip(err.message)
    }
    if (!paths.length) return
    this.setData({ prodUploading: true })
    try {
      const next = [...current]
      let addedCount = 0
      for (const filePath of paths) {
        if (next.length >= 6) break
        const uploaded = await m.uploadImage(filePath)
        if (!next.some(item => item.raw === uploaded.url)) {
          next.push({ raw: uploaded.url, url: m.picture(uploaded.url) })
          addedCount++
        }
      }
      const patch = { 'prodForm.images': next }
      if (!current.length && next.length) {
        patch['prodForm.image'] = next[0].raw
        patch['prodForm.coverUrl'] = next[0].url
      }
      this.setData(patch)
      if (addedCount > 0) m.tip('已上传 ' + addedCount + ' 张图')
    } catch (error) {
      if (error && error.authRequired) {
        m.setAdminToken('')
        this.setData({ merchantAuthed: false, merchantInfo: {} })
        m.tip('商家登录已过期，请重新登录')
      } else {
        m.tip((error && error.message) || '部分图片上传失败')
      }
    } finally {
      this.setData({ prodUploading: false })
    }
  },
  setProdCover(event) {
    const idx = Number(event.currentTarget.dataset.index)
    const list = [...(this.data.prodForm.images || [])]
    const item = list[idx]
    if (!item) return
    list.splice(idx, 1)
    list.unshift(item)
    this.setData({
      'prodForm.image': item.raw,
      'prodForm.coverUrl': item.url,
      'prodForm.images': list
    })
    m.tip('已设为封面图')
  },
  removeProdGalleryImage(event) {
    const idx = Number(event.currentTarget.dataset.index)
    const list = [...(this.data.prodForm.images || [])]
    const removed = list.splice(idx, 1)[0]
    if (!removed) return
    const patch = { 'prodForm.images': list }
    if (this.data.prodForm.image === removed.raw) {
      const fallbackRaw = list[0] ? list[0].raw : 'gift'
      patch['prodForm.image'] = fallbackRaw
      patch['prodForm.coverUrl'] = m.picture(fallbackRaw)
    }
    this.setData(patch)
  },
  prodSkuInput(event) {
    const { index, field } = event.currentTarget.dataset
    const skus = [...(this.data.prodForm.skus || [])]
    if (!skus[index]) return
    skus[index] = { ...skus[index], [field]: event.detail.value }
    this.setData({ 'prodForm.skus': skus })
  },
  addProdSku() {
    const skus = [...(this.data.prodForm.skus || [])]
    if (skus.length >= 20) return m.tip('最多配置 20 个规格')
    skus.push({ id: '', label: '', priceYuan: '', origYuan: '', stock: '50' })
    this.setData({ 'prodForm.skus': skus })
  },
  removeProdSku(event) {
    const idx = Number(event.currentTarget.dataset.index)
    const skus = [...(this.data.prodForm.skus || [])]
    if (skus.length <= 1) return m.tip('至少保留 1 个商品规格')
    skus.splice(idx, 1)
    this.setData({ 'prodForm.skus': skus })
  },
  saveMerchantProduct() {
    if (this.data.prodUploading) return m.tip('图片正在上传中，请稍候')
    const f = this.data.prodForm || {}
    const name = String(f.name || '').trim()
    if (!name || name.length > 50) return m.tip('请填写 1–50 字的商品名称')
    const rawSkus = f.skus || []
    if (!rawSkus.length) return m.tip('请至少配置 1 个商品规格')
    const parsedSkus = []
    for (let i = 0; i < rawSkus.length; i++) {
      const s = rawSkus[i]
      const label = String(s.label || '').trim()
      if (!label) return m.tip('请填写第 ' + (i + 1) + ' 个规格的名称')
      const priceNum = Number(s.priceYuan)
      const price = Math.round(priceNum * 100)
      if (!Number.isFinite(priceNum) || price < 1) return m.tip('请为「' + label + '」填写大于 0 的售价')
      const origRaw = String(s.origYuan || '').trim()
      const originalPrice = origRaw ? Math.round(Number(origRaw) * 100) : 0
      if (origRaw && (!Number.isFinite(originalPrice) || originalPrice < 0)) return m.tip('「' + label + '」划线价格式有误')
      const stock = parseInt(String(s.stock != null ? s.stock : ''), 10)
      if (!Number.isFinite(stock) || stock < 0 || stock > 99999) return m.tip('「' + label + '」库存应为 0–99999')
      parsedSkus.push({ id: s.id || '', label, price, originalPrice, stock })
    }
    const existing = this.data.editingProdId ? this.data.merchantProducts.find(p => p.id === this.data.editingProdId) : null
    const galleryRaw = (f.images || []).map(x => x.raw).filter(Boolean)
    const cover = String(f.image || '').trim() || galleryRaw[0] || 'strawberry'
    const images = galleryRaw.length
      ? [cover, ...galleryRaw.filter(x => x !== cover)].slice(0, 6)
      : []
    this.submit(async () => {
      const payload = {
        name,
        category: f.category || 'fruit',
        origin: String(f.origin || '').trim(),
        tag: String(f.tag || '').trim(),
        image: cover,
        images,
        description: String(f.description || '').trim(),
        onSale: existing ? existing.onSale : true,
        selfOperated: !!f.selfOperated,
        featured: !!f.featured,
        skus: parsedSkus
      }
      if (this.data.editingProdId) await m.admin('/products/' + this.data.editingProdId, 'PUT', payload)
      else await m.admin('/products', 'POST', payload)
      const wasEditing = !!this.data.editingProdId
      this.setData({ prodEditorOpen: false, editingProdId: '' })
      await this.load()
      m.tip(wasEditing ? '商品信息已更新' : '新商品已上架')
    })
  },
  async deleteMerchantProduct() {
    const id = this.data.editingProdId
    if (!id) return
    const ok = await m.confirm('删除商品', '确定删除「' + (this.data.prodForm.name || '该商品') + '」？删除后不可恢复。')
    if (!ok) return
    this.submit(async () => {
      await m.admin('/products/' + id, 'DELETE')
      this.setData({ prodEditorOpen: false, editingProdId: '' })
      await this.load()
      m.tip('商品已删除')
    })
  },
  toggleMerchantSale(event) {
    const id = event.currentTarget.dataset.id
    const p = this.data.merchantProducts.find(x => x.id === id)
    if (!p) return
    this.submit(async () => {
      const payload = {
        name: p.name, category: p.category, origin: p.origin, tag: p.tag, image: p.image,
        description: p.description, onSale: !p.onSale, selfOperated: p.selfOperated, featured: p.featured, skus: p.skus
      }
      if (Array.isArray(p.images) && p.images.length) payload.images = p.images
      await m.admin('/products/' + id, 'PUT', payload)
      await this.load()
      m.tip(p.onSale ? '已下架' : '已上架')
    })
  },
  async merchantShip(event) {
    const id = event.currentTarget.dataset.id
    const tracking = await m.confirm('订单发货', '请输入物流单号（如：顺丰 SF123456）', true)
    if (!tracking) return
    this.submit(async () => {
      await m.admin('/orders/' + id + '/ship', 'POST', { tracking })
      await this.load()
      m.tip('已发货')
    })
  },
  async merchantRefundAction(event) {
    const { id, act } = event.currentTarget.dataset
    const isApprove = act === 'approve-refund'
    const ok = await m.confirm(
      isApprove ? '同意退款' : '驳回售后',
      isApprove ? '确认同意该笔订单退款？商品库存与已用权益将按规则退回。' : '确认驳回该笔售后申请？订单将恢复至申请前状态。'
    )
    if (!ok) return
    this.submit(async () => {
      await m.admin('/orders/' + id + '/' + act, 'POST', {})
      await this.load()
      m.tip(isApprove ? '已同意退款' : '已驳回售后')
    })
  },
  storeFormInput(event) {
    this.setData({ merchantStore: { ...this.data.merchantStore, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  saveMerchantStore() {
    const st = this.data.merchantStore || {}
    if (!String(st.name || '').trim()) return m.tip('请填写店铺名称')
    const coords = this._merchantStoreCoords || {}
    const payload = {
      ...st,
      latitude: st.latitude != null && st.latitude !== '' ? st.latitude : (coords.latitude || ''),
      longitude: st.longitude != null && st.longitude !== '' ? st.longitude : (coords.longitude || '')
    }
    this.submit(async () => {
      await m.admin('/store', 'PUT', payload)
      await this.load()
      m.tip('店铺配置已保存')
    })
  },

  openProductReviews() {
    const p = this.data.product
    if (!p || !p.id) return
    wx.navigateTo({
      url: `/pages/reviews/index?mode=list&productId=${encodeURIComponent(p.id)}&productName=${encodeURIComponent(p.name || '')}`
    })
  },
  async onProductReviewHelpful(e) {
    const id = e && e.detail && e.detail.id
    if (!id) return
    if (!m.requireLogin(this.currentRoute())) return
    try {
      const res = await m.reviewService.toggleHelpful(id)
      const list = (this.data.productReviews || []).map(item =>
        item.id === id ? { ...item, helpfulCount: res.helpfulCount, likedByMe: res.likedByMe } : item
      )
      this.setData({ productReviews: list })
    } catch (err) {
      if (err && err.authRequired) return this.requireLogin()
      m.tip((err && err.message) || '点赞失败')
    }
  },
  openOrderReview(e) {
    const { sku, name, label, image } = e.currentTarget.dataset
    const ord = this.data.order
    if (!ord || !ord.id || !sku) return
    wx.navigateTo({
      url: `/pages/reviews/index?mode=compose&orderId=${encodeURIComponent(ord.id)}&skuId=${encodeURIComponent(sku)}&productName=${encodeURIComponent(name || '')}&skuLabel=${encodeURIComponent(label || '')}&image=${encodeURIComponent(image || '')}`
    })
  },
  openOrderAppendReview(e) {
    const { reviewId, name, label } = e.currentTarget.dataset
    if (!reviewId) return
    wx.navigateTo({
      url: `/pages/reviews/index?mode=append&reviewId=${encodeURIComponent(reviewId)}&productName=${encodeURIComponent(name || '')}&skuLabel=${encodeURIComponent(label || '')}`
    })
  },
  openMerchantAnalytics(e) {
    const tab = (e.currentTarget && e.currentTarget.dataset.tab) || 'overview'
    wx.navigateTo({
      url: `/pages/merchant-analytics/index?tab=${encodeURIComponent(tab)}`
    })
  },

  async submit(task) {
    if (this.data.sending) return
    this.setData({ sending: true })
    try { await task() }
    catch (error) {
      if (error && error.authRequired) {
        if (this.data.mode === 'merchant') {
          m.setAdminToken('')
          this.setData({ merchantAuthed: false, merchantInfo: {} })
          m.tip(error.message || '商家登录已过期，请重新登录')
        } else {
          m.tip(error.message || '请先登录后继续')
          this.requireLogin()
        }
      } else {
        m.tip((error && error.message) || '操作失败，请稍后重试')
      }
    }
    finally { this.setData({ sending: false }) }
  },
  onShareAppMessage() {
    if (this.data.mode === 'product' && this.data.product) {
      return { title: this.data.product.name + ' · ¥' + this.data.product.shownPrice, path: m.route('product', { id: this.data.product.id }) }
    }
    return { title: (m.config.appName || '鲜果集') + ' · 当季鲜果直采', path: '/pages/home/index' }
  }
})
