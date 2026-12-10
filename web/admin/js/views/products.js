import { api, resolveImgUrl } from '../api.js';
import { state, appHooks } from '../store.js';
import {
  ICONS, toast, yuan, esc,
  isImageUrl, findPreset, imgPreview,
  getPresetsForIndustry, getStorefront,
  openModal, closeModal, askConfirm
} from '../utils.js';
import { uploadSingleFile } from '../components/uploader.js';

const MAX_GALLERY = 9;

let productGallery = [];
let uploadingCount = 0;
let catUploading = false;
let eventsBound = false;

export function getGalleryState() {
  return { productGallery, uploadingCount };
}

export function setGallery(next) {
  productGallery = next;
}

export function switchProdSubTab(sub) {
  document.getElementById('subtabProdBtn')?.classList.toggle('active', sub === 'products');
  document.getElementById('subtabCatBtn')?.classList.toggle('active', sub === 'categories');
  document.getElementById('subpanel-products')?.classList.toggle('hidden', sub !== 'products');
  document.getElementById('subpanel-categories')?.classList.toggle('hidden', sub !== 'categories');
}

export function renderCategorySelects() {
  const filter = document.getElementById('prodCatFilter');
  const prev = filter.value;
  filter.innerHTML = '<option value="">全部分类</option>' + state.categories.map(c => `<option value="${esc(c.id)}">${esc(c.name)}</option>`).join('');
  filter.value = prev;
  document.getElementById('pmCategory').innerHTML = state.categories.map(c => `<option value="${esc(c.id)}">${esc(c.name)}</option>`).join('');
}

const DEFAULT_SPEC_LABELS = ['净含量', '保质期', '储存方式', '品牌', '产地'];

export function renderProducts() {
  const sf = getStorefront(state.store);
  const lowThreshold = sf.analyticsDefaults.lowStockThreshold;
  const originLabel = sf.terminology.originLabel || '品牌/产地';

  const searchInp = document.getElementById('prodSearch');
  if (searchInp) searchInp.placeholder = `搜索商品名 / ${originLabel} / 标签…`;
  const lowOpt = document.querySelector('#prodStatusFilter option[value="low"]');
  if (lowOpt) lowOpt.textContent = `低库存 (≤${lowThreshold})`;

  const q = (searchInp?.value || '').trim().toLowerCase();
  const cat = document.getElementById('prodCatFilter').value;
  const status = document.getElementById('prodStatusFilter').value;
  const catName = id => (state.categories.find(c => c.id === id) || {}).name || id;
  const list = state.products.filter(p => {
    if (cat && p.category !== cat) return false;
    if (q && !((p.name || '') + (p.origin || '') + (p.tag || '')).toLowerCase().includes(q)) return false;
    const skuList = p.skus || [];
    const totalStock = skuList.reduce((n, s) => n + Number(s.stock || 0), 0);
    const hasLowSku = skuList.some(s => Number(s.stock || 0) <= lowThreshold);
    if (status === 'on') return !!p.onSale;
    if (status === 'off') return !p.onSale;
    if (status === 'out') return totalStock <= 0;
    if (status === 'low') return totalStock <= lowThreshold || hasLowSku;
    return true;
  });
  const hasFilter = !!(q || cat || status);
  const emptyHtml = `<tr class="empty-row"><td colspan="7"><div class="empty-state">
    <div>${hasFilter ? '当前筛选条件下没有符合的商品' : '还没有任何商品，立即上架第一款商品吧'}</div>
    <div class="row" style="justify-content:center;margin-top:4px">
      ${hasFilter ? '<button type="button" class="btn-ghost btn-sm" data-action="reset-product-filters">重置筛选</button>' : ''}
      <button type="button" class="btn-primary btn-sm" data-action="open-product-modal">上架新商品</button>
    </div>
  </div></td></tr>`;
  document.getElementById('productTable').innerHTML = list.map(p => {
    const skuList = p.skus || [];
    const skus = skuList.map(s => {
      const st = Number(s.stock || 0);
      const badge = st <= 0
        ? '<span class="pill pill-red pill-xs">售罄</span>'
        : (st <= lowThreshold ? '<span class="pill pill-amber pill-xs">低库存</span>' : '');
      const stockColor = st <= 0 ? 'var(--danger-ink)' : (st <= lowThreshold ? 'var(--amber-ink)' : 'var(--muted)');
      return `<div class="prod-sku-line"><span>${esc(s.label)}</span> <b class="price">¥${yuan(s.price)}</b> <span style="color:${stockColor}">(${st}件)</span>${badge}</div>`;
    }).join('');
    const totalStock = skuList.reduce((n, s) => n + Number(s.stock || 0), 0);
    const hasLowSku = skuList.some(s => Number(s.stock || 0) <= lowThreshold);
    let stockCell;
    if (totalStock <= 0) {
      stockCell = '<div class="row" style="gap:6px"><span style="font-weight:700;color:var(--danger-ink)">0</span><span class="pill pill-red">已售罄</span></div>';
    } else if (totalStock <= lowThreshold || hasLowSku) {
      stockCell = `<div class="row" style="gap:6px"><span style="font-weight:700;color:var(--amber-ink)">${totalStock}</span><span class="pill pill-amber">低库存</span></div>`;
    } else {
      stockCell = `<span>${totalStock}</span>`;
    }
    const imgCount = Array.isArray(p.images) && p.images.length > 1 ? ` <span class="pill pill-gray">${p.images.length}图</span>` : '';
    const subText = [p.origin || '', p.tag || ''].filter(Boolean).join(' · ');
    return `<tr>
      <td class="cell-primary" data-label="商品"><div class="prod-cell-head">${imgPreview(p.image)}<div class="prod-cell-info"><div class="prod-cell-title"><b>${esc(p.name)}</b> ${p.selfOperated ? '<span class="pill pill-orange">自营</span>' : ''} ${p.featured ? '<span class="pill pill-green">精选</span>' : ''}${imgCount}</div>${subText ? `<div class="prod-cell-sub">${esc(subText)}</div>` : ''}</div></div></td>
      <td class="cell-cat" data-label="分类"><span class="pill pill-gray prod-cat-pill">${esc(catName(p.category))}</span></td>
      <td class="cell-skus cell-full" data-label="规格与价格">${skus}</td>
      <td class="cell-stock" data-label="总库存">${stockCell}</td>
      <td class="cell-sold" data-label="销量">${Number(p.sold || 0)}</td>
      <td class="cell-status" data-label="状态"><span class="pill ${p.onSale ? 'pill-green' : 'pill-gray'}">${p.onSale ? '在售' : '已下架'}</span></td>
      <td class="cell-actions" data-label="操作"><div class="row table-actions" style="gap:6px">
        <button type="button" class="btn-ghost btn-sm" data-action="edit-product" data-id="${esc(p.id)}">编辑</button>
        <button type="button" class="btn-ghost btn-sm" data-action="toggle-sale" data-id="${esc(p.id)}">${p.onSale ? '下架' : '上架'}</button>
        <button type="button" class="btn-danger btn-sm" data-action="delete-product" data-id="${esc(p.id)}">删除</button>
      </div></td>
    </tr>`;
  }).join('') || emptyHtml;
}

