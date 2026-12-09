import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import {
  STATUS_MAP, toast, yuan, esc, shortOrderId,
  openModal, closeModal, askConfirm
} from '../utils.js';

let eventsBound = false;

export async function loadOrders() {
  try {
    const [orders, stats] = await Promise.all([
      api('/admin/orders'),
      api('/admin/stats').catch(() => null)
    ]);
    state.orders = orders;
    if (stats) state.stats = stats;
    else appHooks.recomputeStatsFromLocal?.();
    appHooks.updateSidebarBadges();
    appHooks.renderOverview?.();
    renderOrders();
    toast('订单列表已刷新', 'info');
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function renderOrders() {
  const tabs = [
    ['', '全部'], ['paid', '待发货'], ['refunding', '售后待审'],
    ['unpaid', '待付款'], ['shipped', '待收货'], ['completed', '已完成'],
    ['refunded', '已退款'], ['cancelled', '已取消']
  ];
  const counts = {};
  (state.orders || []).forEach(o => { counts[o.status] = (counts[o.status] || 0) + 1; });
  document.getElementById('orderTabs').innerHTML = tabs.map(([v, l]) => {
    const cnt = v ? (counts[v] || 0) : state.orders.length;
    const isActive = state.orderStatus === v;
    const attentionCls = !isActive && cnt > 0
      ? (v === 'paid' ? ' tab-warn' : (v === 'refunding' ? ' tab-danger' : ''))
      : '';
    const dot = attentionCls ? '<span class="tab-dot" aria-hidden="true"></span>' : '';
    return `<button type="button" class="tab${isActive ? ' active' : ''}${attentionCls}" data-action="order-status" data-status="${esc(v)}">${dot}${esc(l)} (${cnt})</button>`;
  }).join('');

  const q = (document.getElementById('orderSearch').value || '').trim().toLowerCase();
  const list = (state.orders || []).filter(o => {
    if (state.orderStatus && o.status !== state.orderStatus) return false;
    if (!q) return true;
    const hay = [
      o.id || '', o.tracking || '', o.note || '',
      o.address?.name || '', o.address?.phone || '',
      ...(o.items || []).map(i => i.name || '')
    ].join(' ').toLowerCase();
    return hay.includes(q);
  });

  const hasOrderFilter = !!(state.orderStatus || q);
  const emptyOrdersHtml = `<div class="card"><div class="empty-state">
    <div>${hasOrderFilter ? '该筛选条件下暂无订单' : '暂无订单，顾客下单后将实时同步到这里'}</div>
    ${hasOrderFilter
      ? '<button type="button" class="btn-ghost btn-sm" data-action="reset-order-filters">查看全部订单</button>'
      : '<button type="button" class="btn-ghost btn-sm" data-action="load-orders">刷新订单</button>'}
  </div></div>`;

  document.getElementById('orderList').innerHTML = list.map(o => {
    const [lbl, cls] = STATUS_MAP[o.status] || [o.status, 'pill-gray'];
    const items = (o.items || []).map(i => `
      <div class="row between" style="padding:6px 0;border-bottom:1px dashed var(--line)">
        <span>${esc(i.name)} <span style="color:var(--muted)">(${esc(i.label)} × ${Number(i.qty || 0)})</span></span>
        <span class="price">¥${yuan((i.price || 0) * (i.qty || 0))}</span>
      </div>
    `).join('');
    const addr = o.address && o.address.name
      ? `${esc(o.address.name)} ${esc(o.address.phone)} · ${esc(o.address.region)} ${esc(o.address.detail)}`
      : '虚拟卡券 / 无收货地址';
    return `<div class="card">
      <div class="row between" style="margin-bottom:10px">
        <div class="row" style="gap:8px">
          <b>订单 #${esc(shortOrderId(o.id))}</b>
          <span class="pill ${esc(cls)}">${esc(lbl)}</span>
        </div>
        <div style="font-size:12px;color:var(--muted)">${esc((o.createdAt || '').slice(0, 19).replace('T', ' '))}</div>
      </div>
      ${items}
      <div style="margin-top:10px;font-size:13px;color:var(--muted)">收货：${addr}</div>
      ${o.note ? `<div style="font-size:13px;color:var(--muted);margin-top:3px">备注：${esc(o.note)}</div>` : ''}
      ${o.tracking ? `<div style="font-size:13px;color:var(--green-ink);margin-top:3px;font-weight:600">物流单号：${esc(o.tracking)}</div>` : ''}
      ${o.refundReason ? `<div style="font-size:13px;color:var(--danger-ink);margin-top:3px">售后原因：${esc(o.refundReason)}</div>` : ''}
      <div class="row between" style="margin-top:14px">
        <div>实付 <b class="price" style="font-size:18px">¥${yuan(o.total)}</b> <span style="font-size:12px;color:var(--muted)">(含运费 ¥${yuan(o.freight)}${o.discount ? `，券减 ¥${yuan(o.discount)}` : ''}${o.passUsed ? `，卡抵 ¥${yuan(o.passUsed)}` : ''})</span></div>
        <div class="row" style="gap:8px">
          ${o.status === 'paid' ? `<button type="button" class="btn-primary btn-sm" data-action="open-ship-modal" data-id="${esc(o.id)}">填写单号发货</button>` : ''}
          ${o.status === 'refunding' ? `<button type="button" class="btn-green btn-sm" data-action="order-act" data-id="${esc(o.id)}" data-act="approve-refund">同意退款</button><button type="button" class="btn-danger btn-sm" data-action="order-act" data-id="${esc(o.id)}" data-act="reject-refund">驳回售后</button>` : ''}
        </div>
      </div>
    </div>`;
  }).join('') || emptyOrdersHtml;
}

export function openShipModal(id) {
  const o = state.orders.find(x => x.id === id);
  document.getElementById('shipOrderId').value = id;
  document.getElementById('shipTracking').value = '';
  const addr = o && o.address?.name ? `${o.address.name} (${o.address.phone}) · ${o.address.region} ${o.address.detail}` : '无收货地址';
  document.getElementById('shipOrderMeta').textContent = `订单 #${shortOrderId(id)} · 收货人：${addr}`;
  openModal('shipModal');
  setTimeout(() => document.getElementById('shipTracking').focus(), 120);
}

export async function confirmShip() {
  const id = document.getElementById('shipOrderId').value;
  const tracking = document.getElementById('shipTracking').value.trim();
  if (!tracking) return toast('请填写快递公司及物流单号', 'error');
  const btn = document.getElementById('shipSubmitBtn');
  if (btn.disabled) return;
  btn.disabled = true;
  try {
    await api(`/admin/orders/${id}/ship`, 'POST', { tracking });
    closeModal('shipModal');
    toast('订单已标记发货', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function orderAct(id, act) {
  const isApprove = act === 'approve-refund';
  const ok = await askConfirm({
    title: isApprove ? '确认同意退款' : '确认驳回售后',
    message: isApprove
      ? `确定同意订单 #${shortOrderId(id)} 的退款申请？系统将自动恢复商品库存、退回已抵扣特权卡余额及已使用的优惠券。`
      : `确定驳回订单 #${shortOrderId(id)} 的售后申请并恢复原订单状态？`,
    okText: isApprove ? '同意退款' : '确认驳回',
    danger: !isApprove
  });
  if (!ok) return;
  try {
    await api(`/admin/orders/${id}/${act}`, 'POST', {});
    toast(isApprove ? '已同意退款' : '已驳回售后申请', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function handleOrdersAction(act, btn) {
  switch (act) {
    case 'order-status':
      state.orderStatus = btn.dataset.status || '';
      renderOrders();
      return true;
    case 'reset-order-filters': {
      state.orderStatus = '';
      const searchEl = document.getElementById('orderSearch');
      if (searchEl) searchEl.value = '';
      renderOrders();
      return true;
    }
    case 'load-orders':
      loadOrders();
      return true;
    case 'open-ship-modal':
      openShipModal(btn.dataset.id);
      return true;
    case 'ship-preset': {
      const inp = document.getElementById('shipTracking');
      if (inp) {
        inp.value = btn.dataset.val + inp.value.replace(/^(顺丰速运|京东物流|中通快递|同城闪送)\s*/, '');
        inp.focus();
      }
      return true;
    }
    case 'confirm-ship':
      confirmShip();
      return true;
    case 'order-act':
      orderAct(btn.dataset.id, btn.dataset.act);
      return true;
    default:
      return false;
  }
}

export function bindOrdersEvents() {
  if (eventsBound) return;
  eventsBound = true;

  document.getElementById('orderSearch')?.addEventListener('input', renderOrders);
  document.getElementById('shipTracking')?.addEventListener('keydown', e => {
    if (e.key === 'Enter') confirmShip();
  });
}
