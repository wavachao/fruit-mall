import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import { esc, yuan, yuanComma, imgPreview, toast, getStorefront } from '../utils.js';

let eventsBound = false;
let restockingSku = '';

const ALERT_META = {
  out: { label: '缺货', pillCls: 'pill-red', cardCls: 'lvl-out' },
  urgent: { label: '紧急', pillCls: 'pill-orange', cardCls: 'lvl-urgent' },
  low: { label: '不足', pillCls: 'pill-amber', cardCls: 'lvl-low' },
  healthy: { label: '充足', pillCls: 'pill-green', cardCls: 'lvl-healthy' }
};

function ensureEventsBound() {
  if (eventsBound) return;
  eventsBound = true;
  document.addEventListener('change', e => {
    const el = e.target;
    if (!el) return;
    if (el.id === 'repSortSelect') {
      state.replenishSort = el.value || 'days';
      loadReplenishment(false);
    } else if (el.id === 'repDaysSelect') {
      state.replenishDays = Number(el.value || getStorefront(state.store).analyticsDefaults.defaultSafetyDays);
      state.replenishDaysManual = true;
      loadReplenishment(false);
    }
  });
  document.addEventListener('input', e => {
    const el = e.target;
    if (!el || !el.matches?.('input[data-restock-input]')) return;
    const card = el.closest('.rep-card');
    const preview = card?.querySelector('.rep-stock-preview');
    if (!preview) return;
    const cur = Number(el.dataset.curStock || 0);
    const add = Math.round(Number(el.value));
    if (Number.isFinite(add) && add > 0) {
      preview.innerHTML = `现 ${cur} → 补后 <strong>${cur + add}</strong> 件`;
    } else {
      preview.innerHTML = `现 ${cur} 件`;
    }
  });
}

export async function loadReplenishment(manual = false) {
  const defaultDays = getStorefront(state.store).analyticsDefaults.defaultSafetyDays;
  if (!state.replenishDaysManual) {
    state.replenishDays = defaultDays;
  }
  const params = new URLSearchParams();
  if (state.replenishFilter && state.replenishFilter !== 'all') {
    params.set('filter', state.replenishFilter);
  }
  if (state.replenishSort) {
    params.set('sort', state.replenishSort);
  }
  params.set('days', String(state.replenishDays || defaultDays));

  try {
    const data = await api('/admin/analytics/replenishment?' + params.toString());
    state.replenishment = data;
    renderReplenishment();
    appHooks.updateSidebarBadges();
    if (manual) toast('补货预测已更新', 'info');
    return data;
  } catch (e) {
    if (manual) toast(e.message, 'error');
    throw e;
  }
}

function countdownText(item) {
  if (item.alertLevel === 'out' || Number(item.currentStock || 0) <= 0) {
    return { left: '当前已断货，请尽快采购补货', right: '立即补货' };
  }
  const days = Number(item.daysUntilStockout || 0);
  if (days >= 999) {
    return item.alertLevel === 'healthy'
      ? { left: '近 180 天暂无动销，库存平稳', right: '库存充足' }
      : { left: '低库存预警（暂无近期动销）', right: `余 ${Number(item.currentStock || 0)} 件` };
  }
  if (item.alertLevel === 'urgent' || item.alertLevel === 'low') {
    return { left: '按近 30 天动销测算', right: `预计断货 ${days} 天后` };
  }
  return { left: '按当前动销节奏可维持', right: `约 ${days} 天` };
}