export function renderCategories() {
  const countMap = {};
  (state.products || []).forEach(p => { countMap[p.category] = (countMap[p.category] || 0) + 1; });
  document.getElementById('categoryTable').innerHTML = (state.categories || []).map(c => `
    <tr>
      <td class="cell-primary" data-label="分类"><div class="prod-cell-head">${imgPreview(c.image)}<div class="prod-cell-info"><div class="prod-cell-title"><b>${esc(c.name)}</b></div></div></div></td>
      <td data-label="分类 ID"><code>${esc(c.id)}</code></td>
      <td data-label="商品数">${countMap[c.id] || 0} 件</td>
      <td data-label="自营属性"><span class="pill ${c.selfOperated ? 'pill-green' : 'pill-gray'}">${c.selfOperated ? '自营核心' : '常规分类'}</span></td>
      <td data-label="排序">${Number(c.sortOrder || 0)}</td>
      <td class="cell-actions" data-label="操作"><div class="row table-actions" style="gap:6px">
        <button type="button" class="btn-ghost btn-sm" data-action="edit-category" data-id="${esc(c.id)}">编辑</button>
        <button type="button" class="btn-danger btn-sm" data-action="delete-category" data-id="${esc(c.id)}">删除</button>
      </div></td>
    </tr>
  `).join('') || `<tr class="empty-row"><td colspan="6"><div class="empty-state">
    <div>暂无商品分类</div>
    <button type="button" class="btn-primary btn-sm" data-action="open-category-modal">新增分类</button>
  </div></td></tr>`;
}

