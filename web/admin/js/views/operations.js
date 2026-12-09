import { api, getAdminToken, setAdminToken, resolveImgUrl, API_BASE } from '../api.js';
import { state, appHooks } from '../store.js';
import {
  PRESETS, STATUS_MAP, ICONS, toast, yuan, esc, shortOrderId,
  isCampaignExpired, isImageUrl, findPreset, imgPreview, defaultEndsAt,
  openModal, closeModal, askConfirm
} from '../utils.js';

const MAX_UPLOAD_BYTES = 5 * 1024 * 1024;
const ALLOWED_MIME = new Set(['image/jpeg', 'image/png', 'image/webp']);
const MAX_GALLERY = 9;

let productGallery = [];
let uploadingCount = 0;
let catUploading = false;

function refreshAll(manual = false) { return appHooks.refreshAll(manual); }
function updateSidebarBadges() { return appHooks.updateSidebarBadges(); }
function renderOverview() { return appHooks.renderOverview ? appHooks.renderOverview() : undefined; }
function recomputeStatsFromLocal() { return appHooks.recomputeStatsFromLocal ? appHooks.recomputeStatsFromLocal() : undefined; }
function productNameById(id) {
  if (!id) return '';
  const p = state.products.find(x => x.id === id);
  return p ? p.name : id;
}

export function getGalleryState() { return { productGallery, uploadingCount }; }
export function setGallery(next) { productGallery = next; }
/* === Products & Categories === */
function renderCategorySelects(){
  const filter = document.getElementById('prodCatFilter');
  const prev = filter.value;
  filter.innerHTML = '<option value="">全部分类</option>' + state.categories.map(c => `<option value="${esc(c.id)}">${esc(c.name)}</option>`).join('');
  filter.value = prev;
  document.getElementById('pmCategory').innerHTML = state.categories.map(c => `<option value="${esc(c.id)}">${esc(c.name)}</option>`).join('');
}

