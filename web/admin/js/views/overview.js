import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import { esc, yuan, yuanComma, shortOrderId, imgPreview, STATUS_MAP, ICONS, toast, getStorefront } from '../utils.js';
import { renderWeekdayBars, renderWeeklyTrend, renderCategoryBars } from '../components/charts.js';

let editingProfit = false;
let savingProfit = false;
let eventsBound = false;

function ensureEventsBound() {
  if (eventsBound) return;
  eventsBound = true;
  document.addEventListener('change', e => {
    const sel = e.target;
    if (sel && sel.id === 'biMonthSelect') {
      state.analyticsMonth = sel.value || '';
      editingProfit = false;
      loadOverview().then(() => renderOverview()).catch(err => toast(err.message, 'error'));
    }
  });
  document.addEventListener('keydown', e => {
    if (e.target && e.target.id === 'biProfitInput') {
      if (e.key === 'Enter') {
        e.preventDefault();
        submitActualProfit();
      } else if (e.key === 'Escape') {
        editingProfit = false;
        renderOverview();
      }
    }
  });
}

export async function loadOverview() {
  const qs = state.analyticsMonth ? ('?month=' + encodeURIComponent(state.analyticsMonth)) : '';
  const data = await api('/admin/analytics/overview' + qs);
  state.analytics = data;
  if (!state.analyticsMonth && data?.month) {
    state.analyticsMonth = data.month;
  }
  return data;
}

async function submitActualProfit(clear = false) {
  if (savingProfit) return;
  const ov = state.analytics || {};
  const month = state.analyticsMonth || ov.month;
  if (!month) return;

  let amount = null;
  if (!clear) {
    const raw = (document.getElementById('biProfitInput')?.value || '').trim();
    if (raw === '') {
      amount = null;
    } else {
      const parsed = Number(raw);
      if (!Number.isFinite(parsed) || parsed < -9999999 || parsed > 9999999) {
        toast('请输入有效的净利金额（单位：元）', 'error');
        return;
      }
      amount = Math.round(parsed * 100);
    }
  }

  savingProfit = true;
  try {
    await api('/admin/analytics/actual-profit', 'PUT', { month, amount });
    editingProfit = false;
    await loadOverview();
    renderOverview();
    toast(amount === null ? '已清空本月真实到手净利' : '已保存本月真实到手净利', 'success');
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    savingProfit = false;
  }
}

