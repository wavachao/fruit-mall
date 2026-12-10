import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import {
  STATUS_MAP, toast, yuan, esc, shortOrderId, getStorefront,
  openModal, closeModal, askConfirm
} from '../utils.js';

let eventsBound = false;

const METHOD_META = {
  local: ['同城配送', 'pill-green'],
  pickup: ['到店自提', 'pill-orange'],
  express: ['全国快递', 'pill-gray']
};

const DELIVERY_STATUS_MAP = {
  pending: '待发货',
  ready: '待取货 / 待接单',
  assigned: '骑手已接单',
  picked_up: '已取货 / 揽收',
  delivering: '配送中',
  delivered: '已送达 / 已核销',
  cancelled: '已取消'
};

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
    const del = o.delivery || {};
    const hay = [
      o.id || '', o.tracking || '', o.note || '',
      del.pickupCode || '', del.trackingNo || '', del.riderName || '', del.pickupPhone || '',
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
    const del = o.delivery || {};
    const method = del.method || (o.kind === 'goods' ? 'express' : '');
    const [mLbl, mCls] = METHOD_META[method] || ['', ''];
    const delStatusLbl = del.status ? (DELIVERY_STATUS_MAP[del.status] || del.status) : '';

    const items = (o.items || []).map(i => `
      <div class="row between" style="padding:6px 0;border-bottom:1px dashed var(--line)">
        <span>${esc(i.name)} <span style="color:var(--muted)">(${esc(i.label)} × ${Number(i.qty || 0)})</span></span>
        <span class="price">¥${yuan((i.price || 0) * (i.qty || 0))}</span>
      </div>
    `).join('');

    let addrLine = '';
    if (method === 'pickup') {
      addrLine = `到店自提${del.pickupPhone ? ` · 联系手机 ${esc(del.pickupPhone)}` : ''}${del.slot ? ` · 预约 ${esc(del.slot)}` : ''}`;
    } else if (o.address && o.address.name) {
      const distText = del.distanceM ? ` · 距门店 ${(del.distanceM / 1000).toFixed(1)} km` : '';
      const slotText = del.slot ? ` · ${esc(del.slot)}` : '';
      addrLine = `${esc(o.address.name)} ${esc(o.address.phone)} · ${esc(o.address.region)} ${esc(o.address.detail)}${distText}${slotText}`;
    } else {
      addrLine = '虚拟卡券 / 无收货地址';
    }

    const deliveryDetailLines = [];
    if (method === 'pickup' && del.pickupCode) {
      deliveryDetailLines.push(`<div style="font-size:13px;color:var(--accent-ink, #c2410c);margin-top:4px;font-weight:700">自提核销码：${esc(del.pickupCode)}</div>`);
    }
    if (del.riderName) {
      deliveryDetailLines.push(`<div style="font-size:13px;color:var(--green-ink);margin-top:3px;font-weight:600">同城配送员：${esc(del.riderName)} ${esc(del.riderPhone || '')}${del.externalOrderId ? ` · 运单 ${esc(del.externalOrderId)}` : ''}</div>`);
    } else if (o.tracking) {
      deliveryDetailLines.push(`<div style="font-size:13px;color:var(--green-ink);margin-top:3px;font-weight:600">履约信息：${esc(o.tracking)}</div>`);
    }
    if (del.wechatUploaded) {
      deliveryDetailLines.push(`<div style="font-size:12px;color:var(--muted);margin-top:2px">✓ 已同步上报微信发货信息管理</div>`);
    }

    const actions = [];
    if (o.status === 'paid' && o.kind === 'goods') {
      if (method === 'pickup') {
        actions.push(`<button type="button" class="btn-green btn-sm" data-action="verify-pickup-order" data-id="${esc(o.id)}">核销自提完成</button>`);
        actions.push(`<button type="button" class="btn-ghost btn-sm" data-action="open-ship-modal" data-id="${esc(o.id)}">标记备货完成</button>`);
      } else {
        actions.push(`<button type="button" class="btn-primary btn-sm" data-action="open-ship-modal" data-id="${esc(o.id)}">${method === 'local' ? '同城派单发货' : '填写单号发货'}</button>`);
      }
    }
    if (o.status === 'shipped' && o.kind === 'goods') {
      actions.push(`<button type="button" class="btn-ghost btn-sm" data-action="view-track" data-id="${esc(o.id)}">查看轨迹</button>`);
      if (method === 'pickup') {
        actions.push(`<button type="button" class="btn-green btn-sm" data-action="verify-pickup-order" data-id="${esc(o.id)}">核销自提码</button>`);
      } else if (method === 'local' && del.status !== 'delivered') {
        actions.push(`<button type="button" class="btn-green btn-sm" data-action="mark-delivered" data-id="${esc(o.id)}">标记已送达</button>`);
      }
      if (del.provider === 'wechat_instant' && del.externalOrderId && del.status !== 'delivered') {
        actions.push(`<button type="button" class="btn-danger btn-sm" data-action="cancel-instant" data-id="${esc(o.id)}">取消外部骑手</button>`);
      }
    } else if (o.status === 'completed' && o.kind === 'goods' && (o.tracking || (del.events && del.events.length))) {
      actions.push(`<button type="button" class="btn-ghost btn-sm" data-action="view-track" data-id="${esc(o.id)}">履约记录</button>`);
    }
    if (o.status === 'refunding') {
      actions.push(`<button type="button" class="btn-green btn-sm" data-action="order-act" data-id="${esc(o.id)}" data-act="approve-refund">同意退款</button>`);
      actions.push(`<button type="button" class="btn-danger btn-sm" data-action="order-act" data-id="${esc(o.id)}" data-act="reject-refund">驳回售后</button>`);
    }

    const privTitle = getStorefront(state.store).privilege.title || '特权卡';
    return `<div class="card">
      <div class="row between" style="margin-bottom:10px">
        <div class="row" style="gap:8px;flex-wrap:wrap">
          <b>订单 #${esc(shortOrderId(o.id))}</b>
          <span class="pill ${esc(cls)}">${esc(lbl)}</span>
          ${mLbl ? `<span class="pill ${esc(mCls)}">${esc(mLbl)}</span>` : ''}
          ${delStatusLbl && o.status === 'shipped' ? `<span class="pill pill-gray">${esc(delStatusLbl)}</span>` : ''}
        </div>
        <div style="font-size:12px;color:var(--muted)">${esc((o.createdAt || '').slice(0, 19).replace('T', ' '))}</div>
      </div>
      ${items}
      <div style="margin-top:10px;font-size:13px;color:var(--muted)">履约：${addrLine}</div>
      ${o.note ? `<div style="font-size:13px;color:var(--muted);margin-top:3px">备注：${esc(o.note)}</div>` : ''}
      ${deliveryDetailLines.join('')}
      ${o.refundReason ? `<div style="font-size:13px;color:var(--danger-ink);margin-top:3px">售后原因：${esc(o.refundReason)}</div>` : ''}
      <div class="row between" style="margin-top:14px;flex-wrap:wrap;gap:10px">
        <div>实付 <b class="price" style="font-size:18px">¥${yuan(o.total)}</b> <span style="font-size:12px;color:var(--muted)">(含运费 ¥${yuan(o.freight)}${o.discount ? `，券减 ¥${yuan(o.discount)}` : ''}${o.passUsed ? `，${esc(privTitle)}抵 ¥${yuan(o.passUsed)}` : ''})</span></div>
        <div class="row" style="gap:8px;flex-wrap:wrap">${actions.join('')}</div>
      </div>
    </div>`;
  }).join('') || emptyOrdersHtml;
}

