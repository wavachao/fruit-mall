import { api, getAdminToken, setAdminToken, resolveImgUrl } from './api.js';
import { state, appHooks } from './store.js';
import {
  ICONS, toast, esc, closeModal, resolveConfirm,
  getTopOpenModal, trapModalFocus,
  getStorefront, normalizeHex, hexToRgb, mixHex, isImageUrl
} from './utils.js';
import { loadOverview, renderOverview, handleOverviewAction } from './views/overview.js';
import { loadReplenishment, renderReplenishment, handleReplenishmentAction } from './views/replenishment.js';
import { loadReviews, renderReviews, handleReviewAction } from './views/reviews.js';
import {
  renderCategorySelects, renderProducts, renderCategories,
  switchProdSubTab, handleProductsAction, bindProductsEvents
} from './views/products.js';
import { renderOrders, handleOrdersAction, bindOrdersEvents } from './views/orders.js';
import { renderMarketing, handleMarketingAction, bindMarketingEvents } from './views/marketing.js';
import { loadPresets, renderStorefront, handleStorefrontAction, bindStorefrontEvents } from './views/storefront.js';
import { renderStore, handleStoreAction } from './views/store.js';
import { renderInquiries, handleInquiriesAction } from './views/inquiries.js';
import { renderAccount, handleAccountAction } from './views/account.js';

let loginMode = 'account';

const ACTION_HANDLERS = [
  handleOverviewAction,
  handleReplenishmentAction,
  handleReviewAction,
  handleProductsAction,
  handleOrdersAction,
  handleMarketingAction,
  handleStorefrontAction,
  handleStoreAction,
  handleInquiriesAction,
  handleAccountAction
];

function detectGlassCapable() {
  const supportsBlur = !!(window.CSS && CSS.supports && (CSS.supports('backdrop-filter', 'blur(1px)') || CSS.supports('-webkit-backdrop-filter', 'blur(1px)')));
  const redTrans = !!(window.matchMedia && window.matchMedia('(prefers-reduced-transparency: reduce)').matches);
  const redMotion = !!(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);
  const lowCores = typeof navigator.hardwareConcurrency === 'number' && navigator.hardwareConcurrency > 0 && navigator.hardwareConcurrency <= 2;
  const lowMem = typeof navigator.deviceMemory === 'number' && navigator.deviceMemory > 0 && navigator.deviceMemory <= 2;
  return supportsBlur && !redTrans && !redMotion && !lowCores && !lowMem;
}

function syncAppearanceUI() {
  const theme = document.documentElement.dataset.theme || 'auto';
  const glass = document.documentElement.dataset.glass === 'on';
  document.querySelectorAll('[data-action="set-theme"]').forEach(btn => {
    btn.classList.toggle('active', btn.dataset.val === theme);
  });
  const themeLabels = { auto: '自动', light: '浅色', dark: '深色' };
  const mobBtn = document.getElementById('mobileThemeBtn');
  if (mobBtn) mobBtn.textContent = '主题: ' + (themeLabels[theme] || '自动');
  document.querySelectorAll('.glass-label').forEach(el => {
    el.textContent = glass ? '液态玻璃: 开' : '液态玻璃: 关';
  });
  document.querySelectorAll('.glass-label-short').forEach(el => {
    el.textContent = glass ? '玻璃:开' : '玻璃:关';
  });
}

function setTheme(val) {
  const next = (val === 'light' || val === 'dark' || val === 'auto') ? val : 'auto';
  document.documentElement.dataset.theme = next;
  try {
    localStorage.setItem('mall.admin.theme', next);
    localStorage.removeItem('fruitmall.admin.theme');
  } catch {}
  syncAppearanceUI();
  if (state.analytics) renderOverview();
}

function cycleTheme() {
  const order = ['auto', 'light', 'dark'];
  const cur = document.documentElement.dataset.theme || 'auto';
  setTheme(order[(order.indexOf(cur) + 1) % order.length]);
}

function toggleGlass() {
  const next = document.documentElement.dataset.glass === 'on' ? 'off' : 'on';
  document.documentElement.dataset.glass = next;
  try {
    localStorage.setItem('mall.admin.glass', next);
    localStorage.removeItem('fruitmall.admin.glass');
  } catch {}
  syncAppearanceUI();
  toast(next === 'on' ? '已开启液态玻璃视觉效果' : '已切换为轻量化纯色高对比模式', 'info');
}