function renderProducts(){
  const q = (document.getElementById('prodSearch').value || '').trim().toLowerCase();
  const cat = document.getElementById('prodCatFilter').value;
  const status = document.getElementById('prodStatusFilter').value;
  const catName = id => (state.categories.find(c => c.id === id) || {}).name || id;
  const list = state.products.filter(p => {
    if (cat && p.category !== cat) return false;
    if (q && !((p.name || '') + (p.origin || '') + (p.tag || '')).toLowerCase().includes(q)) return false;
    const skuList = p.skus || [];
    const totalStock = skuList.reduce((n, s) => n + Number(s.stock || 0), 0);
    const hasLowSku = skuList.some(s => Number(s.stock || 0) <= 10);
    if (status === 'on') return !!p.onSale;
    if (status === 'off') return !p.onSale;
    if (status === 'out') return totalStock <= 0;
    if (status === 'low') return totalStock <= 10 || hasLowSku;
    return true;
  });
  const hasFilter = !!(q || cat || status);
  const emptyHtml = `<tr><td colspan="7"><div class="empty-state">
    <div>${hasFilter ? '当前筛选条件下没有符合的商品' : '还没有任何商品，立即上架第一款鲜果吧'}</div>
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
        : (st <= 10 ? '<span class="pill pill-amber pill-xs">低库存</span>' : '');
      const stockColor = st <= 0 ? 'var(--danger-ink)' : (st <= 10 ? 'var(--amber-ink)' : 'var(--muted)');
      return `${esc(s.label)} <b class="price">¥${yuan(s.price)}</b> <span style="color:${stockColor}">(${st}件)</span>${badge}`;
    }).join('<br>');
    const totalStock = skuList.reduce((n, s) => n + Number(s.stock || 0), 0);
    const hasLowSku = skuList.some(s => Number(s.stock || 0) <= 10);
    let stockCell;
    if (totalStock <= 0) {
      stockCell = '<div class="row" style="gap:6px"><span style="font-weight:700;color:var(--danger-ink)">0</span><span class="pill pill-red">已售罄</span></div>';
    } else if (totalStock <= 10 || hasLowSku) {
      stockCell = `<div class="row" style="gap:6px"><span style="font-weight:700;color:var(--amber-ink)">${totalStock}</span><span class="pill pill-amber">低库存</span></div>`;
    } else {
      stockCell = `<span>${totalStock}</span>`;
    }
    const imgCount = Array.isArray(p.images) && p.images.length > 1 ? ` <span class="pill pill-gray">${p.images.length}图</span>` : '';
    return `<tr>
      <td><div class="row" style="flex-wrap:nowrap;gap:12px">${imgPreview(p.image)}<div><b>${esc(p.name)}</b> ${p.selfOperated ? '<span class="pill pill-orange">自营</span>' : ''} ${p.featured ? '<span class="pill pill-green">精选</span>' : ''}${imgCount}<div style="font-size:12px;color:var(--muted);margin-top:2px">${esc(p.origin || '')} ${esc(p.tag || '')}</div></div></div></td>
      <td>${esc(catName(p.category))}</td>
      <td style="font-size:12.5px;line-height:1.7">${skus}</td>
      <td>${stockCell}</td>
      <td>${Number(p.sold || 0)}</td>
      <td><span class="pill ${p.onSale ? 'pill-green' : 'pill-gray'}">${p.onSale ? '在售' : '已下架'}</span></td>
      <td><div class="row" style="gap:6px">
        <button type="button" class="btn-ghost btn-sm" data-action="edit-product" data-id="${esc(p.id)}">编辑</button>
        <button type="button" class="btn-ghost btn-sm" data-action="toggle-sale" data-id="${esc(p.id)}">${p.onSale ? '下架' : '上架'}</button>
        <button type="button" class="btn-danger btn-sm" data-action="delete-product" data-id="${esc(p.id)}">删除</button>
      </div></td>
    </tr>`;
  }).join('') || emptyHtml;
}

function renderCategories(){
  const countMap = {};
  (state.products || []).forEach(p => { countMap[p.category] = (countMap[p.category] || 0) + 1; });
  document.getElementById('categoryTable').innerHTML = (state.categories || []).map(c => `
    <tr>
      <td><div class="row" style="flex-wrap:nowrap;gap:11px">${imgPreview(c.image)}<b>${esc(c.name)}</b></div></td>
      <td><code>${esc(c.id)}</code></td>
      <td>${countMap[c.id] || 0} 件</td>
      <td><span class="pill ${c.selfOperated ? 'pill-green' : 'pill-gray'}">${c.selfOperated ? '自营核心' : '常规分类'}</span></td>
      <td>${Number(c.sortOrder || 0)}</td>
      <td><div class="row" style="gap:6px">
        <button type="button" class="btn-ghost btn-sm" data-action="edit-category" data-id="${esc(c.id)}">编辑</button>
        <button type="button" class="btn-danger btn-sm" data-action="delete-category" data-id="${esc(c.id)}">删除</button>
      </div></td>
    </tr>
  `).join('') || `<tr><td colspan="6"><div class="empty-state">
    <div>暂无商品分类</div>
    <button type="button" class="btn-primary btn-sm" data-action="open-category-modal">新增分类</button>
  </div></td></tr>`;
}

/* === Product Multi-Image Gallery & Upload === */
function syncCoverPreview(){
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

function renderGalleryStrip(){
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

function renderPresetChips(){
  const cur = document.getElementById('pmImage').value.trim();
  document.getElementById('presetPhotos').innerHTML = PRESETS.map(([k, n, color]) =>
    `<button type="button" class="preset-chip ${cur === k ? 'chosen' : ''}" data-action="preset-pick" data-key="${esc(k)}"><span class="preset-dot" style="background:${color}"></span>${esc(n)}</button>`
  ).join('');
}

function syncProductMediaUI(){
  const cover = productGallery[0] || '';
  const input = document.getElementById('pmImage');
  if (input.value.trim() !== cover) input.value = cover;
  syncCoverPreview();
  renderGalleryStrip();
  renderPresetChips();
}

function setUploadingState(count, currentIdx, total){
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

async function uploadSingleFile(file){
  if (!ALLOWED_MIME.has(file.type)) {
    throw new Error(`「${file.name || '图片'}」格式不支持，仅限 JPG / PNG / WebP`);
  }
  if (file.size > MAX_UPLOAD_BYTES) {
    throw new Error(`「${file.name || '图片'}」超过 5MB 大小限制`);
  }
  const fd = new FormData();
  fd.append('file', file);
  const res = await fetch(API_BASE + '/admin/upload', {
    method: 'POST',
    headers: { Authorization: 'Bearer ' + adminKey },
    body: fd
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || ('图片上传失败 (' + res.status + ')'));
  if (!data.url) throw new Error('上传响应缺少图片地址');
  return data.url;
}

async function handleProductFiles(fileList){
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

/* === SKU Rows & Product CRUD === */
function addSkuRow(s = { label: '', price: 2990, originalPrice: 3990, costPrice: 0, stock: 50, id: '' }){
  const div = document.createElement('div');
  div.className = 'sku-row';
  div.dataset.id = s.id || '';
  div.innerHTML = `
    <input class="sku-label" placeholder="规格名（如 500g）" value="${esc(s.label)}">
    <input class="sku-price" type="number" step="0.01" min="0.01" placeholder="售价" value="${s.price ? (Number(s.price) / 100).toFixed(2) : ''}">
    <input class="sku-orig" type="number" step="0.01" min="0" placeholder="原价" value="${s.originalPrice ? (Number(s.originalPrice) / 100).toFixed(2) : ''}">
    <input class="sku-cost" type="number" step="0.01" min="0" placeholder="成本(选填)" value="${s.costPrice ? (Number(s.costPrice) / 100).toFixed(2) : ''}">
    <input class="sku-stock" type="number" min="0" placeholder="库存" value="${s.stock ?? 50}">
    <button type="button" class="btn-danger btn-sm sku-del" data-action="remove-sku">删除</button>
  `;
  document.getElementById('skuRows').appendChild(div);
}

function openProductModal(id){
  const p = id ? state.products.find(x => x.id === id) : null;
  document.getElementById('pmTitle').textContent = p ? '编辑商品' : '新增商品';
  document.getElementById('pmId').value = p ? p.id : '';
  document.getElementById('pmName').value = p ? p.name : '';
  document.getElementById('pmCategory').value = p ? p.category : (state.categories[0]?.id || 'fruit');
  document.getElementById('pmOrigin').value = p ? (p.origin || '') : '';
  document.getElementById('pmTag').value = p ? (p.tag || '') : '当季直发';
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
    productGallery = ['strawberry'];
  }
  syncProductMediaUI();

  document.getElementById('skuRows').innerHTML = '';
  (p && p.skus?.length ? p.skus : [
    { label: '500g', price: 2990, originalPrice: 3990, stock: 50 },
    { label: '1kg', price: 5590, originalPrice: 6990, stock: 30 }
  ]).forEach(addSkuRow);
  openModal('productModal');
}

async function saveProduct(){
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
    if (!label) return toast(`第 ${i + 1} 个规格名称不能为空`, 'error');
    if (!Number.isFinite(priceYuan) || priceYuan < 0.01) return toast(`规格「${label}」售价必须大于 ¥0.01`, 'error');
    if (!Number.isFinite(origYuan) || origYuan < 0) return toast(`规格「${label}」原价不能为负数`, 'error');
    if (!Number.isFinite(costYuan) || costYuan < 0) return toast(`规格「${label}」进货价不能为负数`, 'error');
    if (!Number.isInteger(stock) || stock < 0 || stock > 99999) return toast(`规格「${label}」库存应为 0–99999 整数`, 'error');
    skus.push({
      id: r.dataset.id || '',
      label,
      price: Math.round(priceYuan * 100),
      originalPrice: Math.round(origYuan * 100),
      costPrice: Math.round(costYuan * 100),
      stock
    });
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
    refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
    btn.textContent = '保存商品';
  }
}

async function toggleSale(id){
  const p = state.products.find(x => x.id === id);
  if (!p) return;
  const body = {
    name: p.name, category: p.category, origin: p.origin, tag: p.tag, image: p.image,
    images: Array.isArray(p.images) && p.images.length ? p.images : (p.image ? [p.image] : []),
    description: p.description, onSale: !p.onSale, selfOperated: p.selfOperated,
    featured: p.featured, sortOrder: p.sortOrder, skus: p.skus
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
}

async function deleteProduct(id){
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
}

/* === Category Modal & CRUD === */
function syncCategoryPreview(){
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
  document.getElementById('catPresetPhotos').innerHTML = PRESETS.map(([k, n, color]) =>
    `<button type="button" class="preset-chip ${val === k ? 'chosen' : ''}" data-action="cat-preset-pick" data-key="${esc(k)}"><span class="preset-dot" style="background:${color}"></span>${esc(n)}</button>`
  ).join('');
}

function openCategoryModal(id){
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

async function handleCategoryFile(file){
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

async function saveCategory(){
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function deleteCategory(id){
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
}

/* === Orders === */
async function loadOrders(){
  try {
    const [orders, stats] = await Promise.all([
      api('/admin/orders'),
      api('/admin/stats').catch(() => null)
    ]);
    state.orders = orders;
    if (stats) state.stats = stats;
    else recomputeStatsFromLocal();
    updateSidebarBadges();
    renderOverview();
    renderOrders();
    toast('订单列表已刷新', 'info');
  } catch (e) { toast(e.message, 'error'); }
}

function renderOrders(){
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

function openShipModal(id){
  const o = state.orders.find(x => x.id === id);
  document.getElementById('shipOrderId').value = id;
  document.getElementById('shipTracking').value = '';
  const addr = o && o.address?.name ? `${o.address.name} (${o.address.phone}) · ${o.address.region} ${o.address.detail}` : '无收货地址';
  document.getElementById('shipOrderMeta').textContent = `订单 #${shortOrderId(id)} · 收货人：${addr}`;
  openModal('shipModal');
  setTimeout(() => document.getElementById('shipTracking').focus(), 120);
}