function syncShipModalFields() {
  const method = document.getElementById('shipMethod')?.value || 'express';
  const provider = document.getElementById('shipLocalProvider')?.value || 'self';
  document.getElementById('shipExpressFields')?.classList.toggle('hidden', method !== 'express');
  document.getElementById('shipLocalFields')?.classList.toggle('hidden', method !== 'local');
  document.getElementById('shipPickupFields')?.classList.toggle('hidden', method !== 'pickup');
  document.getElementById('shipSelfRiderFields')?.classList.toggle('hidden', provider !== 'self');
  document.getElementById('shipInstantFields')?.classList.toggle('hidden', provider !== 'wechat_instant');

  const btn = document.getElementById('shipSubmitBtn');
  if (btn) {
    if (method === 'pickup') btn.textContent = '确认备货完成';
    else if (method === 'local' && provider === 'wechat_instant') btn.textContent = '呼叫骑手并派单';
    else if (method === 'local') btn.textContent = '确认门店自配出发';
    else btn.textContent = '确认快递发货';
  }
}

export function openShipModal(id) {
  const o = state.orders.find(x => x.id === id);
  const del = o?.delivery || {};
  const method = del.method || 'express';
  const missingAddr = method !== 'pickup' && !(o && o.address && o.address.name && o.address.detail);
  document.getElementById('shipOrderId').value = id;
  const methodSel = document.getElementById('shipMethod');
  if (methodSel) {
    methodSel.value = method;
    methodSel.disabled = true;
  }
  document.getElementById('shipTracking').value = '';
  document.getElementById('shipRiderName').value = '';
  document.getElementById('shipRiderPhone').value = (state.store && state.store.phone) || '';
  document.getElementById('shipNote').value = '';
  const quoteEl = document.getElementById('shipInstantQuoteText');
  if (quoteEl) {
    const ready = !!state.deliveryCapabilities?.wechatInstantReady;
    quoteEl.textContent = ready
      ? '微信即时配送已就绪，可先点击查询实时运力报价'
      : '提示：未配置 WECHAT_INSTANT_* 密钥，目前请使用「门店自配」';
  }
  const providerSel = document.getElementById('shipLocalProvider');
  if (providerSel) {
    providerSel.value = state.deliveryCapabilities?.wechatInstantReady ? 'wechat_instant' : 'self';
  }
  const metaEl = document.getElementById('shipOrderMeta');
  if (metaEl) {
    if (missingAddr) {
      metaEl.style.color = 'var(--danger-ink)';
      metaEl.textContent = `订单 #${shortOrderId(id)} · 缺少收货地址，无法按快递或同城配送发货`;
    } else {
      metaEl.style.color = '';
      const addr = method === 'pickup'
        ? `到店自提（6 位自提核销码 ${del.pickupCode || '自动生成'}）`
        : `${o.address.name}${o.address.phone ? ` (${o.address.phone})` : ''} · ${[o.address.region, o.address.detail].filter(Boolean).join(' ')}`;
      metaEl.textContent = `订单 #${shortOrderId(id)} · ${addr}`;
    }
  }
  syncShipModalFields();
  const submitBtn = document.getElementById('shipSubmitBtn');
  if (submitBtn) submitBtn.disabled = missingAddr;
  openModal('shipModal', method === 'express' && !missingAddr ? { initialFocus: '#shipTracking' } : {});
}

