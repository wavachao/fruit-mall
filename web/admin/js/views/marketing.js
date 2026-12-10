import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import {
  toast, yuan, esc, isCampaignExpired, defaultEndsAt,
  openModal, closeModal, askConfirm
} from '../utils.js';

let eventsBound = false;

export function renderMarketing() {
  document.getElementById('campaignList').innerHTML = (state.campaigns || []).map(c => {
    const expired = isCampaignExpired(c);
    const statusPill = expired
      ? '<span class="pill pill-gray">已过期</span>'
      : (c.active ? '<span class="pill pill-green">进行中</span>' : '<span class="pill pill-gray">已停用</span>');
    return `
    <div class="row between" style="padding:11px 0;border-bottom:1px solid var(--line);gap:10px">
      <div style="min-width:0;flex:1 1 200px">
        <div class="row" style="gap:6px;margin-bottom:3px">
          <span class="pill ${c.kind === 'flash' ? 'pill-orange' : 'pill-green'}">${c.kind === 'flash' ? '限时抢购' : '超值拼团'}</span>
          ${statusPill}
          <b>${esc(c.title)}</b>
        </div>
        <div style="font-size:12px;color:var(--muted)">
          活动价 <span class="price">¥${yuan(c.price)}</span> / 原价 ¥${yuan(c.originalPrice)}
          ${c.kind === 'group' && c.targetSize ? ` · ${Number(c.targetSize)}人团` : ''}
          ${c.badge ? ` · ${esc(c.badge)}` : ''}
          ${c.endsAt ? ` · 截止 ${esc(c.endsAt)}` : ''}
        </div>
      </div>
      <div class="row" style="gap:6px">
        <button type="button" class="btn-ghost btn-sm" data-action="toggle-campaign" data-id="${esc(c.id)}">${c.active ? '停用' : '启用'}</button>
        <button type="button" class="btn-ghost btn-sm" data-action="edit-campaign" data-id="${esc(c.id)}">编辑</button>
        <button type="button" class="btn-danger btn-sm" data-action="delete-campaign" data-id="${esc(c.id)}">删除</button>
      </div>
    </div>`;
  }).join('') || `<div class="empty-state">
    <div>暂无营销活动</div>
    <button type="button" class="btn-primary btn-sm" data-action="open-campaign-modal">新增活动</button>
  </div>`;

  document.getElementById('couponList').innerHTML = (state.coupons || []).map(c => `
    <div class="row between" style="padding:11px 0;border-bottom:1px solid var(--line);gap:10px">
      <div style="min-width:0;flex:1 1 200px">
        <b>${esc(c.title)}</b>
        <div style="font-size:12px;color:var(--muted);margin-top:2px">
          减 <span class="price">¥${yuan(c.amount)}</span>（满 ¥${yuan(c.minimum)} 可用）· ${c.points ? Number(c.points) + ' 积分兑换' : '免费领取'}
        </div>
      </div>
      <div class="row" style="gap:6px">
        <button type="button" class="btn-ghost btn-sm" data-action="edit-coupon" data-id="${esc(c.id)}">编辑</button>
        <button type="button" class="btn-danger btn-sm" data-action="delete-coupon" data-id="${esc(c.id)}">删除</button>
      </div>
    </div>
  `).join('') || `<div class="empty-state">
    <div>暂无优惠券</div>
    <button type="button" class="btn-green btn-sm" data-action="open-coupon-modal">新增优惠券</button>
  </div>`;
}

export function syncCampaignKindUI() {
  const kind = document.getElementById('cmKind').value;
  document.getElementById('cmTargetField').classList.toggle('hidden', kind !== 'group');
}

export function openCampaignModal(id) {
  const c = id ? state.campaigns.find(x => x.id === id) : null;
  const sel = document.getElementById('cmSku');
  sel.innerHTML = state.products.flatMap(p => (p.skus || []).map(s => `<option value="${esc(s.id)}">${esc(p.name)} - ${esc(s.label)} (¥${yuan(s.price)})</option>`)).join('');
  document.getElementById('cmModalTitle').textContent = c ? '编辑营销活动' : '新建营销活动';
  document.getElementById('cmId').value = c ? c.id : '';
  document.getElementById('cmKind').value = c ? c.kind : 'flash';
  if (c && c.skuId) sel.value = c.skuId;
  document.getElementById('cmTitle').value = c ? c.title : '';
  document.getElementById('cmPrice').value = c ? (Number(c.price || 0) / 100).toFixed(2) : '';
  document.getElementById('cmBadge').value = c ? (c.badge || '') : '';
  document.getElementById('cmTarget').value = c ? (c.targetSize || 2) : 2;
  document.getElementById('cmEndsAt').value = c ? (c.endsAt || '') : defaultEndsAt();
  document.getElementById('cmActive').checked = c ? !!c.active : true;
  syncCampaignKindUI();
  openModal('campaignModal');
}

