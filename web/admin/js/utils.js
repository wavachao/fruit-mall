import { resolveImgUrl } from './api.js';

export const PRESETS = [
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
  ['basket', '果篮', '#10b981']
];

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

export function openModal(id) {
  document.getElementById(id)?.classList.add('open');
}

export function closeModal(id) {
  document.getElementById(id)?.classList.remove('open');
  if (id === 'confirmModal' && confirmResolver) {
    const r = confirmResolver;
    confirmResolver = null;
    r(false);
  }
}

export function resolveConfirm(ok) {
  const r = confirmResolver;
  confirmResolver = null;
  document.getElementById('confirmModal')?.classList.remove('open');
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
    openModal('confirmModal');
  });
}
