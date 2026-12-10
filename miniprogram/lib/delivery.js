const TIME_RANGE_RE = /(\d{1,2})[:：](\d{2})\s*[-–—~至]\s*(\d{1,2})[:：](\d{2})/

function money(cents) {
  return (Number(cents || 0) / 100).toFixed(2)
}

function moneyCompact(cents) {
  const n = Number(cents || 0)
  if (n % 100 === 0) return String(n / 100)
  return (n / 100).toFixed(2)
}

function hasConfig(cfg) {
  return !!(cfg && typeof cfg === 'object' && Object.keys(cfg).length)
}

function filterAvailableTimeSlots(slots, nowDate = new Date()) {
  if (!Array.isArray(slots)) return []
  const now = nowDate instanceof Date && !Number.isNaN(nowDate.getTime()) ? nowDate : new Date()
  const cst = new Date(now.getTime() + 8 * 3600 * 1000)
  const nowMin = cst.getUTCHours() * 60 + cst.getUTCMinutes()
  return slots.filter(slot => {
    const text = String(slot || '').trim()
    if (!text) return false
    if (text.includes('今日') || text.includes('今天')) {
      const match = text.match(TIME_RANGE_RE)
      if (match) {
        const endH = Number(match[3])
        const endM = Number(match[4])
        if (nowMin >= endH * 60 + endM) return false
      }
    }
    return true
  })
}

function buildCartShippingState(cfg, subtotalCents, selectedPieceCount) {
  const subtotal = Math.max(0, Number(subtotalCents || 0))
  const pieces = Number(selectedPieceCount || 0)
  const defaultBottomSub = pieces ? '运费按配送方式在结算时计算' : '请选择结算商品'

  if (!hasConfig(cfg)) {
    return {
      showBar: false,
      ready: false,
      percent: 0,
      barText: '',
      bottomSub: defaultBottomSub
    }
  }

  const expressEnabled = cfg.expressEnabled !== false
  const localEnabled = cfg.localEnabled !== false
  const pickupEnabled = cfg.pickupEnabled !== false
  const expressT = expressEnabled ? Math.max(0, Number(cfg.expressFreeThreshold || 0)) : 0
  const localT = localEnabled ? Math.max(0, Number(cfg.localFreeThreshold || 0)) : 0
  const expressBaseFee = Math.max(0, Number(cfg.expressBaseFee || 0))

  if (localT > 0 && expressT > 0) {
    if (localT === expressT) {
      const ready = subtotal >= localT
      const percent = Math.min(100, Math.round((subtotal / localT) * 100))
      const barText = ready
        ? ('🎉 已满 ¥' + money(localT) + '，同城配送与全国快递均享免运费')
        : ('🚚 同城/全国快递满 ¥' + money(localT) + ' 免运费，再买 ¥' + money(localT - subtotal) + ' 享免运')
      const bottomSub = !pieces
        ? '请选择结算商品'
        : (ready ? '同城/快递已达免运门槛' : '运费按配送方式在结算时计算')
      return { showBar: true, ready, percent, barText, bottomSub }
    }

    const maxT = Math.max(localT, expressT)
    const ready = subtotal >= maxT
    const percent = Math.min(100, Math.round((subtotal / maxT) * 100))
    let barText = ''
    let bottomSub = defaultBottomSub

    if (subtotal >= maxT) {
      barText = '🎉 已满 ¥' + money(maxT) + '，同城配送与全国快递均享免运费'
      bottomSub = pieces ? '同城/快递均已达免运门槛' : '请选择结算商品'
    } else if (subtotal >= localT && subtotal < expressT) {
      barText = '🚚 同城已满 ¥' + money(localT) + ' 免配送费；全国快递满 ¥' + money(expressT) + ' 包邮，还差 ¥' + money(expressT - subtotal)
      bottomSub = defaultBottomSub
    } else if (subtotal >= expressT && subtotal < localT) {
      barText = '🚚 全国快递已满 ¥' + money(expressT) + ' 包邮；同城满 ¥' + money(localT) + ' 免配送费，还差 ¥' + money(localT - subtotal)
      bottomSub = defaultBottomSub
    } else {
      barText = '🚚 同城满 ¥' + money(localT) + ' 免配送费，全国快递满 ¥' + money(expressT) + ' 包邮'
      bottomSub = defaultBottomSub
    }
    return { showBar: true, ready, percent, barText, bottomSub }
  }

  if (expressT > 0) {
    const ready = subtotal >= expressT
    const percent = Math.min(100, Math.round((subtotal / expressT) * 100))
    const barText = ready
      ? ('🎉 已满 ¥' + money(expressT) + '，全国快递享包邮')
      : ('🚚 全国快递满 ¥' + money(expressT) + ' 包邮，再买 ¥' + money(expressT - subtotal) + (expressBaseFee ? (' 免 ¥' + money(expressBaseFee) + ' 运费') : ' 享免运费'))
    const bottomSub = !pieces
      ? '请选择结算商品'
      : (ready
        ? '全国快递已享包邮'
        : (pickupEnabled
          ? '运费按配送方式在结算时计算'
          : (expressBaseFee ? ('不含全国快递运费 ¥' + money(expressBaseFee)) : '运费按配送方式在结算时计算')))
    return { showBar: true, ready, percent, barText, bottomSub }
  }

  if (localT > 0) {
    const ready = subtotal >= localT
    const percent = Math.min(100, Math.round((subtotal / localT) * 100))
    const barText = ready
      ? ('🎉 已满 ¥' + money(localT) + '，同城配送享免配送费')
      : ('🚚 同城配送满 ¥' + money(localT) + ' 免配送费，再买 ¥' + money(localT - subtotal) + ' 享免运')
    const bottomSub = !pieces
      ? '请选择结算商品'
      : (ready ? '同城配送已享免配送费' : '运费按配送方式在结算时计算')
    return { showBar: true, ready, percent, barText, bottomSub }
  }

  return {
    showBar: false,
    ready: false,
    percent: 0,
    barText: '',
    bottomSub: defaultBottomSub
  }
}