/* === Multi-Image Gallery Workbench === */
export function syncCoverPreview() {
  const cover = (productGallery[0] || document.getElementById('pmImage').value || '').trim();
  const imgEl = document.getElementById('pmCoverPreview');
  const fbEl = document.getElementById('pmCoverFallback');
  if (!cover) {
    imgEl.classList.add('hidden');
    imgEl.removeAttribute('src');
    fbEl.classList.remove('hidden');
    fbEl.innerHTML = `${ICONS.image}<span>暂无封面图</span>`;
    return;
  }
  if (isImageUrl(cover)) {
    fbEl.classList.add('hidden');
    imgEl.classList.remove('hidden');
    imgEl.src = resolveImgUrl(cover);
  } else {
    imgEl.classList.add('hidden');
    imgEl.removeAttribute('src');
    const p = findPreset(cover);
    fbEl.classList.remove('hidden');
    if (p) {
      fbEl.innerHTML = `<div style="width:44px;height:44px;border-radius:12px;display:grid;place-items:center;font-weight:800;font-size:15px;background:${p[2]}24;color:${p[2]};border:1px solid ${p[2]}55">${esc(p[1])}</div><span>内置图：${esc(p[1])}</span>`;
    } else {
      fbEl.innerHTML = `${ICONS.image}<span>${esc(cover)}</span>`;
    }
  }
}

export function renderGalleryStrip() {
  const strip = document.getElementById('pmGallery');
  if (!productGallery.length) {
    strip.innerHTML = '';
    return;
  }
  strip.innerHTML = productGallery.map((img, idx) => {
    let mediaHtml;
    if (isImageUrl(img)) {
      mediaHtml = `<img src="${esc(resolveImgUrl(img))}" alt="" data-fallback="1">`;
    } else {
      const p = findPreset(img);
      mediaHtml = p
        ? `<div style="width:100%;height:100%;display:grid;place-items:center;background:${p[2]}22;color:${p[2]};font-weight:700">${esc(p[1])}</div>`
        : `<span>${esc(img.slice(0, 6))}</span>`;
    }
    return `<div class="gallery-tile ${idx === 0 ? 'is-cover' : ''}">
      <div class="gallery-thumb">
        ${mediaHtml}
        ${idx === 0 ? '<span class="gallery-badge">封面</span>' : ''}
        <button type="button" class="gallery-remove-btn" data-action="gallery-remove" data-idx="${idx}" title="删除图片" aria-label="删除图片">${ICONS.x}</button>
      </div>
      <div class="gallery-actions">
        ${idx > 0
          ? `<button type="button" class="gallery-cover-btn" data-action="gallery-cover" data-idx="${idx}" title="设为封面">设为封面</button>`
          : '<span class="gallery-cover-text">主图</span>'}
        <div class="gallery-move-group">
          <button type="button" data-action="gallery-left" data-idx="${idx}" ${idx === 0 ? 'disabled' : ''} title="左移" aria-label="左移">${ICONS.left}</button>
          <button type="button" data-action="gallery-right" data-idx="${idx}" ${idx === productGallery.length - 1 ? 'disabled' : ''} title="右移" aria-label="右移">${ICONS.right}</button>
        </div>
      </div>
    </div>`;
  }).join('');
}

export function renderPresetChips() {
  const cur = document.getElementById('pmImage').value.trim();
  const presets = getPresetsForIndustry(getStorefront(state.store).presetId);
  document.getElementById('presetPhotos').innerHTML = presets.map(([k, n, color]) =>
    `<button type="button" class="preset-chip ${cur === k ? 'chosen' : ''}" data-action="preset-pick" data-key="${esc(k)}"><span class="preset-dot" style="background:${color}"></span>${esc(n)}</button>`
  ).join('');
}

export function syncProductMediaUI() {
  const cover = productGallery[0] || '';
  const input = document.getElementById('pmImage');
  if (input.value.trim() !== cover) input.value = cover;
  syncCoverPreview();
  renderGalleryStrip();
  renderPresetChips();
}

function setUploadingState(count, currentIdx, total) {
  uploadingCount = count;
  const dz = document.getElementById('pmDropZone');
  const badge = document.getElementById('pmUploadBadge');
  const title = document.getElementById('pmUploadTitle');
  const sub = document.getElementById('pmUploadSub');
  const saveBtn = document.getElementById('pmSaveBtn');
  if (count > 0) {
    dz.classList.add('uploading');
    badge.innerHTML = ICONS.spinner;
    title.textContent = total > 1 ? `正在上传第 ${currentIdx}/${total} 张图片…` : '正在上传图片…';
    sub.textContent = '上传完成前请勿关闭窗口';
    saveBtn.disabled = true;
  } else {
    dz.classList.remove('uploading');
    badge.innerHTML = ICONS.upload;
    title.textContent = '拖拽图片到此处、点击上传或粘贴截图';
    sub.textContent = '支持 JPG / PNG / WebP · 单张 ≤ 5MB · 支持一次上传多张';
    saveBtn.disabled = false;
  }
}

