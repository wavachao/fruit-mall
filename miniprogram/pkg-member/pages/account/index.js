const m = require('../../../lib/mall')
const pb = require('../../../lib/page-base')
const authService = require('../../../services/auth')
const catalogService = require('../../../services/catalog')

const TITLES = {
  login: '登录 / 注册',
  settings: '账号与设置',
  inquiry: '在线留言'
}

Page({
  data: {
    mode: 'login',
    options: {},
    busy: true,
    sending: false,
    error: '',
    // Login state
    loginTab: 'phone',
    loginForm: { phone: '', password: '', name: '' },
    storeName: m.config.appName || '精选商城',
    loginLogoUrl: '',
    // Settings state
    profile: {},
    themeClass: 'theme-light',
    glassClass: 'glass-on',
    themePref: 'auto',
    glassPref: 'auto',
    autoGlass: true,
    // Inquiry state
    business: false,
    inquiryProduct: null,
    form: {},
    sent: false
  },

  onStorefrontChange(sf) {
    const logoUrl = (sf && sf.theme && sf.theme.logoUrl) ? m.picture(sf.theme.logoUrl) : ''
    this.setData({ loginLogoUrl: logoUrl })
  },

  onLoad(options = {}) {
    pb.initTimers(this)
    this._loadedOnce = false
    pb.attachAppearance(this)
    const mode = TITLES[options.mode] ? options.mode : 'login'
    this.setData({
      mode,
      options,
      business: options.id === 'business'
    })
    wx.setNavigationBarTitle({ title: TITLES[mode] })
  },

  onShow() {
    pb.syncAppearance(this)
    const { mode } = this.data
    if (this._loadedOnce && (mode === 'inquiry' || mode === 'login')) return
    this._loadedOnce = true
    this.load()
  },

  onUnload() {
    pb.cleanupTimers(this)
    pb.detachAppearance(this)
  },

  async onPullDownRefresh() {
    if (this.data.mode === 'inquiry' || this.data.mode === 'login') {
      wx.stopPullDownRefresh()
      return
    }
    try {
      await this.load()
    } finally {
      wx.stopPullDownRefresh()
    }
  },

  currentRoute() {
    return pb.currentRoute(this.data.mode, this.data.options)
  },

  async load() {
    const { mode, options } = this.data
    if (mode === 'settings' && !m.isLoggedIn()) {
      this.setData({ busy: false, error: '' })
      return wx.redirectTo({ url: m.route('login', { redirect: this.currentRoute() }) })
    }
    const revision = (this.loadRevision || 0) + 1
    this.loadRevision = revision
    const show = data => { if (this.loadRevision === revision && !this._unloaded) this.setData(data) }
    show({ busy: true, error: '' })
    try {
      if (mode === 'settings') {
        show({ profile: m.bindProfile(await authService.getProfile()) })
      } else if (mode === 'inquiry') {
        if (options.product) {
          const p = await catalogService.getProduct(options.product)
          show({ inquiryProduct: { ...p, photo: m.picture(p.image) } })
        }
      } else {
        const st = await catalogService.getStore().catch(() => ({}))
        show({ storeName: st.name || m.config.appName || '精选商城' })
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

  home() {
    wx.reLaunch({ url: '/pages/home/index' })
  },

  // --- APPEARANCE PREFERENCES ---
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

  // --- SETTINGS ACTIONS ---
  async editNickname() {
    const name = await m.confirm('修改昵称', '请输入新昵称', true, this.data.profile.name || '')
    if (!name) return
    pb.runSubmit(this, async () => {
      const profile = await authService.updateProfile({ name })
      this.setData({ profile: m.bindProfile(profile) })
      m.tip('昵称已更新')
    }, { redirect: this.currentRoute() })
  },

  async bindPhoneAction() {
    const phone = await m.confirm('绑定手机号', '请输入 11 位手机号', true)
    if (!phone) return
    if (!/^1\d{10}$/.test(phone)) return m.tip('请输入正确的 11 位手机号')
    const password = await m.confirm('设置登录密码', '请设置 6 位以上登录密码', true)
    if (!password) return
    if (password.length < 6) return m.tip('密码长度需至少 6 位')
    pb.runSubmit(this, async () => {
      const profile = await authService.bindPhone(phone, password)
      this.setData({ profile: m.bindProfile(profile) })
      m.tip('手机号已绑定，可用于密码登录')
    }, { redirect: this.currentRoute() })
  },

  async customerLogout() {
    if (!await m.confirm('退出登录', '确定退出当前顾客账号？')) return
    await authService.logout()
    m.setAdminToken('')
    m.tip('已退出登录')
    setTimeout(() => wx.reLaunch({ url: '/pages/home/index?tab=me' }), 350)
  },

  // --- LOGIN / REGISTER ACTIONS ---
  switchLoginTab(event) {
    this.setData({ loginTab: event.currentTarget.dataset.id })
  },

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
      if (m.isSafeRoute(target)) {
        wx.redirectTo({ url: target })
      } else if (getCurrentPages().length > 1) {
        wx.navigateBack()
      } else {
        wx.reLaunch({ url: '/pages/home/index?tab=me' })
      }
    }, 350)
  },

  doWechatLogin() {
    pb.runSubmit(this, async () => {
      await authService.wechatLogin()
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
    pb.runSubmit(this, async () => {
      if (this.data.loginTab === 'register') await authService.phoneRegister(phone, password, name)
      else await authService.phoneLogin(phone, password)
      this.finishLogin()
    })
  },

  // --- INQUIRY ACTIONS ---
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
    if (!m.config.catalogOnly && !m.requireLogin(this.currentRoute())) return
    pb.runSubmit(this, async () => {
      await catalogService.createInquiry({
        name,
        phone,
        message,
        type: this.data.business ? 'business' : 'customer',
        product: this.data.inquiryProduct ? this.data.inquiryProduct.id : ''
      }, !m.config.catalogOnly)
      this.setData({ sent: true })
    }, { redirect: this.currentRoute() })
  }
})
