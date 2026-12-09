import { state } from '../store.js';
import { esc, yuan, shortOrderId, STATUS_MAP, ICONS } from '../utils.js';

export async function loadOverview() {}

export function renderOverview() {
  const root = document.getElementById('analyticsOverviewRoot');
  const s = state.stats || {};
  if (root) {
    root.innerHTML = `<div class="stats">
      <div class="stat"><div class="stat-head"><div class="label">累计有效营收</div><div class="icon-badge orange">${ICONS.revenue}</div></div><div class="val orange">¥${yuan(s.revenue)}</div><div class="meta">总订单 ${Number(s.orderCount || 0)} 笔</div></div>
      <div class="stat"><div class="stat-head"><div class="label">待发货订单</div><div class="icon-badge">${ICONS.truck}</div></div><div class="val">${Number(s.pendingShip || 0)}</div><div class="meta">售后待审 ${Number(s.refundCount || 0)} 笔</div></div>
      <div class="stat"><div class="stat-head"><div class="label">在售商品</div><div class="icon-badge">${ICONS.bag}</div></div><div class="val green">${Number(s.onSaleCount || 0)} / ${Number(s.productCount || 0)}</div><div class="meta">低库存预警 ${Number(s.lowStockCount || 0)} 个</div></div>
      <div class="stat"><div class="stat-head"><div class="label">待跟进留言</div><div class="icon-badge">${ICONS.chat}</div></div><div class="val">${Number(s.unreadInquiries || 0)}</div><div class="meta">累计咨询 ${Number(s.inquiryCount || 0)} 条</div></div>
    </div>`;
  }
  const recentEl = document.getElementById('recentOrders');
  if (recentEl) {
    const recent = (state.orders || []).slice(0, 6);
    recentEl.innerHTML = recent.length
      ? `<table><thead><tr><th>订单号</th><th>商品</th><th>金额</th><th>状态</th><th>时间</th></tr></thead><tbody>` +
        recent.map(o => {
          const [lbl, cls] = STATUS_MAP[o.status] || [o.status, 'pill-gray'];
          const items = (o.items || []).map(i => `${esc(i.name)}(${esc(i.label)})×${Number(i.qty || 0)}`).join('、');
          return `<tr><td><code>${esc(shortOrderId(o.id))}</code></td><td>${items}</td><td class="price">¥${yuan(o.total)}</td><td><span class="pill ${esc(cls)}">${esc(lbl)}</span></td><td style="color:var(--muted);font-size:12.5px">${esc((o.createdAt || '').slice(0, 16).replace('T', ' '))}</td></tr>`;
        }).join('') + `</tbody></table>`
      : '<div class="empty-state">暂无订单</div>';
  }
}

export function handleOverviewAction() { return false; }