export function renderReplenishment() {
  ensureEventsBound();
  const root = document.getElementById('replenishmentRoot');
  if (!root) return;

  const sf = getStorefront(state.store);
  const defaultDays = sf.analyticsDefaults.defaultSafetyDays;
  const subEl = document.getElementById('replenishSub');
  if (subEl) {
    subEl.textContent = `基于历史动销速度与安全库存天数（默认 ${defaultDays} 天）自动预测断货天数与补货资金`;
  }

  const rep = state.replenishment;
  if (!rep) {
    root.innerHTML = '<div class="card"><div class="empty-state">正在加载智能补货清单…</div></div>';
    return;
  }

  const targetDays = Number(rep.targetDays || state.replenishDays || defaultDays);
  const daysLabel = `补足 ${targetDays} 天库存`;
  const dayChoices = Array.from(new Set([7, 15, 30, defaultDays, targetDays])).filter(d => d > 0).sort((a, b) => a - b);
  const dayOptionsHtml = dayChoices.map(d => {
    const suffix = d === defaultDays ? '（店铺默认）' : (d === 15 ? '（半月）' : (d === 30 ? '（整月）' : ''));
    return `<option value="${d}" ${targetDays === d ? 'selected' : ''}>补货周期：${d} 天${suffix}</option>`;
  }).join('');
  const totalCount = Number(rep.outOfStockCount || 0) + Number(rep.urgentCount || 0) + Number(rep.lowCount || 0) + Number(rep.healthyCount || 0);
  const actionableCount = Number(rep.outOfStockCount || 0) + Number(rep.urgentCount || 0) + Number(rep.lowCount || 0);
  const curFilter = state.replenishFilter || 'all';
  const curSort = state.replenishSort || 'days';
  const items = Array.isArray(rep.items) ? rep.items : [];

  const cardsHtml = items.length
    ? `<div class="rep-grid">${items.map(item => {
        const meta = ALERT_META[item.alertLevel] || ALERT_META.healthy;
        const cd = countdownText(item);
        const curStock = Number(item.currentStock || 0);
        const suggested = Number(item.suggestedRestock || 0);
        const defaultAdd = suggested > 0 ? suggested : 10;
        const isBusy = restockingSku === item.skuId;
        return `<article class="rep-card ${meta.cardCls}">
          <div class="rep-card-body">
            <div class="rep-card-head">
              ${imgPreview(item.productImage)}
              <div class="rep-card-info">
                <div class="rep-card-title-row">
                  <div class="rep-card-name" title="${esc(item.productName)}">${esc(item.productName)}</div>
                  <span class="pill ${meta.pillCls}">${esc(meta.label)}</span>
                </div>
                <div class="rep-card-sku">
                  <span>规格：${esc(item.skuLabel)}</span>
                  <span>·</span>
                  <span>${esc(item.categoryName || item.category)}</span>
                  <span>·</span>
                  <span>售价 ¥${esc(yuan(item.price))}</span>
                </div>
              </div>
            </div>
            <div class="rep-countdown">
              <span>${esc(cd.left)}</span>
              <span class="rep-countdown-big">${esc(cd.right)}</span>
            </div>
            <div class="rep-metrics-4">
              <div class="rep-metric-box">
                <span>当前库存</span>
                <strong class="${Number(item.currentStock || 0) <= 5 ? 'danger' : ''}">${Number(item.currentStock || 0)} 件</strong>
              </div>
              <div class="rep-metric-box">
                <span>月均销量</span>
                <strong>${Number(item.monthlyAvgSales || 0).toFixed(1)} 件</strong>
              </div>
              <div class="rep-metric-box">
                <span>180天累计</span>
                <strong>${Number(item.cumulative180Sales || 0)} 件</strong>
              </div>
              <div class="rep-metric-box">
                <span>进货单价${item.costEstimated ? '(估)' : ''}</span>
                <strong>¥${esc(yuan(item.costPrice))}</strong>
              </div>
            </div>
          </div>
          <div class="rep-card-foot">
            <div class="rep-foot-summary">
              <span>建议补货 <strong>${suggested} 件</strong></span>
              <span>补货金额 <strong>¥${esc(yuanComma(item.restockCost))}</strong></span>
            </div>
            <div class="rep-foot-actions">
              <span class="rep-stock-preview" title="当前库存 → 补货入库后总库存">现 ${curStock} → 补后 <strong>${curStock + defaultAdd}</strong> 件</span>
              <input class="rep-qty-input" type="number" min="1" max="99999" value="${defaultAdd}" data-restock-input="${esc(item.skuId)}" data-cur-stock="${curStock}" aria-label="补货数量">
              <button type="button" class="rep-restock-btn" data-action="rep-quick-restock" data-sku="${esc(item.skuId)}" data-name="${esc(item.productName + ' ' + item.skuLabel)}" ${isBusy ? 'disabled' : ''}>
                ${isBusy ? '入库中…' : '一键补货'}
              </button>
            </div>
          </div>
        </article>`;
      }).join('')}</div>`
    : `<div class="card"><div class="empty-state">当前筛选条件下暂无需要补货的商品规格</div></div>`;

  root.innerHTML = `
    <div class="rep-summary-grid">
      <div class="rep-summary-card">
        <div class="rep-summary-label">${esc(daysLabel)}</div>
        <div class="rep-summary-val emerald">${Number(rep.halfMonthNeedQty || 0)} 件</div>
        <div class="rep-summary-sub">覆盖全部在售商品 ${totalCount} 个规格</div>
      </div>
      <div class="rep-summary-card accent-orange">
        <div class="rep-summary-label">建议补货总量</div>
        <div class="rep-summary-val orange">${Number(rep.suggestedRestockQty || 0)} 件</div>
        <div class="rep-summary-sub">含安全库存缓冲系数（1.2×）</div>
      </div>
      <div class="rep-summary-card accent-amber">
        <div class="rep-summary-label">预计补货资金</div>
        <div class="rep-summary-val">¥${esc(yuanComma(rep.restockBudget))}</div>
        <div class="rep-summary-sub">缺货 ${Number(rep.outOfStockCount || 0)} · 紧急 ${Number(rep.urgentCount || 0)} · 不足 ${Number(rep.lowCount || 0)}</div>
      </div>
    </div>

    <div class="rep-toolbar">
      <div class="rep-pills" role="tablist" aria-label="按预警级别筛选">
        <button type="button" class="rep-pill pill-out ${curFilter === 'out' ? 'active' : ''}" data-action="rep-filter" data-val="out">
          缺货 <span class="cnt">${Number(rep.outOfStockCount || 0)}</span>
        </button>
        <button type="button" class="rep-pill pill-urgent ${curFilter === 'urgent' ? 'active' : ''}" data-action="rep-filter" data-val="urgent">
          紧急 <span class="cnt">${Number(rep.urgentCount || 0)}</span>
        </button>
        <button type="button" class="rep-pill pill-low ${curFilter === 'low' ? 'active' : ''}" data-action="rep-filter" data-val="low">
          不足 <span class="cnt">${Number(rep.lowCount || 0)}</span>
        </button>
        <button type="button" class="rep-pill ${curFilter === 'actionable' ? 'active' : ''}" data-action="rep-filter" data-val="actionable">
          需补货 <span class="cnt">${actionableCount}</span>
        </button>
        <button type="button" class="rep-pill ${curFilter === 'all' ? 'active' : ''}" data-action="rep-filter" data-val="all">
          全部 <span class="cnt">${totalCount}</span>
        </button>
      </div>
      <div class="rep-controls">
        <select id="repDaysSelect" aria-label="安全库存覆盖天数">
          ${dayOptionsHtml}
        </select>
        <select id="repSortSelect" aria-label="补货排序方式">
          <option value="days" ${curSort === 'days' ? 'selected' : ''}>按断货紧急度排序</option>
          <option value="sales" ${curSort === 'sales' ? 'selected' : ''}>按月均销量从高到低</option>
          <option value="cost" ${curSort === 'cost' ? 'selected' : ''}>按补货金额从高到低</option>
          <option value="stock" ${curSort === 'stock' ? 'selected' : ''}>按当前库存从低到高</option>
        </select>
      </div>
    </div>

    ${cardsHtml}
  `;
}

