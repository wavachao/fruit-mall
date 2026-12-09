const m = require('../../../lib/mall')
const adminService = require('../../../services/admin')

const SORT_OPTIONS = [
  { key: 'days', label: '按断货紧急度' },
  { key: 'sales', label: '按月均销量' },
  { key: 'cost', label: '按补货金额' },
  { key: 'stock', label: '按库存从低到高' }
]

const DAYS_OPTIONS = [
  { value: 7, label: '补足 7 天' },
  { value: 15, label: '补足半月(15天)' },
  { value: 30, label: '补足整月(30天)' }
]

const CAT_COLORS = ['#0d8a72', '#ff5d22', '#d97706', '#2563eb', '#9333ea', '#059669', '#e11d48']

const ALERT_LABELS = {
  out: '缺货',
  urgent: '紧急',
  low: '不足',
  healthy: '充足'
}

function moneyComma(cents) {
  const num = Number(cents || 0) / 100
  const fixed = num.toFixed(2)
  const parts = fixed.split('.')
  parts[0] = parts[0].replace(/\B(?=(\d{3})+(?!\d))/g, ',')
  return parts.join('.')
}

function compactYuan(cents) {
  const v = Number(cents || 0) / 100
  if (v >= 10000) return (v / 10000).toFixed(1) + 'w'
  if (v >= 1000) return String(Math.round(v))
  return v.toFixed(v % 1 === 0 ? 0 : 1)
}

function formatMonthLabel(ym) {
  if (!ym || !ym.includes('-')) return ym || ''
  const [y, mon] = ym.split('-')
  return `${y}年${Number(mon)}月`
}

