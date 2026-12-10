import { resolveImgUrl } from './api.js';

export const SUPERMARKET_PRESETS = [
  ['market-hero', '超市主图', '#1668DC'],
  ['dairy', '乳品烘焙', '#0ea5e9'],
  ['beverage', '酒水饮料', '#06b6d4'],
  ['grain-oil', '米面粮油', '#d97706'],
  ['snacks', '休闲零食', '#f97316'],
  ['daily', '日用百货', '#64748b'],
  ['care', '个人护理', '#ec4899'],
  ['cleaning', '家居清洁', '#14b8a6']
];

export const FRUIT_PRESETS = [
  ['strawberry', '草莓', '#ef4444'],
  ['grape', '青提', '#84cc16'],
  ['orange', '脐橙', '#f97316'],
  ['blueberry', '蓝莓', '#6366f1'],
  ['apple', '苹果', '#dc2626'],
  ['mango', '芒果', '#eab308'],
  ['mushroom', '香菇', '#a16207'],
  ['date', '红枣', '#b91c1c'],
  ['chili', '剁椒', '#e11d48'],
  ['bacon', '腊肉', '#9a3412'],
  ['gift', '礼盒', '#ec4899'],
  ['basket', '果篮', '#10b981'],
  ['seasonal', '当季热卖', '#16a34a']
];

export const GENERAL_RETAIL_PRESETS = [
  ['tumbler', '保温杯', '#4f46e5']
];

export const PRESETS = [...SUPERMARKET_PRESETS, ...GENERAL_RETAIL_PRESETS, ...FRUIT_PRESETS];

export function getPresetsForIndustry(presetId) {
  if (presetId === 'fresh_fruit') {
    return [...FRUIT_PRESETS, ...SUPERMARKET_PRESETS, ...GENERAL_RETAIL_PRESETS];
  }
  if (presetId === 'general_retail') {
    return [...GENERAL_RETAIL_PRESETS, ...SUPERMARKET_PRESETS, ...FRUIT_PRESETS];
  }
  return [...SUPERMARKET_PRESETS, ...GENERAL_RETAIL_PRESETS, ...FRUIT_PRESETS];
}

export const DEFAULT_STOREFRONT = {
  presetId: 'supermarket',
  theme: {
    primary: '#1668DC',
    primaryDark: '#0F4FB0',
    accent: '#FF5D22',
    headerBgLight: '#EFF6FF',
    headerBgDark: '#0F1B2E',
    meHeaderLight: '#1668DC',
    meHeaderDark: '#0F2547',
    brandBadgeText: '商',
    logoUrl: '',
    heroImage: 'market-hero',
    heroBadge: '品质直供',
    heroTitle: '每日精选好物',
    heroSubtitle: '同城极速送达 · 到店便捷自提',
    siteHeroImage: 'market-hero',
    siteTagline: '用心严选每一件日常好物',
    promises: [
      { title: '正品保障', desc: '源头直采严控品质', icon: 'shield' },
      { title: '同城速达', desc: '门店现配最快30分钟', icon: 'truck' },
      { title: '到店自提', desc: '线上下单到店免排队', icon: 'store' },
      { title: '无忧售后', desc: '破损少件极速处理', icon: 'check' }
    ]
  },
  terminology: {
    memberTerm: '会员',
    anonymousAuthor: '匿名顾客',
    originLabel: '品牌 / 产地',
    originFallback: '门店严选',
    searchPlaceholder: '搜索商品名称、品牌或标签',
    hotKeywords: [],
    homeRecommendTitle: '门店热销推荐',
    emptyShippingTip: '满额即享免运费配送',
    b2bBannerText: '支持企业团购与大宗采购，欢迎咨询报价',
    referralTitle: '邀请好友领好礼',
    referralSubtitle: '好友首单立享优惠',
    orderNotePlaceholder: '可备注送达时间、门牌信息或包装需求',
    defaultGoodsDesc: '品质严选，放心选购',
    deliveredNote: '订单已送达，感谢您的惠顾',
    defaultCity: '',
    reviewDimensions: ['商品品质', '包装外观', '物流服务'],
    reviewQuickTags: ['品质很赞', '包装完好', '配送很快', '性价比高'],
    merchantQuickReplies: [
      '感谢您的用心好评！我们会持续严选好物并做好履约服务，期待您的再次光临～',
      '非常抱歉给您带来不佳体验，请联系店内客服，我们将第一时间为您妥善处理或补发！',
      '谢谢您对商品品质与包装的认可，有任何需求欢迎随时联系门店客服！'
    ],
    reviewPlaceholder: '分享您的使用感受，帮助更多顾客参考…',
    skuUnitTemplates: ['标准装', '家庭装', '整箱', '500g', '1kg'],
    cargoFirstClass: '食品饮料',
    cargoSecondClass: '商超百货'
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
    id: 'vip-pass',
    title: '特权卡',
    price: 3000,
    value: 3000,
    days: 365,
    rules: '有效期内可抵扣普通商品订单金额，余额用完为止，可与门店优惠券叠加使用。'
  },
  analyticsDefaults: {
    defaultMarginPct: 28,
    defaultSafetyDays: 15,
    lowStockThreshold: 10
  }
};