export async function handleProductFiles(fileList) {
  const files = Array.from(fileList || []).filter(Boolean);
  if (!files.length) return;
  const remaining = MAX_GALLERY - productGallery.length;
  if (remaining <= 0) return toast(`最多支持上传 ${MAX_GALLERY} 张商品图片`, 'error');
  const queue = files.slice(0, remaining);
  if (files.length > remaining) toast(`已截取前 ${remaining} 张（最多 ${MAX_GALLERY} 张）`, 'info');

  let uploaded = 0;
  setUploadingState(queue.length, 1, queue.length);
  try {
    for (let i = 0; i < queue.length; i++) {
      setUploadingState(queue.length - i, i + 1, queue.length);
      const url = await uploadSingleFile(queue[i]);
      // If gallery currently only has a single default preset key, replace it with the uploaded real photo as cover
      if (productGallery.length === 1 && findPreset(productGallery[0]) && uploaded === 0) {
        productGallery = [url];
      } else if (!productGallery.includes(url)) {
        productGallery.push(url);
      }
      uploaded++;
      syncProductMediaUI();
    }
    toast(uploaded > 1 ? `成功上传 ${uploaded} 张商品图片` : '商品图片上传成功', 'success');
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    setUploadingState(0, 0, 0);
    document.getElementById('pmFileInput').value = '';
  }
}

/* === SKU Rows, Specs & Product CRUD === */
export function addSkuRow(s = { label: '', price: 2990, originalPrice: 3990, costPrice: 0, stock: 50, safetyDays: 0, id: '' }) {
  const sf = getStorefront(state.store);
  const defSafety = sf.analyticsDefaults.defaultSafetyDays;
  const sampleUnit = sf.terminology.skuUnitTemplates[0] || '标准装';
  const div = document.createElement('div');
  div.className = 'sku-row';
  div.dataset.id = s.id || '';
  div.innerHTML = `
    <input class="sku-label" list="skuUnitList" placeholder="规格名（如 ${esc(sampleUnit)}）" value="${esc(s.label)}">
    <input class="sku-price" type="number" step="0.01" min="0.01" placeholder="售价" value="${s.price ? (Number(s.price) / 100).toFixed(2) : ''}">
    <input class="sku-orig" type="number" step="0.01" min="0" placeholder="原价" value="${s.originalPrice ? (Number(s.originalPrice) / 100).toFixed(2) : ''}">
    <input class="sku-cost" type="number" step="0.01" min="0" placeholder="成本(选填)" value="${s.costPrice ? (Number(s.costPrice) / 100).toFixed(2) : ''}">
    <input class="sku-stock" type="number" min="0" placeholder="库存" value="${s.stock ?? 50}">
    <input class="sku-safety" type="number" min="0" max="365" placeholder="默认${defSafety}天" value="${Number(s.safetyDays || 0) > 0 ? Number(s.safetyDays) : ''}" title="安全库存覆盖天数（留空继承店铺默认 ${defSafety} 天）">
    <button type="button" class="btn-danger btn-sm sku-del" data-action="remove-sku">删除</button>
  `;
  document.getElementById('skuRows').appendChild(div);
}

export function addSpecRow(spec = { label: '', value: '' }) {
  const container = document.getElementById('specRows');
  if (!container) return;
  const div = document.createElement('div');
  div.className = 'spec-row';
  div.innerHTML = `
    <input class="spec-label" maxlength="20" placeholder="参数名（如 保质期）" value="${esc(spec.label || '')}">
    <input class="spec-value" maxlength="60" placeholder="参数值（如 12个月）" value="${esc(spec.value || '')}">
    <button type="button" class="btn-danger btn-sm" data-action="remove-spec">删除</button>
  `;
  container.appendChild(div);
}

function renderSkuUnitHelpers(sf) {
  const units = sf.terminology.skuUnitTemplates || [];
  const dl = document.getElementById('skuUnitList');
  if (dl) {
    dl.innerHTML = units.map(u => `<option value="${esc(u)}"></option>`).join('');
  }
  const bar = document.getElementById('skuUnitSuggestions');
  if (bar) {
    bar.innerHTML = units.length
      ? `<span class="sku-unit-hint">常用规格模板：</span>` + units.map(u =>
          `<button type="button" class="preset-chip" data-action="apply-sku-unit" data-unit="${esc(u)}">+ ${esc(u)}</button>`
        ).join('')
      : '';
  }
  const specBar = document.getElementById('specQuickBar');
  if (specBar) {
    specBar.innerHTML = `<span class="sku-unit-hint">快捷参数项：</span>` + DEFAULT_SPEC_LABELS.map(lbl =>
      `<button type="button" class="preset-chip" data-action="add-spec-preset" data-label="${esc(lbl)}">+ ${esc(lbl)}</button>`
    ).join('');
  }
}

