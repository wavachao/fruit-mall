const m = require('../../lib/mall')
const pb = require('../../lib/page-base')
const catalogService = require('../../services/catalog')
const tradeService = require('../../services/trade')

const sorting = [
  { id: '', name: '综合' },
  { id: 'sales', name: '销量' },
  { id: 'price', name: '价格' }
]

Page({
  data: {
    sorting: m.config.catalogOnly ? [] : sorting,
    hotKeywords: [],
    busy: true,
    sending: false,
    error: '',
    items: [],
    categories: [],
    query: '',
    category: '',
    sort: '',
    selfOnly: false,
    inStock: false,
    searchFocus: false,
    catScrollTop: 0,
    catCartCounts: {},
    cartCount: 0,
    catalogOnly: m.config.catalogOnly,
    themeClass: 'theme-light',
    glassClass: 'glass-on',
    flyOrbs: [],
    cartBump: false
  },

  onStorefrontChange(sf) {
    const kws = (sf && sf.terminology && Array.isArray(sf.terminology.hotKeywords)) ? sf.terminology.hotKeywords : []
    this.setData({ hotKeywords: kws })
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    this._cartLines = []
    this._rawCatalogItems = []
    this._allProducts = null
    pb.attachAppearance(this)
    this.setData({
      category: options.category || '',
      query: options.q || '',
      searchFocus: options.focus === '1'
    })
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

  syncCatalogCart(lines, setter) {
    const apply = setter || (data => this.setData(data))
    this._cartLines = Array.isArray(lines) ? lines : []
    const cartCount = this._cartLines.reduce((n, l) => n + Number(l.qty || 0), 0)
    const rawItems = this._rawCatalogItems && this._rawCatalogItems.length ? this._rawCatalogItems : this.data.items
    const items = m.attachCartState(rawItems || [], this._cartLines)
    const catCartCounts = m.cartCountByCategory(this._cartLines, this._allProducts || rawItems || [])
    apply({ cartCount, items, catCartCounts })
  },

  async load() {
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      const { category, query, sort, inStock, selfOnly } = this.data
      const isFiltered = !!(category || query || selfOnly || inStock)
      const needAllProducts = !this._allProducts && isFiltered && !m.config.catalogOnly && m.isLoggedIn()
      const [products, categories, allProducts] = await Promise.all([
        catalogService.listProducts({
          category,
          q: query,
          sort,
          stock: inStock ? '1' : '0',
          self: selfOnly ? '1' : '0'
        }),
        catalogService.listCategories(),
        needAllProducts ? catalogService.listProducts().catch(() => null) : Promise.resolve(null)
      ])
      if (!isFiltered) this._allProducts = products
      else if (Array.isArray(allProducts)) this._allProducts = allProducts
      this._rawCatalogItems = (products || []).map(m.presentation)
      show({
        items: m.attachCartState(this._rawCatalogItems, this._cartLines || []),
        categories: [{ id: '', name: '全部商品' }, ...(categories || [])],
        catCartCounts: m.cartCountByCategory(this._cartLines || [], this._allProducts || this._rawCatalogItems)
      })
      if (!m.config.catalogOnly && m.isLoggedIn()) {
        tradeService.getCart().then(lines => {
          if (Array.isArray(lines)) this.syncCatalogCart(lines, show)
        }).catch(() => {})
      } else {
        this._cartLines = []
        show({ cartCount: 0, catCartCounts: {}, items: m.attachCartState(this._rawCatalogItems, []) })
      }
    } catch (error) {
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

  queryInput(event) {
    this.setData({ query: event.detail.value })
  },

  search() {
    this.setData({ searchFocus: false, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },

  clear() {
    this.setData({ query: '', searchFocus: false, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },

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

  chooseCategory(event) {
    this.setData({
      category: event.currentTarget.dataset.id,
      catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0
    })
    this.load()
  },

  toggleSelf() {
    this.setData({ selfOnly: !this.data.selfOnly, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },

  toggleStock() {
    this.setData({ inStock: !this.data.inStock, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },

  changeSort(event) {
    let id = event.currentTarget.dataset.id
    if (id === 'price' && this.data.sort === 'price') id = 'price-desc'
    this.setData({ sort: id, catScrollTop: this.data.catScrollTop === 0 ? 0.01 : 0 })
    this.load()
  },

  async quickAddCatalog(event) {
    const { sku, name, maxed } = event.currentTarget.dataset
    if (maxed === 1 || maxed === '1' || maxed === true) return m.tip('已达当前规格库存上限')
    const { x, y } = pb.extractTapPoint(event)
    if (!sku || !m.requireLogin()) return
    pb.runSubmit(this, async () => {
      const lines = await tradeService.updateCartItem(sku, { delta: 1 })
      if (Array.isArray(lines)) {
        this.syncCatalogCart(lines)
      }
      pb.launchFlyOrb(this, x, y, '.view-cart-target')
      m.tip('已加入购物车：' + (name || ''))
    })
  },

  async quickSubCatalog(event) {
    const { sku, multi } = event.currentTarget.dataset
    if (!sku || !m.requireLogin()) return
    if (multi === 1 || multi === '1' || multi === true) {
      const goCart = await m.confirm('多规格商品', '该商品有多个规格在购物车中，前往购物车调整？')
      if (goCart) m.open('cart')
      return
    }
    pb.runSubmit(this, async () => {
      const lines = await tradeService.updateCartItem(sku, { delta: -1 })
      pb.haptic('light')
      if (Array.isArray(lines)) {
        this.syncCatalogCart(lines)
      }
    })
  },

  onShareAppMessage() {
    return {
      title: (m.config.appName || '精选商城') + ' · 分类选购',
      path: m.route('catalog', this.data.category ? { category: this.data.category } : {})
    }
  }
})