export function renderOverview() {
  ensureEventsBound();
  const root = document.getElementById('analyticsOverviewRoot');
  const ov = state.analytics;
  const s = state.stats || {};

  if (root) {
    if (!ov) {
      root.innerHTML = `<div class="stats">
        <div class="stat"><div class="stat-head"><div class="label">累计有效营收</div><div class="icon-badge orange">${ICONS.revenue}</div></div><div class="val orange">¥${yuan(s.revenue)}</div><div class="meta">总订单 ${Number(s.orderCount || 0)} 笔</div></div>
        <div class="stat"><div class="stat-head"><div class="label">待发货订单</div><div class="icon-badge">${ICONS.truck}</div></div><div class="val">${Number(s.pendingShip || 0)}</div><div class="meta">售后待审 ${Number(s.refundCount || 0)} 笔</div></div>
        <div class="stat"><div class="stat-head"><div class="label">在售商品</div><div class="icon-badge">${ICONS.bag}</div></div><div class="val green">${Number(s.onSaleCount || 0)} / ${Number(s.productCount || 0)}</div><div class="meta">低库存预警 ${Number(s.lowStockCount || 0)} 个</div></div>
        <div class="stat"><div class="stat-head"><div class="label">待跟进留言</div><div class="icon-badge">${ICONS.chat}</div></div><div class="val">${Number(s.unreadInquiries || 0)}</div><div class="meta">累计咨询 ${Number(s.inquiryCount || 0)} 条</div></div>
      </div>`;
    } else {
      const sf = getStorefront(state.store);
      const privTitle = sf.privilege.title || '特权卡';
      const defaultMarginPct = sf.analyticsDefaults.defaultMarginPct;

      const months = (ov.availableMonths && ov.availableMonths.length) ? ov.availableMonths : [ov.month];
      const monthOptions = months.map(m =>
        `<option value="${esc(m)}" ${m === ov.month ? 'selected' : ''}>${esc(m.replace('-', ' 年 '))} 月</option>`
      ).join('');

      const monthLabel = ov.month ? ov.month.replace('-', ' 年 ') + ' 月' : '当前所选月份';
      const hasActual = ov.actualNetProfit !== null && ov.actualNetProfit !== undefined;
      const actualYuanVal = hasActual ? (Number(ov.actualNetProfit) / 100).toFixed(2) : '';
      const actualBlock = editingProfit
        ? `<div class="bi-metric-head"><span>录入 ${esc(monthLabel)} 真实到手净利（元）</span></div>
           <div class="bi-profit-editor">
             <input id="biProfitInput" type="number" step="0.01" placeholder="正数盈利 / 负数亏损，如 -500.00" value="${esc(actualYuanVal)}" aria-label="${esc(monthLabel)}真实到手净利（元）">
             <button type="button" class="bi-btn-light" data-action="bi-save-profit">保存</button>
             ${hasActual ? '<button type="button" class="bi-btn-glass" data-action="bi-clear-profit">清空</button>' : ''}
             <button type="button" class="bi-btn-glass" data-action="bi-cancel-profit">取消</button>
           </div>
           <div class="bi-metric-sub">作用于当前所选月份（${esc(monthLabel)}），支持输入负数记录亏损</div>`
        : `<div class="bi-metric-head"><span>真实到手净利</span><span class="bi-metric-tag">${hasActual ? '点击修改' : '点击录入'}</span></div>
           <div class="bi-metric-val ${hasActual ? '' : 'pending'}">${hasActual ? ('¥' + esc(yuanComma(ov.actualNetProfit))) : '待录入'}</div>
           <div class="bi-metric-sub">${hasActual ? `已核对入账（${esc(monthLabel)}，支持负数亏损）` : `仅作用于 ${esc(monthLabel)}，支持负数记录亏损`}</div>`;

      const ch = ov.channel || {};
      const promoTotal = Number(ch.campaignRevenue || 0) + Number(ch.passRevenue || 0);
      const wowPct = Number(ov.weekOverWeekPct || 0);
      const wowCls = wowPct > 0 ? 'up' : (wowPct < 0 ? 'down' : 'flat');
      const wowArrow = wowPct > 0 ? '▲' : (wowPct < 0 ? '▼' : '•');
      const wowLabel = `${wowArrow} ${wowPct > 0 ? '+' : ''}${wowPct.toFixed(2)}%`;

      const rep = state.replenishment;
      const urgentRep = rep
        ? Number(rep.outOfStockCount || 0) + Number(rep.urgentCount || 0)
        : Number(s.lowStockCount || 0);
      const lowRep = rep ? Number(rep.lowCount || 0) : 0;

      const topProductsHtml = (ov.topProducts || []).length
        ? `<div class="bi-prod-list">${ov.topProducts.map((p, idx) => `
            <div class="bi-prod-row">
              <div class="bi-prod-rank ${idx < 3 ? 'top' : ''}">${idx + 1}</div>
              ${imgPreview(p.image)}
              <div class="bi-prod-meta">
                <div class="bi-prod-name">${esc(p.productName)}</div>
                <div class="bi-prod-sub">
                  <span>售出 ${Number(p.soldQty || 0)} 件</span>
                  ${Number(p.ratingAvg || 0) > 0 ? `<span>★ ${Number(p.ratingAvg).toFixed(1)}</span>` : ''}
                </div>
              </div>
              <div class="bi-prod-rev">
                <strong>¥${esc(yuanComma(p.revenue))}</strong>
                <span>净利 ¥${esc(yuan(p.profit))}</span>
              </div>
            </div>`).join('')}</div>`
        : '<div class="empty-state">本月暂无热销商品排行</div>';

      root.innerHTML = `
        <section class="bi-hero" aria-label="月度经营记账">
          <div class="bi-hero-top">
            <div class="bi-hero-controls">
              <select id="biMonthSelect" class="bi-month-select" aria-label="选择统计月份">${monthOptions}</select>
              <span class="bi-hero-title">月度经营记账</span>
            </div>
            <span class="bi-sync-pill"><span class="bi-sync-dot"></span>已同步 ${esc(ov.syncedAt || '')}</span>
          </div>
          <div class="bi-hero-main">
            <div>
              <div class="bi-hero-kicker">本月有效营收（元）</div>
              <div class="bi-hero-amount"><span class="sym">¥</span>${esc(yuanComma(ov.monthlyRevenue))}</div>
              <div class="bi-hero-subpills">
                <span class="bi-hero-chip">有效订单 ${Number(ov.monthlyOrderCount || 0)} 笔</span>
                <span class="bi-hero-chip">客单价 ¥${esc(yuan(ov.monthlyAvgOrderValue))}</span>
                <span class="bi-hero-chip">退款 ¥${esc(yuan(ov.monthlyRefundAmount))}（${Number(ov.monthlyRefundRate || 0).toFixed(1)}%）</span>
              </div>
            </div>
            <div class="bi-topcat-badge">
              <div class="bi-topcat-label">本月主力品类</div>
              <div class="bi-topcat-name">${esc(ov.topCategoryName || '暂无销售')}</div>
              <div class="bi-topcat-meta">${ov.topCategoryName ? `¥${esc(yuanComma(ov.topCategoryRevenue))} · 占比 ${Number(ov.topCategorySharePct || 0).toFixed(1)}%` : '成单后自动汇总'}</div>
            </div>
          </div>
          <div class="bi-hero-strip">
            <div class="bi-hero-metric">
              <div class="bi-metric-head">
                <span>预估净利润</span>
                <span class="bi-metric-tag">${ov.profitEstimatedByMargin ? '含参考毛利' : '按进货成本'}</span>
              </div>
              <div class="bi-metric-val">¥${esc(yuanComma(ov.estimatedNetProfit))}</div>
              <div class="bi-metric-sub">${ov.profitEstimatedByMargin ? `部分规格未填成本价，按 ${defaultMarginPct}% 参考毛利估算` : '已按商品进货成本精确核算'}</div>
            </div>
            <div class="bi-hero-metric ${editingProfit ? '' : 'editable'}" ${editingProfit ? '' : 'data-action="bi-edit-profit" role="button" tabindex="0"'}>
              ${actualBlock}
            </div>
            <div class="bi-hero-metric">
              <div class="bi-metric-head">
                <span>营销 &amp; ${esc(privTitle)}营收</span>
                <span class="bi-metric-tag">渠道拆解</span>
              </div>
              <div class="bi-metric-val">¥${esc(yuanComma(promoTotal))}</div>
              <div class="bi-metric-sub">常规 ¥${esc(yuan(ch.standardRevenue))} · 活动 ¥${esc(yuan(ch.campaignRevenue))} · 卡 ¥${esc(yuan(ch.passRevenue))}</div>
            </div>
          </div>
        </section>

        <div class="bi-today-grid">
          <div class="bi-today-card">
            <div class="bi-today-label">今日有效营收</div>
            <div class="bi-today-val emerald">¥${esc(yuanComma(ov.todayRevenue))}</div>
            <div class="bi-today-meta">今日成交 ${Number(ov.todayOrders || 0)} 笔</div>
          </div>
          <div class="bi-today-card">
            <div class="bi-today-label">今日${esc(ov.topCategoryName || '主力品类')}</div>
            <div class="bi-today-val orange">¥${esc(yuanComma(ov.todayTopCategoryRevenue))}</div>
            <div class="bi-today-meta">占今日商品营收 ${Number(ov.todayTopCategoryShare || 0).toFixed(1)}%</div>
          </div>
          <div class="bi-today-card">
            <div class="bi-today-label">今日预估净利</div>
            <div class="bi-today-val">¥${esc(yuanComma(ov.todayEstimatedProfit))}</div>
            <div class="bi-today-meta">实时按订单成本核算</div>
          </div>
        </div>

        <div class="bi-charts-grid">
          <div class="card">
            <div class="card-title">
              <span>周度环比 &amp; 近 4 周日均分布</span>
              <span class="bi-delta ${wowCls}">${esc(wowLabel)}</span>
            </div>
            <div class="bi-wow-banner">
              <div class="bi-wow-nums">
                <div class="bi-wow-pair">
                  <span>本周至今营收</span>
                  <strong>¥${esc(yuanComma(ov.thisWeekRevenue))}</strong>
                </div>
                <div class="bi-wow-pair">
                  <span>上周整周营收</span>
                  <strong>¥${esc(yuanComma(ov.lastWeekRevenue))}</strong>
                </div>
              </div>
              <span style="font-size:12px;color:var(--muted)">周一至周日 CST 统计</span>
            </div>
            ${renderWeekdayBars(ov.weeklyAvgBars, ov.troughDayLabel, ov.troughDayAvg)}
          </div>
          <div class="card">
            <div class="card-title">
              <span>最近 8 周营收趋势</span>
              <span class="pill pill-green">按自然周</span>
            </div>
            ${renderWeeklyTrend(ov.eightWeekTrend, ov.weekOverWeekPct)}
          </div>
        </div>

        <div class="bi-insights-grid">
          <div class="card">
            <div class="card-title">
              <span>本月品类销售占比</span>
              <span class="pill pill-gray">${(ov.categoryShares || []).length} 个品类</span>
            </div>
            ${renderCategoryBars(ov.categoryShares)}
          </div>
          <div class="card">
            <div class="card-title">
              <span>本月热销商品 Top 6</span>
              <button type="button" class="btn-ghost btn-sm" data-action="switch-tab" data-tab="products">商品管理</button>
            </div>
            ${topProductsHtml}
          </div>
        </div>

        <div class="stats">
          <div class="stat stat-clickable" data-action="switch-tab" data-tab="orders" tabindex="0">
            <div class="stat-head"><div class="label">待发货订单</div><div class="icon-badge orange">${ICONS.truck}</div></div>
            <div class="val ${Number(ov.pendingShip || 0) > 0 ? 'orange' : ''}">${Number(ov.pendingShip || 0)}</div>
            <div class="meta ${Number(ov.refundCount || 0) > 0 ? 'meta-alert' : ''}">售后待审 ${Number(ov.refundCount || 0)} 笔</div>
          </div>
          <div class="stat stat-clickable" data-action="switch-tab" data-tab="replenishment" tabindex="0">
            <div class="stat-head"><div class="label">缺货与紧急补货</div><div class="icon-badge danger">${ICONS.bag}</div></div>
            <div class="val ${urgentRep > 0 ? 'danger' : 'green'}">${urgentRep}</div>
            <div class="meta ${lowRep > 0 ? 'meta-warn' : ''}">库存不足 ${lowRep} 款 · 点击进入补货清单</div>
          </div>
          <div class="stat stat-clickable" data-action="switch-tab" data-tab="reviews" tabindex="0">
            <div class="stat-head"><div class="label">待回复商品评价</div><div class="icon-badge">${ICONS.star}</div></div>
            <div class="val">${Number(ov.pendingReplyReviews || 0)}</div>
            <div class="meta">全店好评率 ${Number(ov.positiveReviewRate || 0).toFixed(1)}%</div>
          </div>
          <div class="stat stat-clickable" data-action="switch-tab" data-tab="inquiries" tabindex="0">
            <div class="stat-head"><div class="label">待跟进留言</div><div class="icon-badge">${ICONS.chat}</div></div>
            <div class="val">${Number(ov.unreadInquiries || 0)}</div>
            <div class="meta">累计注册客户 ${Number(ov.userCount || 0)} 人</div>
          </div>
        </div>
      `;

      if (editingProfit) {
        const inp = document.getElementById('biProfitInput');
        if (inp) {
          inp.focus();
          inp.select();
        }
      }
    }
  }

  const recentEl = document.getElementById('recentOrders');
  if (recentEl) {
    const recent = (state.orders || []).slice(0, 6);
    recentEl.innerHTML = recent.length
      ? `<table class="responsive-table recent-orders-table"><thead><tr><th>订单号</th><th>商品</th><th>金额</th><th>状态</th><th>时间</th></tr></thead><tbody>` +
        recent.map(o => {
          const [lbl, cls] = STATUS_MAP[o.status] || [o.status, 'pill-gray'];
          const items = (o.items || []).map(i => `${esc(i.name)}(${esc(i.label)})×${Number(i.qty || 0)}`).join('、');
          return `<tr><td data-label="订单号"><code>${esc(shortOrderId(o.id))}</code></td><td class="cell-full" data-label="商品">${items}</td><td class="price" data-label="金额">¥${yuan(o.total)}</td><td data-label="状态"><span class="pill ${esc(cls)}">${esc(lbl)}</span></td><td data-label="时间" style="color:var(--muted);font-size:12.5px">${esc((o.createdAt || '').slice(0, 16).replace('T', ' '))}</td></tr>`;
        }).join('') + `</tbody></table>`
      : '<div class="empty-state">暂无订单</div>';
  }
}

export function handleOverviewAction(act) {
  switch (act) {
    case 'bi-edit-profit':
      editingProfit = true;
      renderOverview();
      return true;
    case 'bi-cancel-profit':
      editingProfit = false;
      renderOverview();
      return true;
    case 'bi-save-profit':
      submitActualProfit(false);
      return true;
    case 'bi-clear-profit':
      submitActualProfit(true);
      return true;
    default:
      return false;
  }
}
