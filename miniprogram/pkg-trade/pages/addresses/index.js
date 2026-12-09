const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const authService = require('../../../services/auth')
const tradeService = require('../../../services/trade')

Page({
  data: {
    options: {},
    choose: false,
    busy: true,
    sending: false,
    error: '',
    addressList: [],
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    pb.attachAppearance(this)
    this.setData({ options, choose: options.choose === '1' })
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
    return pb.currentRoute('addresses', this.data.options)
  },

  async load() {
    if (!m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      const profile = await authService.getProfile()
      show({ addressList: profile.addresses || [] })
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      show({ error: (error && error.message) || '加载地址失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  go(event) {
    const { mode, id } = event.currentTarget.dataset
    if (!mode) return
    m.open(mode, id ? { id } : {})
  },

  pickAddress(event) {
    if (!this.data.choose) return
    const address = this.data.addressList.find(a => a.id === event.currentTarget.dataset.id)
    if (!address) return
    const channel = this.getOpenerEventChannel()
    if (channel && typeof channel.emit === 'function') {
      channel.emit('addressChosen', address)
    }
    wx.navigateBack()
  },

  setDefaultAddress(event) {
    const id = event.currentTarget.dataset.id
    const item = (this.data.addressList || []).find(a => a.id === id)
    if (!item || item.default) return
    pb.runSubmit(this, async () => {
      await tradeService.saveAddress(item.id, {
        name: item.name,
        phone: item.phone,
        region: item.region,
        detail: item.detail,
        latitude: Number(item.latitude || 0),
        longitude: Number(item.longitude || 0),
        default: true
      })
      await this.load()
      m.tip('已设为默认地址')
    }, { redirect: this.currentRoute() })
  },

  async deleteAddress(event) {
    const id = event.currentTarget.dataset.id
    if (!await m.confirm('删除地址', '删除后下单时将无法选择该地址。')) return
    pb.runSubmit(this, async () => {
      await tradeService.deleteAddress(id)
      await this.load()
    }, { redirect: this.currentRoute() })
  }
})
