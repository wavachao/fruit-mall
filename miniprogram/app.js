const config = require('./config')
const themeLib = require('./lib/theme')

const THEME_PREF_KEY = 'mall.themePref'
const LEGACY_THEME_PREF_KEY = 'fruitmall.themePref'
const GLASS_PREF_KEY = 'mall.glassPref'
const LEGACY_GLASS_PREF_KEY = 'fruitmall.glassPref'
const STOREFRONT_KEY = 'mall.storefront'

const VALID_THEME_PREFS = ['auto', 'light', 'dark']
const VALID_GLASS_PREFS = ['auto', 'on', 'off']

function readStorageWithFallback(primaryKey, legacyKey, valid, fallback) {
  try {
    const val = wx.getStorageSync(primaryKey)
    if (valid.includes(val)) return val
  } catch {}
  if (legacyKey) {
    try {
      const legacy = wx.getStorageSync(legacyKey)
      if (valid.includes(legacy)) {
        try { wx.setStorageSync(primaryKey, legacy) } catch {}
        return legacy
      }
    } catch {}
  }
  return fallback
}

function readCachedStorefront() {
  try {
    const raw = wx.getStorageSync(STOREFRONT_KEY)
    if (raw && typeof raw === 'object') return raw
  } catch {}
  return null
}

function parseMajorVersion(systemStr) {
  const m = String(systemStr || '').match(/(\d+)(?:\.\d+)?/)
  return m ? parseInt(m[1], 10) : 0
}

function safeGetAppBaseInfo() {
  try {
    if (typeof wx.getAppBaseInfo === 'function') return wx.getAppBaseInfo() || {}
  } catch {}
  try {
    if (typeof wx.getSystemInfoSync === 'function') return wx.getSystemInfoSync() || {}
  } catch {}
  return {}
}

function safeGetDeviceInfo() {
  try {
    if (typeof wx.getDeviceInfo === 'function') return wx.getDeviceInfo() || {}
  } catch {}
  try {
    if (typeof wx.getSystemInfoSync === 'function') return wx.getSystemInfoSync() || {}
  } catch {}
  return {}
}

function detectInitialGlass(info) {
  const platform = String((info && info.platform) || '').toLowerCase()
  if (platform === 'devtools' || platform === 'mac' || platform === 'windows') {
    return true
  }
  const major = parseMajorVersion(info && info.system)
  if (platform === 'ios') {
    return major >= 15
  }
  if (platform === 'android') {
    const benchmark = typeof info.benchmarkLevel === 'number' ? info.benchmarkLevel : 0
    const memory = typeof info.memorySize === 'number' ? info.memorySize : 0
    const benchmarkOk = benchmark >= 22 || benchmark <= 0
    const memoryOk = !memory || memory >= 4096
    return major >= 11 && benchmarkOk && memoryOk
  }
  return false
}

