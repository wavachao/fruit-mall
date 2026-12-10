const m = require('./mall')
const themeLib = require('./theme')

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

function initTimers(page) {
  page._unloaded = false
  page._timers = new Set()
  page._orbSeq = 0
}

function schedule(page, fn, delay) {
  if (!page._timers) page._timers = new Set()
  const id = setTimeout(() => {
    if (page._timers) page._timers.delete(id)
    if (!page._unloaded) fn()
  }, delay)
  page._timers.add(id)
  return id
}

function clearTimer(page, id) {
  if (!id) return
  clearTimeout(id)
  if (page._timers) page._timers.delete(id)
}

function cleanupTimers(page) {
  page._unloaded = true
  if (page._timers) {
    page._timers.forEach(id => clearTimeout(id))
    page._timers.clear()
  }
}

function applyAppearanceSnapshot(page, ap, navType = 'view') {
  const app = getApp()
  const sfFallback = themeLib.getDefaultStorefront(m.config.preset)
  const info = ap || (app && app.getAppearance ? app.getAppearance() : {
    themeClass: 'theme-light',
    glassClass: 'glass-on',
    themePref: 'auto',
    glassPref: 'auto',
    autoGlass: true,
    storefront: sfFallback,
    brandStyle: themeLib.buildBrandStyle(sfFallback, false),
    primaryColor: sfFallback.theme.primary,
    accentColor: sfFallback.theme.accent
  })
  const sf = info.storefront || sfFallback
  const isDark = info.themeClass === 'theme-dark'
  page.setData({
    themeClass: info.themeClass,
    glassClass: info.glassClass,
    themePref: info.themePref,
    glassPref: info.glassPref,
    autoGlass: info.autoGlass,
    brandStyle: info.brandStyle || themeLib.buildBrandStyle(sf, isDark),
    primaryColor: info.primaryColor || themeLib.resolvePrimaryColor(sf, isDark),
    accentColor: info.accentColor || themeLib.resolveAccentColor(sf, isDark),
    sf
  })
  if (typeof page.onStorefrontChange === 'function') {
    try { page.onStorefrontChange(sf, info) } catch {}
  }
  if (app && typeof app.syncNavBar === 'function') app.syncNavBar(navType)
}

function attachAppearance(page, navType = 'view') {
  const app = getApp()
  if (app && typeof app.getAppearance === 'function') {
    applyAppearanceSnapshot(page, app.getAppearance(), navType)
    page._unsubAppearance = app.subscribeAppearance(next => applyAppearanceSnapshot(page, next, navType))
  } else {
    applyAppearanceSnapshot(page, null, navType)
  }
}

function syncAppearance(page, navType = 'view') {
  applyAppearanceSnapshot(page, null, navType)
}

function detachAppearance(page) {
  if (typeof page._unsubAppearance === 'function') {
    page._unsubAppearance()
    page._unsubAppearance = null
  }
}

function currentRoute(mode, options = {}) {
  if (!mode || mode === 'login') return ''
  const params = {}
  Object.keys(options || {}).forEach(k => {
    if (k !== 'mode' && options[k] !== undefined && options[k] !== '') params[k] = options[k]
  })
  return m.route(mode, params)
}

function bumpCart(page) {
  clearTimer(page, page._cartBumpTimer)
  clearTimer(page, page._cartBumpKickTimer)
  haptic('light')
  const trigger = () => {
    page.setData({ cartBump: true })
    page._cartBumpTimer = schedule(page, () => {
      page.setData({ cartBump: false })
    }, 440)
  }
  if (page.data.cartBump) {
    page.setData({ cartBump: false })
    page._cartBumpKickTimer = schedule(page, trigger, 20)
  } else {
    trigger()
  }
}

function launchFlyOrb(page, startX, startY, targetSelector) {
  if (page.data.glassClass === 'glass-off') {
    bumpCart(page)
    return
  }
  const win = getWindowMetrics()
  const isProduct = targetSelector === '.cart-compact'
  const sx = typeof startX === 'number' && Number.isFinite(startX) ? startX : win.windowWidth * 0.5
  const sy = typeof startY === 'number' && Number.isFinite(startY) ? startY : (isProduct ? win.windowHeight - 80 : win.windowHeight * 0.5)
  const query = wx.createSelectorQuery().in(page)
  query.select(targetSelector || '.view-cart-target').boundingClientRect()
  query.exec(rects => {
    if (page._unloaded) return
    const rect = rects && rects[0]
    const fallbackX = isProduct ? win.windowWidth * 0.42 : (win.windowWidth - 36)
    const fallbackY = isProduct ? (win.windowHeight - 40) : 36
    const tx = rect && rect.width > 0 ? (rect.left + rect.width / 2) : fallbackX
    const ty = rect && rect.height > 0 ? (rect.top + rect.height / 2) : fallbackY
    const orbId = ++page._orbSeq
    const orb = {
      id: orbId,
      sx: Math.round(sx),
      sy: Math.round(sy),
      dx: Math.round(tx - sx),
      dy: Math.round(ty - sy),
      active: false
    }
    const next = (page.data.flyOrbs || []).slice(-7).concat(orb)
    page.setData({ flyOrbs: next }, () => {
      schedule(page, () => {
        const list = page.data.flyOrbs || []
        const idx = list.findIndex(o => o.id === orbId)
        if (idx >= 0) page.setData({ ['flyOrbs[' + idx + '].active']: true })
        schedule(page, () => bumpCart(page), 510)
        schedule(page, () => {
          const cur = page.data.flyOrbs || []
          if (cur.some(o => o.id === orbId)) {
            page.setData({ flyOrbs: cur.filter(o => o.id !== orbId) })
          }
        }, 560)
      }, 24)
    })
  })
}

function showFxToast(page, text) {
  clearTimer(page, page._fxToastTimer)
  clearTimer(page, page._fxToastKickTimer)
  haptic('medium')
  const key = (page.data.fxToastKey || 0) + 1
  const show = () => {
    page.setData({ fxToast: text, fxToastKey: key })
    page._fxToastTimer = schedule(page, () => {
      page.setData({ fxToast: '' })
    }, 1350)
  }
  if (page.data.fxToast) {
    page.setData({ fxToast: '' })
    page._fxToastKickTimer = schedule(page, show, 24)
  } else {
    show()
  }
}

async function runSubmit(page, task, opts = {}) {
  if (page.data.sending) return
  page.setData({ sending: true })
  try {
    await task()
  } catch (error) {
    if (error && error.authRequired) {
      if (opts.merchant) {
        m.setAdminToken('')
        page.setData({ merchantAuthed: false, merchantInfo: {} })
        m.tip(error.message || '商家登录已过期，请重新登录')
      } else {
        m.tip(error.message || '请先登录后继续')
        m.open('login', opts.redirect ? { redirect: opts.redirect } : {})
      }
    } else {
      m.tip((error && error.message) || '操作失败，请稍后重试')
    }
  } finally {
    if (!page._unloaded) page.setData({ sending: false })
  }
}

module.exports = {
  haptic,
  getWindowMetrics,
  extractTapPoint,
  initTimers,
  schedule,
  clearTimer,
  cleanupTimers,
  attachAppearance,
  syncAppearance,
  detachAppearance,
  currentRoute,
  bumpCart,
  launchFlyOrb,
  showFxToast,
  runSubmit
}