function buildShippingGuaranteeText(cfg) {
  if (!hasConfig(cfg)) return '✓ 运费结算时按方式计算'
  const expressEnabled = cfg.expressEnabled !== false
  const localEnabled = cfg.localEnabled !== false
  const pickupEnabled = cfg.pickupEnabled !== false
  const expressT = expressEnabled ? Math.max(0, Number(cfg.expressFreeThreshold || 0)) : 0
  const localT = localEnabled ? Math.max(0, Number(cfg.localFreeThreshold || 0)) : 0

  if (expressT > 0 && localT > 0) {
    if (expressT === localT) return '✓ 满¥' + moneyCompact(expressT) + '免运费'
    return '✓ 快递满¥' + moneyCompact(expressT) + '/同城满¥' + moneyCompact(localT) + '免运'
  }
  if (expressT > 0) return '✓ 快递满¥' + moneyCompact(expressT) + '包邮'
  if (localT > 0) return '✓ 同城满¥' + moneyCompact(localT) + '免配送费'
  if (pickupEnabled && !expressEnabled && !localEnabled) return '✓ 支持到店自提'
  return '✓ 运费结算时按方式计算'
}

function buildEmptyShippingTip(cfg, storefront) {
  const term = (storefront && storefront.terminology) || {}
  const lead = term.originFallback || '门店严选直发'
  if (!hasConfig(cfg)) return term.emptyShippingTip || `${lead}，运费按配送方式在结算时计算`
  const expressEnabled = cfg.expressEnabled !== false
  const localEnabled = cfg.localEnabled !== false
  const pickupEnabled = cfg.pickupEnabled !== false
  const expressT = expressEnabled ? Math.max(0, Number(cfg.expressFreeThreshold || 0)) : 0
  const localT = localEnabled ? Math.max(0, Number(cfg.localFreeThreshold || 0)) : 0

  if (localT > 0 && expressT > 0) {
    if (localT === expressT) return `${lead}，同城/全国快递满 ¥` + moneyCompact(localT) + ' 即享免运费'
    return '同城配送满 ¥' + moneyCompact(localT) + ' 免配送费，全国快递满 ¥' + moneyCompact(expressT) + ' 包邮'
  }
  if (expressT > 0) return `${lead}，全国快递满 ¥` + moneyCompact(expressT) + ' 即享包邮'
  if (localT > 0) return `${lead}，同城配送满 ¥` + moneyCompact(localT) + ' 免配送费'
  if (pickupEnabled && !expressEnabled && !localEnabled) return `${lead}，支持到店自提免配送费`
  return term.emptyShippingTip || `${lead}，运费按配送方式在结算时计算`
}

