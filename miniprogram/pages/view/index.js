const m = require('../../lib/mall')

const titles = {
  catalog: '选购商品', product: '商品详情', cart: '购物车', checkout: '确认订单', orders: '我的订单',
  order: '订单详情', addresses: '收货地址', address: '编辑收货地址', favorites: '我的收藏',
  history: '浏览足迹', follow: '我的关注', pass: '卡券详情', checkin: '每日签到', points: '积分商城',
  coupons: '领券中心', wallet: '我的券包', settings: '设置', inquiry: '在线留言', draw: '幸运大转盘',
  prizes: '中奖记录', group: '拼团活动', bargain: '我的砍价', flash: '限时抢购',
  contest: '分享大赛', stored: '联盟储值卡', creator: '创客', earn: '赚购物券'
}
const states = [
  { id: '', name: '全部' }, { id: 'unpaid', name: '待付款' }, { id: 'paid', name: '待发货' },
  { id: 'shipped', name: '待收货' }, { id: 'after-sale', name: '退换货' }
]
const sorting = [
  { id: '', name: '综合' }, { id: 'sales', name: '销量' }, { id: 'price', name: '价格' }
]
const modes = {
  group: ['拼团活动', '我的拼团', '我的推广'], bargain: ['砍价活动', '我的砍价'],
  flash: ['限时抢购', '我的推广'], contest: ['进行中', '未开始', '已结束'],
  stored: [], draw: ['进行中', '即将开始', '已结束']
}
const info = {
  group: '暂无开放的拼团商品', bargain: '暂无可参与的砍价活动', flash: '暂无限时抢购活动',
  contest: '暂无分享大赛', stored: '暂无可用的商家储值卡', creator: '暂无开放的创客活动', earn: '暂无赚券任务'
}
const draftKey = 'fruitmall.checkout'
const blankAddress = { name: '', phone: '', region: '', detail: '', default: false }
const catalogModes = ['catalog', 'product', 'inquiry']