async function confirmShip(){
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function orderAct(id, act){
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
}

/* === Marketing (Campaigns & Coupons) === */
function renderMarketing(){
  document.getElementById('campaignList').innerHTML = (state.campaigns || []).map(c => {
    const expired = isCampaignExpired(c);
    const statusPill = expired
      ? '<span class="pill pill-gray">已过期</span>'
      : (c.active ? '<span class="pill pill-green">进行中</span>' : '<span class="pill pill-gray">已停用</span>');
    return `
    <div class="row between" style="padding:11px 0;border-bottom:1px solid var(--line);gap:10px">
      <div style="min-width:0;flex:1">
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
      <div style="min-width:0;flex:1">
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

function syncCampaignKindUI(){
  const kind = document.getElementById('cmKind').value;
  document.getElementById('cmTargetField').classList.toggle('hidden', kind !== 'group');
}

function openCampaignModal(id){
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

async function saveCampaign(){
  const btn = document.getElementById('cmSaveBtn');
  if (btn.disabled) return;
  const title = document.getElementById('cmTitle').value.trim();
  const priceYuan = Number(document.getElementById('cmPrice').value);
  const kind = document.getElementById('cmKind').value;
  if (title.length < 2) return toast('请填写至少 2 个字的活动标题', 'error');
  if (!Number.isFinite(priceYuan) || priceYuan < 0.01) return toast('请填写有效的活动价', 'error');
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function toggleCampaignActive(id){
  const c = state.campaigns.find(x => x.id === id);
  if (!c) return;
  try {
    await api('/admin/campaigns', 'POST', {
      id: c.id, kind: c.kind, productId: c.productId, skuId: c.skuId,
      title: c.title, badge: c.badge, price: c.price, originalPrice: c.originalPrice,
      targetSize: c.targetSize || 0, endsAt: c.endsAt || '', active: !c.active
    });
    toast(c.active ? '活动已停用' : '活动已启用', 'success');
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
}

async function delCampaign(id){
  const c = state.campaigns.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除营销活动',
    message: `确定删除活动「${c ? c.title : id}」吗？`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try { await api('/admin/campaigns/' + id, 'DELETE'); toast('活动已删除', 'success'); refreshAll(); } catch (e) { toast(e.message, 'error'); }
}

function openCouponModal(id){
  const c = id ? state.coupons.find(x => x.id === id) : null;
  document.getElementById('cpModalTitle').textContent = c ? '编辑优惠券' : '新建优惠券';
  document.getElementById('cpId').value = c ? c.id : '';
  document.getElementById('cpTitle').value = c ? c.title : '';
  document.getElementById('cpAmount').value = c ? (Number(c.amount || 0) / 100).toFixed(2) : '10';
  document.getElementById('cpMin').value = c ? (Number(c.minimum || 0) / 100).toFixed(2) : '88';
  document.getElementById('cpPoints').value = c ? Number(c.points || 0) : 0;
  openModal('couponModal');
}

async function saveCoupon(){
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
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function delCoupon(id){
  const c = state.coupons.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除优惠券',
    message: `确定删除优惠券「${c ? c.title : id}」吗？`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try { await api('/admin/coupons/' + id, 'DELETE'); toast('优惠券已删除', 'success'); refreshAll(); } catch (e) { toast(e.message, 'error'); }
}

/* === Store Profile === */
function renderStore(){
  const s = state.store || {};
  document.getElementById('stName').value = s.name || '';
  document.getElementById('stBossName').value = s.bossName || '';
  document.getElementById('stBossTitle').value = s.bossTitle || '';
  document.getElementById('stContact').value = s.contact || '';
  document.getElementById('stPhone').value = s.phone || '';
  document.getElementById('stWeChat').value = s.wechat || '';
  document.getElementById('stHours').value = s.hours || '';
  document.getElementById('stAddress').value = s.address || '';
  document.getElementById('stLat').value = s.latitude || '';
  document.getElementById('stLng').value = s.longitude || '';
  document.getElementById('stNotice').value = s.notice || '';
  document.getElementById('stDesc').value = s.description || '';
}

async function saveStore(){
  const btn = document.getElementById('saveStoreBtn');
  if (btn.disabled) return;
  const name = document.getElementById('stName').value.trim();
  if (!name) return toast('店铺名称不能为空', 'error');
  btn.disabled = true;
  try {
    await api('/admin/store', 'PUT', {
      name,
      bossName: document.getElementById('stBossName').value.trim(),
      bossTitle: document.getElementById('stBossTitle').value.trim(),
      contact: document.getElementById('stContact').value.trim() || document.getElementById('stBossName').value.trim() || '门店客服',
      phone: document.getElementById('stPhone').value.trim(),
      wechat: document.getElementById('stWeChat').value.trim(),
      hours: document.getElementById('stHours').value.trim(),
      address: document.getElementById('stAddress').value.trim(),
      latitude: document.getElementById('stLat').value.trim(),
      longitude: document.getElementById('stLng').value.trim(),
      notice: document.getElementById('stNotice').value.trim(),
      description: document.getElementById('stDesc').value.trim()
    });
    toast('店铺配置已保存', 'success');
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

/* === Inquiries === */
async function loadInquiries(){
  try {
    const [inquiries, stats] = await Promise.all([
      api('/admin/inquiries'),
      api('/admin/stats').catch(() => null)
    ]);
    state.inquiries = inquiries;
    if (stats) state.stats = stats;
    else recomputeStatsFromLocal();
    updateSidebarBadges();
    renderOverview();
    renderInquiries();
    toast('留言列表已刷新', 'info');
  } catch (e) { toast(e.message, 'error'); }
}

function renderInquiries(){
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
      <div style="min-width:0;flex:1">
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

async function resolveInq(id){
  try {
    await api(`/admin/inquiries/${id}/resolve`, 'POST', {});
    toast('已标记为处理完成', 'success');
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
}

/* === Account & Staff === */
async function reloadStaff(){
  try {
    state.staff = await api('/admin/staff');
    state.staffError = '';
    renderAccount();
    toast('员工列表已刷新', 'info');
  } catch (e) {
    state.staffError = e.message || '加载员工列表失败';
    renderAccount();
    toast(state.staffError, 'error');
  }
}

function renderAccount(){
  const isAdminKey = state.currentMerchant && state.currentMerchant.id === 'admin-key';
  const isOwner = state.currentMerchant && state.currentMerchant.role === 'owner';
  document.getElementById('passwordCard').classList.toggle('hidden', isAdminKey);
  document.getElementById('adminKeyNoticeCard').classList.toggle('hidden', !isAdminKey);
  document.getElementById('staffCard').classList.toggle('hidden', !isOwner);
  if (!isOwner) return;
  const staffEl = document.getElementById('staffList');
  if (state.staffError) {
    staffEl.innerHTML = `<div class="empty-state" style="padding:20px 12px">
      <div>员工账号列表加载失败：${esc(state.staffError)}</div>
      <button type="button" class="btn-ghost btn-sm" data-action="reload-staff">重试加载</button>
    </div>`;
    return;
  }
  staffEl.innerHTML = (state.staff || []).map(a => `
    <div class="row between" style="padding:10px 0;border-bottom:1px solid var(--line)">
      <div class="row" style="gap:7px">
        <b>${esc(a.name)}</b>
        <code>${esc(a.username)}</code>
        <span class="pill ${a.role === 'owner' ? 'pill-orange' : 'pill-green'}">${a.role === 'owner' ? '店主' : '店员'}</span>
        ${a.bound ? '<span class="pill pill-green">已绑微信</span>' : ''}
      </div>
      ${a.id !== state.currentMerchant?.id ? `<button type="button" class="btn-danger btn-sm" data-action="delete-staff" data-id="${esc(a.id)}">删除</button>` : '<span class="pill pill-gray">当前账号</span>'}
    </div>
  `).join('') || `<div class="empty-state" style="padding:20px 12px">
    <div>暂无店员账号</div>
    <button type="button" class="btn-green btn-sm" data-action="focus-new-staff">立即添加店员</button>
  </div>`;
}

async function changePassword(){
  const oldPassword = document.getElementById('oldPwd').value;
  const newPassword = document.getElementById('newPwd').value;
  const confirmPwd = document.getElementById('confirmPwd').value;
  if (!oldPassword || !newPassword) return toast('请填写当前密码和新密码', 'error');
  if (newPassword.length < 6 || newPassword.length > 64) return toast('新密码长度应为 6–64 位', 'error');
  if (newPassword !== confirmPwd) return toast('两次输入的新密码不一致', 'error');
  const btn = document.getElementById('changePwdBtn');
  if (btn.disabled) return;
  btn.disabled = true;
  try {
    const res = await api('/admin/auth/password', 'POST', { oldPassword, newPassword });
    if (res.token) { adminKey = res.token; sessionStorage.setItem('mall.adminToken', adminKey); }
    document.getElementById('oldPwd').value = '';
    document.getElementById('newPwd').value = '';
    document.getElementById('confirmPwd').value = '';
    toast('密码修改成功，其他设备旧会话已下线', 'success');
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function createStaff(){
  const btn = document.getElementById('createStaffBtn');
  if (btn.disabled) return;
  const username = document.getElementById('newStaffUser').value.trim();
  const name = document.getElementById('newStaffName').value.trim();
  const password = document.getElementById('newStaffPwd').value;
  if (!username) return toast('请输入员工登录账号', 'error');
  if (!name) return toast('请输入员工姓名或称呼', 'error');
  if (!password || password.length < 6 || password.length > 64) return toast('初始密码不能为空且需为 6–64 位', 'error');
  btn.disabled = true;
  try {
    await api('/admin/staff', 'POST', {
      username,
      name,
      password,
      role: document.getElementById('newStaffRole').value
    });
    document.getElementById('newStaffUser').value = '';
    document.getElementById('newStaffName').value = '';
    document.getElementById('newStaffPwd').value = '';
    toast('员工账号已创建', 'success');
    refreshAll();
  } catch (e) { toast(e.message, 'error'); }
  finally { btn.disabled = false; }
}

async function deleteStaff(id){
  const st = state.staff.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除员工账号',
    message: `确定删除员工「${st ? st.name : id}」并立即吊销其登录状态吗？`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try { await api('/admin/staff/' + id, 'DELETE'); toast('账号已删除', 'success'); refreshAll(); } catch (e) { toast(e.message, 'error'); }
}

export {
  renderCategorySelects, renderProducts, renderCategories,
  syncCoverPreview, renderGalleryStrip, renderPresetChips, syncProductMediaUI,
  handleProductFiles, addSkuRow, openProductModal, saveProduct, toggleSale, deleteProduct,
  syncCategoryPreview, openCategoryModal, handleCategoryFile, saveCategory, deleteCategory,
  loadOrders, renderOrders, openShipModal, confirmShip, orderAct,
  renderMarketing, syncCampaignKindUI, openCampaignModal, saveCampaign, toggleCampaignActive, delCampaign,
  openCouponModal, saveCoupon, delCoupon,
  renderStore, saveStore,
  loadInquiries, renderInquiries, resolveInq,
  reloadStaff, renderAccount, changePassword, createStaff, deleteStaff
};