export async function saveCampaign() {
  const btn = document.getElementById('cmSaveBtn');
  if (btn.disabled) return;
  const title = document.getElementById('cmTitle').value.trim();
  const priceYuan = Number(document.getElementById('cmPrice').value);
  const kind = document.getElementById('cmKind').value;
  if (title.length < 2) return toast('请填写至少 2 个字的活动标题', 'error');
  if (!Number.isFinite(priceYuan) || priceYuan < 0.01) return toast('活动价不能低于 ¥0.01', 'error');
  btn.disabled = true;
  try {
    await api('/admin/campaigns', 'POST', {
      id: document.getElementById('cmId').value.trim(),
      kind,
      skuId: document.getElementById('cmSku').value,
      title,
      price: Math.round(priceYuan * 100),
      badge: document.getElementById('cmBadge').value.trim(),
      targetSize: kind === 'group' ? Math.max(2, parseInt(document.getElementById('cmTarget').value || '2', 10) || 2) : 0,
      endsAt: document.getElementById('cmEndsAt').value.trim(),
      active: document.getElementById('cmActive').checked
    });
    closeModal('campaignModal');
    toast('营销活动已保存', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function toggleCampaignActive(id) {
  const c = state.campaigns.find(x => x.id === id);
  if (!c) return;
  try {
    await api('/admin/campaigns', 'POST', {
      id: c.id, kind: c.kind, productId: c.productId, skuId: c.skuId,
      title: c.title, badge: c.badge, price: c.price, originalPrice: c.originalPrice,
      targetSize: c.targetSize || 0, endsAt: c.endsAt || '', active: !c.active
    });
    toast(c.active ? '活动已停用' : '活动已启用', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export async function delCampaign(id) {
  const c = state.campaigns.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除营销活动',
    message: `确定删除活动「${c ? c.title : id}」吗？`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try {
    await api('/admin/campaigns/' + id, 'DELETE');
    toast('活动已删除', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function openCouponModal(id) {
  const c = id ? state.coupons.find(x => x.id === id) : null;
  document.getElementById('cpModalTitle').textContent = c ? '编辑优惠券' : '新建优惠券';
  document.getElementById('cpId').value = c ? c.id : '';
  document.getElementById('cpTitle').value = c ? c.title : '';
  document.getElementById('cpAmount').value = c ? (Number(c.amount || 0) / 100).toFixed(2) : '10';
  document.getElementById('cpMin').value = c ? (Number(c.minimum || 0) / 100).toFixed(2) : '88';
  document.getElementById('cpPoints').value = c ? Number(c.points || 0) : 0;
  openModal('couponModal');
}

export async function saveCoupon() {
  const btn = document.getElementById('cpSaveBtn');
  if (btn.disabled) return;
  const title = document.getElementById('cpTitle').value.trim();
  const amount = Math.round(Number(document.getElementById('cpAmount').value || 0) * 100);
  const minimum = Math.round(Number(document.getElementById('cpMin').value || 0) * 100);
  const points = Math.max(0, parseInt(document.getElementById('cpPoints').value || '0', 10) || 0);
  if (title.length < 2) return toast('优惠券名称至少 2 个字', 'error');
  if (amount < 100 || minimum < amount) return toast('面额须 ≥ ¥1 且使用门槛不低于面额', 'error');
  btn.disabled = true;
  try {
    await api('/admin/coupons', 'POST', {
      id: document.getElementById('cpId').value.trim(),
      title, amount, minimum, points
    });
    closeModal('couponModal');
    toast('优惠券已保存', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function delCoupon(id) {
  const c = state.coupons.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除优惠券',
    message: `确定删除优惠券「${c ? c.title : id}」吗？`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try {
    await api('/admin/coupons/' + id, 'DELETE');
    toast('优惠券已删除', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function handleMarketingAction(act, btn) {
  switch (act) {
    case 'open-campaign-modal':
      openCampaignModal();
      return true;
    case 'edit-campaign':
      openCampaignModal(btn.dataset.id);
      return true;
    case 'toggle-campaign':
      toggleCampaignActive(btn.dataset.id);
      return true;
    case 'delete-campaign':
      delCampaign(btn.dataset.id);
      return true;
    case 'save-campaign':
      saveCampaign();
      return true;
    case 'open-coupon-modal':
      openCouponModal();
      return true;
    case 'edit-coupon':
      openCouponModal(btn.dataset.id);
      return true;
    case 'delete-coupon':
      delCoupon(btn.dataset.id);
      return true;
    case 'save-coupon':
      saveCoupon();
      return true;
    default:
      return false;
  }
}

export function bindMarketingEvents() {
  if (eventsBound) return;
  eventsBound = true;

  document.getElementById('cmKind')?.addEventListener('change', syncCampaignKindUI);
}
