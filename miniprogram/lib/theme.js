const PRESET_DEFAULTS = {
  fresh_fruit: {
    presetId: 'fresh_fruit',
    theme: {
      primary: '#2a7945',
      primaryDark: '#1b522e',
      accent: '#ff5d22',
      headerBgLight: '#d3efb6',
      headerBgDark: '#14241a',
      meHeaderLight: '#ff8c3e',
      meHeaderDark: '#321c12',
      brandBadgeText: '鲜',
      logoUrl: '',
      heroImage: 'seasonal',
      heroBadge: '每日现摘 · 产地直达',
      heroTitle: '新鲜直采',
      heroSubtitle: '自然好味',
      siteHeroImage: 'basket',
      siteTagline: '深耕社区 · 链接产地 · 严选当季精品鲜果与地道特产',
      promises: [
        { title: '产地直采', desc: '源头果园每日现摘', icon: 'shop' },
        { title: '新鲜直达', desc: '冷链保鲜当日发货', icon: 'truck' },
        { title: '坏果包赔', desc: '签收24h极速售后', icon: 'check' },
        { title: '企采定制', desc: '礼盒团购专属报价', icon: 'gift' }
      ]
    },
    terminology: {
      memberTerm: '果友',
      anonymousAuthor: '匿名果友',
      originLabel: '产地',
      originFallback: '产地直发',
      searchPlaceholder: '搜索水果、干货、特产、产地',
      hotKeywords: ['草莓', '芒果', '礼盒', '脐橙'],
      homeRecommendTitle: '人气鲜果推荐',
      emptyShippingTip: '当季鲜果产地直发，运费按配送方式在结算时计算',
      b2bBannerText: '支持鲜果礼盒定制、单位福利及批量直供',
      referralTitle: '鲜果推荐官',
      referralSubtitle: '分享给好友，共享当季产地好果',
      orderNotePlaceholder: '选填订单备注（如：放门口 / 挑选偏硬一点的）',
      defaultGoodsDesc: '鲜果商品',
      deliveredNote: '坏果包赔',
      defaultCity: '长沙',
      reviewDimensions: ['果品新鲜度', '口感与甜度', '包装与物流'],
      reviewQuickTags: ['新鲜脆甜', '果肉饱满', '包装严实', '物流很快', '坏果包赔', '回购推荐'],
      merchantQuickReplies: ['感谢您的好评与认可，期待您再次光临！'],
      reviewPlaceholder: '分享商品的新鲜程度、口感体验、个头大小和物流包装体验吧（至少 5 个字）…',
      skuUnitTemplates: ['500g', '1kg', '2.5kg礼盒', '1箱'],
      cargoFirstClass: '生鲜果蔬',
      cargoSecondClass: '水果'
    },
    modules: {
      enableFlashSale: true,
      enableGroupBuy: true,
      enablePointsCheckIn: true,
      enableLuckyDraw: true,
      enablePrivilegePass: true,
      enableReviews: true,
      enableBusinessCard: true,
      enableOfficialSite: true,
      enableInquiries: true
    },
    privilege: {
      id: 'pass-year',
      title: '鲜果特权卡',
      price: 1990,
      value: 3000,
      days: 365,
      rules: '下单自动抵扣，可叠加门店优惠券，余额用完为止'
    },
    analyticsDefaults: {
      defaultMarginPct: 35,
      defaultSafetyDays: 7,
      lowStockThreshold: 10
    }
  },

  supermarket: {
    presetId: 'supermarket',
    theme: {
      primary: '#1668dc',
      primaryDark: '#0e4ba8',
      accent: '#ff6b1a',
      headerBgLight: '#dcebff',
      headerBgDark: '#102038',
      meHeaderLight: '#1f78e8',
      meHeaderDark: '#132642',
      brandBadgeText: '超',
      logoUrl: '',
      heroImage: 'market-hero',
      heroBadge: '邻里优选 · 同城直达',
      heroTitle: '品质商超',
      heroSubtitle: '日用生鲜一站购',
      siteHeroImage: 'market-hero',
      siteTagline: '深耕社区 · 严选品质 · 粮油乳饮零食日用一站直达',
      promises: [
        { title: '正品保障', desc: '品牌直供严格品控', icon: 'shop' },
        { title: '便捷配送', desc: '同城配送与到店自提可选', icon: 'truck' },
        { title: '无忧售后', desc: '破损缺漏极速赔付', icon: 'check' },
        { title: '企采团购', desc: '单位福利批量专属价', icon: 'gift' }
      ]
    },
    terminology: {
      memberTerm: '会员',
      anonymousAuthor: '匿名会员',
      originLabel: '品牌/产地',
      originFallback: '严选正品',
      searchPlaceholder: '搜索乳品、零食、粮油、日用洗护',
      hotKeywords: ['纯牛奶', '纸巾', '零食', '洗衣液'],
      homeRecommendTitle: '人气好物推荐',
      emptyShippingTip: '日用百货与生鲜零食一站直达，运费按配送方式在结算时计算',
      b2bBannerText: '支持企业物资采购、单位福利及批量直供',
      referralTitle: '好物推荐官',
      referralSubtitle: '分享给好友，共享平价好物与满减福利',
      orderNotePlaceholder: '选填订单备注（如：放门口 / 需要购物袋 / 联系门卫）',
      defaultGoodsDesc: '商超精选',
      deliveredNote: '无忧售后',
      defaultCity: '上海',
      reviewDimensions: ['商品品质', '性价比', '包装与物流'],
      reviewQuickTags: ['正品实惠', '日期新鲜', '包装完好', '配送很快', '性价比高', '回购推荐'],
      merchantQuickReplies: ['感谢您的支持与认可，期待您再次光临选购！'],
      reviewPlaceholder: '分享商品的品质、生产日期、性价比和配送包装体验吧（至少 5 个字）…',
      skuUnitTemplates: ['单件装', '3件组', '整箱装', '家庭装'],
      cargoFirstClass: '日用百货',
      cargoSecondClass: '商超综合'
    },
    modules: {
      enableFlashSale: true,
      enableGroupBuy: true,
      enablePointsCheckIn: true,
      enableLuckyDraw: true,
      enablePrivilegePass: true,
      enableReviews: true,
      enableBusinessCard: true,
      enableOfficialSite: true,
      enableInquiries: true
    },
    privilege: {
      id: 'pass-year',
      title: '超市省钱卡',
      price: 1990,
      value: 3000,
      days: 365,
      rules: '全场商品通用，下单自动抵扣，可叠加门店优惠券'
    },
    analyticsDefaults: {
      defaultMarginPct: 25,
      defaultSafetyDays: 14,
      lowStockThreshold: 15
    }
  },

  general_retail: {
    presetId: 'general_retail',
    theme: {
      primary: '#2b4c7e',
      primaryDark: '#1b3256',
      accent: '#e85d2a',
      headerBgLight: '#e3ebf6',
      headerBgDark: '#131c2b',
      meHeaderLight: '#2f5a96',
      meHeaderDark: '#17253b',
      brandBadgeText: '选',
      logoUrl: '',
      heroImage: 'gift',
      heroBadge: '精选好物 · 品质保障',
      heroTitle: '严选好物',
      heroSubtitle: '品质生活馆',
      siteHeroImage: 'gift',
      siteTagline: '严选好物 · 匠心服务 · 打造舒适省心的购物体验',
      promises: [
        { title: '严选正品', desc: '源头直供多重质检', icon: 'shop' },
        { title: '快速发货', desc: '同城速达全国直发', icon: 'truck' },
        { title: '售后保障', desc: '专业客服极速响应', icon: 'check' },
        { title: '企业团购', desc: '批量采购定制报价', icon: 'gift' }
      ]
    },
    terminology: {
      memberTerm: '会员',
      anonymousAuthor: '匿名会员',
      originLabel: '品牌/产地',
      originFallback: '品质严选',
      searchPlaceholder: '搜索商品名称、品牌或关键词',
      hotKeywords: ['热销', '新品', '礼盒', '特惠'],
      homeRecommendTitle: '人气好物推荐',
      emptyShippingTip: '精选好物直发，运费按配送方式在结算时计算',
      b2bBannerText: '支持企业集采、员工福利定制及批量直供',
      referralTitle: '好物推荐官',
      referralSubtitle: '分享给好友，一起发现更多品质好物',
      orderNotePlaceholder: '选填订单备注（如：期望配送时间或特殊需求）',
      defaultGoodsDesc: '精选商品',
      deliveredNote: '售后保障',
      defaultCity: '深圳',
      reviewDimensions: ['商品质量', '使用体验', '包装与物流'],
      reviewQuickTags: ['品质优良', '描述相符', '包装严实', '物流很快', '服务贴心', '回购推荐'],
      merchantQuickReplies: ['感谢您的真诚评价，期待再次为您服务！'],
      reviewPlaceholder: '分享商品的品质、做工细节、使用感受和物流包装体验吧（至少 5 个字）…',
      skuUnitTemplates: ['标准装', '升级装', '礼盒装', '组合装'],
      cargoFirstClass: '日用百货',
      cargoSecondClass: '综合零售'
    },
    modules: {
      enableFlashSale: true,
      enableGroupBuy: true,
      enablePointsCheckIn: true,
      enableLuckyDraw: true,
      enablePrivilegePass: true,
      enableReviews: true,
      enableBusinessCard: true,
      enableOfficialSite: true,
      enableInquiries: true
    },
    privilege: {
      id: 'pass-year',
      title: '会员特权卡',
      price: 1990,
      value: 3000,
      days: 365,
      rules: '全场通用，下单自动抵扣，可叠加门店优惠券'
    },
    analyticsDefaults: {
      defaultMarginPct: 30,
      defaultSafetyDays: 10,
      lowStockThreshold: 10
    }
  }
}

