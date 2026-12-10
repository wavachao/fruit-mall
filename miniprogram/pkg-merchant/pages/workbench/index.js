const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const authService = require('../../../services/auth')
const themeLib = require('../../../lib/theme')

const merchantOrderTabs = [
  { id: 'all', name: '全部' },
  { id: 'paid', name: '待发货' },
  { id: 'shipped', name: '已发货' },
  { id: 'refund_requested', name: '售后审核' },
  { id: 'completed', name: '已完成' },
  { id: 'refunded', name: '已退款' }
]

function makeBlankSku(defaultLabel = '标准装') {
  return { id: '', label: defaultLabel, priceYuan: '29.90', origYuan: '', costYuan: '', safetyDays: 0, stock: '50' }
}

function makeBlankProdForm(defaultCat = '', defaultImg = 'gift', defaultSkuLabel = '标准装') {
  return {
    name: '', category: defaultCat, origin: '', tag: '门店热卖',
    image: defaultImg, coverUrl: m.picture(defaultImg), images: [],
    skus: [makeBlankSku(defaultSkuLabel)], selfOperated: true, featured: true, onSale: true,
    description: ''
  }
}

Page({
  data: {
    merchantOrderTabs,
    photoPresets: themeLib.getPresetAssets(m.config.preset),
    skuUnitHint: '标准装 / 礼盒装',
    busy: true,
    sending: false,
    error: '',
    merchantAuthed: false,
    merchantInfo: {},
    merchantUser: '',
    merchantPass: '',
    merchantTab: 'products',
    merchantStats: {},
    merchantProducts: [],
    merchantOrders: [],
    merchantOrderStatus: 'all',
    filteredMerchantOrders: [],
    merchantStore: {},
    categories: [],
    prodEditorOpen: false,
    prodUploading: false,
    editingProdId: '',
    prodForm: makeBlankProdForm(),
    catIndex: 0,
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onStorefrontChange(sf) {
    const presets = themeLib.getPresetAssets(sf && sf.presetId)
    const templates = (sf && sf.terminology && Array.isArray(sf.terminology.skuUnitTemplates))
      ? sf.terminology.skuUnitTemplates
      : []
    const skuUnitHint = templates.length ? templates.slice(0, 2).join(' / ') : '标准装 / 礼盒装'
    this.setData({ photoPresets: presets, skuUnitHint })
  },

  onLoad() {
    pb.initTimers(this)
    this._skipNextShow = false
    this._loadedOnce = false
    pb.attachAppearance(this)
  },

  onShow() {
    pb.syncAppearance(this)
    if (this._skipNextShow) {
      this._skipNextShow = false
      return
    }
    if (this._loadedOnce && this.data.prodEditorOpen) return
    this._loadedOnce = true
    this.load()
  },

  onUnload() {
    pb.cleanupTimers(this)
    pb.detachAppearance(this)
  },

  async onPullDownRefresh() {
    if (this.data.prodEditorOpen) {
      wx.stopPullDownRefresh()
      return
    }
    try {
      await this.load()
    } finally {
      wx.stopPullDownRefresh()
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
      m.admin('/auth/me'),
      m.admin('/stats'),
      m.admin('/products'),
      m.admin('/orders'),
      m.admin('/store'),
      m.admin('/categories')
    ])
    const boundOrders = (orders || []).map(m.bindOrder)
    this._merchantStoreCoords = {
      latitude: store && store.latitude ? store.latitude : '',
      longitude: store && store.longitude ? store.longitude : ''
    }
    if (store && store.storefront) {
      const app = getApp()
      if (app && typeof app.setStorefront === 'function') app.setStorefront(store.storefront)
    }
    show({
      merchantAuthed: true,
      merchantInfo: me,
      merchantStats: { ...stats, revenueText: m.money(stats.revenue) },
      merchantProducts: (products || []).map(m.presentation),
      merchantOrders: boundOrders,
      filteredMerchantOrders: this.filterMerchantOrders(boundOrders, this.data.merchantOrderStatus),
      merchantStore: store,
      categories: categories || []
    })
  },

  async load() {
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      if (!m.getAdminToken() && m.isLoggedIn()) {
        try { await authService.merchantSSO() } catch {}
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
    } catch (error) {
      if (error && error.authRequired) {
        m.setAdminToken('')
        show({ merchantAuthed: false, merchantInfo: {} })
        return
      }
      show({ error: (error && error.message) || '加载失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  merchantUserInput(event) { this.setData({ merchantUser: event.detail.value }) },
  merchantPassInput(event) { this.setData({ merchantPass: event.detail.value }) },

  merchantLogin() {
    const username = String(this.data.merchantUser || '').trim()
    const password = String(this.data.merchantPass || '').trim()
    if (!username || !password) return m.tip('请输入商家账号和密码')
    pb.runSubmit(this, async () => {
      await authService.merchantLogin(username, password)
      this.setData({ merchantPass: '' })
      await this.load()
      m.tip('已进入商家工作台')
    }, { merchant: true })
  },

  async merchantChangePwd() {
    const oldPassword = await m.confirm('修改商家密码', '请输入当前密码', true)
    if (!oldPassword) return
    const newPassword = await m.confirm('设置新密码', '请输入 6–64 位新密码', true)
    if (!newPassword) return
    pb.runSubmit(this, async () => {
      const res = await authService.merchantChangePassword(oldPassword, newPassword)
      if (res && res.token) m.setAdminToken(res.token)
      m.tip('密码已修改，其他设备已自动下线')
    }, { merchant: true })
  },

  async merchantBindWechat() {
    if (!m.isLoggedIn()) {
      m.tip('请先完成顾客微信登录，再绑定商家权限')
      return m.open('login')
    }
    pb.runSubmit(this, async () => {
      const info = await authService.merchantBindCurrentWechat()
      this.setData({ merchantInfo: info })
      m.tip('已绑定当前微信，今后「我的」页将专属显示商家入口')
    }, { merchant: true })
  },

  async merchantUnbindWechat() {
    if (!await m.confirm('解绑微信', '解绑后「我的」页将隐藏商家工作台快捷入口。')) return
    pb.runSubmit(this, async () => {
      const info = await authService.merchantUnbindCurrentWechat()
      this.setData({ merchantInfo: info })
      m.tip('已解绑当前微信')
    }, { merchant: true })
  },

  async merchantLogout() {
    await authService.merchantLogout()
    this.setData({ merchantAuthed: false, merchantInfo: {} })
    m.tip('已安全退出商家端')
  },

  switchMerchantTab(event) {
    this.setData({ merchantTab: event.currentTarget.dataset.id })
  },

  switchMerchantOrderStatus(event) {
    const status = event.currentTarget.dataset.id || 'all'
    this.setData({
      merchantOrderStatus: status,
      filteredMerchantOrders: this.filterMerchantOrders(this.data.merchantOrders, status)
    })
  },

  resetMerchantOrdersFilter() {
    this.setData({
      merchantOrderStatus: 'all',
      filteredMerchantOrders: this.filterMerchantOrders(this.data.merchantOrders, 'all')
    })
  },

  openMerchantAnalytics(e) {
    const tab = (e.currentTarget && e.currentTarget.dataset.tab) || 'overview'
    m.open('merchant-analytics', { tab })
  },

  openProdEditor(event) {
    const id = event.currentTarget.dataset.id || ''
    const existing = id ? this.data.merchantProducts.find(p => p.id === id) : null
    const defaultCat = (this.data.categories[0] && this.data.categories[0].id) || ''
    const defaultImg = (this.data.photoPresets[0] && this.data.photoPresets[0].id) || 'gift'
    const templates = (this.data.sf && this.data.sf.terminology && this.data.sf.terminology.skuUnitTemplates) || []
    const defaultSkuLabel = templates[0] || '标准装'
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
      const coverRaw = existing.image || (gallery[0] && gallery[0].raw) || defaultImg
      const skus = existing.skus && existing.skus.length
        ? existing.skus.map(s => ({
          id: s.id || '',
          label: s.label || '',
          priceYuan: m.money(s.price),
          origYuan: s.originalPrice ? m.money(s.originalPrice) : '',
          costYuan: s.costPrice ? m.money(s.costPrice) : '',
          safetyDays: s.safetyDays || 0,
          stock: String(s.stock != null ? s.stock : 0)
        }))
        : [makeBlankSku(defaultSkuLabel)]
      this.setData({
        prodEditorOpen: true,
        editingProdId: id,
        catIndex: catIdx,
        prodForm: {
          name: existing.name || '',
          category: existing.category || defaultCat,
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
        prodForm: makeBlankProdForm(defaultCat, defaultImg, defaultSkuLabel)
      })
    }
  },

  closeProdEditor() {
    this.setData({ prodEditorOpen: false, editingProdId: '' })
  },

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
    skus.push({ id: '', label: '', priceYuan: '', origYuan: '', costYuan: '', safetyDays: 0, stock: '50' })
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
      const costRaw = String(s.costYuan != null ? s.costYuan : '').trim()
      let costPrice = 0
      if (costRaw !== '') {
        const costNum = Number(costRaw)
        if (!Number.isFinite(costNum) || costNum < 0 || costNum > 999999) return m.tip('「' + label + '」进货成本格式有误')
        costPrice = Math.round(costNum * 100)
      }
      const stock = parseInt(String(s.stock != null ? s.stock : ''), 10)
      if (!Number.isFinite(stock) || stock < 0 || stock > 99999) return m.tip('「' + label + '」库存应为 0–99999')
      const skuPayload = { id: s.id || '', label, price, originalPrice, costPrice, stock }
      const safetyDays = Number(s.safetyDays) || 0
      if (safetyDays > 0) skuPayload.safetyDays = safetyDays
      parsedSkus.push(skuPayload)
    }
    const existing = this.data.editingProdId ? this.data.merchantProducts.find(p => p.id === this.data.editingProdId) : null
    const defaultCat = (this.data.categories[0] && this.data.categories[0].id) || ''
    const defaultImg = (this.data.photoPresets[0] && this.data.photoPresets[0].id) || 'gift'
    const galleryRaw = (f.images || []).map(x => x.raw).filter(Boolean)
    const cover = String(f.image || '').trim() || galleryRaw[0] || defaultImg
    const images = galleryRaw.length
      ? [cover, ...galleryRaw.filter(x => x !== cover)].slice(0, 6)
      : []
    pb.runSubmit(this, async () => {
      const payload = {
        name,
        category: f.category || defaultCat,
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
    }, { merchant: true })
  },

  async deleteMerchantProduct() {
    const id = this.data.editingProdId
    if (!id) return
    const ok = await m.confirm('删除商品', '确定删除「' + (this.data.prodForm.name || '该商品') + '」？删除后不可恢复。')
    if (!ok) return
    pb.runSubmit(this, async () => {
      await m.admin('/products/' + id, 'DELETE')
      this.setData({ prodEditorOpen: false, editingProdId: '' })
      await this.load()
      m.tip('商品已删除')
    }, { merchant: true })
  },

  toggleMerchantSale(event) {
    const id = event.currentTarget.dataset.id
    const p = this.data.merchantProducts.find(x => x.id === id)
    if (!p) return
    pb.runSubmit(this, async () => {
      const payload = {
        name: p.name, category: p.category, origin: p.origin, tag: p.tag, image: p.image,
        description: p.description, onSale: !p.onSale, selfOperated: p.selfOperated, featured: p.featured, skus: p.skus
      }
      if (Array.isArray(p.images) && p.images.length) payload.images = p.images
      await m.admin('/products/' + id, 'PUT', payload)
      await this.load()
      m.tip(p.onSale ? '已下架' : '已上架')
    }, { merchant: true })
  },

  async merchantShip(event) {
    const id = event.currentTarget.dataset.id
    const method = event.currentTarget.dataset.method || 'express'
    if (method === 'pickup') {
      const ok = await m.confirm('确认备货完成', '标记后订单将更新为待自提状态，顾客可在订单详情查看 6 位自提核销码。')
      if (!ok) return
      return pb.runSubmit(this, async () => {
        await m.admin('/orders/' + id + '/ship', 'POST', { method: 'pickup' })
        await this.load()
        m.tip('已标记备货完成，顾客可在订单详情查看取货信息')
      }, { merchant: true })
    }
    if (method === 'local') {
      const riderInput = await m.confirm('同城自配派单', '请输入配送员姓名（留空默认「门店配送员」，也可前往 Web 后台呼叫第三方骑手）', true)
      if (riderInput === false) return
      return pb.runSubmit(this, async () => {
        await m.admin('/orders/' + id + '/ship', 'POST', {
          method: 'local',
          provider: 'self',
          riderName: String(riderInput || '').trim() || '门店配送员',
          riderPhone: (this.data.merchantStore && this.data.merchantStore.phone) || ''
        })
        await this.load()
        m.tip('已指派门店配送员出发')
      }, { merchant: true })
    }
    const tracking = await m.confirm('快递发货', '请输入快递公司及单号（如：顺丰速运 SF123456）', true)
    if (!tracking) return
    pb.runSubmit(this, async () => {
      await m.admin('/orders/' + id + '/ship', 'POST', { method: 'express', tracking })
      await this.load()
      m.tip('已标记快递发货')
    }, { merchant: true })
  },

  async merchantMarkDelivered(event) {
    const id = event.currentTarget.dataset.id
    const ok = await m.confirm('标记已送达', '确认该同城配送订单已送达顾客处？')
    if (!ok) return
    pb.runSubmit(this, async () => {
      await m.admin('/orders/' + id + '/deliver', 'POST', {})
      await this.load()
      m.tip('已更新为送达状态')
    }, { merchant: true })
  },

  async merchantVerifyPickup(event) {
    const id = event.currentTarget.dataset.id
    const code = await m.confirm('自提码核销', '请输入顾客出示的 6 位自提核销码', true)
    if (!code) return
    pb.runSubmit(this, async () => {
      await m.admin('/orders/' + id + '/verify-pickup', 'POST', { pickupCode: String(code).trim() })
      await this.load()
      m.tip('自提核销成功，订单已完成')
    }, { merchant: true })
  },

  async merchantRefundAction(event) {
    const { id, act } = event.currentTarget.dataset
    const isApprove = act === 'approve-refund'
    const ok = await m.confirm(
      isApprove ? '同意退款' : '驳回售后',
      isApprove ? '确认同意该笔订单退款？商品库存与已用权益将按规则退回。' : '确认驳回该笔售后申请？订单将恢复至申请前状态。'
    )
    if (!ok) return
    pb.runSubmit(this, async () => {
      await m.admin('/orders/' + id + '/' + act, 'POST', {})
      await this.load()
      m.tip(isApprove ? '已同意退款' : '已驳回售后')
    }, { merchant: true })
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
    pb.runSubmit(this, async () => {
      await m.admin('/store', 'PUT', payload)
      await this.load()
      m.tip('店铺配置已保存')
    }, { merchant: true })
  }
})
