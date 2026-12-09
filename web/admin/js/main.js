import { api, getAdminToken, setAdminToken } from './api.js';
import { state, appHooks } from './store.js';
import { ICONS, toast, esc, closeModal, resolveConfirm } from './utils.js';
import { loadOverview, renderOverview, handleOverviewAction } from './views/overview.js';
import { loadReplenishment, renderReplenishment, handleReplenishmentAction } from './views/replenishment.js';
import { loadReviews, renderReviews, handleReviewAction } from './views/reviews.js';
import * as ops from './views/operations.js';

let loginMode = 'account';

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
  try { localStorage.setItem('fruitmall.admin.theme', next); } catch {}
  syncAppearanceUI();
}

function cycleTheme() {
  const order = ['auto', 'light', 'dark'];
  const cur = document.documentElement.dataset.theme || 'auto';
  setTheme(order[(order.indexOf(cur) + 1) % order.length]);
}

function toggleGlass() {
  const next = document.documentElement.dataset.glass === 'on' ? 'off' : 'on';
  document.documentElement.dataset.glass = next;
  try { localStorage.setItem('fruitmall.admin.glass', next); } catch {}
  syncAppearanceUI();
  toast(next === 'on' ? '已开启液态玻璃视觉效果' : '已切换为轻量化纯色高对比模式', 'info');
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
  const target = document.getElementById('tab-' + name);
  if (target) target.classList.remove('hidden');
  document.querySelectorAll('.sidebar .nav-btn[data-tab]').forEach(b => {
    b.classList.toggle('active', b.dataset.tab === name);
  });
  if (name === 'replenishment') loadReplenishment();
  if (name === 'reviews') loadReviews();
}

function switchProdSubTab(sub) {
  document.getElementById('subtabProdBtn').classList.toggle('active', sub === 'products');
  document.getElementById('subtabCatBtn').classList.toggle('active', sub === 'categories');
  document.getElementById('subpanel-products').classList.toggle('hidden', sub !== 'products');
  document.getElementById('subpanel-categories').classList.toggle('hidden', sub !== 'categories');
}

function updateSidebarBadges() {
  const bProd = document.getElementById('badgeProducts');
  if (bProd) {
    bProd.textContent = String(state.products.length);
    bProd.classList.toggle('alert', Number(state.stats.lowStockCount || 0) > 0);
  }
  const urgentOrders = Number(state.stats.pendingShip || 0) + Number(state.stats.refundCount || 0);
  const bOrd = document.getElementById('badgeOrders');
  if (bOrd) {
    bOrd.textContent = String(urgentOrders);
    bOrd.classList.toggle('alert', urgentOrders > 0);
  }
  const unreadInq = Number(state.stats.unreadInquiries || 0);
  const bInq = document.getElementById('badgeInquiries');
  if (bInq) {
    bInq.textContent = String(unreadInq);
    bInq.classList.toggle('alert', unreadInq > 0);
  }
  const pendingRev = Number(state.stats.pendingReviews || 0);
  const bRev = document.getElementById('badgeReviews');
  if (bRev) {
    bRev.textContent = String(pendingRev);
    bRev.classList.toggle('alert', pendingRev > 0);
  }
  const rep = state.replenishment;
  const urgentRep = rep ? (Number(rep.outOfStockCount || 0) + Number(rep.urgentCount || 0)) : Number(state.stats.lowStockCount || 0);
  const bRep = document.getElementById('badgeReplenish');
  if (bRep) {
    bRep.textContent = String(urgentRep);
    bRep.classList.toggle('alert', urgentRep > 0);
  }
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
  Object.assign(state.stats, { revenue, orderCount: orders.length, pendingShip, refundCount, inquiryCount: (state.inquiries || []).length, unreadInquiries });
}

