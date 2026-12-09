const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const authService = require('../../../services/auth')
const tradeService = require('../../../services/trade')

const blankAddress = { name: '', phone: '', region: '', detail: '', default: false }

Page({
  data: {
    options: {},
    editing: false,
    busy: true,
    sending: false,
    error: '',
    address: { ...blankAddress },
    addrRegion: [],
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    this._skipNextShow = false
    this._loadedOnce = false
    pb.attachAppearance(this)
    this.setData({ options, editing: !!options.id })
    wx.setNavigationBarTitle({ title: options.id ? '编辑收货地址' : '新增收货地址' })
  },

  onShow() {
    pb.syncAppearance(this)
    if (this._skipNextShow) {
      this._skipNextShow = false
      return
    }
    if (this._loadedOnce) return
    this._loadedOnce = true
    this.load()
  },

  onUnload() {
    pb.cleanupTimers(this)
    pb.detachAppearance(this)
  },

  currentRoute() {
    return pb.currentRoute('address', this.data.options)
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
      const id = this.data.options && this.data.options.id
      const address = id ? (profile.addresses || []).find(a => a.id === id) : null
      const addrRegion = address && address.region
        ? String(address.region).split(/\s+/).filter(Boolean).slice(0, 3)
        : []
      show({
        address: address || { ...blankAddress },
        addrRegion,
        editing: !!address
      })
    } catch (error) {
      if (error && error.authRequired) {
        return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
      }
      show({ error: (error && error.message) || '加载失败，请重试' })
    } finally {
      show({ busy: false })
    }
  },

  addressInput(event) {
    this.setData({
      address: { ...this.data.address, [event.currentTarget.dataset.id]: event.detail.value }
    })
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
            ...this.data.address,
            name: a.userName,
            phone: a.telNumber,
            region: regionArr.join(' '),
            detail: a.detailInfo
          }
        })
      },
      fail: () => m.tip('也可以手动填写地址'),
      complete: () => { setTimeout(() => { this._skipNextShow = false }, 1000) }
    })
  },

  pickLocation() {
    if (typeof wx.chooseLocation !== 'function') {
      return m.tip('当前环境不支持地图选点，请直接填写详细地址')
    }
    this._skipNextShow = true
    wx.chooseLocation({
      success: loc => {
        const cur = this.data.address || {}
        const detail = [loc.name, loc.address].filter(Boolean).join(' ')
        this.setData({
          address: {
            ...cur,
            detail: cur.detail ? cur.detail : detail.slice(0, 150),
            latitude: Number(loc.latitude || 0),
            longitude: Number(loc.longitude || 0)
          }
        })
        m.tip('已获取精准坐标')
      },
      fail: err => {
        if (err && err.errMsg && err.errMsg.includes('cancel')) return
        m.tip('地图选点未开通或被取消，可直接填地址保存')
      },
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
    pb.runSubmit(this, async () => {
      await tradeService.saveAddress(address.id || 'new', { ...address, name, phone, detail })
      wx.navigateBack()
    }, { redirect: this.currentRoute() })
  }
})