export function openProductModal(id) {
  const sf = getStorefront(state.store);
  const presets = getPresetsForIndustry(sf.presetId);
  const defaultCover = presets[0]?.[0] || 'daily';
  const originLabel = sf.terminology.originLabel || '品牌 / 产地';
  const originFallback = sf.terminology.originFallback || '品牌名或产地';
  const units = sf.terminology.skuUnitTemplates || ['标准装', '家庭装'];

  const originLblEl = document.getElementById('pmOriginLabel');
  if (originLblEl) originLblEl.textContent = originLabel;
  const originInp = document.getElementById('pmOrigin');
  if (originInp) originInp.placeholder = `如：${originFallback}`;

  const p = id ? state.products.find(x => x.id === id) : null;
  document.getElementById('pmTitle').textContent = p ? '编辑商品' : '新增商品';
  document.getElementById('pmId').value = p ? p.id : '';
  document.getElementById('pmName').value = p ? p.name : '';
  document.getElementById('pmCategory').value = p ? p.category : (state.categories[0]?.id || '');
  document.getElementById('pmOrigin').value = p ? (p.origin || '') : '';
  document.getElementById('pmTag').value = p ? (p.tag || '') : '热销推荐';
  document.getElementById('pmDesc').value = p ? (p.description || '') : '';
  document.getElementById('pmSort').value = p ? (p.sortOrder ?? 1) : (state.products.length + 1);
  document.getElementById('pmOnSale').checked = p ? !!p.onSale : true;
  document.getElementById('pmSelf').checked = p ? !!p.selfOperated : true;
  document.getElementById('pmFeatured').checked = p ? !!p.featured : false;

  if (p) {
    const imgs = Array.isArray(p.images) && p.images.length ? p.images.filter(Boolean) : (p.image ? [p.image] : []);
    if (p.image && !imgs.includes(p.image)) imgs.unshift(p.image);
    productGallery = imgs.slice(0, MAX_GALLERY);
  } else {
    productGallery = [defaultCover];
  }
  syncProductMediaUI();
  renderSkuUnitHelpers(sf);

  document.getElementById('skuRows').innerHTML = '';
  (p && p.skus?.length ? p.skus : [
    { label: units[0] || '标准装', price: 2990, originalPrice: 3990, stock: 50, safetyDays: 0 },
    { label: units[1] || '家庭装', price: 5590, originalPrice: 6990, stock: 30, safetyDays: 0 }
  ]).forEach(addSkuRow);

  const specRowsEl = document.getElementById('specRows');
  if (specRowsEl) {
    specRowsEl.innerHTML = '';
    if (p && Array.isArray(p.specs) && p.specs.length) {
      p.specs.forEach(addSpecRow);
    }
  }
  openModal('productModal');
}

