import { esc, yuan, yuanComma } from '../utils.js';

const BASE_PALETTE = ['#d97706', '#2563eb', '#9333ea', '#059669', '#e11d48', '#0891b2'];

function getChartColors() {
  const styles = typeof window !== 'undefined' && window.getComputedStyle
    ? window.getComputedStyle(document.documentElement)
    : null;
  const read = (prop, fallback) => {
    const val = styles ? styles.getPropertyValue(prop).trim() : '';
    return val || fallback;
  };
  const primary = read('--chart-primary', read('--brand-primary', '#1668dc'));
  const accent = read('--chart-accent', read('--brand-accent', '#ff5d22'));
  const palette = [primary, accent];
  for (const c of BASE_PALETTE) {
    if (!palette.some(p => p.toLowerCase() === c.toLowerCase())) {
      palette.push(c);
    }
  }
  return { primary, accent, palette };
}

function compactYuan(cents) {
  const v = Number(cents || 0) / 100;
  if (v >= 10000) return '¥' + (v / 10000).toFixed(1) + '万';
  if (v >= 1000) return '¥' + Math.round(v);
  return '¥' + v.toFixed(v % 1 === 0 ? 0 : 1);
}

export function renderWeekdayBars(bars = [], troughLabel = '', troughAvg = 0) {
  const list = Array.isArray(bars) ? bars : [];
  if (!list.length) {
    return '<div class="empty-state">暂无近 4 周销售分布数据</div>';
  }
  const hasAny = list.some(b => Number(b.avgRevenue || 0) > 0);
  const callout = hasAny && troughLabel
    ? `<div class="bi-trough-callout">
         <span>低谷日预警：<strong>${esc(troughLabel)}</strong> 日均仅 ¥${esc(yuanComma(troughAvg))}</span>
         <span>建议${esc(troughLabel)}推送限时抢购或满减券拉动复购</span>
       </div>`
    : `<div class="bi-trough-callout" style="background:var(--surface-subtle);color:var(--muted)">
         <span>近 4 周暂无有效订单记录，成单后将自动识别低谷日与高峰日</span>
       </div>`;

  const cols = list.map(b => {
    const avg = Number(b.avgRevenue || 0);
    const ratio = Math.max(0, Math.min(1, Number(b.ratio || 0)));
    const pct = avg > 0 ? Math.max(8, Math.round(ratio * 100)) : 5;
    const cls = b.isTrough ? 'is-trough' : (b.isPeak ? 'is-peak' : '');
    const tag = b.isTrough
      ? '<span class="bi-wbar-tag trough">低谷</span>'
      : (b.isPeak ? '<span class="bi-wbar-tag peak">高峰</span>' : '<span class="bi-wbar-tag empty">-</span>');
    return `<div class="bi-wbar-col ${cls}" title="周${esc(b.label)} 日均 ¥${esc(yuan(avg))}">
      ${tag}
      <div class="bi-wbar-val">${avg > 0 ? esc(compactYuan(avg)) : '¥0'}</div>
      <div class="bi-wbar-track">
        <div class="bi-wbar-fill" style="height:${pct}%"></div>
      </div>
      <div class="bi-wbar-lbl">周${esc(b.label)}</div>
    </div>`;
  }).join('');

  return `${callout}<div class="bi-weekday-chart" role="img" aria-label="近4周周一至周日日均营收柱状图">${cols}</div>`;
}

