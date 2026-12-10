import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import { toast, esc } from '../utils.js';

function productNameById(id) {
  if (!id) return '';
  const p = state.products.find(x => x.id === id);
  return p ? p.name : id;
}

export async function loadInquiries() {
  try {
    const [inquiries, stats] = await Promise.all([
      api('/admin/inquiries'),
      api('/admin/stats').catch(() => null)
    ]);
    state.inquiries = inquiries;
    if (stats) state.stats = stats;
    else appHooks.recomputeStatsFromLocal?.();
    appHooks.updateSidebarBadges();
    appHooks.renderOverview?.();
    renderInquiries();
    toast('留言列表已刷新', 'info');
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function renderInquiries() {
  const all = [...(state.inquiries || [])].reverse();
  const unreadCount = all.filter(i => !i.resolved).length;
  const resolvedCount = all.length - unreadCount;
  const tabs = [['all', `全部 (${all.length})`], ['unread', `待跟进 (${unreadCount})`], ['resolved', `已处理 (${resolvedCount})`]];
  document.getElementById('inquiryTabs').innerHTML = tabs.map(([v, l]) =>
    `<button type="button" class="tab ${state.inquiryFilter === v ? 'active' : ''}" data-action="inquiry-filter" data-val="${v}">${l}</button>`
  ).join('');

  const list = all.filter(i => {
    if (state.inquiryFilter === 'unread') return !i.resolved;
    if (state.inquiryFilter === 'resolved') return !!i.resolved;
    return true;
  });

  const isFiltered = state.inquiryFilter !== 'all';
  const emptyInqHtml = `<div class="empty-state">
    <div>${isFiltered ? '该筛选条件下暂无客户留言' : '暂无客户留言'}</div>
    ${isFiltered
      ? '<button type="button" class="btn-ghost btn-sm" data-action="reset-inquiry-filters">查看全部留言</button>'
      : '<button type="button" class="btn-ghost btn-sm" data-action="load-inquiries">刷新留言</button>'}
  </div>`;

  document.getElementById('inquiryList').innerHTML = list.map(i => `
    <div class="row between" style="padding:13px 0;border-bottom:1px solid var(--line);gap:12px">
      <div style="min-width:0;flex:1 1 220px">
        <div class="row" style="gap:7px">
          <span class="pill ${i.type === 'business' ? 'pill-orange' : 'pill-green'}">${i.type === 'business' ? '企业采购' : '顾客咨询'}</span>
          <b>${esc(i.name)}</b>
          <span style="color:var(--muted)">${esc(i.phone)}</span>
          ${i.product ? `<span class="pill pill-gray">商品：${esc(productNameById(i.product))}</span>` : ''}
        </div>
        <div style="margin-top:6px;line-height:1.6">${esc(i.message)}</div>
        <div style="font-size:12px;color:var(--muted);margin-top:4px">${esc((i.created || '').slice(0, 19).replace('T', ' '))}</div>
      </div>
      <div>${i.resolved ? '<span class="pill pill-gray">已处理</span>' : `<button type="button" class="btn-green btn-sm" data-action="resolve-inquiry" data-id="${esc(i.id)}">标记已处理</button>`}</div>
    </div>
  `).join('') || emptyInqHtml;
}

export async function resolveInq(id) {
  try {
    await api(`/admin/inquiries/${id}/resolve`, 'POST', {});
    toast('已标记为处理完成', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function handleInquiriesAction(act, btn) {
  switch (act) {
    case 'load-inquiries':
      loadInquiries();
      return true;
    case 'inquiry-filter':
      state.inquiryFilter = btn.dataset.val || 'all';
      renderInquiries();
      return true;
    case 'reset-inquiry-filters':
      state.inquiryFilter = 'all';
      renderInquiries();
      return true;
    case 'resolve-inquiry':
      resolveInq(btn.dataset.id);
      return true;
    default:
      return false;
  }
}
