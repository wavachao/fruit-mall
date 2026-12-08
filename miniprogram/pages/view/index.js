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
const sorting = [
  { id: '', name: '综合' }, { id: 'sales', name: '销量' }, { id: 'price', name: '价格' }
]
const drawSlots = [
  { title: '10 积分', sub: '每日幸运奖' }, { title: '满59减5', sub: '新人礼券' },
  { title: '20 积分', sub: '果粉福利' }, { title: '满99减10', sub: '鲜果满减' },
  { title: '30 积分', sub: '超级好运' }, { title: '特权体验', sub: '会员专享' }
]
const photoPresets = [
  { id: 'strawberry', name: '草莓' }, { id: 'grape', name: '青提' }, { id: 'orange', name: '脐橙' },
  { id: 'blueberry', name: '蓝莓' }, { id: 'apple', name: '苹果' }, { id: 'mango', name: '芒果' },
  { id: 'mushroom', name: '香菇' }, { id: 'date', name: '红枣' }, { id: 'chili', name: '剁椒' },
  { id: 'bacon', name: '腊肉' }, { id: 'gift', name: '礼盒' }
]
const draftKey = 'fruitmall.checkout'
const blankAddress = { name: '', phone: '', region: '', detail: '', default: false }
const blankProdForm = { name: '', category: 'fruit', origin: '', tag: '当季直发', label: '500g', price: '29.90', origPrice: '39.90', stock: '50', image: 'strawberry', description: '' }
const catalogModes = ['catalog', 'product', 'inquiry']