const PRESET_ASSETS_BY_INDUSTRY = {
  supermarket: [
    { id: 'market-hero', name: '商超头图' },
    { id: 'dairy', name: '乳品鲜奶' },
    { id: 'beverage', name: '酒水饮料' },
    { id: 'grain-oil', name: '粮油调味' },
    { id: 'snacks', name: '休闲零食' },
    { id: 'daily', name: '日用百货' },
    { id: 'care', name: '个护美妆' },
    { id: 'cleaning', name: '纸品清洁' },
    { id: 'gift', name: '礼盒' }
  ],
  fresh_fruit: [
    { id: 'strawberry', name: '草莓' },
    { id: 'grape', name: '青提' },
    { id: 'orange', name: '脐橙' },
    { id: 'blueberry', name: '蓝莓' },
    { id: 'apple', name: '苹果' },
    { id: 'mango', name: '芒果' },
    { id: 'mushroom', name: '香菇' },
    { id: 'date', name: '红枣' },
    { id: 'chili', name: '剁椒' },
    { id: 'bacon', name: '腊肉' },
    { id: 'gift', name: '礼盒' }
  ],
  general_retail: [
    { id: 'tumbler', name: '保温杯' },
    { id: 'gift', name: '精选礼盒' },
    { id: 'daily', name: '日用家居' },
    { id: 'care', name: '个护好物' },
    { id: 'snacks', name: '美食零食' },
    { id: 'beverage', name: '饮品茶歇' },
    { id: 'market-hero', name: '门店形象' }
  ]
}