export function applyStorefrontTheme(store) {
  const s = store || {};
  const sf = getStorefront(s);
  const t = sf.theme;
  const storeName = (s.name || '').trim() || '我的店铺';

  const primary = normalizeHex(t.primary, '#1668dc');
  const primaryDark = normalizeHex(t.primaryDark, mixHex(primary, '#000000', 0.24));
  const primaryLight = mixHex(primary, '#ffffff', 0.18);
  const primaryOnDark = mixHex(primary, '#ffffff', 0.42);
  const accent = normalizeHex(t.accent, '#ff5d22');
  const accentLight = mixHex(accent, '#ffffff', 0.16);
  const accentDark = mixHex(accent, '#000000', 0.18);
  const accentOnDark = mixHex(accent, '#ffffff', 0.30);

  const pRgb = hexToRgb(primary);
  const aRgb = hexToRgb(accent);
  const rootStyle = document.documentElement.style;
  rootStyle.setProperty('--brand-primary', primary);
  rootStyle.setProperty('--brand-primary-dark', primaryDark);
  rootStyle.setProperty('--brand-primary-light', primaryLight);
  rootStyle.setProperty('--brand-primary-on-dark', primaryOnDark);
  rootStyle.setProperty('--brand-primary-rgb', `${pRgb.r}, ${pRgb.g}, ${pRgb.b}`);
  rootStyle.setProperty('--brand-wash', `rgba(${pRgb.r}, ${pRgb.g}, ${pRgb.b}, 0.12)`);

  rootStyle.setProperty('--brand-accent', accent);
  rootStyle.setProperty('--brand-accent-light', accentLight);
  rootStyle.setProperty('--brand-accent-dark', accentDark);
  rootStyle.setProperty('--brand-accent-on-dark', accentOnDark);
  rootStyle.setProperty('--brand-accent-rgb', `${aRgb.r}, ${aRgb.g}, ${aRgb.b}`);

  document.title = `${storeName} · 商家管理后台`;
  const loginTitle = document.getElementById('loginStoreTitle');
  if (loginTitle) loginTitle.textContent = `${storeName} · 商家管理后台`;
  const sideName = document.getElementById('sideStoreName');
  if (sideName) sideName.textContent = storeName;
  const mobName = document.getElementById('mobileStoreName');
  if (mobName) mobName.textContent = storeName;

  const badgeText = ((t.brandBadgeText || '').trim() || storeName.slice(0, 1) || '店').slice(0, 2);
  const logoUrl = (t.logoUrl || '').trim();
  const hasLogo = !!logoUrl && isImageUrl(logoUrl);
  const resolvedLogo = hasLogo ? resolveImgUrl(logoUrl) : '';

  ['loginLogoBadge', 'mobileLogoBadge', 'sideLogoBadge'].forEach(id => {
    const el = document.getElementById(id);
    if (!el) return;
    if (hasLogo) {
      el.classList.add('has-logo-img');
      el.innerHTML = `<img class="logo-badge-img" src="${esc(resolvedLogo)}" alt="${esc(storeName)}" data-logo-fallback="${esc(badgeText)}">`;
    } else {
      el.classList.remove('has-logo-img');
      el.innerHTML = `<span class="logo-badge-text">${esc(badgeText)}</span>`;
    }
  });

  if (state.analytics && state.activeTab === 'overview') {
    renderOverview();
  }
}

function setLoginMode(mode) {
  loginMode = mode;
  document.getElementById('modeAccountBtn').classList.toggle('active', mode === 'account');
  document.getElementById('modeKeyBtn').classList.toggle('active', mode === 'key');
  document.getElementById('accountFields').classList.toggle('hidden', mode !== 'account');
  document.getElementById('keyFields').classList.toggle('hidden', mode !== 'key');
}

function switchTab(name) {
  state.activeTab = name;
  document.querySelectorAll('.tab-panel').forEach(p => p.classList.add('hidden'));
  document.getElementById('tab-' + name)?.classList.remove('hidden');
  document.querySelectorAll('.sidebar .nav-btn[data-tab]').forEach(b => {
    b.classList.toggle('active', b.dataset.tab === name);
  });
  if (name === 'replenishment') loadReplenishment();
  if (name === 'reviews') loadReviews();
  if (name === 'storefront') {
    renderStorefront();
    if (!state.presets) loadPresets(false);
  }
}