function renderAll() {
  const st = state.store || {};
  const storeName = st.name || '鲜果集';
  document.getElementById('sideStoreName').textContent = storeName;
  document.getElementById('mobileStoreName').textContent = storeName;
  updateSidebarBadges();
  if (state.currentMerchant) {
    const m = state.currentMerchant;
    const roleLbl = m.id === 'admin-key' ? '运维密钥' : (m.role === 'owner' ? '店主' : '店员');
    document.getElementById('sideUserMeta').innerHTML = `<strong>${esc(m.name)}</strong>${esc(m.username)} · ${esc(roleLbl)}`;
  }
  renderOverview();
  renderReplenishment();
  renderReviews();
  ops.renderCategorySelects();
  ops.renderProducts();
  ops.renderCategories();
  ops.renderOrders();
  ops.renderMarketing();
  ops.renderStore();
  ops.renderInquiries();
  ops.renderAccount();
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
    const [stats, categories, products, orders, campaigns, coupons, store, inquiries, staff] = await Promise.all([
      api('/admin/stats'),
      api('/admin/categories'),
      api('/admin/products'),
      api('/admin/orders'),
      api('/admin/campaigns'),
      api('/admin/coupons'),
      api('/admin/store'),
      api('/admin/inquiries'),
      staffPromise
    ]);
    Object.assign(state, { stats, categories, products, orders, campaigns, coupons, store, inquiries, staff, staffError });
    await Promise.all([
      loadOverview().catch(() => {}),
      loadReplenishment().catch(() => {}),
      loadReviews().catch(() => {})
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

appHooks.refreshAll = refreshAll;
appHooks.switchTab = switchTab;
appHooks.renderAll = renderAll;
appHooks.updateSidebarBadges = updateSidebarBadges;
appHooks.renderOverview = renderOverview;
appHooks.recomputeStatsFromLocal = recomputeStatsFromLocal;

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
    const btn = e.target.closest('[data-action]');
    if (!btn) return;
    const act = btn.dataset.action;

    if (handleOverviewAction(act, btn)) return;
    if (handleReplenishmentAction(act, btn)) return;
    if (handleReviewAction(act, btn)) return;

    switch (act) {
      case 'set-theme': setTheme(btn.dataset.val); break;
      case 'cycle-theme': cycleTheme(); break;
      case 'toggle-glass': toggleGlass(); break;
      case 'login-mode': setLoginMode(btn.dataset.mode); break;
      case 'do-login': doLogin(); break;
      case 'logout': logout(); break;
      case 'switch-tab': switchTab(btn.dataset.tab); break;
      case 'refresh-all': refreshAll(true); break;
      case 'refresh-replenishment': loadReplenishment(true); break;
      case 'refresh-reviews': loadReviews(true); break;
      case 'prod-subtab': switchProdSubTab(btn.dataset.sub); break;
      case 'open-product-modal': ops.openProductModal(); break;
      case 'edit-product': ops.openProductModal(btn.dataset.id); break;
      case 'toggle-sale': ops.toggleSale(btn.dataset.id); break;
      case 'delete-product': ops.deleteProduct(btn.dataset.id); break;
      case 'open-category-modal': ops.openCategoryModal(); break;
      case 'edit-category': ops.openCategoryModal(btn.dataset.id); break;
      case 'delete-category': ops.deleteCategory(btn.dataset.id); break;
      case 'trigger-cat-upload': document.getElementById('catFileInput').click(); break;
      case 'save-category': ops.saveCategory(); break;
      case 'order-status': state.orderStatus = btn.dataset.status; ops.renderOrders(); break;
      case 'load-orders': ops.loadOrders(); break;
      case 'open-ship-modal': ops.openShipModal(btn.dataset.id); break;
      case 'ship-preset': {
        const inp = document.getElementById('shipTracking');
        inp.value = btn.dataset.val + inp.value.replace(/^(顺丰速运|京东物流|中通快递|同城闪送)\s*/, '');
        inp.focus();
        break;
      }
      case 'confirm-ship': ops.confirmShip(); break;
      case 'order-act': ops.orderAct(btn.dataset.id, btn.dataset.act); break;
      case 'open-campaign-modal': ops.openCampaignModal(); break;
      case 'edit-campaign': ops.openCampaignModal(btn.dataset.id); break;
      case 'toggle-campaign': ops.toggleCampaignActive(btn.dataset.id); break;
      case 'delete-campaign': ops.delCampaign(btn.dataset.id); break;
      case 'save-campaign': ops.saveCampaign(); break;
      case 'open-coupon-modal': ops.openCouponModal(); break;
      case 'edit-coupon': ops.openCouponModal(btn.dataset.id); break;
      case 'delete-coupon': ops.delCoupon(btn.dataset.id); break;
      case 'save-coupon': ops.saveCoupon(); break;
      case 'save-store': ops.saveStore(); break;
      case 'load-inquiries': ops.loadInquiries(); break;
      case 'inquiry-filter': state.inquiryFilter = btn.dataset.val; ops.renderInquiries(); break;
      case 'resolve-inquiry': ops.resolveInq(btn.dataset.id); break;
      case 'change-password': ops.changePassword(); break;
      case 'create-staff': ops.createStaff(); break;
      case 'delete-staff': ops.deleteStaff(btn.dataset.id); break;
      case 'add-sku': ops.addSkuRow(); break;
      case 'remove-sku': btn.closest('.sku-row')?.remove(); break;
      case 'save-product': ops.saveProduct(); break;
      case 'close-modal': closeModal(btn.dataset.modal); break;
      case 'clear-cover': {
        const g = ops.getGalleryState().productGallery;
        if (g.length > 0) g.shift();
        document.getElementById('pmImage').value = g[0] || '';
        ops.syncProductMediaUI();
        break;
      }
      case 'preset-pick': {
        const key = btn.dataset.key;
        const g = ops.getGalleryState().productGallery;
        if (!g.length) ops.setGallery([key]);
        else g[0] = key;
        ops.syncProductMediaUI();
        break;
      }
      case 'cat-preset-pick': {
        document.getElementById('catImage').value = btn.dataset.key;
        ops.syncCategoryPreview();
        break;
      }
      case 'gallery-cover': {
        const idx = Number(btn.dataset.idx);
        const g = ops.getGalleryState().productGallery;
        if (idx > 0 && idx < g.length) {
          const [picked] = g.splice(idx, 1);
          g.unshift(picked);
          ops.syncProductMediaUI();
        }
        break;
      }
      case 'gallery-left': {
        const idx = Number(btn.dataset.idx);
        const g = ops.getGalleryState().productGallery;
        if (idx > 0 && idx < g.length) {
          [g[idx - 1], g[idx]] = [g[idx], g[idx - 1]];
          ops.syncProductMediaUI();
        }
        break;
      }
      case 'gallery-right': {
        const idx = Number(btn.dataset.idx);
        const g = ops.getGalleryState().productGallery;
        if (idx >= 0 && idx < g.length - 1) {
          [g[idx], g[idx + 1]] = [g[idx + 1], g[idx]];
          ops.syncProductMediaUI();
        }
        break;
      }
      case 'gallery-remove': {
        const idx = Number(btn.dataset.idx);
        const g = ops.getGalleryState().productGallery;
        if (idx >= 0 && idx < g.length) {
          g.splice(idx, 1);
          ops.syncProductMediaUI();
        }
        break;
      }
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
    if (img.dataset.fallback) {
      const span = document.createElement('div');
      span.className = img.classList.contains('thumb') ? 'thumb' : '';
      span.style.cssText = img.classList.contains('thumb') ? '' : 'width:100%;height:100%;display:grid;place-items:center;font-size:11px;color:var(--muted)';
      span.textContent = '加载失败';
      img.replaceWith(span);
    }
  }, true);

  document.getElementById('prodSearch')?.addEventListener('input', ops.renderProducts);
  document.getElementById('prodCatFilter')?.addEventListener('change', ops.renderProducts);
  document.getElementById('prodStatusFilter')?.addEventListener('change', ops.renderProducts);
  document.getElementById('orderSearch')?.addEventListener('input', ops.renderOrders);
  document.getElementById('cmKind')?.addEventListener('change', ops.syncCampaignKindUI);
  document.getElementById('catImage')?.addEventListener('input', ops.syncCategoryPreview);
  document.getElementById('pmImage')?.addEventListener('input', e => {
    const val = e.target.value.trim();
    const g = ops.getGalleryState().productGallery;
    if (!val) {
      if (g.length === 1) ops.setGallery([]);
    } else if (!g.length) {
      ops.setGallery([val]);
    } else {
      g[0] = val;
    }
    ops.syncCoverPreview();
    ops.renderGalleryStrip();
    ops.renderPresetChips();
  });

  ['userInput', 'passInput', 'keyInput'].forEach(id => {
    document.getElementById(id)?.addEventListener('keydown', e => {
      if (e.key === 'Enter') doLogin();
    });
  });
  document.getElementById('shipTracking')?.addEventListener('keydown', e => {
    if (e.key === 'Enter') ops.confirmShip();
  });

  const dz = document.getElementById('pmDropZone');
  const fileInput = document.getElementById('pmFileInput');
  if (dz && fileInput) {
    dz.addEventListener('click', () => { if (ops.getGalleryState().uploadingCount === 0) fileInput.click(); });
    dz.addEventListener('keydown', e => { if ((e.key === 'Enter' || e.key === ' ') && ops.getGalleryState().uploadingCount === 0) { e.preventDefault(); fileInput.click(); } });
    fileInput.addEventListener('change', e => ops.handleProductFiles(e.target.files));
    ['dragenter', 'dragover'].forEach(evt => dz.addEventListener(evt, e => { e.preventDefault(); e.stopPropagation(); dz.classList.add('drag-over'); }));
    ['dragleave', 'drop'].forEach(evt => dz.addEventListener(evt, e => { e.preventDefault(); e.stopPropagation(); dz.classList.remove('drag-over'); }));
    dz.addEventListener('drop', e => { if (e.dataTransfer?.files?.length) ops.handleProductFiles(e.dataTransfer.files); });
  }
  document.getElementById('catFileInput')?.addEventListener('change', e => {
    if (e.target.files?.[0]) ops.handleCategoryFile(e.target.files[0]);
  });

  document.addEventListener('paste', e => {
    const prodOpen = document.getElementById('productModal')?.classList.contains('open');
    const catOpen = document.getElementById('categoryModal')?.classList.contains('open');
    if (!prodOpen && !catOpen) return;
    const items = Array.from(e.clipboardData?.items || []);
    const files = items.filter(it => it.kind === 'file' && it.type.startsWith('image/')).map(it => it.getAsFile()).filter(Boolean);
    if (!files.length) return;
    e.preventDefault();
    if (prodOpen) ops.handleProductFiles(files);
    else if (catOpen) ops.handleCategoryFile(files[0]);
  });

  document.addEventListener('keydown', e => {
    if (e.key !== 'Escape') return;
    const order = ['confirmModal', 'shipModal', 'couponModal', 'campaignModal', 'categoryModal', 'productModal'];
    for (const id of order) {
      if (document.getElementById(id)?.classList.contains('open')) {
        closeModal(id);
        break;
      }
    }
  });

  if (window.matchMedia) {
    ['(prefers-reduced-transparency: reduce)', '(prefers-reduced-motion: reduce)'].forEach(q => {
      const mq = window.matchMedia(q);
      const onChange = () => {
        try {
          if (!localStorage.getItem('fruitmall.admin.glass')) {
            document.documentElement.dataset.glass = detectGlassCapable() ? 'on' : 'off';
            syncAppearanceUI();
          }
        } catch {}
      };
      if (mq.addEventListener) mq.addEventListener('change', onChange);
    });
  }
}

async function init() {
  syncAppearanceUI();
  bindEvents();
  try {
    const health = await api('/health');
    document.getElementById('loginHint').innerHTML = health.demo
      ? '默认店主账号：<code>boss</code>，初始密码：<code>Fruit2026!</code>（登录后可在「账号与安全」立即修改密码；微信登录状态：<b>' + (health.wechatLogin ? '已启用' : '演示模式') + '</b>）。'
      : '请使用店主或店员账号密码登录（登录后可在「账号与安全」修改密码或管理店员）。';
  } catch {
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