const PRESET_CANVAS_PALETTES = {
  supermarket: {
    light: {
      bg: '#f3f7fc',
      navBg: '#f3f7fc',
      card: '#ffffff',
      surfaceSoft: '#e8f0fa',
      surfaceSubtle: '#eef4fc',
      ink: '#152033',
      ink2: '#334155',
      muted: '#64748b',
      line: 'rgba(21, 32, 51, 0.08)',
      lineStrong: 'rgba(21, 32, 51, 0.14)',
      glassBg: 'rgba(255, 255, 255, 0.74)',
      glassBgStrong: 'rgba(255, 255, 255, 0.84)',
      glassFabBg: 'rgba(21, 32, 51, 0.76)',
      glassFabSolid: '#152033'
    },
    dark: {
      bg: '#0b111c',
      navBg: '#0e1624',
      card: '#131d2e',
      surfaceSoft: '#1a273d',
      surfaceSubtle: '#162235',
      ink: '#edf3fc',
      ink2: '#c5d2e6',
      muted: '#8b9cb5',
      line: 'rgba(237, 243, 252, 0.09)',
      lineStrong: 'rgba(237, 243, 252, 0.16)',
      glassBg: 'rgba(19, 29, 46, 0.74)',
      glassBgStrong: 'rgba(19, 29, 46, 0.84)',
      glassFabBg: 'rgba(26, 39, 61, 0.82)',
      glassFabSolid: '#1a273d'
    }
  },
  fresh_fruit: {
    light: {
      bg: '#f4f7f2',
      navBg: '#f4f7f2',
      card: '#ffffff',
      surfaceSoft: '#ebf2e7',
      surfaceSubtle: '#f1f6ee',
      ink: '#1b2820',
      ink2: '#3c4b41',
      muted: '#6c7a71',
      line: 'rgba(27, 40, 32, 0.08)',
      lineStrong: 'rgba(27, 40, 32, 0.14)',
      glassBg: 'rgba(255, 255, 255, 0.72)',
      glassBgStrong: 'rgba(255, 255, 255, 0.80)',
      glassFabBg: 'rgba(27, 40, 32, 0.74)',
      glassFabSolid: '#1e2d23'
    },
    dark: {
      bg: '#0e1511',
      navBg: '#111914',
      card: '#152019',
      surfaceSoft: '#1d2b22',
      surfaceSubtle: '#19261e',
      ink: '#edf3ee',
      ink2: '#c6d4ca',
      muted: '#8fa195',
      line: 'rgba(237, 243, 238, 0.09)',
      lineStrong: 'rgba(237, 243, 238, 0.16)',
      glassBg: 'rgba(21, 32, 25, 0.72)',
      glassBgStrong: 'rgba(21, 32, 25, 0.82)',
      glassFabBg: 'rgba(29, 43, 34, 0.80)',
      glassFabSolid: '#1d2b22'
    }
  },
  general_retail: {
    light: {
      bg: '#f5f6f8',
      navBg: '#f5f6f8',
      card: '#ffffff',
      surfaceSoft: '#eaedf3',
      surfaceSubtle: '#f0f2f6',
      ink: '#181e29',
      ink2: '#3b4252',
      muted: '#697386',
      line: 'rgba(24, 30, 41, 0.08)',
      lineStrong: 'rgba(24, 30, 41, 0.14)',
      glassBg: 'rgba(255, 255, 255, 0.74)',
      glassBgStrong: 'rgba(255, 255, 255, 0.84)',
      glassFabBg: 'rgba(24, 30, 41, 0.76)',
      glassFabSolid: '#181e29'
    },
    dark: {
      bg: '#0d1018',
      navBg: '#111520',
      card: '#161b28',
      surfaceSoft: '#1e2536',
      surfaceSubtle: '#192030',
      ink: '#eef1f7',
      ink2: '#c8cfde',
      muted: '#8d96ab',
      line: 'rgba(238, 241, 247, 0.09)',
      lineStrong: 'rgba(238, 241, 247, 0.16)',
      glassBg: 'rgba(22, 27, 40, 0.74)',
      glassBgStrong: 'rgba(22, 27, 40, 0.84)',
      glassFabBg: 'rgba(30, 37, 54, 0.82)',
      glassFabSolid: '#1e2536'
    }
  }
}