export function renderWeeklyTrend(points = [], wowPct = 0) {
  const list = Array.isArray(points) ? points : [];
  if (!list.length) {
    return '<div class="empty-state">暂无近 8 周趋势数据</div>';
  }

  const width = 560;
  const height = 210;
  const padL = 48;
  const padR = 22;
  const padT = 26;
  const padB = 34;
  const plotW = width - padL - padR;
  const plotH = height - padT - padB;

  const maxRev = Math.max(100, ...list.map(p => Number(p.revenue || 0)));
  const stepX = list.length > 1 ? plotW / (list.length - 1) : 0;

  const coords = list.map((p, i) => {
    const rev = Number(p.revenue || 0);
    const x = padL + i * stepX;
    const y = padT + plotH - (rev / maxRev) * plotH;
    return { x, y, rev, point: p };
  });

  const gridLines = [0, 0.5, 1].map(frac => {
    const y = padT + plotH * (1 - frac);
    const label = compactYuan(Math.round(maxRev * frac));
    return `<line class="bi-trend-grid" x1="${padL}" y1="${y.toFixed(1)}" x2="${width - padR}" y2="${y.toFixed(1)}"/>
      <text class="bi-trend-axis-txt" x="${padL - 8}" y="${(y + 3.5).toFixed(1)}" text-anchor="end">${esc(label)}</text>`;
  }).join('');

  const linePts = coords.map(c => `${c.x.toFixed(1)},${c.y.toFixed(1)}`).join(' ');
  const areaPath = coords.length
    ? `M ${coords[0].x.toFixed(1)} ${(padT + plotH).toFixed(1)} ` +
      coords.map(c => `L ${c.x.toFixed(1)} ${c.y.toFixed(1)}`).join(' ') +
      ` L ${coords[coords.length - 1].x.toFixed(1)} ${(padT + plotH).toFixed(1)} Z`
    : '';

  const { primary, accent } = getChartColors();

  const nodes = coords.map((c, idx) => {
    const isLast = idx === coords.length - 1;
    const fill = isLast ? accent : primary;
    const r = isLast ? 5.2 : 3.8;
    const valLbl = c.rev > 0 ? compactYuan(c.rev) : '';
    return `<g>
      <circle cx="${c.x.toFixed(1)}" cy="${c.y.toFixed(1)}" r="${r}" fill="${fill}" stroke="#ffffff" stroke-width="2">
        <title>${esc(c.point.startDate)} ~ ${esc(c.point.endDate)}: ¥${esc(yuan(c.rev))} (${Number(c.point.orderCount || 0)}笔)</title>
      </circle>
      ${valLbl ? `<text class="bi-trend-val-txt" x="${c.x.toFixed(1)}" y="${Math.max(13, c.y - 9).toFixed(1)}" text-anchor="middle">${esc(valLbl)}</text>` : ''}
      <text class="bi-trend-axis-txt" x="${c.x.toFixed(1)}" y="${height - 10}" text-anchor="middle">${esc(c.point.weekLabel)}</text>
    </g>`;
  }).join('');

  const totalRev = list.reduce((s, p) => s + Number(p.revenue || 0), 0);
  const totalOrders = list.reduce((s, p) => s + Number(p.orderCount || 0), 0);
  const totalProfit = list.reduce((s, p) => s + Number(p.profit || 0), 0);
  const wowText = Number(wowPct || 0) > 0
    ? `+${Number(wowPct).toFixed(2)}%`
    : `${Number(wowPct || 0).toFixed(2)}%`;

  return `<div class="bi-svg-wrap">
      <svg class="bi-trend-svg" viewBox="0 0 ${width} ${height}" preserveAspectRatio="xMidYMid meet" role="img" aria-label="最近8周营收趋势图">
        <defs>
          <linearGradient id="biTrendGrad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="${esc(primary)}" stop-opacity="0.32"/>
            <stop offset="100%" stop-color="${esc(primary)}" stop-opacity="0.02"/>
          </linearGradient>
        </defs>
        ${gridLines}
        ${areaPath ? `<path d="${areaPath}" fill="url(#biTrendGrad)"/>` : ''}
        ${linePts ? `<polyline points="${linePts}" fill="none" stroke="${esc(primary)}" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"/>` : ''}
        ${nodes}
      </svg>
    </div>
    <div class="bi-trend-footer">
      <div class="bi-trend-stat"><span>8周累计营收</span><strong>¥${esc(yuanComma(totalRev))}</strong></div>
      <div class="bi-trend-stat"><span>8周有效订单</span><strong>${totalOrders} 笔</strong></div>
      <div class="bi-trend-stat"><span>8周预估净利 · 环比 ${esc(wowText)}</span><strong style="color:var(--green)">¥${esc(yuanComma(totalProfit))}</strong></div>
    </div>`;
}

export function renderCategoryBars(shares = []) {
  const list = Array.isArray(shares) ? shares : [];
  if (!list.length) {
    return '<div class="empty-state">本月暂无品类销售数据</div>';
  }
  const { palette } = getChartColors();
  return `<div class="bi-cat-list">${list.map((c, idx) => {
    const color = palette[idx % palette.length];
    const pct = Math.max(0, Math.min(100, Number(c.sharePct || 0)));
    return `<div class="bi-cat-row">
      <div class="bi-cat-head">
        <span class="bi-cat-name"><span class="bi-cat-dot" style="background:${esc(color)}"></span>${esc(c.categoryName || c.categoryId)}</span>
        <span class="bi-cat-nums"><strong>¥${esc(yuanComma(c.revenue))}</strong>${Number(c.orderQty || 0)} 件 · ${pct.toFixed(1)}%</span>
      </div>
      <div class="bi-cat-track">
        <div class="bi-cat-fill" style="width:${Math.max(pct, 2)}%;background:${esc(color)}"></div>
      </div>
    </div>`;
  }).join('')}</div>`;
}