export function getStorefront(store) {
  const sf = (store && store.storefront) || {};
  const t = sf.theme || {};
  const term = sf.terminology || {};
  const mod = sf.modules || {};
  const priv = sf.privilege || {};
  const ana = sf.analyticsDefaults || {};
  const rawDims = Array.isArray(term.reviewDimensions) ? term.reviewDimensions.filter(Boolean) : [];
  const reviewDimensions = [
    rawDims[0] || DEFAULT_STOREFRONT.terminology.reviewDimensions[0],
    rawDims[1] || DEFAULT_STOREFRONT.terminology.reviewDimensions[1],
    rawDims[2] || DEFAULT_STOREFRONT.terminology.reviewDimensions[2]
  ];
  const rawReplies = Array.isArray(term.merchantQuickReplies) ? term.merchantQuickReplies.filter(Boolean) : [];
  const rawMargin = Number(ana.defaultMarginPct);
  const defaultMarginPct = Number.isFinite(rawMargin) && rawMargin > 0
    ? (rawMargin < 1 ? Math.round(rawMargin * 100) : Math.round(rawMargin))
    : DEFAULT_STOREFRONT.analyticsDefaults.defaultMarginPct;
  const rawSafety = Number(ana.defaultSafetyDays);
  const defaultSafetyDays = Number.isFinite(rawSafety) && rawSafety > 0
    ? Math.round(rawSafety)
    : DEFAULT_STOREFRONT.analyticsDefaults.defaultSafetyDays;
  const rawLow = Number(ana.lowStockThreshold);
  const lowStockThreshold = Number.isFinite(rawLow) && rawLow > 0
    ? Math.round(rawLow)
    : DEFAULT_STOREFRONT.analyticsDefaults.lowStockThreshold;

  return {
    presetId: sf.presetId || DEFAULT_STOREFRONT.presetId,
    theme: {
      ...DEFAULT_STOREFRONT.theme,
      ...t,
      promises: Array.isArray(t.promises) && t.promises.length
        ? t.promises.map(p => ({ title: p?.title || '', desc: p?.desc || '', icon: p?.icon || '' }))
        : DEFAULT_STOREFRONT.theme.promises.map(p => ({ ...p }))
    },
    terminology: {
      ...DEFAULT_STOREFRONT.terminology,
      ...term,
      hotKeywords: Array.isArray(term.hotKeywords) ? term.hotKeywords.filter(Boolean) : [],
      reviewDimensions,
      reviewQuickTags: Array.isArray(term.reviewQuickTags) ? term.reviewQuickTags.filter(Boolean) : DEFAULT_STOREFRONT.terminology.reviewQuickTags.slice(),
      merchantQuickReplies: rawReplies.length ? rawReplies : DEFAULT_STOREFRONT.terminology.merchantQuickReplies.slice(),
      skuUnitTemplates: Array.isArray(term.skuUnitTemplates) && term.skuUnitTemplates.length
        ? term.skuUnitTemplates.filter(Boolean)
        : DEFAULT_STOREFRONT.terminology.skuUnitTemplates.slice()
    },
    modules: {
      ...DEFAULT_STOREFRONT.modules,
      ...mod
    },
    privilege: {
      ...DEFAULT_STOREFRONT.privilege,
      ...priv
    },
    analyticsDefaults: {
      defaultMarginPct,
      defaultSafetyDays,
      lowStockThreshold
    }
  };
}