function getCanvasPalette(presetId, isDark = false) {
  const key = resolvePresetId(presetId)
  const palette = PRESET_CANVAS_PALETTES[key] || PRESET_CANVAS_PALETTES.fresh_fruit
  return isDark ? palette.dark : palette.light
}

const VALID_UI_ICONS = new Set([
  'arrow', 'box', 'calendar', 'card', 'cart', 'chat', 'check', 'clock',
  'gift', 'globe', 'group', 'location', 'me', 'plus', 'search', 'settings',
  'shop', 'star', 'tag', 'ticket', 'truck', 'undo', 'wallet'
])

function resolvePresetId(id) {
  return PRESET_DEFAULTS[id] ? id : 'fresh_fruit'
}

function getDefaultStorefront(presetId) {
  const key = resolvePresetId(presetId)
  return JSON.parse(JSON.stringify(PRESET_DEFAULTS[key]))
}

function getPresetAssets(presetId) {
  const key = resolvePresetId(presetId)
  return (PRESET_ASSETS_BY_INDUSTRY[key] || PRESET_ASSETS_BY_INDUSTRY.fresh_fruit).slice()
}

function normalizeHex(hex, fallback = '#2a7945') {
  const raw = String(hex || '').trim()
  const full = raw.match(/^#([0-9a-fA-F]{6})$/)
  if (full) return '#' + full[1].toLowerCase()
  const short = raw.match(/^#([0-9a-fA-F]{3})$/)
  if (short) {
    const s = short[1].toLowerCase()
    return '#' + s[0] + s[0] + s[1] + s[1] + s[2] + s[2]
  }
  return fallback
}

function hexToRgb(hex) {
  const clean = normalizeHex(hex, '#2a7945').slice(1)
  return {
    r: parseInt(clean.slice(0, 2), 16),
    g: parseInt(clean.slice(2, 4), 16),
    b: parseInt(clean.slice(4, 6), 16)
  }
}

function rgbToHex(r, g, b) {
  const clamp = v => Math.max(0, Math.min(255, Math.round(v)))
  const to2 = v => clamp(v).toString(16).padStart(2, '0')
  return '#' + to2(r) + to2(g) + to2(b)
}

function mixHex(hexA, hexB, weightB = 0.5) {
  const w = Math.max(0, Math.min(1, Number(weightB) || 0))
  const a = hexToRgb(hexA)
  const b = hexToRgb(hexB)
  return rgbToHex(
    a.r + (b.r - a.r) * w,
    a.g + (b.g - a.g) * w,
    a.b + (b.b - a.b) * w
  )
}

function rgba(hex, alpha = 1) {
  const { r, g, b } = hexToRgb(hex)
  const a = Math.max(0, Math.min(1, Number(alpha)))
  return `rgba(${r}, ${g}, ${b}, ${a})`
}

function relativeLuminance(hex) {
  const { r, g, b } = hexToRgb(hex)
  const lin = c => {
    const s = c / 255
    return s <= 0.03928 ? s / 12.92 : Math.pow((s + 0.055) / 1.055, 2.4)
  }
  return 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b)
}

function pickStr(val, fallback) {
  if (typeof val === 'string' && val.trim() !== '') return val.trim()
  return fallback
}

function pickArr(val, fallback) {
  if (Array.isArray(val) && val.length) {
    const cleaned = val.map(x => String(x || '').trim()).filter(Boolean)
    if (cleaned.length) return cleaned
  }
  return Array.isArray(fallback) ? fallback.slice() : []
}

function normalizePromises(val, fallback) {
  if (Array.isArray(val) && val.length) {
    const cleaned = val
      .filter(p => p && (p.title || p.desc))
      .map((p, idx) => {
        const fb = fallback[idx] || fallback[0] || { title: '品质保障', desc: '', icon: 'check' }
        const icon = VALID_UI_ICONS.has(p.icon) ? p.icon : fb.icon
        return {
          title: pickStr(p.title, fb.title),
          desc: pickStr(p.desc, fb.desc),
          icon
        }
      })
    if (cleaned.length) return cleaned
  }
  return (fallback || []).map(p => ({ ...p }))
}

function normalizeStorefront(raw, fallbackPreset) {
  const rawObj = raw && typeof raw === 'object' ? raw : {}
  const presetId = resolvePresetId(rawObj.presetId || fallbackPreset)
  const base = getDefaultStorefront(presetId)
  const rawTheme = rawObj.theme && typeof rawObj.theme === 'object' ? rawObj.theme : {}
  const rawTerm = rawObj.terminology && typeof rawObj.terminology === 'object' ? rawObj.terminology : {}
  const rawMod = rawObj.modules && typeof rawObj.modules === 'object' ? rawObj.modules : {}
  const rawPriv = rawObj.privilege && typeof rawObj.privilege === 'object' ? rawObj.privilege : {}
  const rawAna = rawObj.analyticsDefaults && typeof rawObj.analyticsDefaults === 'object' ? rawObj.analyticsDefaults : {}

  const dims = pickArr(rawTerm.reviewDimensions, base.terminology.reviewDimensions)
  while (dims.length < 3) dims.push(base.terminology.reviewDimensions[dims.length] || '综合体验')

  const modules = {}
  Object.keys(base.modules).forEach(k => {
    modules[k] = typeof rawMod[k] === 'boolean' ? rawMod[k] : base.modules[k]
  })

  return {
    presetId,
    theme: {
      primary: normalizeHex(rawTheme.primary, base.theme.primary),
      primaryDark: normalizeHex(rawTheme.primaryDark, base.theme.primaryDark),
      accent: normalizeHex(rawTheme.accent, base.theme.accent),
      headerBgLight: normalizeHex(rawTheme.headerBgLight, base.theme.headerBgLight),
      headerBgDark: normalizeHex(rawTheme.headerBgDark, base.theme.headerBgDark),
      meHeaderLight: normalizeHex(rawTheme.meHeaderLight, base.theme.meHeaderLight),
      meHeaderDark: normalizeHex(rawTheme.meHeaderDark, base.theme.meHeaderDark),
      brandBadgeText: pickStr(rawTheme.brandBadgeText, base.theme.brandBadgeText),
      logoUrl: typeof rawTheme.logoUrl === 'string' ? rawTheme.logoUrl.trim() : base.theme.logoUrl,
      heroImage: pickStr(rawTheme.heroImage, base.theme.heroImage),
      heroBadge: pickStr(rawTheme.heroBadge, base.theme.heroBadge),
      heroTitle: pickStr(rawTheme.heroTitle, base.theme.heroTitle),
      heroSubtitle: pickStr(rawTheme.heroSubtitle, base.theme.heroSubtitle),
      siteHeroImage: pickStr(rawTheme.siteHeroImage, base.theme.siteHeroImage),
      siteTagline: pickStr(rawTheme.siteTagline, base.theme.siteTagline),
      promises: normalizePromises(rawTheme.promises, base.theme.promises)
    },
    terminology: {
      memberTerm: pickStr(rawTerm.memberTerm, base.terminology.memberTerm),
      anonymousAuthor: pickStr(rawTerm.anonymousAuthor, base.terminology.anonymousAuthor),
      originLabel: pickStr(rawTerm.originLabel, base.terminology.originLabel),
      originFallback: pickStr(rawTerm.originFallback, base.terminology.originFallback),
      searchPlaceholder: pickStr(rawTerm.searchPlaceholder, base.terminology.searchPlaceholder),
      hotKeywords: pickArr(rawTerm.hotKeywords, base.terminology.hotKeywords),
      homeRecommendTitle: pickStr(rawTerm.homeRecommendTitle, base.terminology.homeRecommendTitle),
      emptyShippingTip: pickStr(rawTerm.emptyShippingTip, base.terminology.emptyShippingTip),
      b2bBannerText: pickStr(rawTerm.b2bBannerText, base.terminology.b2bBannerText),
      referralTitle: pickStr(rawTerm.referralTitle, base.terminology.referralTitle),
      referralSubtitle: pickStr(rawTerm.referralSubtitle, base.terminology.referralSubtitle),
      orderNotePlaceholder: pickStr(rawTerm.orderNotePlaceholder, base.terminology.orderNotePlaceholder),
      defaultGoodsDesc: pickStr(rawTerm.defaultGoodsDesc, base.terminology.defaultGoodsDesc),
      deliveredNote: pickStr(rawTerm.deliveredNote, base.terminology.deliveredNote),
      defaultCity: pickStr(rawTerm.defaultCity, base.terminology.defaultCity),
      reviewDimensions: dims.slice(0, 3),
      reviewQuickTags: pickArr(rawTerm.reviewQuickTags, base.terminology.reviewQuickTags),
      merchantQuickReplies: pickArr(rawTerm.merchantQuickReplies, base.terminology.merchantQuickReplies),
      reviewPlaceholder: pickStr(rawTerm.reviewPlaceholder, base.terminology.reviewPlaceholder),
      skuUnitTemplates: pickArr(rawTerm.skuUnitTemplates, base.terminology.skuUnitTemplates),
      cargoFirstClass: pickStr(rawTerm.cargoFirstClass, base.terminology.cargoFirstClass),
      cargoSecondClass: pickStr(rawTerm.cargoSecondClass, base.terminology.cargoSecondClass)
    },
    modules,
    privilege: {
      id: pickStr(rawPriv.id, base.privilege.id),
      title: pickStr(rawPriv.title, base.privilege.title),
      price: Number.isFinite(Number(rawPriv.price)) && Number(rawPriv.price) >= 0 ? Number(rawPriv.price) : base.privilege.price,
      value: Number.isFinite(Number(rawPriv.value)) && Number(rawPriv.value) >= 0 ? Number(rawPriv.value) : base.privilege.value,
      days: Number.isFinite(Number(rawPriv.days)) && Number(rawPriv.days) > 0 ? Number(rawPriv.days) : base.privilege.days,
      rules: pickStr(rawPriv.rules, base.privilege.rules)
    },
    analyticsDefaults: {
      defaultMarginPct: Number.isFinite(Number(rawAna.defaultMarginPct)) ? Number(rawAna.defaultMarginPct) : base.analyticsDefaults.defaultMarginPct,
      defaultSafetyDays: Number.isFinite(Number(rawAna.defaultSafetyDays)) ? Number(rawAna.defaultSafetyDays) : base.analyticsDefaults.defaultSafetyDays,
      lowStockThreshold: Number.isFinite(Number(rawAna.lowStockThreshold)) ? Number(rawAna.lowStockThreshold) : base.analyticsDefaults.lowStockThreshold
    }
  }
}

function resolvePrimaryColor(storefront, isDark = false) {
  const sf = normalizeStorefront(storefront)
  return isDark ? mixHex(sf.theme.primary, '#ffffff', 0.28) : sf.theme.primary
}

function resolveAccentColor(storefront, isDark = false) {
  const sf = normalizeStorefront(storefront)
  return isDark ? mixHex(sf.theme.accent, '#ffffff', 0.14) : sf.theme.accent
}

function buildBrandStyle(storefront, isDark = false) {
  const sf = normalizeStorefront(storefront)
  const t = sf.theme
  const canvas = getCanvasPalette(sf.presetId, isDark)

  const primary = isDark ? mixHex(t.primary, '#ffffff', 0.28) : t.primary
  const primaryDeep = t.primaryDark
  const primaryLight = isDark ? mixHex(t.primary, '#ffffff', 0.42) : mixHex(t.primary, '#ffffff', 0.22)
  const primarySoft = isDark ? rgba(primary, 0.18) : mixHex(t.primary, '#ffffff', 0.88)

  const headerWash = isDark ? t.headerBgDark : t.headerBgLight
  const headerWashMid = isDark
    ? mixHex(t.headerBgDark, canvas.bg, 0.52)
    : mixHex(t.headerBgLight, canvas.bg, 0.45)

  const accent = isDark ? mixHex(t.accent, '#ffffff', 0.14) : t.accent
  const accentLight = isDark ? mixHex(t.accent, '#ffffff', 0.30) : mixHex(t.accent, '#ffffff', 0.22)
  const accentDeep = isDark ? t.accent : mixHex(t.accent, '#000000', 0.12)
  const accentSoft = isDark ? rgba(accent, 0.18) : mixHex(t.accent, '#ffffff', 0.91)
  const accentBorder = isDark ? rgba(accent, 0.38) : rgba(accent, 0.28)

  const meStart = isDark ? t.meHeaderDark : t.meHeaderLight
  const meEnd = isDark ? mixHex(t.meHeaderDark, '#000000', 0.30) : mixHex(t.meHeaderLight, '#000000', 0.16)

  const heroBg = isDark ? mixHex(t.primaryDark, '#000000', 0.48) : mixHex(t.primaryDark, '#000000', 0.32)
  const passStart = isDark ? mixHex(t.primaryDark, '#000000', 0.28) : mixHex(t.primaryDark, '#000000', 0.16)
  const passMid = isDark ? t.primaryDark : t.primary
  const passEnd = isDark ? t.primary : mixHex(t.primary, '#ffffff', 0.16)

  const zoneStart = isDark ? mixHex(t.headerBgDark, t.primary, 0.20) : mixHex(t.headerBgLight, '#ffffff', 0.26)
  const zoneEnd = isDark ? t.headerBgDark : t.headerBgLight
  const zoneBanner = isDark ? mixHex(t.headerBgDark, t.primary, 0.28) : mixHex(t.primaryDark, '#111827', 0.35)

  const brandShadow = isDark ? 'rgba(0, 0, 0, 0.38)' : rgba(t.primaryDark, 0.24)
  const accentShadow = isDark ? 'rgba(0, 0, 0, 0.36)' : rgba(t.accent, 0.26)

  const vars = [
    // Preset-aware semantic canvas & surface tokens
    `--bg:${canvas.bg}`,
    `--card:${canvas.card}`,
    `--surface-soft:${canvas.surfaceSoft}`,
    `--surface-subtle:${canvas.surfaceSubtle}`,
    `--ink:${canvas.ink}`,
    `--ink-2:${canvas.ink2}`,
    `--muted:${canvas.muted}`,
    `--line:${canvas.line}`,
    `--line-strong:${canvas.lineStrong}`,
    `--preset-glass-bg:${canvas.glassBg}`,
    `--preset-glass-bg-strong:${canvas.glassBgStrong}`,
    `--preset-glass-fab-bg:${canvas.glassFabBg}`,
    `--preset-glass-fab-solid:${canvas.glassFabSolid}`,
    // Legacy tokens (dynamically mapped to active brand)
    `--green:${primary}`,
    `--green-deep:${primaryDeep}`,
    `--green-soft:${primarySoft}`,
    `--green-wash:${headerWash}`,
    `--green-wash-mid:${headerWashMid}`,
    `--orange:${accent}`,
    `--orange-light:${accentLight}`,
    `--orange-soft:${accentSoft}`,
    `--orange-border:${accentBorder}`,
    // Semantic brand tokens
    `--brand-primary:${primary}`,
    `--brand-primary-deep:${primaryDeep}`,
    `--brand-primary-light:${primaryLight}`,
    `--brand-primary-soft:${primarySoft}`,
    `--brand-accent:${accent}`,
    `--brand-accent-light:${accentLight}`,
    `--brand-accent-deep:${accentDeep}`,
    `--brand-accent-soft:${accentSoft}`,
    `--brand-accent-border:${accentBorder}`,
    `--brand-header-wash:${headerWash}`,
    `--brand-header-wash-mid:${headerWashMid}`,
    `--brand-me-start:${meStart}`,
    `--brand-me-end:${meEnd}`,
    `--brand-hero-bg:${heroBg}`,
    `--brand-pass-start:${passStart}`,
    `--brand-pass-mid:${passMid}`,
    `--brand-pass-end:${passEnd}`,
    `--brand-zone-start:${zoneStart}`,
    `--brand-zone-end:${zoneEnd}`,
    `--brand-zone-banner:${zoneBanner}`,
    `--brand-shadow:${brandShadow}`,
    `--brand-accent-shadow:${accentShadow}`
  ]
  return vars.join(';')
}

function buildNavColors(storefront, isDark = false, pageType = 'view', tab = 'shop') {
  const sf = normalizeStorefront(storefront)
  const t = sf.theme
  const canvas = getCanvasPalette(sf.presetId, isDark)
  const canvasColor = canvas.bg
  let backgroundColor = canvas.navBg
  let frontColor = isDark ? '#ffffff' : '#000000'

  if (pageType === 'home') {
    if (tab === 'shop') {
      backgroundColor = normalizeHex(isDark ? t.headerBgDark : t.headerBgLight, canvas.navBg)
      frontColor = relativeLuminance(backgroundColor) < 0.42 ? '#ffffff' : '#000000'
    } else if (tab === 'me') {
      backgroundColor = normalizeHex(isDark ? t.meHeaderDark : t.meHeaderLight, canvas.navBg)
      frontColor = relativeLuminance(backgroundColor) > 0.72 ? '#000000' : '#ffffff'
    }
  }

  return { backgroundColor, frontColor, canvasColor }
}

module.exports = {
  PRESET_DEFAULTS,
  PRESET_ASSETS_BY_INDUSTRY,
  PRESET_CANVAS_PALETTES,
  resolvePresetId,
  getDefaultStorefront,
  getPresetAssets,
  getCanvasPalette,
  normalizeHex,
  hexToRgb,
  rgbToHex,
  mixHex,
  rgba,
  relativeLuminance,
  normalizeStorefront,
  resolvePrimaryColor,
  resolveAccentColor,
  buildBrandStyle,
  buildNavColors
}