function handleKpiJump(target) {
  const s = state.stats || {};
  const ov = state.analytics || {};
  switch (target) {
    case 'orders':
    case 'pending-ship': {
      const pending = Number(ov.pendingShip ?? s.pendingShip ?? 0);
      const refunds = Number(ov.refundCount ?? s.refundCount ?? 0);
      state.orderStatus = (target === 'pending-ship' || pending > 0) ? 'paid' : (refunds > 0 ? 'refunding' : '');
      switchTab('orders');
      renderOrders();
      break;
    }
    case 'products':
    case 'low-stock': {
      const low = Number(s.lowStockCount || 0);
      switchTab('products');
      switchProdSubTab('products');
      const statusSel = document.getElementById('prodStatusFilter');
      if (statusSel) statusSel.value = (target === 'low-stock' || low > 0) ? 'low' : '';
      renderProducts();
      break;
    }
    case 'inquiries': {
      const unread = Number(ov.unreadInquiries ?? s.unreadInquiries ?? 0);
      state.inquiryFilter = unread > 0 ? 'unread' : 'all';
      switchTab('inquiries');
      renderInquiries();
      break;
    }
    case 'replenishment': {
      const rep = state.replenishment;
      const actionable = rep
        ? Number(rep.outOfStockCount || 0) + Number(rep.urgentCount || 0) + Number(rep.lowCount || 0)
        : Number(s.lowStockCount || 0);
      state.replenishFilter = actionable > 0 ? 'actionable' : 'all';
      switchTab('replenishment');
      break;
    }
    case 'reviews': {
      const pendingRev = Number(ov.pendingReplyReviews ?? s.pendingReviews ?? 0);
      state.reviewFilter = pendingRev > 0 ? 'pending_reply' : 'all';
      switchTab('reviews');
      break;
    }
    default:
      if (target) switchTab(target);
      break;
  }
}

function updateSidebarBadges() {
  const setBadge = (id, count, alert) => {
    const el = document.getElementById(id);
    if (!el) return;
    el.textContent = String(count);
    el.classList.toggle('alert', !!alert);
  };
  const urgentOrders = Number(state.stats.pendingShip || 0) + Number(state.stats.refundCount || 0);
  const unreadInq = Number(state.stats.unreadInquiries || 0);
  const pendingRev = Number(state.stats.pendingReviews || 0);
  const rep = state.replenishment;
  const urgentRep = rep
    ? (Number(rep.outOfStockCount || 0) + Number(rep.urgentCount || 0))
    : Number(state.stats.lowStockCount || 0);

  setBadge('badgeProducts', state.products.length, Number(state.stats.lowStockCount || 0) > 0);
  setBadge('badgeOrders', urgentOrders, urgentOrders > 0);
  setBadge('badgeInquiries', unreadInq, unreadInq > 0);
  setBadge('badgeReviews', pendingRev, pendingRev > 0);
  setBadge('badgeReplenish', urgentRep, urgentRep > 0);

  const sp = document.getElementById('subProdCount');
  const sc = document.getElementById('subCatCount');
  if (sp) sp.textContent = state.products.length ? `(${state.products.length})` : '';
  if (sc) sc.textContent = state.categories.length ? `(${state.categories.length})` : '';
}

function recomputeStatsFromLocal() {
  const orders = state.orders || [];
  let revenue = 0, pendingShip = 0, refundCount = 0;
  for (const o of orders) {
    if (o.status === 'paid' || o.status === 'shipped' || o.status === 'completed') revenue += Number(o.total || 0);
    if (o.status === 'paid') pendingShip++;
    if (o.status === 'refunding') refundCount++;
  }
  const unreadInquiries = (state.inquiries || []).filter(i => !i.resolved).length;
  Object.assign(state.stats, {
    revenue, orderCount: orders.length, pendingShip, refundCount,
    inquiryCount: (state.inquiries || []).length, unreadInquiries
  });
}

function renderAll() {
  applyStorefrontTheme(state.store);
  updateSidebarBadges();
  if (state.currentMerchant) {
    const m = state.currentMerchant;
    const roleLbl = m.id === 'admin-key' ? '运维密钥' : (m.role === 'owner' ? '店主' : '店员');
    document.getElementById('sideUserMeta').innerHTML = `<strong>${esc(m.name)}</strong>${esc(m.username)} · ${esc(roleLbl)}`;
  }
  renderOverview();
  renderReplenishment();
  renderReviews();
  renderCategorySelects();
  renderProducts();
  renderCategories();
  renderOrders();
  renderMarketing();
  renderStorefront();
  renderStore();
  renderInquiries();
  renderAccount();
}