function decorateOverview(raw) {
  if (!raw) return null
  const months = (raw.availableMonths && raw.availableMonths.length) ? raw.availableMonths : [raw.month]
  const monthLabels = months.map(formatMonthLabel)
  const monthIndex = Math.max(0, months.indexOf(raw.month))

  const hasActual = raw.actualNetProfit !== null && raw.actualNetProfit !== undefined
  const ch = raw.channel || {}
  const promoTotal = Number(ch.campaignRevenue || 0) + Number(ch.passRevenue || 0)
  const wowPct = Number(raw.weekOverWeekPct || 0)
  const wowDir = wowPct > 0 ? 'up' : (wowPct < 0 ? 'down' : 'flat')
  const wowText = `${wowPct > 0 ? '+' : ''}${wowPct.toFixed(2)}%`

  const weeklyAvgBars = (raw.weeklyAvgBars || []).map(b => {
    const avg = Number(b.avgRevenue || 0)
    const ratio = Math.max(0, Math.min(1, Number(b.ratio || 0)))
    return {
      ...b,
      barPct: avg > 0 ? Math.max(10, Math.round(ratio * 100)) : 6,
      shortVal: avg > 0 ? compactYuan(avg) : '0'
    }
  })
  const hasWeekdayData = weeklyAvgBars.some(b => Number(b.avgRevenue || 0) > 0)

  const trendRaw = raw.eightWeekTrend || []
  const maxTrend = Math.max(100, ...trendRaw.map(p => Number(p.revenue || 0)))
  const eightWeekTrend = trendRaw.map((p, idx) => {
    const rev = Number(p.revenue || 0)
    return {
      ...p,
      barPct: rev > 0 ? Math.max(10, Math.round((rev / maxTrend) * 100)) : 6,
      shortVal: rev > 0 ? compactYuan(rev) : '0',
      isCurrent: idx === trendRaw.length - 1
    }
  })
  const eightWeekTotal = trendRaw.reduce((s, p) => s + Number(p.revenue || 0), 0)
  const eightWeekOrders = trendRaw.reduce((s, p) => s + Number(p.orderCount || 0), 0)
  const eightWeekProfit = trendRaw.reduce((s, p) => s + Number(p.profit || 0), 0)

  const categoryShares = (raw.categoryShares || []).map((c, idx) => ({
    ...c,
    color: CAT_COLORS[idx % CAT_COLORS.length],
    revenueText: moneyComma(c.revenue),
    shareText: Number(c.sharePct || 0).toFixed(1),
    barWidth: Math.max(3, Math.min(100, Number(c.sharePct || 0)))
  }))

  const topProducts = (raw.topProducts || []).map((p, idx) => ({
    ...p,
    rank: idx + 1,
    photo: m.picture(p.image),
    revenueText: moneyComma(p.revenue),
    profitText: m.money(p.profit),
    ratingText: Number(p.ratingAvg || 0) > 0 ? Number(p.ratingAvg).toFixed(1) : ''
  }))

  return {
    ...raw,
    months,
    monthLabels,
    monthIndex,
    monthLabel: formatMonthLabel(raw.month),
    monthlyRevenueText: moneyComma(raw.monthlyRevenue),
    avgOrderText: m.money(raw.monthlyAvgOrderValue),
    refundAmountText: m.money(raw.monthlyRefundAmount),
    refundRateText: Number(raw.monthlyRefundRate || 0).toFixed(1),
    topCategoryRevenueText: moneyComma(raw.topCategoryRevenue),
    topCategoryShareText: Number(raw.topCategorySharePct || 0).toFixed(1),
    estimatedProfitText: moneyComma(raw.estimatedNetProfit),
    hasActualProfit: hasActual,
    actualProfitText: hasActual ? moneyComma(raw.actualNetProfit) : '待录入',
    promoTotalText: moneyComma(promoTotal),
    standardRevText: m.money(ch.standardRevenue),
    campaignRevText: m.money(ch.campaignRevenue),
    passRevText: m.money(ch.passRevenue),
    todayRevenueText: moneyComma(raw.todayRevenue),
    todayTopCatText: moneyComma(raw.todayTopCategoryRevenue),
    todayTopCatShareText: Number(raw.todayTopCategoryShare || 0).toFixed(1),
    todayProfitText: moneyComma(raw.todayEstimatedProfit),
    thisWeekText: moneyComma(raw.thisWeekRevenue),
    lastWeekText: moneyComma(raw.lastWeekRevenue),
    wowDir,
    wowText,
    troughDayAvgText: moneyComma(raw.troughDayAvg),
    hasWeekdayData,
    weeklyAvgBars,
    eightWeekTrend,
    eightWeekTotalText: moneyComma(eightWeekTotal),
    eightWeekOrders,
    eightWeekProfitText: moneyComma(eightWeekProfit),
    categoryShares,
    topProducts,
    positiveRateText: Number(raw.positiveReviewRate || 0).toFixed(1)
  }
}

function decorateReplenishment(raw) {
  if (!raw) return null
  const outCnt = Number(raw.outOfStockCount || 0)
  const urgentCnt = Number(raw.urgentCount || 0)
  const lowCnt = Number(raw.lowCount || 0)
  const healthyCnt = Number(raw.healthyCount || 0)
  const totalCount = outCnt + urgentCnt + lowCnt + healthyCnt
  const actionableCount = outCnt + urgentCnt + lowCnt

  const items = (raw.items || []).map(item => {
    let countdownMain = ''
    let countdownSub = ''
    if (item.alertLevel === 'out' || Number(item.currentStock || 0) <= 0) {
      countdownSub = '当前已断货'
      countdownMain = '立即补货'
    } else if (Number(item.daysUntilStockout || 0) >= 999) {
      countdownSub = item.alertLevel === 'healthy' ? '近 180 天暂无动销' : '低库存提醒'
      countdownMain = `余 ${Number(item.currentStock || 0)} 件`
    } else if (item.alertLevel === 'urgent' || item.alertLevel === 'low') {
      countdownSub = '预计断货'
      countdownMain = `${Number(item.daysUntilStockout || 0)} 天后`
    } else {
      countdownSub = '预计可售'
      countdownMain = `${Number(item.daysUntilStockout || 0)} 天`
    }

    return {
      ...item,
      photo: m.picture(item.productImage),
      alertLabel: ALERT_LABELS[item.alertLevel] || '充足',
      priceText: m.money(item.price),
      costText: m.money(item.costPrice),
      monthlyAvgText: Number(item.monthlyAvgSales || 0).toFixed(1),
      restockCostText: moneyComma(item.restockCost),
      countdownSub,
      countdownMain
    }
  })

  return {
    ...raw,
    totalCount,
    actionableCount,
    restockBudgetText: moneyComma(raw.restockBudget),
    items
  }
}