function buildDefaultNotice(cfg, catalogOnly, storefront) {
  const term = (storefront && storefront.terminology) || {}
  const originLead = term.originFallback || '品质直供'
  const guarantee = term.deliveredNote || '售后无忧'
  if (catalogOnly) return `承接单位团购、企业采购、批发合作 · ${originLead} · 欢迎在线咨询`
  if (!hasConfig(cfg)) return `承接单位团购、企业采购、批发合作 · ${originLead} · ${guarantee}`
  const expressEnabled = cfg.expressEnabled !== false
  const localEnabled = cfg.localEnabled !== false
  const expressT = expressEnabled ? Math.max(0, Number(cfg.expressFreeThreshold || 0)) : 0
  const localT = localEnabled ? Math.max(0, Number(cfg.localFreeThreshold || 0)) : 0

  if (localT > 0 && expressT > 0) {
    if (localT === expressT) {
      return '承接单位团购、企业采购、批发合作 · 同城/快递满 ¥' + moneyCompact(localT) + ` 免运费 · ${guarantee}`
    }
    return '承接单位团购、企业采购、批发合作 · 同城满 ¥' + moneyCompact(localT) + ' 免运 / 快递满 ¥' + moneyCompact(expressT) + ` 包邮 · ${guarantee}`
  }
  if (expressT > 0) {
    return '承接单位团购、企业采购、批发合作 · 全国快递满 ¥' + moneyCompact(expressT) + ` 包邮 · ${guarantee}`
  }
  if (localT > 0) {
    return '承接单位团购、企业采购、批发合作 · 同城满 ¥' + moneyCompact(localT) + ` 免配送费 · ${guarantee}`
  }
  return `承接单位团购、企业采购、批发合作 · ${originLead} · ${guarantee}`
}

function buildDeliverySummary(cfg, catalogOnly) {
  if (catalogOnly || !hasConfig(cfg)) return ''
  const expressEnabled = cfg.expressEnabled !== false
  const localEnabled = cfg.localEnabled !== false
  const pickupEnabled = cfg.pickupEnabled !== false
  const expressT = expressEnabled ? Math.max(0, Number(cfg.expressFreeThreshold || 0)) : 0
  const localT = localEnabled ? Math.max(0, Number(cfg.localFreeThreshold || 0)) : 0

  if (localT > 0 && expressT > 0) {
    if (localT === expressT) return '同城/全国快递满 ¥' + moneyCompact(localT) + ' 免运费'
    return '同城满 ¥' + moneyCompact(localT) + ' 免配送费 · 快递满 ¥' + moneyCompact(expressT) + ' 包邮'
  }
  if (localT > 0) {
    return '同城满 ¥' + moneyCompact(localT) + ' 免配送费' + (pickupEnabled ? ' · 支持到店自提' : '')
  }
  if (expressT > 0) {
    return '全国快递满 ¥' + moneyCompact(expressT) + ' 包邮' + (pickupEnabled ? ' · 支持到店自提' : '')
  }
  if (pickupEnabled && !localEnabled && !expressEnabled) {
    return '支持到店自提免配送费'
  }
  return ''
}

module.exports = {
  money,
  moneyCompact,
  filterAvailableTimeSlots,
  buildCartShippingState,
  buildShippingGuaranteeText,
  buildEmptyShippingTip,
  buildDefaultNotice,
  buildDeliverySummary
}