export async function saveProduct() {
  if (uploadingCount > 0) return toast('请等待图片上传完成后再保存', 'info');
  const btn = document.getElementById('pmSaveBtn');
  if (btn.disabled) return;

  const name = document.getElementById('pmName').value.trim();
  if (!name || name.length > 50) return toast('商品名称应为 1–50 个字', 'error');

  const skuRows = [...document.querySelectorAll('#skuRows .sku-row')];
  if (!skuRows.length) return toast('请至少配置 1 个商品规格', 'error');
  const skus = [];
  for (let i = 0; i < skuRows.length; i++) {
    const r = skuRows[i];
    const label = r.querySelector('.sku-label').value.trim();
    const priceYuan = Number(r.querySelector('.sku-price').value);
    const origRaw = r.querySelector('.sku-orig').value.trim();
    const origYuan = origRaw === '' ? 0 : Number(origRaw);
    const costRaw = r.querySelector('.sku-cost')?.value.trim() || '';
    const costYuan = costRaw === '' ? 0 : Number(costRaw);
    const stock = parseInt(r.querySelector('.sku-stock').value, 10);
    const safetyRaw = r.querySelector('.sku-safety')?.value.trim() || '';
    const safetyDays = safetyRaw === '' ? 0 : parseInt(safetyRaw, 10);
    if (!label) return toast(`第 ${i + 1} 个规格名称不能为空`, 'error');
    if (!Number.isFinite(priceYuan) || priceYuan < 0.01) return toast(`规格「${label}」售价不能低于 ¥0.01`, 'error');
    if (!Number.isFinite(origYuan) || origYuan < 0) return toast(`规格「${label}」原价不能为负数`, 'error');
    if (!Number.isFinite(costYuan) || costYuan < 0) return toast(`规格「${label}」进货价不能为负数`, 'error');
    if (!Number.isInteger(stock) || stock < 0 || stock > 99999) return toast(`规格「${label}」库存应为 0–99999 整数`, 'error');
    if (!Number.isInteger(safetyDays) || safetyDays < 0 || safetyDays > 365) return toast(`规格「${label}」安全库存天数应为 0–365 整数`, 'error');
    skus.push({
      id: r.dataset.id || '',
      label,
      price: Math.round(priceYuan * 100),
      originalPrice: Math.round(origYuan * 100),
      costPrice: Math.round(costYuan * 100),
      stock,
      safetyDays
    });
  }

  const specRows = [...document.querySelectorAll('#specRows .spec-row')];
  const specs = [];
  for (let i = 0; i < specRows.length; i++) {
    const label = specRows[i].querySelector('.spec-label')?.value.trim() || '';
    const value = specRows[i].querySelector('.spec-value')?.value.trim() || '';
    if (!label && !value) continue;
    if (!label || !value) return toast(`第 ${i + 1} 条规格参数请同时填写参数名和参数值`, 'error');
    specs.push({ label, value });
  }

  const cover = (document.getElementById('pmImage').value || '').trim() || productGallery[0] || '';
  const gallery = [...productGallery].filter(Boolean);
  if (cover && gallery[0] !== cover) {
    const existingIdx = gallery.indexOf(cover);
    if (existingIdx >= 0) gallery.splice(existingIdx, 1);
    gallery.unshift(cover);
  }
  const parsedSort = parseInt(document.getElementById('pmSort').value, 10);
  const sortOrder = Math.max(0, Number.isNaN(parsedSort) ? 1 : parsedSort);

  const body = {
    name,
    category: document.getElementById('pmCategory').value,
    origin: document.getElementById('pmOrigin').value.trim(),
    tag: document.getElementById('pmTag').value.trim(),
    image: cover,
    images: gallery,
    description: document.getElementById('pmDesc').value.trim(),
    onSale: document.getElementById('pmOnSale').checked,
    selfOperated: document.getElementById('pmSelf').checked,
    featured: document.getElementById('pmFeatured').checked,
    sortOrder,
    specs,
    skus
  };

  const pid = document.getElementById('pmId').value;
  btn.disabled = true;
  btn.textContent = '正在保存…';
  try {
    try {
      await api(pid ? '/admin/products/' + pid : '/admin/products', pid ? 'PUT' : 'POST', body);
    } catch (err) {
      if (err.status === 400 && err.message === '请求内容无效') {
        const legacyBody = { ...body };
        delete legacyBody.images;
        await api(pid ? '/admin/products/' + pid : '/admin/products', pid ? 'PUT' : 'POST', legacyBody);
      } else {
        throw err;
      }
    }
    closeModal('productModal');
    toast(pid ? '商品已更新' : '新商品已上架', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = '保存商品';
  }
}

export async function toggleSale(id) {
  const p = state.products.find(x => x.id === id);
  if (!p) return;
  const body = {
    name: p.name, category: p.category, origin: p.origin, tag: p.tag, image: p.image,
    images: Array.isArray(p.images) && p.images.length ? p.images : (p.image ? [p.image] : []),
    description: p.description, onSale: !p.onSale, selfOperated: p.selfOperated,
    featured: p.featured, sortOrder: p.sortOrder, specs: Array.isArray(p.specs) ? p.specs : [], skus: p.skus
  };
  try {
    try {
      await api('/admin/products/' + id, 'PUT', body);
    } catch (err) {
      if (err.status === 400 && err.message === '请求内容无效') {
        const legacyBody = { ...body };
        delete legacyBody.images;
        await api('/admin/products/' + id, 'PUT', legacyBody);
      } else {
        throw err;
      }
    }
    toast(p.onSale ? '商品已下架' : '商品已重新上架', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export async function deleteProduct(id) {
  const p = state.products.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除商品',
    message: `确认永久删除商品「${p ? p.name : id}」吗？删除后不可恢复。`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try {
    await api('/admin/products/' + id, 'DELETE');
    toast('商品已删除', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

/* === Category Modal & CRUD === */
export function syncCategoryPreview() {
  const val = document.getElementById('catImage').value.trim();
  const box = document.getElementById('catPreviewBox');
  if (!val) {
    box.innerHTML = '无图';
    box.style.background = '';
    box.style.color = '';
  } else if (isImageUrl(val)) {
    box.innerHTML = `<img src="${esc(resolveImgUrl(val))}" alt="" style="width:100%;height:100%;object-fit:cover" data-fallback="1">`;
    box.style.background = '';
  } else {
    const p = findPreset(val);
    if (p) {
      box.innerHTML = esc(p[1]);
      box.style.background = p[2] + '22';
      box.style.color = p[2];
    } else {
      box.innerHTML = esc(val.slice(0, 4));
      box.style.background = '';
      box.style.color = '';
    }
  }
  const presets = getPresetsForIndustry(getStorefront(state.store).presetId);
  document.getElementById('catPresetPhotos').innerHTML = presets.map(([k, n, color]) =>
    `<button type="button" class="preset-chip ${val === k ? 'chosen' : ''}" data-action="cat-preset-pick" data-key="${esc(k)}"><span class="preset-dot" style="background:${color}"></span>${esc(n)}</button>`
  ).join('');
}

export function openCategoryModal(id) {
  const c = id ? state.categories.find(x => x.id === id) : null;
  document.getElementById('catModalTitle').textContent = c ? '编辑分类' : '新增分类';
  document.getElementById('catId').value = c ? c.id : '';
  document.getElementById('catName').value = c ? c.name : '';
  document.getElementById('catSort').value = c ? (c.sortOrder || 1) : (state.categories.length + 1);
  document.getElementById('catImage').value = c ? (c.image || '') : '';
  document.getElementById('catSelf').checked = c ? !!c.selfOperated : true;
  syncCategoryPreview();
  openModal('categoryModal');
}

export async function handleCategoryFile(file) {
  if (!file || catUploading) return;
  catUploading = true;
  const btn = document.getElementById('catUploadBtn');
  const saveBtn = document.getElementById('catSaveBtn');
  btn.disabled = true;
  saveBtn.disabled = true;
  btn.textContent = '上传中…';
  try {
    const url = await uploadSingleFile(file);
    document.getElementById('catImage').value = url;
    syncCategoryPreview();
    toast('分类图片上传成功', 'success');
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    catUploading = false;
    btn.disabled = false;
    saveBtn.disabled = false;
    btn.innerHTML = '<svg class="btn-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="17 8 12 3 7 8"/><line x1="12" y1="3" x2="12" y2="15"/></svg>上传图片';
    document.getElementById('catFileInput').value = '';
  }
}

export async function saveCategory() {
  if (catUploading) return toast('请等待图片上传完成', 'info');
  const btn = document.getElementById('catSaveBtn');
  if (btn.disabled) return;
  const name = document.getElementById('catName').value.trim();
  if (!name || name.length > 20) return toast('分类名称应为 1–20 个字', 'error');
  btn.disabled = true;
  try {
    await api('/admin/categories', 'POST', {
      id: document.getElementById('catId').value.trim(),
      name,
      image: document.getElementById('catImage').value.trim(),
      selfOperated: document.getElementById('catSelf').checked,
      sortOrder: Math.max(1, parseInt(document.getElementById('catSort').value || '1', 10) || 1)
    });
    closeModal('categoryModal');
    toast('分类已保存', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function deleteCategory(id) {
  const c = state.categories.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除商品分类',
    message: `确定删除分类「${c ? c.name : id}」吗？若该分类下仍有商品，请先转移商品。`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try {
    await api('/admin/categories/' + id, 'DELETE');
    toast('分类已删除', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function handleProductsAction(act, btn) {
  switch (act) {
    case 'prod-subtab':
      switchProdSubTab(btn.dataset.sub);
      return true;
    case 'open-product-modal':
      openProductModal();
      return true;
    case 'edit-product':
      openProductModal(btn.dataset.id);
      return true;
    case 'toggle-sale':
      toggleSale(btn.dataset.id);
      return true;
    case 'delete-product':
      deleteProduct(btn.dataset.id);
      return true;
    case 'reset-product-filters': {
      const searchEl = document.getElementById('prodSearch');
      const catEl = document.getElementById('prodCatFilter');
      const statusEl = document.getElementById('prodStatusFilter');
      if (searchEl) searchEl.value = '';
      if (catEl) catEl.value = '';
      if (statusEl) statusEl.value = '';
      renderProducts();
      return true;
    }
    case 'open-category-modal':
      openCategoryModal();
      return true;
    case 'edit-category':
      openCategoryModal(btn.dataset.id);
      return true;
    case 'delete-category':
      deleteCategory(btn.dataset.id);
      return true;
    case 'trigger-cat-upload':
      document.getElementById('catFileInput')?.click();
      return true;
    case 'save-category':
      saveCategory();
      return true;
    case 'add-sku':
      addSkuRow();
      return true;
    case 'remove-sku':
      btn.closest('.sku-row')?.remove();
      return true;
    case 'apply-sku-unit': {
      const unit = btn.dataset.unit || '';
      if (!unit) return true;
      const rows = [...document.querySelectorAll('#skuRows .sku-row')];
      const emptyInput = rows.map(r => r.querySelector('.sku-label')).find(inp => inp && !inp.value.trim());
      if (emptyInput) {
        emptyInput.value = unit;
        emptyInput.focus();
      } else {
        addSkuRow({ label: unit, price: 1990, originalPrice: 2590, costPrice: 0, stock: 50, safetyDays: 0, id: '' });
      }
      return true;
    }
    case 'add-spec':
      addSpecRow();
      return true;
    case 'add-spec-preset':
      addSpecRow({ label: btn.dataset.label || '', value: '' });
      return true;
    case 'remove-spec':
      btn.closest('.spec-row')?.remove();
      return true;
    case 'save-product':
      saveProduct();
      return true;
    case 'clear-cover': {
      if (productGallery.length > 0) productGallery.shift();
      document.getElementById('pmImage').value = productGallery[0] || '';
      syncProductMediaUI();
      return true;
    }
    case 'preset-pick': {
      const key = btn.dataset.key;
      if (!productGallery.length) productGallery = [key];
      else productGallery[0] = key;
      syncProductMediaUI();
      return true;
    }
    case 'cat-preset-pick':
      document.getElementById('catImage').value = btn.dataset.key;
      syncCategoryPreview();
      return true;
    case 'gallery-cover': {
      const idx = Number(btn.dataset.idx);
      if (idx > 0 && idx < productGallery.length) {
        const [picked] = productGallery.splice(idx, 1);
        productGallery.unshift(picked);
        syncProductMediaUI();
      }
      return true;
    }
    case 'gallery-left': {
      const idx = Number(btn.dataset.idx);
      if (idx > 0 && idx < productGallery.length) {
        [productGallery[idx - 1], productGallery[idx]] = [productGallery[idx], productGallery[idx - 1]];
        syncProductMediaUI();
      }
      return true;
    }
    case 'gallery-right': {
      const idx = Number(btn.dataset.idx);
      if (idx >= 0 && idx < productGallery.length - 1) {
        [productGallery[idx], productGallery[idx + 1]] = [productGallery[idx + 1], productGallery[idx]];
        syncProductMediaUI();
      }
      return true;
    }
    case 'gallery-remove': {
      const idx = Number(btn.dataset.idx);
      if (idx >= 0 && idx < productGallery.length) {
        productGallery.splice(idx, 1);
        syncProductMediaUI();
      }
      return true;
    }
    default:
      return false;
  }
}

export function bindProductsEvents() {
  if (eventsBound) return;
  eventsBound = true;

  document.getElementById('prodSearch')?.addEventListener('input', renderProducts);
  document.getElementById('prodCatFilter')?.addEventListener('change', renderProducts);
  document.getElementById('prodStatusFilter')?.addEventListener('change', renderProducts);
  document.getElementById('catImage')?.addEventListener('input', syncCategoryPreview);
  document.getElementById('pmImage')?.addEventListener('input', e => {
    const val = e.target.value.trim();
    if (!val) {
      if (productGallery.length === 1) productGallery = [];
    } else if (!productGallery.length) {
      productGallery = [val];
    } else {
      productGallery[0] = val;
    }
    syncCoverPreview();
    renderGalleryStrip();
    renderPresetChips();
  });

  const dz = document.getElementById('pmDropZone');
  const fileInput = document.getElementById('pmFileInput');
  if (dz && fileInput) {
    dz.addEventListener('click', () => {
      if (uploadingCount === 0) fileInput.click();
    });
    dz.addEventListener('keydown', e => {
      if ((e.key === 'Enter' || e.key === ' ') && uploadingCount === 0) {
        e.preventDefault();
        fileInput.click();
      }
    });
    fileInput.addEventListener('change', e => handleProductFiles(e.target.files));
    ['dragenter', 'dragover'].forEach(evt => dz.addEventListener(evt, e => {
      e.preventDefault();
      e.stopPropagation();
      dz.classList.add('drag-over');
    }));
    ['dragleave', 'drop'].forEach(evt => dz.addEventListener(evt, e => {
      e.preventDefault();
      e.stopPropagation();
      dz.classList.remove('drag-over');
    }));
    dz.addEventListener('drop', e => {
      if (e.dataTransfer?.files?.length) handleProductFiles(e.dataTransfer.files);
    });
  }

  document.getElementById('catFileInput')?.addEventListener('change', e => {
    if (e.target.files?.[0]) handleCategoryFile(e.target.files[0]);
  });

  document.addEventListener('paste', e => {
    const prodOpen = document.getElementById('productModal')?.classList.contains('open');
    const catOpen = document.getElementById('categoryModal')?.classList.contains('open');
    if (!prodOpen && !catOpen) return;
    const items = Array.from(e.clipboardData?.items || []);
    const files = items.filter(it => it.kind === 'file' && it.type.startsWith('image/')).map(it => it.getAsFile()).filter(Boolean);
    if (!files.length) return;
    e.preventDefault();
    if (prodOpen) handleProductFiles(files);
    else if (catOpen) handleCategoryFile(files[0]);
  });
}