Page({
  data: {
    activeTab: 'ledger', // 'ledger' | 'replenishment'
    authed: false,
    loading: true,
    error: '',
    selectedMonth: '',
    overview: null,
    replenishment: null,
    repFilter: 'all',
    sortOptions: SORT_OPTIONS,
    sortIndex: 0,
    daysOptions: DAYS_OPTIONS,
    daysIndex: 1,
    restockingSku: '',
    themeClass: 'theme-light',
    glassClass: 'glass-on'
  },

  onLoad(options = {}) {
    const app = getApp()
    if (app && typeof app.getAppearance === 'function') {
      const ap = app.getAppearance()
      this.setData({ themeClass: ap.themeClass, glassClass: ap.glassClass })
      this._unsubAppearance = app.subscribeAppearance(next => {
        this.setData({ themeClass: next.themeClass, glassClass: next.glassClass })
        if (typeof app.syncNavBar === 'function') app.syncNavBar('view')
      })
      if (typeof app.syncNavBar === 'function') app.syncNavBar('view')
    }

    const tab = options.tab === 'replenishment' ? 'replenishment' : 'ledger'
    this.setData({ activeTab: tab })
    this.bootstrap()
  },

  onShow() {
    const app = getApp()
    if (app && typeof app.syncNavBar === 'function') app.syncNavBar('view')
    if (!this.data.authed && m.getAdminToken()) {
      this.bootstrap()
    }
  },

  onUnload() {
    if (this._unsubAppearance) {
      this._unsubAppearance()
      this._unsubAppearance = null
    }
  },

  async onPullDownRefresh() {
    await this.refreshCurrent()
    wx.stopPullDownRefresh()
  },

  async ensureMerchantAuth() {
    if (m.getAdminToken()) return true
    if (m.isLoggedIn()) {
      try {
        await m.merchantSSO()
        return !!m.getAdminToken()
      } catch {}
    }
    return false
  },

  async bootstrap() {
    this.setData({ loading: true, error: '' })
    const ok = await this.ensureMerchantAuth()
    if (!ok) {
      this.setData({ authed: false, loading: false })
      return
    }
    this.setData({ authed: true })
    await this.refreshCurrent()
  },

  async refreshCurrent() {
    this.setData({ loading: true, error: '' })
    try {
      await Promise.all([
        this.loadOverview(),
        this.loadReplenishment()
      ])
    } catch (err) {
      const msg = (err && err.message) || '数据加载失败'
      if (err && (err.status === 401 || err.status === 403)) {
        m.setAdminToken('')
        this.setData({ authed: false, loading: false, error: msg })
        return
      }
      this.setData({ error: msg })
      m.tip(msg)
    } finally {
      this.setData({ loading: false })
    }
  },

  async loadOverview() {
    const raw = await adminService.getAnalyticsOverview(this.data.selectedMonth)
    const overview = decorateOverview(raw)
    this.setData({
      overview,
      selectedMonth: this.data.selectedMonth || (raw && raw.month) || ''
    })
  },

  async loadReplenishment() {
    const sortObj = SORT_OPTIONS[this.data.sortIndex] || SORT_OPTIONS[0]
    const daysObj = DAYS_OPTIONS[this.data.daysIndex] || DAYS_OPTIONS[1]
    const raw = await adminService.getReplenishment({
      filter: this.data.repFilter === 'all' ? '' : this.data.repFilter,
      sort: sortObj.key,
      days: daysObj.value
    })
    this.setData({ replenishment: decorateReplenishment(raw) })
  },

  switchTab(e) {
    const tab = e.currentTarget.dataset.tab
    if (!tab || tab === this.data.activeTab) return
    this.setData({ activeTab: tab })
  },

  async onMonthChange(e) {
    const idx = Number(e.detail.value || 0)
    const ov = this.data.overview
    if (!ov || !ov.months || !ov.months[idx]) return
    const nextMonth = ov.months[idx]
    if (nextMonth === this.data.selectedMonth) return
    this.setData({ selectedMonth: nextMonth })
    try {
      wx.showLoading({ title: '加载中', mask: false })
      await this.loadOverview()
    } catch (err) {
      m.tip((err && err.message) || '切换月份失败')
    } finally {
      wx.hideLoading()
    }
  },

  async editActualProfit() {
    const ov = this.data.overview
    if (!ov) return
    const curVal = ov.hasActualProfit ? (Number(ov.actualNetProfit) / 100).toFixed(2) : ''
    const res = await m.confirm(
      `录入 ${ov.monthLabel} 真实到手净利`,
      '单位：元（留空确定可清除）',
      true,
      curVal
    )
    if (res === false) return

    let amount = null
    if (res !== '') {
      const parsed = Number(res)
      if (!Number.isFinite(parsed) || parsed < -9999999 || parsed > 9999999) {
        m.tip('请输入有效的金额（元）')
        return
      }
      amount = Math.round(parsed * 100)
    }

    try {
      wx.showLoading({ title: '保存中', mask: true })
      await adminService.saveActualProfit(ov.month, amount)
      await this.loadOverview()
      m.tip(amount === null ? '已清除本月净利记录' : '已保存真实到手净利')
    } catch (err) {
      m.tip((err && err.message) || '保存失败')
    } finally {
      wx.hideLoading()
    }
  },

  async setRepFilter(e) {
    const val = e.currentTarget.dataset.val || 'all'
    if (val === this.data.repFilter) return
    this.setData({ repFilter: val })
    try {
      await this.loadReplenishment()
    } catch (err) {
      m.tip((err && err.message) || '筛选失败')
    }
  },

  async onSortChange(e) {
    const idx = Number(e.detail.value || 0)
    if (idx === this.data.sortIndex) return
    this.setData({ sortIndex: idx })
    try {
      await this.loadReplenishment()
    } catch (err) {
      m.tip((err && err.message) || '排序失败')
    }
  },

  async onDaysChange(e) {
    const idx = Number(e.detail.value || 1)
    if (idx === this.data.daysIndex) return
    this.setData({ daysIndex: idx })
    try {
      await this.loadReplenishment()
    } catch (err) {
      m.tip((err && err.message) || '刷新失败')
    }
  },

  async onQuickRestock(e) {
    const { sku, name, suggested } = e.currentTarget.dataset
    if (!sku || this.data.restockingSku) return
    const defaultQty = Number(suggested || 0) > 0 ? String(suggested) : '10'
    const val = await m.confirm(
      `一键补货 · ${name}`,
      '请输入本次采购入库件数',
      true,
      defaultQty
    )
    if (val === false) return
    const addQty = Math.round(Number(val))
    if (!Number.isFinite(addQty) || addQty < 1 || addQty > 99999) {
      m.tip('请输入 1–99999 的整数件数')
      return
    }

    this.setData({ restockingSku: sku })
    try {
      const res = await adminService.quickRestock(sku, addQty)
      m.tip(`已入库 +${addQty} 件（现库存 ${res.stock} 件）`)
      await this.loadReplenishment()
    } catch (err) {
      m.tip((err && err.message) || '补货失败')
    } finally {
      this.setData({ restockingSku: '' })
    }
  },

  openMerchantLogin() {
    m.open('merchant')
  }
})