async function refreshAll(manual = false) {
  const btn = document.getElementById('refreshAllBtn');
  if (manual && btn) {
    btn.disabled = true;
    btn.innerHTML = `${ICONS.spinnerBtn}刷新中…`;
  }
  try {
    let staffError = '';
    const staffPromise = (state.currentMerchant && state.currentMerchant.role === 'owner')
      ? api('/admin/staff').catch(err => { staffError = err.message || '账号列表加载失败'; return []; })
      : Promise.resolve([]);
    const [stats, categories, products, orders, campaigns, coupons, store, inquiries, staff, deliveryCapabilities] = await Promise.all([
      api('/admin/stats'),
      api('/admin/categories'),
      api('/admin/products'),
      api('/admin/orders'),
      api('/admin/campaigns'),
      api('/admin/coupons'),
      api('/admin/store'),
      api('/admin/inquiries'),
      staffPromise,
      api('/admin/delivery/capabilities').catch(() => null)
    ]);
    Object.assign(state, { stats, categories, products, orders, campaigns, coupons, store, inquiries, staff, staffError, deliveryCapabilities });
    if (!state.replenishDaysManual) {
      state.replenishDays = getStorefront(store).analyticsDefaults.defaultSafetyDays;
    }
    applyStorefrontTheme(store);
    await Promise.all([
      loadOverview().catch(() => {}),
      loadReplenishment().catch(() => {}),
      loadReviews().catch(() => {}),
      (state.activeTab === 'storefront' || !state.presets) ? loadPresets(false).catch(() => {}) : Promise.resolve()
    ]);
    renderAll();
    if (manual) toast('数据已刷新', 'info');
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    if (btn) {
      btn.disabled = false;
      btn.innerHTML = `${ICONS.refresh}刷新数据`;
    }
  }
}

Object.assign(appHooks, {
  refreshAll, switchTab, renderAll, updateSidebarBadges, renderOverview, recomputeStatsFromLocal, applyStorefrontTheme
});

function enterApp() {
  document.getElementById('loginView').classList.add('hidden');
  document.getElementById('appView').classList.remove('hidden');
  refreshAll(false);
}

async function doLogin() {
  const btn = document.getElementById('loginSubmitBtn');
  if (btn.disabled) return;
  try {
    let payload;
    if (loginMode === 'key') {
      const key = document.getElementById('keyInput').value.trim();
      if (!key) return toast('请输入运维密钥', 'error');
      payload = { key };
    } else {
      const username = document.getElementById('userInput').value.trim();
      const password = document.getElementById('passInput').value.trim();
      if (!username || !password) return toast('请输入商家账号和密码', 'error');
      payload = { username, password };
    }
    btn.disabled = true;
    btn.textContent = '正在登录…';
    const res = await api('/admin/auth/login', 'POST', payload);
    setAdminToken(res.token);
    state.currentMerchant = res.merchant;
    toast(`欢迎回来，${res.merchant.name}`, 'success');
    enterApp();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = '进入商家工作台';
  }
}

async function logout() {
  try { await api('/admin/auth/logout', 'POST'); } catch {}
  setAdminToken('');
  state.currentMerchant = null;
  document.getElementById('appView').classList.add('hidden');
  document.getElementById('loginView').classList.remove('hidden');
  toast('已安全退出登录', 'info');
}