Page({
  data: {
    titles, sorting: m.config.catalogOnly ? [] : sorting, states, mode: '', options: {}, busy: true, sending: false, error: '',
    items: [], categories: [], query: '', category: '', sort: '', filterOpen: false, inStock: false,
    status: '', selected: {}, activityTab: 0, activityTabs: [], detailTab: 'details',
    profile: {}, address: blankAddress, addressList: [], selectedAddress: {}, qty: 1, specs: [],
    sheet: '', form: {}, selectedTotal: '0.00', note: '', kind: 'goods', usePass: false,
    demo: m.config.demo, catalogOnly: m.config.catalogOnly
  },

  onLoad(options) {
    const allowed = titles[options.mode] && (!m.config.catalogOnly || catalogModes.includes(options.mode))
    const mode = allowed ? options.mode : 'catalog'
    if (mode === 'checkout') {
      const draft = options.pass ? { kind: 'pass', items: [] }
        : options.sku ? { kind: 'goods', items: [{ sku: options.sku, qty: Number(options.qty) }] }
          : (wx.getStorageSync(draftKey) || { kind: 'goods', items: [] })
      this.draft = draft
      this.requestID = Date.now().toString(36) + '-' + Math.random().toString(36).slice(2)
    }
    this.setData({
      mode, options, category: options.category || '', status: options.status || '',
      activityTabs: modes[mode] || [], activityText: info[mode] || '',
      editing: !!options.id, choose: options.choose === '1', business: options.id === 'business',
      kind: this.draft ? this.draft.kind : 'goods'
    })
    wx.setNavigationBarTitle({ title: titles[mode] })
  },

  onShow() { this.load() },

  async load() {
    const { mode, options } = this.data
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => {
      if (this.loadRevision === revision) this.setData(data)
    }
    show({ busy: true, error: '' })
    try {
      switch (mode) {
        case 'catalog': {
          const { category, query, sort, inStock } = this.data
          const [products, categories] = await Promise.all([
            m.request('/products?category=' + encodeURIComponent(category) + '&q=' + encodeURIComponent(query) + '&sort=' + sort + '&stock=' + (inStock ? '1' : '0')),
            m.request('/categories')
          ])
          show({ items: products.map(m.presentation), categories: [{ id: '', name: '全部' }, ...categories] })
          break
        }
        case 'product': {
          const p = m.presentation(await m.request('/products/' + options.id))
          const specs = p.skus.map(s => ({ ...s, shownPrice: m.money(s.price) }))
          const sku = specs.find(s => this.data.sku && s.id === this.data.sku.id && s.stock > 0) || specs.find(s => s.stock > 0) || specs[0]
          show({ product: p, specs, sku, qty: Math.max(1, Math.min(this.data.qty, sku.stock)) })
          wx.setNavigationBarTitle({ title: p.name })
          if (m.config.catalogOnly) break
          try {
            const profile = await m.account('/me')
            show({ favorite: (profile.favorites || []).includes(p.id) })
            if (!this.recorded) {
              this.recorded = true
              await m.account('/history/' + p.id, 'PUT', {})
            }
          } catch (error) {
            this.recorded = false
          }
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
        case 'draw':
          show({ profile: this.bindProfile(await m.account('/me')) })
          break
        case 'inquiry':
          if (options.product) show({ inquiryProduct: await m.request('/products/' + encodeURIComponent(options.product)) })
          break
      }
    } catch (error) {
      show({ error: error.message })
    } finally {
      show({ busy: false })
    }
  },

  bindProfile(profile) {
    const pass = profile.pass
    return {
      ...profile, checked: profile.checkIn === m.today(),
      coupons: (profile.coupons || []).map(c => ({ ...c, amountText: m.money(c.amount), minimumText: m.money(c.minimum) })),
      prizes: (profile.prizes || []).map(p => ({ ...p, day: m.date(p.date) })),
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
  orderTab(event) { this.setData({ status: event.currentTarget.dataset.id }); this.load() },
  changeSort(event) {
    let id = event.currentTarget.dataset.id
    if (id === 'price' && this.data.sort === 'price') id = 'price-desc'
    this.setData({ sort: id })
    this.load()
  },
  toggleFilter() { this.setData({ filterOpen: !this.data.filterOpen }) },
  filterStock(event) { this.setData({ inStock: event.detail.value }); this.load() },
  activityTab(event) { this.setData({ activityTab: Number(event.currentTarget.dataset.index) }) },
  detailTab(event) { this.setData({ detailTab: event.currentTarget.dataset.id }) },

  zoom() {
    const photo = this.data.product.photo
    wx.previewImage({ current: photo, urls: [photo] })
  },
  async favorite() {
    if (this.savingFavorite) return
    this.savingFavorite = true
    try {
      const value = !this.data.favorite
      await m.account('/favorites/' + this.data.product.id, 'PUT', { selected: value })
      this.setData({ favorite: value })
      m.tip(value ? '已收藏' : '已取消收藏')
    } catch (error) { m.tip(error.message) }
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
    if (!sku.stock) return m.tip('当前规格已售罄')
    if (sheet === 'buy') {
      this.setData({ sheet: '' })
      return m.open('checkout', { sku: sku.id, qty })
    }
    this.submit(async () => {
      await m.account('/cart/' + sku.id, 'PUT', { delta: qty })
      this.setData({ sheet: '' })
      m.tip('已加入购物车')
    })
  },
  buyPass() { m.open('checkout', { pass: '1' }) },

  cartState(items, selected) {
    const active = items.filter(item => selected[item.sku])
    return {
      items, selected, allSelected: !!items.length && active.length === items.length,
      selectedCount: active.length, selectedTotal: m.money(active.reduce((sum, item) => sum + item.price * item.qty, 0))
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
      requestId: this.requestID, ...this.draft, addressId: this.data.selectedAddress.id || '',
      couponId: this.data.couponId || '', usePass: this.data.usePass, note: this.data.note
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
    if (action === 'pay' && this.data.demo && !await m.confirm('模拟支付', '本次演示不会产生实际扣款。')) return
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
      m.tip('已签到')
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
      await m.confirm('抽奖结果', prize.title)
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
  async submit(task) {
    if (this.data.sending) return
    this.setData({ sending: true })
    try { await task() }
    catch (error) { m.tip(error.message) }
    finally { this.setData({ sending: false }) }
  },
  onShareAppMessage() {
    if (this.data.mode === 'product' && this.data.product) {
      return { title: this.data.product.name, path: m.route('product', { id: this.data.product.id }) }
    }
    return { title: (m.config.appName || '鲜果集') + ' · 当季鲜果', path: '/pages/home/index' }
  }
})