export function normalizeHex(hex, fallback = '#1668DC') {
  const raw = String(hex || '').trim();
  if (/^#[0-9a-fA-F]{6}$/.test(raw)) return raw.toLowerCase();
  if (/^#[0-9a-fA-F]{3}$/.test(raw)) {
    const [, r, g, b] = raw;
    return `#${r}${r}${g}${g}${b}${b}`.toLowerCase();
  }
  return fallback.toLowerCase();
}

export function hexToRgb(hex) {
  const n = normalizeHex(hex);
  return {
    r: parseInt(n.slice(1, 3), 16),
    g: parseInt(n.slice(3, 5), 16),
    b: parseInt(n.slice(5, 7), 16)
  };
}

export function mixHex(hexA, hexB, weightB = 0.2) {
  const a = hexToRgb(hexA);
  const b = hexToRgb(hexB);
  const w = Math.max(0, Math.min(1, Number(weightB) || 0));
  const blend = (x, y) => Math.round(x * (1 - w) + y * w).toString(16).padStart(2, '0');
  return `#${blend(a.r, b.r)}${blend(a.g, b.g)}${blend(a.b, b.b)}`;
}

export const STATUS_MAP = {
  unpaid: ['待付款', 'pill-orange'],
  paid: ['待发货', 'pill-red'],
  shipped: ['待收货', 'pill-green'],
  completed: ['已完成', 'pill-gray'],
  cancelled: ['已取消', 'pill-gray'],
  refunding: ['售后待审', 'pill-red'],
  refunded: ['已退款', 'pill-gray']
};

export const ICONS = {
  revenue: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M9 8.5 12 12l3-3.5"/><path d="M9 13h6"/><path d="M9 16h6"/><path d="M12 12v6"/></svg>',
  truck: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M14 18V6a2 2 0 0 0-2-2H4a2 2 0 0 0-2 2v11a1 1 0 0 0 1 1h2"/><path d="M15 18H9"/><path d="M19 18h2a1 1 0 0 0 1-1v-3.65a1 1 0 0 0-.22-.624l-3.48-4.35A1 1 0 0 0 17.52 8H14"/><circle cx="17" cy="18" r="2"/><circle cx="7" cy="18" r="2"/></svg>',
  bag: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M6 2 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4Z"/><path d="M3 6h18"/><path d="M16 10a4 4 0 0 1-8 0"/></svg>',
  chat: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M7.9 20A9 9 0 1 0 4 16.1L2 22Z"/></svg>',
  star: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2"/></svg>',
  check: '<svg class="toast-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m9 12 2 2 4-4"/></svg>',
  error: '<svg class="toast-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m15 9-6 6"/><path d="m9 9 6 6"/></svg>',
  info: '<svg class="toast-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg>',
  upload: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M4 14.899A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.5 8.242"/><path d="M12 12v9"/><path d="m16 16-4-4-4 4"/></svg>',
  spinner: '<svg class="spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>',
  image: '<svg style="width:24px;height:24px" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2" ry="2"/><circle cx="9" cy="9" r="2"/><path d="m21 15-3.086-3.086a2 2 0 0 0-2.828 0L6 21"/></svg>',
  left: '<svg style="width:12px;height:12px" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m15 18-6-6 6-6"/></svg>',
  right: '<svg style="width:12px;height:12px" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>',
  x: '<svg style="width:12px;height:12px" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>',
  refresh: '<svg class="btn-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16"/><path d="M16 16h5v5"/></svg>',
  spinnerBtn: '<svg class="btn-icon spin" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12a9 9 0 1 1-6.219-8.56"/></svg>'
};

export function toast(msg, kind = 'info') {
  const el = document.getElementById('toast');
  if (!el) return;
  el.dataset.kind = kind;
  document.getElementById('toastIcon').innerHTML = ICONS[kind] || ICONS.info;
  document.getElementById('toastText').textContent = msg;
  el.classList.add('show');
  clearTimeout(el._t);
  el._t = setTimeout(() => el.classList.remove('show'), 2800);
}

export function yuan(cents) {
  return (Number(cents || 0) / 100).toFixed(2);
}

export function yuanComma(cents) {
  const num = Number(cents || 0) / 100;
  return num.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 });
}