function bindEvents() {
  document.addEventListener('click', e => {
    if (e.target && e.target.classList?.contains('modal-mask') && e.target.classList.contains('open') && e.target.id) {
      closeModal(e.target.id);
      return;
    }
    const btn = e.target.closest('[data-action]');
    if (!btn) return;
    const act = btn.dataset.action;

    for (const handle of ACTION_HANDLERS) {
      if (handle(act, btn)) return;
    }

    switch (act) {
      case 'set-theme': setTheme(btn.dataset.val); break;
      case 'cycle-theme': cycleTheme(); break;
      case 'toggle-glass': toggleGlass(); break;
      case 'login-mode': setLoginMode(btn.dataset.mode); break;
      case 'do-login': doLogin(); break;
      case 'logout': logout(); break;
      case 'switch-tab':
        if (btn.classList.contains('stat-clickable')) handleKpiJump(btn.dataset.tab);
        else switchTab(btn.dataset.tab);
        break;
      case 'kpi-jump': handleKpiJump(btn.dataset.target || btn.dataset.tab); break;
      case 'refresh-all': refreshAll(true); break;
      case 'refresh-replenishment': loadReplenishment(true); break;
      case 'refresh-reviews': loadReviews(true); break;
      case 'close-modal': closeModal(btn.dataset.modal); break;
      case 'confirm-ok': resolveConfirm(true); break;
      case 'confirm-cancel': closeModal('confirmModal'); break;
    }
  });

  document.addEventListener('error', e => {
    const img = e.target;
    if (!img || img.tagName !== 'IMG') return;
    if (img.id === 'pmCoverPreview') {
      img.classList.add('hidden');
      const fb = document.getElementById('pmCoverFallback');
      fb.classList.remove('hidden');
      fb.innerHTML = `${ICONS.image}<span>图片加载失败</span>`;
      return;
    }
    if (img.dataset.logoFallback) {
      const badge = img.closest('.logo-badge');
      if (badge) {
        badge.classList.remove('has-logo-img');
        badge.innerHTML = `<span class="logo-badge-text">${esc(img.dataset.logoFallback)}</span>`;
      }
      return;
    }
    if (img.dataset.fallback) {
      const span = document.createElement('div');
      span.className = img.classList.contains('thumb') ? 'thumb' : '';
      span.style.cssText = img.classList.contains('thumb') ? '' : 'width:100%;height:100%;display:grid;place-items:center;font-size:11px;color:var(--muted)';
      span.textContent = '加载失败';
      img.replaceWith(span);
    }
  }, true);

  ['userInput', 'passInput', 'keyInput'].forEach(id => {
    document.getElementById(id)?.addEventListener('keydown', e => {
      if (e.key === 'Enter') doLogin();
    });
  });

  document.addEventListener('keydown', e => {
    if (e.key === 'Tab') {
      if (trapModalFocus(e)) return;
    }
    if ((e.key === 'Enter' || e.key === ' ') && e.target?.matches?.('.stat-clickable[data-action], [data-action="bi-edit-profit"]')) {
      e.preventDefault();
      e.target.click();
      return;
    }
    if (e.key !== 'Escape') return;
    const topModal = getTopOpenModal();
    if (topModal && topModal.id) {
      e.preventDefault();
      closeModal(topModal.id);
    }
  });

  if (window.matchMedia) {
    ['(prefers-reduced-transparency: reduce)', '(prefers-reduced-motion: reduce)'].forEach(q => {
      const mq = window.matchMedia(q);
      const onChange = () => {
        try {
          if (!localStorage.getItem('mall.admin.glass') && !localStorage.getItem('fruitmall.admin.glass')) {
            document.documentElement.dataset.glass = detectGlassCapable() ? 'on' : 'off';
            syncAppearanceUI();
          }
        } catch {}
      };
      if (mq.addEventListener) mq.addEventListener('change', onChange);
    });
  }

  bindProductsEvents();
  bindOrdersEvents();
  bindMarketingEvents();
  bindStorefrontEvents();
}

async function init() {
  syncAppearanceUI();
  bindEvents();
  const [healthRes, publicStore] = await Promise.all([
    api('/health').catch(() => null),
    api('/store').catch(() => null)
  ]);
  if (publicStore && typeof publicStore === 'object') {
    state.store = publicStore;
    applyStorefrontTheme(publicStore);
  }
  if (healthRes) {
    document.getElementById('loginHint').innerHTML = healthRes.demo
      ? '当前为本地演示模式，请使用启动配置的商家账号登录（登录后可在「账号与安全」修改密码；微信登录状态：<b>' + (healthRes.wechatLogin ? '已启用' : '演示模式') + '</b>）。'
      : '请使用店主或店员账号密码登录（登录后可在「账号与安全」修改密码或管理店员）。';
  } else {
    document.getElementById('loginHint').textContent = '无法连接后端 API，请确认 Go 服务已启动。';
  }
  if (getAdminToken()) {
    try {
      state.currentMerchant = await api('/admin/auth/me');
      enterApp();
    } catch {
      setAdminToken('');
    }
  }
}

init();