App({
  appearanceState: {
    systemTheme: 'light',
    themePref: 'auto',
    glassPref: 'auto',
    autoGlass: true
  },
  storefront: null,
  _storefrontSig: '',
  _appearanceListeners: [],
  _lastNav: { pageType: 'view', tab: 'shop' },

  onLaunch() {
    const baseInfo = safeGetAppBaseInfo()
    const deviceInfo = safeGetDeviceInfo()
    const systemTheme = baseInfo.theme === 'dark' ? 'dark' : 'light'
    const themePref = readStorageWithFallback(THEME_PREF_KEY, LEGACY_THEME_PREF_KEY, VALID_THEME_PREFS, 'auto')
    const glassPref = readStorageWithFallback(GLASS_PREF_KEY, LEGACY_GLASS_PREF_KEY, VALID_GLASS_PREFS, 'auto')
    const autoGlass = detectInitialGlass(deviceInfo)

    this.appearanceState = { systemTheme, themePref, glassPref, autoGlass }
    const cachedSf = readCachedStorefront()
    this.storefront = themeLib.normalizeStorefront(cachedSf, config.preset)
    try { this._storefrontSig = JSON.stringify(this.storefront) } catch {}

    if (typeof wx.onThemeChange === 'function') {
      try {
        wx.onThemeChange(res => {
          const next = res && res.theme === 'dark' ? 'dark' : 'light'
          if (this.appearanceState.systemTheme !== next) {
            this.appearanceState.systemTheme = next
            this._notifyAppearance()
          }
        })
      } catch {}
    }

    if (typeof wx.getDeviceBenchmarkInfo === 'function') {
      try {
        wx.getDeviceBenchmarkInfo({
          success: res => {
            if (!res) return
            const lowModel = res.modelLevel === 3
            const lowScore = typeof res.benchmarkLevel === 'number' && res.benchmarkLevel > 0 && res.benchmarkLevel < 20
            if ((lowModel || lowScore) && this.appearanceState.autoGlass) {
              this.appearanceState.autoGlass = false
              this._notifyAppearance()
            }
          },
          fail: () => {}
        })
      } catch {}
    }
  },

  onThemeChange(res) {
    const next = res && res.theme === 'dark' ? 'dark' : 'light'
    if (this.appearanceState.systemTheme !== next) {
      this.appearanceState.systemTheme = next
      this._notifyAppearance()
    }
  },

  getStorefront() {
    if (!this.storefront) {
      const cachedSf = readCachedStorefront()
      this.storefront = themeLib.normalizeStorefront(cachedSf, config.preset)
      try { this._storefrontSig = JSON.stringify(this.storefront) } catch {}
    }
    return this.storefront
  },

  setStorefront(rawStorefront) {
    if (!rawStorefront || typeof rawStorefront !== 'object') return this.getStorefront()
    const normalized = themeLib.normalizeStorefront(rawStorefront, config.preset)
    let sig = ''
    try { sig = JSON.stringify(normalized) } catch {}
    if (sig && sig === this._storefrontSig) return this.storefront

    this.storefront = normalized
    this._storefrontSig = sig
    try { wx.setStorageSync(STOREFRONT_KEY, normalized) } catch {}
    this._notifyAppearance()
    if (this._lastNav) {
      this.syncNavBar(this._lastNav.pageType, this._lastNav.tab)
    }
    return this.storefront
  },

  getAppearance() {
    const st = this.appearanceState || { systemTheme: 'light', themePref: 'auto', glassPref: 'auto', autoGlass: true }
    const theme = st.themePref === 'auto' ? st.systemTheme : st.themePref
    const isDark = theme === 'dark'
    const glassOn = st.glassPref === 'auto' ? !!st.autoGlass : (st.glassPref === 'on')
    const storefront = this.getStorefront()
    return {
      theme,
      themeClass: isDark ? 'theme-dark' : 'theme-light',
      glassOn,
      glassClass: glassOn ? 'glass-on' : 'glass-off',
      themePref: st.themePref,
      glassPref: st.glassPref,
      autoGlass: !!st.autoGlass,
      storefront,
      brandStyle: themeLib.buildBrandStyle(storefront, isDark),
      primaryColor: themeLib.resolvePrimaryColor(storefront, isDark),
      accentColor: themeLib.resolveAccentColor(storefront, isDark)
    }
  },

  setThemePref(pref) {
    if (!VALID_THEME_PREFS.includes(pref)) return this.getAppearance()
    this.appearanceState.themePref = pref
    try { wx.setStorageSync(THEME_PREF_KEY, pref) } catch {}
    this._notifyAppearance()
    return this.getAppearance()
  },

  setGlassPref(pref) {
    if (!VALID_GLASS_PREFS.includes(pref)) return this.getAppearance()
    this.appearanceState.glassPref = pref
    try { wx.setStorageSync(GLASS_PREF_KEY, pref) } catch {}
    this._notifyAppearance()
    return this.getAppearance()
  },

  subscribeAppearance(fn) {
    if (typeof fn !== 'function') return () => {}
    this._appearanceListeners.push(fn)
    return () => {
      this._appearanceListeners = this._appearanceListeners.filter(item => item !== fn)
    }
  },

  _notifyAppearance() {
    const snapshot = this.getAppearance()
    const listeners = this._appearanceListeners.slice()
    for (const fn of listeners) {
      try { fn(snapshot) } catch {}
    }
  },

  syncNavBar(pageType = 'view', tab = 'shop') {
    this._lastNav = { pageType, tab }
    const { theme } = this.getAppearance()
    const isDark = theme === 'dark'
    const { backgroundColor, frontColor, canvasColor } = themeLib.buildNavColors(
      this.getStorefront(),
      isDark,
      pageType,
      tab
    )

    try {
      wx.setNavigationBarColor({
        frontColor,
        backgroundColor,
        animation: { duration: 180, timingFunc: 'easeInOut' },
        fail: () => {}
      })
    } catch {}

    if (typeof wx.setBackgroundColor === 'function') {
      try {
        wx.setBackgroundColor({
          backgroundColor: canvasColor,
          backgroundColorTop: backgroundColor,
          backgroundColorBottom: canvasColor,
          fail: () => {}
        })
      } catch {}
    }
  }
})
