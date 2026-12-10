import { api, resolveImgUrl } from '../api.js';
import { state, appHooks } from '../store.js';
import { esc, imgPreview, shortOrderId, toast, askConfirm, isImageUrl, getStorefront } from '../utils.js';

const FILTER_TABS = [
  { id: 'all', label: '全部评价' },
  { id: 'pending_reply', label: '待回复', warn: true },
  { id: 'negative', label: '中差评预警', danger: true },
  { id: 'featured', label: '精选置顶' },
  { id: 'hidden', label: '已隐藏' }
];

function getQuickReplies() {
  return getStorefront(state.store).terminology.merchantQuickReplies;
}

function getReviewDimensions() {
  return getStorefront(state.store).terminology.reviewDimensions;
}

let allReviewsCache = [];
let openReplyIds = new Set();
let loadingReviews = false;
let searchTimer = null;
let shellMounted = false;
let lightboxPrevFocus = null;
let lightboxKeyHandler = null;

function formatTime(iso) {
  if (!iso) return '';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return String(iso).slice(0, 16).replace('T', ' ');
  const pad = n => String(n).padStart(2, '0');
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function renderStarsHtml(rating) {
  const n = Math.max(0, Math.min(5, Math.round(Number(rating || 0))));
  let html = '';
  for (let i = 1; i <= 5; i++) {
    html += i <= n ? '<span>★</span>' : '<span class="star-empty">★</span>';
  }
  return `<span class="rev-stars" aria-label="${n} 星">${html}<span class="rev-score-num">${n}.0</span></span>`;
}

function computeSummary(list) {
  const rows = Array.isArray(list) ? list : [];
  const visible = rows.filter(r => r.status !== 'hidden');
  const pendingReply = visible.filter(r => !r.reply).length;
  const negative = rows.filter(r => Number(r.rating || 0) <= 2).length;
  const hidden = rows.filter(r => r.status === 'hidden').length;
  const featured = rows.filter(r => !!r.featured).length;
  const positive = visible.filter(r => Number(r.rating || 0) >= 4).length;
  const positiveRate = visible.length > 0 ? Math.round((positive / visible.length) * 1000) / 10 : 0;
  return {
    total: rows.length,
    visibleCount: visible.length,
    pendingReply,
    negative,
    hidden,
    featured,
    positiveRate
  };
}

function syncPendingBadge() {
  const sum = computeSummary(allReviewsCache);
  if (!state.stats || typeof state.stats !== 'object') state.stats = {};
  state.stats.pendingReviews = sum.pendingReply;
  appHooks.updateSidebarBadges();
}

function upsertReviewLocal(updated) {
  if (!updated || !updated.id) return;
  const updateList = list => {
    const idx = list.findIndex(r => r.id === updated.id);
    if (idx >= 0) list[idx] = updated;
  };
  updateList(allReviewsCache);
  updateList(state.reviews);
  syncPendingBadge();
}

function openLightbox(src) {
  const prevFocus = document.getElementById('revLightbox')
    ? lightboxPrevFocus
    : document.activeElement;
  closeLightbox(false);
  lightboxPrevFocus = prevFocus;

  const overlay = document.createElement('div');
  overlay.id = 'revLightbox';
  overlay.className = 'rev-lightbox';
  overlay.setAttribute('role', 'dialog');
  overlay.setAttribute('aria-modal', 'true');
  overlay.setAttribute('aria-label', '晒图大图预览');
  overlay.tabIndex = -1;
  overlay.innerHTML = `
    <button type="button" class="rev-lightbox-close" aria-label="关闭预览">×</button>
    <img src="${esc(src)}" alt="晒图预览">
  `;
  overlay.addEventListener('click', e => {
    if (e.target === overlay || e.target.classList.contains('rev-lightbox-close')) {
      closeLightbox();
    }
  });
  document.body.appendChild(overlay);

  const closeBtn = overlay.querySelector('.rev-lightbox-close');
  closeBtn?.focus();

  lightboxKeyHandler = e => {
    if (e.key === 'Escape') {
      e.preventDefault();
      e.stopImmediatePropagation();
      closeLightbox();
    } else if (e.key === 'Tab') {
      e.preventDefault();
      closeBtn?.focus();
    }
  };
  document.addEventListener('keydown', lightboxKeyHandler, true);
}

function closeLightbox(restoreFocus = true) {
  document.getElementById('revLightbox')?.remove();
  if (lightboxKeyHandler) {
    document.removeEventListener('keydown', lightboxKeyHandler, true);
    lightboxKeyHandler = null;
  }
  const target = lightboxPrevFocus;
  lightboxPrevFocus = null;
  if (restoreFocus && target && target.isConnected && typeof target.focus === 'function') {
    target.focus();
  }
}

function ensureShell(root) {
  if (shellMounted && root.querySelector('#revListContainer')) return;
  root.innerHTML = `
    <div id="revSummaryBar" class="rev-summary-grid"></div>
    <div class="card" style="padding:14px 18px">
      <div class="rev-toolbar">
        <div class="tabs" id="revFilterTabs"></div>
        <div class="rev-search-wrap">
          <svg class="btn-icon search-ico" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
          <input id="reviewSearchInput" placeholder="搜索商品名 / 买家 / 评价内容 / 订单号…" value="${esc(state.reviewSearch || '')}">
        </div>
      </div>
    </div>
    <div id="revListContainer" class="rev-list"></div>
  `;
  const searchEl = root.querySelector('#reviewSearchInput');
  if (searchEl) {
    searchEl.addEventListener('input', e => {
      state.reviewSearch = e.target.value;
      clearTimeout(searchTimer);
      searchTimer = setTimeout(() => {
        loadReviews(false);
      }, 240);
    });
  }
  shellMounted = true;
}

function renderPhotoRow(images) {
  if (!Array.isArray(images) || !images.length) return '';
  const items = images.map(img => {
    if (isImageUrl(img)) {
      const src = resolveImgUrl(img);
      return `<button type="button" class="rev-photo-btn" data-action="review-preview-photo" data-src="${esc(src)}" title="点击查看大图"><img src="${esc(src)}" alt="顾客晒图" data-fallback="1"></button>`;
    }
    return `<div class="rev-photo-btn" style="cursor:default">${imgPreview(img)}</div>`;
  }).join('');
  return `<div class="rev-photos">${items}</div>`;
}

function renderCard(rev) {
  const isHidden = rev.status === 'hidden';
  const isNeg = Number(rev.rating || 0) <= 2;
  const isFeatured = !!rev.featured;
  const replyOpen = openReplyIds.has(rev.id);
  const sf = getStorefront(state.store);
  const dims = getReviewDimensions();
  const quickReplies = getQuickReplies();
  const authorName = rev.authorName || sf.terminology.anonymousAuthor || sf.terminology.memberTerm || '顾客';
  const initial = authorName.slice(0, 1);

  const subScores = [];
  if (rev.freshness > 0) subScores.push(`${dims[0]} ${rev.freshness}★`);
  if (rev.taste > 0) subScores.push(`${dims[1]} ${rev.taste}★`);
  if (rev.packaging > 0) subScores.push(`${dims[2]} ${rev.packaging}★`);

  const tagsHtml = Array.isArray(rev.tags) && rev.tags.length
    ? `<div class="rev-tags">${rev.tags.map(t => `<span class="rev-tag-chip"># ${esc(t)}</span>`).join('')}</div>`
    : '';

  const appendHtml = rev.append
    ? `<div class="rev-append-box">
        <div class="rev-append-head">
          <span>购买 ${Number(rev.append.daysAfter || 0)} 天后追评</span>
          <span style="font-weight:500;color:var(--muted)">${esc(formatTime(rev.append.createdAt))}</span>
        </div>
        <div class="rev-append-text">${esc(rev.append.content)}</div>
        ${renderPhotoRow(rev.append.images)}
      </div>`
    : '';

  const replyHtml = rev.reply
    ? `<div class="rev-reply-box">
        <div class="rev-reply-head">
          <span>商家回复 · ${esc(rev.reply.merchantName || '门店客服')}</span>
          <span style="font-weight:500;opacity:0.8">${esc(formatTime(rev.reply.repliedAt))}</span>
        </div>
        <div class="rev-reply-text">${esc(rev.reply.content)}</div>
      </div>`
    : '';

  const hideNotice = isHidden
    ? `<div class="rev-hide-notice">当前评价已隐藏，前端商品页不可见${rev.hideReason ? `（原因：${esc(rev.hideReason)}）` : ''}</div>`
    : '';

  const editorHtml = replyOpen
    ? `<div class="rev-reply-editor">
        <div class="rev-reply-presets">
          ${quickReplies.map((txt, idx) => `<button type="button" class="preset-chip" data-action="review-reply-preset" data-id="${esc(rev.id)}" data-idx="${idx}" title="${esc(txt)}">快捷话术 ${idx + 1}</button>`).join('')}
        </div>
        <textarea id="revReplyInput-${esc(rev.id)}" maxlength="300" placeholder="输入官方商家回复（2–300字），将公开展示在该评价下方…">${esc(rev.reply ? rev.reply.content : '')}</textarea>
        <div class="rev-reply-editor-actions">
          <button type="button" class="btn-ghost btn-sm" data-action="review-reply-cancel" data-id="${esc(rev.id)}">取消</button>
          <button type="button" class="btn-green btn-sm" data-action="review-reply-submit" data-id="${esc(rev.id)}">${rev.reply ? '更新回复' : '提交回复'}</button>
        </div>
      </div>`
    : '';

  const statusPills = [
    isFeatured ? '<span class="pill pill-amber">精选置顶</span>' : '',
    isNeg ? '<span class="pill pill-red">差评预警</span>' : '',
    isHidden ? '<span class="pill pill-gray">已隐藏</span>' : '',
    !rev.reply && !isHidden ? '<span class="pill pill-orange">待回复</span>' : '',
    rev.isAnonymous ? '<span class="pill pill-gray">前端匿名</span>' : ''
  ].filter(Boolean).join('');

  const cardClasses = [
    'rev-card',
    isHidden ? 'is-hidden' : '',
    isNeg ? 'is-negative' : '',
    isFeatured && !isNeg ? 'is-featured' : ''
  ].filter(Boolean).join(' ');

  return `
    <article class="${cardClasses}" data-review-id="${esc(rev.id)}">
      <div class="rev-head">
        <div class="rev-product">
          ${imgPreview(rev.productImage)}
          <div class="rev-product-meta">
            <div class="rev-product-name">
              <span>${esc(rev.productName || rev.productId || '未命名商品')}</span>
              ${statusPills}
            </div>
            <div class="rev-submeta">
              <span>规格：${esc(rev.skuLabel || rev.skuId || '默认规格')}</span>
              <span>订单：<code>#${esc(shortOrderId(rev.orderId))}</code></span>
              ${rev.purchasedAt ? `<span>下单：${esc(formatTime(rev.purchasedAt))}</span>` : ''}
            </div>
          </div>
        </div>
        <div class="rev-rating-block">
          ${renderStarsHtml(rev.rating)}
          ${subScores.length ? `<div class="rev-subscores">${subScores.map(s => `<span>${esc(s)}</span>`).join(' · ')}</div>` : ''}
        </div>
      </div>

      <div class="rev-author-row">
        <div class="rev-author-left">
          <span class="rev-avatar">${rev.authorAvatar && isImageUrl(rev.authorAvatar) ? `<img src="${esc(resolveImgUrl(rev.authorAvatar))}" alt="">` : esc(initial)}</span>
          <span class="rev-author-name">${esc(authorName)}</span>
          <span class="pill pill-green">已购认证</span>
        </div>
        <span>评价时间：${esc(formatTime(rev.createdAt))}</span>
      </div>

      ${tagsHtml}
      <p class="rev-content">${esc(rev.content)}</p>
      ${renderPhotoRow(rev.images)}
      ${appendHtml}
      ${replyHtml}
      ${hideNotice}
      ${editorHtml}

      <div class="rev-footer">
        <div class="rev-footer-meta">
          <span>有用赞同：<b>${Number(rev.helpfulCount || 0)}</b></span>
          <span>评价 ID：<code>${esc(rev.id)}</code></span>
        </div>
        <div class="rev-actions">
          <button type="button" class="${rev.reply ? 'btn-ghost' : 'btn-primary'} btn-sm" data-action="review-toggle-reply" data-id="${esc(rev.id)}">
            ${replyOpen ? '收起回复框' : (rev.reply ? '修改回复' : '回复评价')}
          </button>
          <button type="button" class="btn-ghost btn-sm" data-action="review-toggle-feature" data-id="${esc(rev.id)}">
            ${isFeatured ? '取消精选' : '设为精选'}
          </button>
          <button type="button" class="${isHidden ? 'btn-green' : 'btn-danger'} btn-sm" data-action="review-toggle-visibility" data-id="${esc(rev.id)}">
            ${isHidden ? '恢复展示' : '隐藏评价'}
          </button>
        </div>
      </div>
    </article>
  `;
}

export async function loadReviews(manual = false) {
  const filter = state.reviewFilter || 'all';
  const q = (state.reviewSearch || '').trim();
  loadingReviews = true;
  if (manual) renderReviews();

  try {
    const qs = new URLSearchParams();
    if (filter && filter !== 'all') qs.set('filter', filter);
    if (q) qs.set('q', q);
    const queryStr = qs.toString() ? `?${qs.toString()}` : '';

    const needAllRefresh = filter !== 'all' || !!q || allReviewsCache.length === 0;
    const [filteredList, allList] = await Promise.all([
      api('/admin/reviews' + queryStr),
      needAllRefresh && (filter !== 'all' || !!q) ? api('/admin/reviews') : Promise.resolve(null)
    ]);

    state.reviews = Array.isArray(filteredList) ? filteredList : [];
    allReviewsCache = Array.isArray(allList) ? allList : state.reviews.slice();
    syncPendingBadge();
    if (manual) toast('评价列表已刷新', 'info');
  } catch (e) {
    toast(e.message || '加载商品评价失败', 'error');
  } finally {
    loadingReviews = false;
    renderReviews();
  }
}

export function renderReviews() {
  const root = document.getElementById('reviewsRoot');
  if (!root) return;
  ensureShell(root);

  const searchInput = root.querySelector('#reviewSearchInput');
  if (searchInput && document.activeElement !== searchInput && searchInput.value !== (state.reviewSearch || '')) {
    searchInput.value = state.reviewSearch || '';
  }

  const sum = computeSummary(allReviewsCache.length ? allReviewsCache : state.reviews);
  const summaryEl = root.querySelector('#revSummaryBar');
  if (summaryEl) {
    summaryEl.innerHTML = `
      <button type="button" class="rev-metric" data-action="review-filter" data-val="all">
        <div class="rev-metric-label"><span>累计评价</span><span class="pill pill-gray">公开 ${sum.visibleCount}</span></div>
        <div class="rev-metric-val">${sum.total}</div>
        <div class="rev-metric-sub">已精选置顶 ${sum.featured} 条</div>
      </button>
      <button type="button" class="rev-metric" data-action="review-filter" data-val="pending_reply">
        <div class="rev-metric-label"><span>待回复评价</span>${sum.pendingReply > 0 ? '<span class="pill pill-orange">需跟进</span>' : '<span class="pill pill-green">已清零</span>'}</div>
        <div class="rev-metric-val ${sum.pendingReply > 0 ? 'orange' : 'green'}">${sum.pendingReply}</div>
        <div class="rev-metric-sub">及时回复可显著提升复购率</div>
      </button>
      <button type="button" class="rev-metric" data-action="review-filter" data-val="negative">
        <div class="rev-metric-label"><span>中差评预警</span>${sum.negative > 0 ? '<span class="pill pill-red">1–2星</span>' : '<span class="pill pill-green">口碑良好</span>'}</div>
        <div class="rev-metric-val ${sum.negative > 0 ? 'danger' : 'green'}">${sum.negative}</div>
        <div class="rev-metric-sub">建议优先核查物流履约与商品品质</div>
      </button>
      <button type="button" class="rev-metric" data-action="review-filter" data-val="all">
        <div class="rev-metric-label"><span>综合好评率</span><span class="pill pill-amber">4–5星</span></div>
        <div class="rev-metric-val amber">${sum.visibleCount > 0 ? `${sum.positiveRate}%` : '—'}</div>
        <div class="rev-metric-sub">已隐藏违规评价 ${sum.hidden} 条</div>
      </button>
    `;
  }

  const curFilter = state.reviewFilter || 'all';
  const countMap = {
    all: sum.total,
    pending_reply: sum.pendingReply,
    negative: sum.negative,
    featured: sum.featured,
    hidden: sum.hidden
  };
  const tabsEl = root.querySelector('#revFilterTabs');
  if (tabsEl) {
    tabsEl.innerHTML = FILTER_TABS.map(t => {
      const cnt = countMap[t.id] || 0;
      const cls = [
        'tab',
        curFilter === t.id ? 'active' : '',
        t.warn && cnt > 0 ? 'tab-warn' : '',
        t.danger && cnt > 0 ? 'tab-danger' : ''
      ].filter(Boolean).join(' ');
      const dot = (t.warn || t.danger) && cnt > 0 ? '<span class="tab-dot"></span>' : '';
      return `<button type="button" class="${cls}" data-action="review-filter" data-val="${esc(t.id)}">${dot}${esc(t.label)} (${cnt})</button>`;
    }).join('');
  }

  const listEl = root.querySelector('#revListContainer');
  if (!listEl) return;

  if (loadingReviews && !state.reviews.length) {
    listEl.innerHTML = '<div class="card"><div class="empty-state">正在加载商品评价…</div></div>';
    return;
  }

  const list = Array.isArray(state.reviews) ? state.reviews : [];
  if (!list.length) {
    const hasFilter = curFilter !== 'all' || !!(state.reviewSearch || '').trim();
    listEl.innerHTML = `
      <div class="card">
        <div class="empty-state">
          <div>${hasFilter ? '当前筛选或搜索条件下暂无匹配评价' : '还没有顾客提交评价，完成订单后顾客即可发布带图评价'}</div>
          ${hasFilter ? '<button type="button" class="btn-ghost btn-sm" data-action="review-reset-filter">查看全部评价</button>' : ''}
        </div>
      </div>
    `;
    return;
  }

  listEl.innerHTML = list.map(renderCard).join('');
}

async function submitReply(reviewId, btn) {
  const textarea = document.getElementById('revReplyInput-' + reviewId);
  const content = (textarea?.value || '').trim();
  if (content.length < 2 || content.length > 300) {
    toast('商家回复需为 2–300 个字', 'error');
    textarea?.focus();
    return;
  }
  btn.disabled = true;
  try {
    const updated = await api(`/admin/reviews/${encodeURIComponent(reviewId)}/reply`, 'POST', { content });
    openReplyIds.delete(reviewId);
    upsertReviewLocal(updated);
    if (state.reviewFilter === 'pending_reply') {
      state.reviews = state.reviews.filter(r => r.id !== reviewId);
    }
    renderReviews();
    toast('商家回复已发布', 'success');
  } catch (e) {
    toast(e.message || '提交回复失败', 'error');
  } finally {
    btn.disabled = false;
  }
}

async function toggleFeatured(reviewId, btn) {
  const rev = state.reviews.find(r => r.id === reviewId) || allReviewsCache.find(r => r.id === reviewId);
  if (!rev) return;
  const next = !rev.featured;
  btn.disabled = true;
  try {
    const updated = await api(`/admin/reviews/${encodeURIComponent(reviewId)}/feature`, 'PUT', { featured: next });
    upsertReviewLocal(updated);
    if (state.reviewFilter === 'featured' && !next) {
      state.reviews = state.reviews.filter(r => r.id !== reviewId);
    }
    renderReviews();
    toast(next ? '已设为精选置顶评价' : '已取消精选置顶', 'success');
  } catch (e) {
    toast(e.message || '操作失败', 'error');
  } finally {
    btn.disabled = false;
  }
}

async function toggleVisibility(reviewId, btn) {
  const rev = state.reviews.find(r => r.id === reviewId) || allReviewsCache.find(r => r.id === reviewId);
  if (!rev) return;
  const hiding = rev.status !== 'hidden';
  const ok = await askConfirm({
    title: hiding ? '隐藏该条评价' : '恢复展示该条评价',
    message: hiding
      ? `确定要隐藏「${rev.productName || '该商品'}」下这条评价吗？隐藏后前端顾客将不可见，且不再计入商品评分统计。`
      : `确定恢复「${rev.productName || '该商品'}」下这条评价在商品详情页公开展示吗？`,
    okText: hiding ? '确认隐藏' : '确认恢复',
    danger: hiding
  });
  if (!ok) return;

  btn.disabled = true;
  try {
    const payload = hiding
      ? { status: 'hidden', reason: '商家后台人工屏蔽' }
      : { status: 'visible', reason: '' };
    const updated = await api(`/admin/reviews/${encodeURIComponent(reviewId)}/visibility`, 'PUT', payload);
    upsertReviewLocal(updated);
    if ((state.reviewFilter === 'hidden' && !hiding) || (state.reviewFilter === 'pending_reply' && hiding)) {
      state.reviews = state.reviews.filter(r => r.id !== reviewId);
    }
    renderReviews();
    toast(hiding ? '评价已隐藏' : '评价已恢复展示', 'success');
  } catch (e) {
    toast(e.message || '更新可见状态失败', 'error');
  } finally {
    btn.disabled = false;
  }
}

export function handleReviewAction(act, btn) {
  switch (act) {
    case 'review-filter':
      state.reviewFilter = btn.dataset.val || 'all';
      loadReviews(false);
      return true;
    case 'review-reset-filter':
      state.reviewFilter = 'all';
      state.reviewSearch = '';
      loadReviews(false);
      return true;
    case 'review-toggle-reply': {
      const id = btn.dataset.id;
      if (openReplyIds.has(id)) openReplyIds.delete(id);
      else openReplyIds.add(id);
      renderReviews();
      if (openReplyIds.has(id)) {
        setTimeout(() => document.getElementById('revReplyInput-' + id)?.focus(), 30);
      }
      return true;
    }
    case 'review-reply-cancel':
      openReplyIds.delete(btn.dataset.id);
      renderReviews();
      return true;
    case 'review-reply-preset': {
      const id = btn.dataset.id;
      const idx = Number(btn.dataset.idx);
      const quickReplies = getQuickReplies();
      const ta = document.getElementById('revReplyInput-' + id);
      if (ta && quickReplies[idx]) {
        ta.value = quickReplies[idx];
        ta.focus();
      }
      return true;
    }
    case 'review-reply-submit':
      submitReply(btn.dataset.id, btn);
      return true;
    case 'review-toggle-feature':
      toggleFeatured(btn.dataset.id, btn);
      return true;
    case 'review-toggle-visibility':
      toggleVisibility(btn.dataset.id, btn);
      return true;
    case 'review-preview-photo':
      if (btn.dataset.src) openLightbox(btn.dataset.src);
      return true;
    default:
      return false;
  }
}