export function esc(s) {
  return String(s ?? '').replace(/[&<>"']/g, m => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[m]));
}

export function shortOrderId(id) {
  return String(id || '').slice(-12).toUpperCase();
}

export function parseEndsAt(raw) {
  const s = String(raw || '').trim();
  if (!s) return null;
  const dateOnly = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s);
  if (dateOnly) {
    return new Date(Number(dateOnly[1]), Number(dateOnly[2]) - 1, Number(dateOnly[3]), 23, 59, 59, 999);
  }
  const dtMatch = /^(\d{4})-(\d{2})-(\d{2})[ T](\d{2}):(\d{2})(?::(\d{2}))?$/.exec(s);
  if (dtMatch) {
    return new Date(Number(dtMatch[1]), Number(dtMatch[2]) - 1, Number(dtMatch[3]), Number(dtMatch[4]), Number(dtMatch[5]), Number(dtMatch[6] || 0), 999);
  }
  const ts = Date.parse(s);
  return Number.isNaN(ts) ? null : new Date(ts);
}

export function isCampaignExpired(c) {
  const d = parseEndsAt(c?.endsAt);
  return !!(d && d.getTime() < Date.now());
}

export function isImageUrl(img) {
  return typeof img === 'string' && (img.startsWith('/api/uploads/') || img.startsWith('http://') || img.startsWith('https://'));
}

export function findPreset(key) {
  return PRESETS.find(p => p[0] === key) || null;
}

export function imgPreview(img) {
  if (!img) return '<div class="thumb">无图</div>';
  if (isImageUrl(img)) {
    const src = resolveImgUrl(img);
    return `<img class="thumb" src="${esc(src)}" alt="" data-fallback="1">`;
  }
  const found = findPreset(img);
  if (found) {
    return `<div class="thumb preset-art" style="background:${found[2]}22;color:${found[2]};border-color:${found[2]}44">${esc(found[1])}</div>`;
  }
  return `<div class="thumb">${esc(img.slice(0, 4))}</div>`;
}

export function defaultEndsAt() {
  const d = new Date(Date.now() + 72 * 3600 * 1000);
  const pad = n => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

let confirmResolver = null;
const modalStack = [];

const FOCUSABLE_SELECTOR = [
  'a[href]',
  'button:not([disabled])',
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])',
  '[tabindex]:not([tabindex="-1"])'
].join(',');

const PREFERRED_FIELD_SELECTOR = [
  'input:not([disabled]):not([type="hidden"])',
  'select:not([disabled])',
  'textarea:not([disabled])'
].join(',');

function isElementFocusableVisible(el) {
  if (!el || !el.isConnected) return false;
  if (el.hidden || el.closest('.hidden, [hidden]')) return false;
  const style = window.getComputedStyle(el);
  if (style.display === 'none' || style.visibility === 'hidden') return false;
  return el.getClientRects().length > 0;
}

export function getFocusableElements(container) {
  if (!container) return [];
  return Array.from(container.querySelectorAll(FOCUSABLE_SELECTOR)).filter(isElementFocusableVisible);
}

function syncBackgroundInert() {
  const active = modalStack.length > 0;
  ['appView', 'loginView'].forEach(id => {
    const el = document.getElementById(id);
    if (!el) return;
    if (active) {
      el.setAttribute('inert', '');
      el.setAttribute('aria-hidden', 'true');
    } else {
      el.removeAttribute('inert');
      el.removeAttribute('aria-hidden');
    }
  });
}

function resolveInitialFocusTarget(modal, initialFocus) {
  if (initialFocus) {
    const cand = typeof initialFocus === 'string' ? modal.querySelector(initialFocus) : initialFocus;
    if (cand && !cand.disabled && isElementFocusableVisible(cand)) {
      return cand;
    }
  }
  const fields = Array.from(modal.querySelectorAll(PREFERRED_FIELD_SELECTOR)).filter(isElementFocusableVisible);
  if (fields.length) {
    return fields[0];
  }
  const focusables = getFocusableElements(modal);
  return focusables[0] || modal;
}