Page({
  data: {
    titles, sorting: m.config.catalogOnly ? [] : sorting, states, drawSlots, photoPresets,
    mode: '', options: {}, busy: true, sending: false, error: '',
    items: [], categories: [], query: '', category: '', sort: '', selfOnly: false, inStock: false,
    status: '', selected: {}, detailTab: 'details', cartCount: 0,
    profile: {}, address: blankAddress, addressList: [], selectedAddress: {}, qty: 1, specs: [],
    sheet: '', form: {}, selectedTotal: '0.00', freeShipGap: '99.00', freeShipReady: false,
    note: '', kind: 'goods', usePass: false, demo: m.config.demo, catalogOnly: m.config.catalogOnly,
    campaigns: [], groups: [],
    // Customer auth state
    loginTab: 'phone', loginForm: { phone: '', password: '', name: '' }, storeName: m.config.appName || '鲜果集',
    // Merchant workbench state
    merchantAuthed: false, merchantInfo: {}, merchantUser: 'boss', merchantPass: '',
    merchantTab: 'products', merchantStats: {}, merchantProducts: [], merchantOrders: [],
    merchantStore: {}, prodEditorOpen: false, editingProdId: '', prodForm: { ...blankProdForm }, catIndex: 0
  },

  onLoad(options) {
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
      editing: !!options.id, choose: options.choose === '1', business: options.id === 'business',
      kind: this.draft ? this.draft.kind : 'goods'
    })
    wx.setNavigationBarTitle({ title: titles[mode] })
  },

  onShow() { this.load() },

  async load() {
    const { mode, options } = this.data
    if (authModes.includes(mode) && !m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login') })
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
          const [products, categories] = await Promise.all([m.request(url), m.request('/categories')])
          show({
            items: products.map(m.presentation),
            categories: [{ id: '', name: '全部商品' }, ...categories]
          })
          break
        }
        case 'product': {
          const p = m.presentation(await m.request('/products/' + options.id))
          const specs = (p.skus || []).map(s => ({
            ...s,
            shownPrice: m.money(s.price),
            origText: s.originalPrice && s.originalPrice > s.price ? m.money(s.originalPrice) : ''
          }))
          const sku = specs.find(s => this.data.sku && s.id === this.data.sku.id && s.stock > 0) || specs.find(s => s.stock > 0) || specs[0]
          show({ product: p, specs, sku, qty: Math.max(1, Math.min(this.data.qty, (sku && sku.stock) || 1)) })
          wx.setNavigationBarTitle({ title: p.name })
          if (m.config.catalogOnly || !m.isLoggedIn()) break
          try {
            const profile = await m.account('/me')
            show({
              favorite: (profile.favorites || []).includes(p.id),
              cartCount: (profile.cart || []).reduce((n, l) => n + l.qty, 0)
            })
            if (!this.recorded) {
              this.recorded = true
              await m.account('/history/' + p.id, 'PUT', {})
            }
          } catch { this.recorded = false }
          break
        }
        case 'cart': {
          const items = (await m.account('/cart')).map(m.bindLine)
          const selected = this.cartLoaded ? { ...this.data.selected } : {}
          for (const item of items) {
            if (!this.cartLoaded) selected[item.sku] = true
          }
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
        case 'order':
          show({ order: m.bindOrder(await m.account('/orders/' + options.id)) })
          break
        case 'addresses': {
          const profile = await m.account('/me')
          show({ addressList: profile.addresses || [] })
          break
        }
        case 'address': {
          const profile = await m.account('/me')
          const address = (profile.addresses || []).find(a => a.id === options.id)
          show({ address: address || { ...blankAddress }, editing: !!address })
          break
        }
        case 'favorites':
        case 'history': {
          const [profile, products] = await Promise.all([m.account('/me'), m.request('/products')])
          const list = mode === 'history' ? profile.history : profile.favorites
          show({ items: (list || []).map(id => products.find(p => p.id === id)).filter(Boolean).map(m.presentation) })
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
          const claimed = (profile.coupons || []).map(c => c.id)
          show({
            profile: this.bindProfile(profile),
            rewards: rewards.filter(c => mode !== 'points' || c.points > 0)
              .map(c => ({ ...c, amountText: m.money(c.amount), minimumText: m.money(c.minimum), claimed: claimed.includes(c.id) }))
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
            campaigns: (campaigns || []).map(c => ({
              ...c, photo: m.picture(c.image), priceText: m.money(c.price), origText: m.money(c.originalPrice),
              savedText: m.money(Math.max(0, c.originalPrice - c.price))
            }))
          })
          break
        }
        case 'group': {
          const [campaigns, groups] = await Promise.all([m.request('/campaigns?kind=group'), m.request('/groups')])
          show({
            campaigns: (campaigns || []).map(c => ({
              ...c, photo: m.picture(c.image), priceText: m.money(c.price), origText: m.money(c.originalPrice)
            })),
            groups: (groups || []).map(g => ({
              ...g, photo: m.picture(g.image), priceText: m.money(g.price),
              remaining: Math.max(0, g.targetSize - (g.members || []).length)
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
            } catch {
              m.setAdminToken('')
              show({ merchantAuthed: false, merchantInfo: {} })
            }
          } else {
            show({ merchantAuthed: false, merchantInfo: {} })
          }
          break
        }
      }
    } catch (error) {
      if (error.authRequired) {
        return wx.redirectTo({ url: m.route('login') })
      }
      show({ error: error.message })
    } finally {
      show({ busy: false })
    }
  },

  async loadMerchantData(show) {
    const [me, stats, products, orders, store, categories] = await Promise.all([
      m.admin('/auth/me'), m.admin('/stats'), m.admin('/products'), m.admin('/orders'), m.admin('/store'), m.admin('/categories')
    ])
    show({
      merchantAuthed: true,
      merchantInfo: me,
      merchantStats: { ...stats, revenueText: m.money(stats.revenue) },
      merchantProducts: products.map(m.presentation),
      merchantOrders: orders.map(m.bindOrder),
      merchantStore: store,
      categories
    })
  },

  bindProfile(profile) {
    const pass = profile.pass
    return {
      ...profile, checked: profile.checkIn === m.today(),
      coupons: (profile.coupons || []).map(c => ({ ...c, amountText: m.money(c.amount), minimumText: m.money(c.minimum) })),
      prizes: (profile.prizes || []).map(p => ({ ...p, day: p.day || m.date(p.date) })),
      pass: pass && { ...pass, balanceText: m.money(pass.balance), day: m.date(pass.expiresAt), active: new Date(pass.expiresAt) > new Date() }
    }
  },

  go(event) {
    const { mode, id } = event.currentTarget.dataset
    m.open(mode, id ? { id } : {})
  },
  home() { wx.reLaunch({ url: '/pages/home/index' }) },
  queryInput(event) { this.setData({ query: event.detail.value }) },
  search() { this.load() },
  clear() { this.setData({ query: '' }); this.load() },
  chooseCategory(event) { this.setData({ category: event.currentTarget.dataset.id }); this.load() },
  toggleSelf() { this.setData({ selfOnly: !this.data.selfOnly }); this.load() },
  toggleStock() { this.setData({ inStock: !this.data.inStock }); this.load() },
  orderTab(event) { this.setData({ status: event.currentTarget.dataset.id }); this.load() },
  changeSort(event) {
    let id = event.currentTarget.dataset.id
    if (id === 'price' && this.data.sort === 'price') id = 'price-desc'
    this.setData({ sort: id })
    this.load()
  },
  detailTab(event) { this.setData({ detailTab: event.currentTarget.dataset.id }) },

  async quickAddCatalog(event) {
    const { sku, name } = event.currentTarget.dataset
    if (!sku || !m.requireLogin()) return
    this.submit(async () => {
      await m.account('/cart/' + sku, 'PUT', { delta: 1 })
      m.tip('已加入购物车：' + (name || ''))
    })
  },

  zoom() {
    const photo = this.data.product.photo
    wx.previewImage({ current: photo, urls: [photo] })
  },
  async favorite() {
    if (!m.requireLogin()) return
    if (this.savingFavorite) return
    this.savingFavorite = true
    try {
      const value = !this.data.favorite
      await m.account('/favorites/' + this.data.product.id, 'PUT', { selected: value })
      this.setData({ favorite: value })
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
    const qty = this.data.qty + Number(event.currentTarget.dataset.delta)
    if (qty >= 1 && qty <= this.data.sku.stock) this.setData({ qty })
  },
  confirmSKU() {
    const { sku, qty, sheet } = this.data
    if (!sku || !sku.stock) return m.tip('当前规格已售罄')
    if (!m.requireLogin()) {
      this.setData({ sheet: '' })
      return
    }
    if (sheet === 'buy') {
      this.setData({ sheet: '' })
      return m.open('checkout', { sku: sku.id, qty })
    }
    this.submit(async () => {
      const lines = await m.account('/cart/' + sku.id, 'PUT', { delta: qty })
      this.setData({ sheet: '', cartCount: (lines || []).reduce((n, l) => n + l.qty, 0) })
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
    const totalCents = active.reduce((sum, item) => sum + item.price * item.qty, 0)
    const gap = Math.max(0, 9900 - totalCents)
    return {
      items, selected,
      allSelected: !!items.length && active.length === items.length,
      selectedCount: active.length,
      selectedTotal: m.money(totalCents),
      freeShipReady: totalCents >= 9900,
      freeShipGap: m.money(gap)
    }
  },
  toggleLine(event) {
    const id = event.currentTarget.dataset.id
    const selected = { ...this.data.selected, [id]: !this.data.selected[id] }
    this.setData(this.cartState(this.data.items, selected))
  },
  toggleAll() {
    const selected = {}
    for (const item of this.data.items) selected[item.sku] = !this.data.allSelected
    this.setData(this.cartState(this.data.items, selected))
  },
  async editCart(event) {
    const { id, delta } = event.currentTarget.dataset
    const item = this.data.items.find(i => i.sku === id)
    if (!item) return
    const qty = Number(delta) === 0 ? 0 : item.qty + Number(delta)
    if (qty <= 0 && !await m.confirm('移除商品', '从购物车移除此规格？')) return
    this.submit(async () => {
      const items = (await m.account('/cart/' + id, 'PUT', { qty })).map(m.bindLine)
      this.setData(this.cartState(items, this.data.selected))
    })
  },
  checkoutCart() {
    const items = this.data.items.filter(i => this.data.selected[i.sku]).map(i => ({ sku: i.sku, qty: i.qty }))
    if (!items.length) return m.tip('请选择要结算的商品')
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
  async requote() {
    const revision = (this.quoteRevision || 0) + 1
    this.quoteRevision = revision
    this.setData({ calculating: true, quoteError: '' })
    try {
      const quote = await m.account('/quote', 'POST', this.orderRequest())
      if (revision !== this.quoteRevision) return
      this.setData({
        quote: m.bindOrder({ ...quote, id: '' }),
        eligibleCoupons: (this.data.profile.coupons || []).filter(c => !c.used && c.minimum <= quote.subtotal)
      })
    } catch (error) {
      if (revision === this.quoteRevision) this.setData({ quoteError: error.message, quote: null })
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
    this.setData({ address: { ...this.data.address, region: event.detail.value.join(' ') } })
  },
  async importAddress() {
    wx.chooseAddress({
      success: a => this.setData({
        address: {
          ...this.data.address, name: a.userName, phone: a.telNumber,
          region: [a.provinceName, a.cityName, a.countyName].filter(Boolean).join(' '), detail: a.detailInfo
        }
      }),
      fail: () => m.tip('也可以手动填写地址')
    })
  },
  saveAddress() {
    this.submit(async () => {
      const address = this.data.address
      await m.account('/addresses/' + (address.id || 'new'), 'PUT', address)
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
  async chooseCoupon() {
    const coupons = this.data.eligibleCoupons || []
    const list = ['不使用优惠券', ...coupons.map(c => c.title + ' −¥' + c.amountText)]
    const index = await new Promise(resolve => wx.showActionSheet({
      itemList: list, success: r => resolve(r.tapIndex), fail: () => resolve(-1)
    }))
    if (index < 0) return
    const coupon = coupons[index - 1]
    this.setData({ couponId: coupon ? coupon.id : '', couponTitle: coupon ? coupon.title : '' })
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
    this.submit(async () => {
      const profile = await m.account('/check-in', 'POST', {})
      this.setData({ profile: this.bindProfile(profile) })
      m.tip('签到成功 +10 积分')
    })
  },
  claimCoupon(event) {
    const id = event.currentTarget.dataset.id
    this.submit(async () => {
      await m.account('/coupons', 'POST', { id })
      await this.load()
      m.tip('已放入券包')
    })
  },
  draw() {
    this.submit(async () => {
      const prize = await m.account('/draw', 'POST', {})
      await this.load()
      await m.confirm('恭喜中奖', prize.title)
    })
  },
  async editNickname() {
    const name = await m.confirm('修改昵称', this.data.profile.name || '输入昵称', true)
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
    if (!m.config.catalogOnly && !m.requireLogin()) return
    this.submit(async () => {
      const send = m.config.catalogOnly ? m.request : m.account
      await send('/inquiries', 'POST', {
        ...this.data.form, type: this.data.business ? 'business' : 'customer',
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
      if (getCurrentPages().length > 1) wx.navigateBack()
      else wx.reLaunch({ url: '/pages/home/index?tab=me' })
    }, 350)
  },
  doWechatLogin() {
    this.submit(async () => {
      await m.wechatLogin()
      this.finishLogin()
    })
  },
  doPhoneAuth() {
    const { phone, password, name } = this.data.loginForm
    this.submit(async () => {
      if (this.data.loginTab === 'register') await m.phoneRegister(phone, password, name)
      else await m.phoneLogin(phone, password)
      this.finishLogin()
    })
  },
  async bindPhoneAction() {
    const phone = await m.confirm('绑定手机号', '请输入 11 位手机号', true)
    if (!phone) return
    const password = await m.confirm('设置登录密码', '请设置 6 位以上登录密码', true)
    if (!password) return
    this.submit(async () => {
      const profile = await m.account('/auth/bind-phone', 'POST', { phone, password })
      this.setData({ profile: this.bindProfile(profile) })
      m.tip('手机号已绑定，可用于密码登录')
    })
  },
  async customerLogout() {
    if (!await m.confirm('退出登录', '确定退出当前顾客账号？')) return
    await m.logout()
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
  openProdEditor(event) {
    const id = event.currentTarget.dataset.id || ''
    const existing = id ? this.data.merchantProducts.find(p => p.id === id) : null
    const firstSku = existing && existing.skus && existing.skus[0]
    const catIdx = existing ? Math.max(0, this.data.categories.findIndex(c => c.id === existing.category)) : 0
    this.setData({
      prodEditorOpen: true,
      editingProdId: id,
      catIndex: catIdx,
      prodForm: existing ? {
        name: existing.name,
        category: existing.category,
        origin: existing.origin || '',
        tag: existing.tag || '',
        label: firstSku ? firstSku.label : '500g',
        price: firstSku ? m.money(firstSku.price) : m.money(existing.price),
        origPrice: firstSku && firstSku.originalPrice ? m.money(firstSku.originalPrice) : '',
        stock: String(firstSku ? firstSku.stock : 50),
        image: existing.image || 'strawberry',
        description: existing.description || ''
      } : { ...blankProdForm }
    })
  },
  closeProdEditor() { this.setData({ prodEditorOpen: false }) },
  prodFormInput(event) {
    this.setData({ prodForm: { ...this.data.prodForm, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  pickProdCat(event) {
    const idx = Number(event.detail.value)
    const cat = this.data.categories[idx]
    if (cat) this.setData({ catIndex: idx, 'prodForm.category': cat.id })
  },
  pickProdPhoto(event) {
    this.setData({ 'prodForm.image': event.currentTarget.dataset.id })
  },
  saveMerchantProduct() {
    const f = this.data.prodForm
    const price = Math.round(Number(f.price || 0) * 100)
    const origPrice = Math.round(Number(f.origPrice || 0) * 100)
    const stock = parseInt(f.stock || '0', 10)
    const existing = this.data.editingProdId ? this.data.merchantProducts.find(p => p.id === this.data.editingProdId) : null
    const skus = existing && existing.skus && existing.skus.length > 1
      ? existing.skus.map((s, idx) => idx === 0 ? { ...s, label: f.label, price, originalPrice: origPrice, stock } : s)
      : [{ id: existing && existing.skus && existing.skus[0] ? existing.skus[0].id : '', label: f.label || '标准装', price, originalPrice: origPrice, stock }]
    this.submit(async () => {
      const payload = {
        name: f.name, category: f.category || 'fruit', origin: f.origin, tag: f.tag,
        image: f.image || 'strawberry', description: f.description,
        onSale: existing ? existing.onSale : true, selfOperated: true, featured: true, skus
      }
      if (this.data.editingProdId) await m.admin('/products/' + this.data.editingProdId, 'PUT', payload)
      else await m.admin('/products', 'POST', payload)
      this.setData({ prodEditorOpen: false })
      await this.load()
      m.tip(this.data.editingProdId ? '商品价格与库存已更新' : '新商品已上架')
    })
  },
  toggleMerchantSale(event) {
    const id = event.currentTarget.dataset.id
    const p = this.data.merchantProducts.find(x => x.id === id)
    if (!p) return
    this.submit(async () => {
      await m.admin('/products/' + id, 'PUT', {
        name: p.name, category: p.category, origin: p.origin, tag: p.tag, image: p.image,
        description: p.description, onSale: !p.onSale, selfOperated: p.selfOperated, featured: p.featured, skus: p.skus
      })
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
  merchantRefundAction(event) {
    const { id, act } = event.currentTarget.dataset
    this.submit(async () => {
      await m.admin('/orders/' + id + '/' + act, 'POST', {})
      await this.load()
      m.tip('售后已处理')
    })
  },
  storeFormInput(event) {
    this.setData({ merchantStore: { ...this.data.merchantStore, [event.currentTarget.dataset.id]: event.detail.value } })
  },
  saveMerchantStore() {
    this.submit(async () => {
      await m.admin('/store', 'PUT', this.data.merchantStore)
      await this.load()
      m.tip('店铺配置已保存')
    })
  },

  async submit(task) {
    if (this.data.sending) return
    this.setData({ sending: true })
    try { await task() }
    catch (error) { m.tip(error.message) }
    finally { this.setData({ sending: false }) }
  },
  onShareAppMessage() {
    if (this.data.mode === 'product' && this.data.product) {
      return { title: this.data.product.name + ' · ¥' + this.data.product.shownPrice, path: m.route('product', { id: this.data.product.id }) }
    }
    return { title: (m.config.appName || '鲜果集') + ' · 当季鲜果直采', path: '/pages/home/index' }
  }
})