async function doQuickRestock(btn) {
  const skuId = btn.dataset.sku;
  const label = btn.dataset.name || skuId;
  if (!skuId || restockingSku) return;

  const card = btn.closest('.rep-card');
  const inp = card ? card.querySelector('input[data-restock-input]') : null;
  const addQty = Math.round(Number(inp ? inp.value : 0));
  if (!Number.isFinite(addQty) || addQty < 1 || addQty > 99999) {
    toast('请输入 1–99999 的有效补货件数', 'error');
    if (inp) inp.focus();
    return;
  }

  restockingSku = skuId;
  renderReplenishment();
  try {
    const res = await api('/admin/analytics/restock', 'POST', { skuId, addQty });
    toast(`已为「${label}」入库 +${addQty} 件（现库存 ${res.stock} 件）`, 'success');
    const [products, stats] = await Promise.all([
      api('/admin/products'),
      api('/admin/stats')
    ]);
    state.products = products;
    state.stats = stats;
    await loadReplenishment(false);
    appHooks.renderAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    restockingSku = '';
    renderReplenishment();
  }
}

export function handleReplenishmentAction(act, btn) {
  switch (act) {
    case 'rep-filter':
      state.replenishFilter = btn.dataset.val || 'all';
      loadReplenishment(false);
      return true;
    case 'rep-quick-restock':
      doQuickRestock(btn);
      return true;
    default:
      return false;
  }
}