function focusInsideModal(mask, initialFocus) {
  if (!mask) return;
  const modal = mask.querySelector('.modal') || mask;
  const applyFocus = () => {
    if (!mask.classList.contains('open')) return;
    // Flush style so .modal-mask.open visibility applies immediately.
    void mask.offsetWidth;
    const target = resolveInitialFocusTarget(modal, initialFocus);
    if (!target || typeof target.focus !== 'function') return;
    if (target === modal && !modal.hasAttribute('tabindex')) {
      modal.setAttribute('tabindex', '-1');
    }
    try {
      target.focus({ preventScroll: true });
    } catch {
      target.focus();
    }
  };
  applyFocus();
  requestAnimationFrame(() => {
    if (mask.classList.contains('open') && (!modal.contains(document.activeElement) || document.activeElement === modal)) {
      applyFocus();
    }
  });
}

export function getTopOpenModal() {
  for (let i = modalStack.length - 1; i >= 0; i--) {
    const el = document.getElementById(modalStack[i].id);
    if (el && el.classList.contains('open')) return el;
  }
  const openMasks = document.querySelectorAll('.modal-mask.open');
  return openMasks.length ? openMasks[openMasks.length - 1] : null;
}

export function trapModalFocus(e) {
  if (e.key !== 'Tab') return false;
  const mask = getTopOpenModal();
  if (!mask) return false;
  const modal = mask.querySelector('.modal') || mask;
  const focusables = getFocusableElements(modal);
  if (!focusables.length) {
    e.preventDefault();
    modal.focus();
    return true;
  }
  const first = focusables[0];
  const last = focusables[focusables.length - 1];
  const active = document.activeElement;
  if (!modal.contains(active)) {
    e.preventDefault();
    (e.shiftKey ? last : first).focus();
    return true;
  }
  if (e.shiftKey && active === first) {
    e.preventDefault();
    last.focus();
    return true;
  }
  if (!e.shiftKey && active === last) {
    e.preventDefault();
    first.focus();
    return true;
  }
  return false;
}

export function openModal(id, opts = {}) {
  const mask = document.getElementById(id);
  if (!mask) return;
  const existingIdx = modalStack.findIndex(item => item.id === id);
  const prevFocus = existingIdx >= 0 ? modalStack[existingIdx].prevFocus : document.activeElement;
  if (existingIdx >= 0) {
    modalStack.splice(existingIdx, 1);
  }
  modalStack.push({ id, prevFocus });
  mask.classList.add('open');
  syncBackgroundInert();
  focusInsideModal(mask, opts?.initialFocus || null);
}

export function closeModal(id) {
  const mask = document.getElementById(id);
  mask?.classList.remove('open');
  const idx = modalStack.findIndex(item => item.id === id);
  const entry = idx >= 0 ? modalStack.splice(idx, 1)[0] : null;
  syncBackgroundInert();

  if (modalStack.length > 0) {
    const topMask = document.getElementById(modalStack[modalStack.length - 1].id);
    if (topMask && topMask.classList.contains('open')) {
      const topModal = topMask.querySelector('.modal') || topMask;
      const target = entry?.prevFocus && topModal.contains(entry.prevFocus) ? entry.prevFocus : null;
      focusInsideModal(topMask, target);
    }
  } else if (entry?.prevFocus && entry.prevFocus.isConnected && isElementFocusableVisible(entry.prevFocus) && typeof entry.prevFocus.focus === 'function') {
    try {
      entry.prevFocus.focus({ preventScroll: true });
    } catch {
      entry.prevFocus.focus();
    }
  }

  if (id === 'confirmModal' && confirmResolver) {
    const r = confirmResolver;
    confirmResolver = null;
    r(false);
  }
}

export function resolveConfirm(ok) {
  const r = confirmResolver;
  confirmResolver = null;
  closeModal('confirmModal');
  if (r) r(ok);
}

export function askConfirm({ title = '确认操作', message = '确定继续吗？', okText = '确认', danger = true } = {}) {
  return new Promise(resolve => {
    confirmResolver = resolve;
    document.getElementById('confirmTitle').textContent = title;
    document.getElementById('confirmMsg').textContent = message;
    const okBtn = document.getElementById('confirmOkBtn');
    okBtn.textContent = okText;
    okBtn.className = danger ? 'btn-danger' : 'btn-green';
    const badge = document.getElementById('confirmIconBadge');
    badge.className = danger ? 'icon-badge danger' : 'icon-badge';
    openModal('confirmModal', { initialFocus: danger ? '[data-action="confirm-cancel"]' : '#confirmOkBtn' });
  });
}