export async function quoteInstantDelivery() {
  const id = document.getElementById('shipOrderId').value;
  const deliveryId = document.getElementById('shipInstantDeliveryId').value;
  const btn = document.getElementById('shipQuoteBtn');
  const out = document.getElementById('shipInstantQuoteText');
  if (btn.disabled) return;
  btn.disabled = true;
  out.textContent = '正在向微信即时配送询价…';
  try {
    const res = await api(`/admin/orders/${id}/delivery/quote`, 'POST', { deliveryId });
    out.textContent = `实时报价：¥${yuan(res.fee)} · 预计 ${res.dispatchMin || 30} 分钟送达${res.distanceM ? ` · 约 ${(res.distanceM / 1000).toFixed(1)} km` : ''}`;
  } catch (e) {
    out.textContent = e.message;
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function confirmShip() {
  const id = document.getElementById('shipOrderId').value;
  const o = (state.orders || []).find(x => x.id === id);
  if (!o) return toast('未找到该订单，请刷新订单列表后重试', 'error');
  const origMethod = o.delivery?.method || 'express';
  const method = document.getElementById('shipMethod').value;
  if (method !== origMethod) {
    return toast('不支持切换履约方式，请按顾客下单履约方式发货', 'error');
  }
  const missingAddr = method !== 'pickup' && !(o.address && o.address.name && o.address.detail);
  if (missingAddr) {
    return toast('订单缺少收货地址，无法按快递或同城配送发货', 'error');
  }
  const note = document.getElementById('shipNote').value.trim();
  const payload = { method, note };

  if (method === 'express') {
    const carrierSel = document.getElementById('shipCarrier');
    const carrierCode = carrierSel.value;
    const carrierName = carrierSel.options[carrierSel.selectedIndex]?.text || '';
    const trackingNo = document.getElementById('shipTracking').value.trim();
    if (!trackingNo) return toast('请填写快递单号', 'error');
    payload.carrierCode = carrierCode;
    payload.carrierName = carrierName;
    payload.trackingNo = trackingNo;
    payload.tracking = `${carrierName} ${trackingNo}`.trim();
  } else if (method === 'local') {
    const provider = document.getElementById('shipLocalProvider').value;
    payload.provider = provider;
    if (provider === 'wechat_instant') {
      payload.deliveryId = document.getElementById('shipInstantDeliveryId').value;
      payload.cargoWeightG = Number(document.getElementById('shipCargoWeight').value) || 1500;
    } else {
      payload.riderName = document.getElementById('shipRiderName').value.trim();
      payload.riderPhone = document.getElementById('shipRiderPhone').value.trim();
    }
  }

  const btn = document.getElementById('shipSubmitBtn');
  if (btn.disabled) return;
  btn.disabled = true;
  try {
    await api(`/admin/orders/${id}/ship`, 'POST', payload);
    closeModal('shipModal');
    toast(method === 'pickup' ? '已标记备货完成，顾客可在订单详情查看取货信息' : '订单已派单发货', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function markDelivered(id) {
  const ok = await askConfirm({
    title: '确认同城已送达',
    message: `确定标记订单 #${shortOrderId(id)} 已送达顾客处？系统将写入送达记录，顾客可在订单详情查看并确认收货。`,
    okText: '确认已送达',
    danger: false
  });
  if (!ok) return;
  try {
    await api(`/admin/orders/${id}/deliver`, 'POST', {});
    toast('已更新为送达状态', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

function setPickupVerifyError(msg) {
  const errEl = document.getElementById('pickupVerifyError');
  if (!errEl) return;
  if (msg) {
    errEl.textContent = msg;
    errEl.classList.remove('hidden');
  } else {
    errEl.textContent = '';
    errEl.classList.add('hidden');
  }
}

export function verifyPickupOrder(id) {
  const o = (state.orders || []).find(x => x.id === id);
  const del = o?.delivery || {};
  document.getElementById('pickupVerifyOrderId').value = id || '';
  const codeInp = document.getElementById('pickupVerifyCode');
  if (codeInp) codeInp.value = '';
  setPickupVerifyError('');
  const metaEl = document.getElementById('pickupVerifyMeta');
  if (metaEl) {
    const phonePart = del.pickupPhone ? ` · 预留手机 ${del.pickupPhone}` : '';
    metaEl.textContent = `订单 #${shortOrderId(id)} · 到店自提核验${phonePart}`;
  }
  openModal('pickupVerifyModal', { initialFocus: '#pickupVerifyCode' });
}

export async function confirmVerifyPickup() {
  const id = document.getElementById('pickupVerifyOrderId')?.value || '';
  const codeInp = document.getElementById('pickupVerifyCode');
  const trimmed = (codeInp?.value || '').trim();
  if (!trimmed) {
    const msg = '请输入顾客出示的 6 位自提核销码';
    setPickupVerifyError(msg);
    toast(msg, 'error');
    codeInp?.focus();
    return;
  }
  if (!/^\d{6}$/.test(trimmed)) {
    const msg = '自提核销码应为 6 位数字，请与顾客订单页核对后重新输入';
    setPickupVerifyError(msg);
    toast(msg, 'error');
    codeInp?.focus();
    return;
  }
  const btn = document.getElementById('pickupVerifySubmitBtn');
  if (btn?.disabled) return;
  if (btn) {
    btn.disabled = true;
    btn.textContent = '正在核销…';
  }
  setPickupVerifyError('');
  try {
    await api(`/admin/orders/${id}/verify-pickup`, 'POST', { pickupCode: trimmed });
    closeModal('pickupVerifyModal');
    toast('自提核销成功，订单已完成', 'success');
    appHooks.refreshAll();
  } catch (e) {
    const msg = e.message || '核销码不匹配或订单状态已变更，请重新核对';
    setPickupVerifyError(msg);
    toast(msg, 'error');
    if (codeInp) {
      codeInp.focus();
      codeInp.select();
    }
  } finally {
    if (btn) {
      btn.disabled = false;
      btn.textContent = '确认核销';
    }
  }
}

export async function cancelInstant(id) {
  const ok = await askConfirm({
    title: '取消外部骑手派单',
    message: `确定取消订单 #${shortOrderId(id)} 的微信即时配送骑手？取消后订单将回退至待发货状态，可重新指派门店自配或再次呼叫骑手。`,
    okText: '确认取消骑手',
    danger: true
  });
  if (!ok) return;
  try {
    await api(`/admin/orders/${id}/cancel-delivery`, 'POST', { reason: '商家取消外部骑手' });
    toast('已取消外部骑手派单', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export async function viewTrack(id) {
  const body = document.getElementById('trackModalBody');
  body.innerHTML = '<div class="hint">正在查询实时物流与履约轨迹…</div>';
  openModal('trackModal');
  try {
    const view = await api(`/admin/orders/${id}/delivery?refresh=1`);
    const del = view.delivery || {};
    const traces = (view.liveTraces && view.liveTraces.length ? view.liveTraces : (del.events || []));
    const sourceMap = { kuaidi100: '快递100 实时轨迹', wechat_instant: '微信即时配送实时状态', local_events: '门店履约记录' };
    const summaryParts = [];
    if (del.carrierName || del.trackingNo) summaryParts.push(`快递：${esc(del.carrierName || '')} ${esc(del.trackingNo || '')}`);
    if (del.riderName) summaryParts.push(`配送员：${esc(del.riderName)} ${esc(del.riderPhone || '')}`);
    if (del.pickupCode) summaryParts.push(`自提核销码：${esc(del.pickupCode)}`);

    const rowsHtml = traces.length
      ? traces.slice().reverse().map(ev => `
          <div style="padding:10px 0;border-bottom:1px dashed var(--line)">
            <div class="row between">
              <strong style="font-size:13.5px">${esc(ev.title || ev.status || '状态更新')}</strong>
              <span style="font-size:12px;color:var(--muted)">${esc((ev.time || '').slice(0, 19).replace('T', ' '))}</span>
            </div>
            ${ev.detail ? `<div style="font-size:13px;color:var(--muted);margin-top:3px">${esc(ev.detail)}</div>` : ''}
            ${ev.location ? `<div style="font-size:12px;color:var(--muted);margin-top:2px">📍 ${esc(ev.location)}</div>` : ''}
          </div>
        `).join('')
      : '<div class="empty-state">暂无物流轨迹节点</div>';

    body.innerHTML = `
      <div class="row between" style="margin-bottom:10px">
        <span class="pill pill-green">${esc(sourceMap[view.source] || view.source)}</span>
        <span style="font-size:12px;color:var(--muted)">${summaryParts.join(' · ')}</span>
      </div>
      ${view.notice ? `<div class="hint" style="margin-top:0;margin-bottom:10px">${esc(view.notice)}</div>` : ''}
      <div style="max-height:360px;overflow:auto">${rowsHtml}</div>
    `;
  } catch (e) {
    body.innerHTML = `<div class="hint" style="color:var(--danger-ink)">${esc(e.message)}</div>`;
  }
}

export async function orderAct(id, act) {
  const isApprove = act === 'approve-refund';
  const privTitle = getStorefront(state.store).privilege.title || '特权卡';
  const ok = await askConfirm({
    title: isApprove ? '确认同意退款' : '确认驳回售后',
    message: isApprove
      ? `确定同意订单 #${shortOrderId(id)} 的退款申请？系统将自动恢复商品库存、退回已抵扣${privTitle}余额及已使用的优惠券。`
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
    case 'quote-instant-delivery':
      quoteInstantDelivery();
      return true;
    case 'confirm-ship':
      confirmShip();
      return true;
    case 'mark-delivered':
      markDelivered(btn.dataset.id);
      return true;
    case 'verify-pickup-order':
      verifyPickupOrder(btn.dataset.id);
      return true;
    case 'confirm-verify-pickup':
      confirmVerifyPickup();
      return true;
    case 'cancel-instant':
      cancelInstant(btn.dataset.id);
      return true;
    case 'view-track':
      viewTrack(btn.dataset.id);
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
  document.getElementById('shipMethod')?.addEventListener('change', syncShipModalFields);
  document.getElementById('shipLocalProvider')?.addEventListener('change', syncShipModalFields);
  document.getElementById('shipTracking')?.addEventListener('keydown', e => {
    if (e.key === 'Enter') confirmShip();
  });
  document.getElementById('pickupVerifyCode')?.addEventListener('input', () => {
    setPickupVerifyError('');
  });
  document.getElementById('pickupVerifyCode')?.addEventListener('keydown', e => {
    if (e.key === 'Enter') {
      e.preventDefault();
      confirmVerifyPickup();
    }
  });
}
