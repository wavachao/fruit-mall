import { api, resolveImgUrl } from '../api.js';
import { state, appHooks } from '../store.js';
import {
  esc, yuan, toast, askConfirm, isImageUrl, findPreset,
  getPresetsForIndustry, getStorefront, normalizeHex, mixHex
} from '../utils.js';
import { uploadSingleFile } from '../components/uploader.js';

const QUICK_PALETTES = [
  {
    name: '便利超市蓝',
    primary: '#1668DC', primaryDark: '#0F4FB0', accent: '#FF5D22',
    headerBgLight: '#EFF6FF', headerBgDark: '#0F1B2E', meHeaderLight: '#1668DC', meHeaderDark: '#0F2547'
  },
  {
    name: '鲜果生鲜绿',
    primary: '#2D7A46', primaryDark: '#1F5E34', accent: '#FF5D22',
    headerBgLight: '#EDF6EF', headerBgDark: '#0F1F15', meHeaderLight: '#2D7A46', meHeaderDark: '#153420'
  },
  {
    name: '品质零售靛',
    primary: '#4F46E5', primaryDark: '#3730A3', accent: '#F59E0B',
    headerBgLight: '#EEF2FF', headerBgDark: '#13152B', meHeaderLight: '#4F46E5', meHeaderDark: '#1E1B4B'
  },
  {
    name: '暖茶烘焙棕',
    primary: '#B45309', primaryDark: '#854D0E', accent: '#EA580C',
    headerBgLight: '#FEF7EC', headerBgDark: '#23170D', meHeaderLight: '#B45309', meHeaderDark: '#3B230E'
  },
  {
    name: '轻奢美妆玫',
    primary: '#BE185D', primaryDark: '#831843', accent: '#7C3AED',
    headerBgLight: '#FDF2F8', headerBgDark: '#24101B', meHeaderLight: '#BE185D', meHeaderDark: '#43122A'
  },
  {
    name: '极简都市墨',
    primary: '#1F2937', primaryDark: '#111827', accent: '#10B981',
    headerBgLight: '#F3F4F6', headerBgDark: '#0F131A', meHeaderLight: '#1F2937', meHeaderDark: '#111827'
  }
];

const COLOR_FIELDS = [
  ['primary', '品牌主色'],
  ['primaryDark', '品牌深主色'],
  ['accent', '强调 / 价格色'],
  ['headerBgLight', '浅色顶部背景'],
  ['headerBgDark', '深色顶部背景'],
  ['meHeaderLight', '个人中心浅色头图'],
  ['meHeaderDark', '个人中心深色头图']
];

const MODULE_ITEMS = [
  ['enableFlashSale', '限时秒杀', '首页及营销频道限时特价抢购'],
  ['enableGroupBuy', '超值拼团', '多人拼团裂变优惠活动'],
  ['enablePointsCheckIn', '积分签到', '每日签到领积分与积分兑券'],
  ['enableLuckyDraw', '幸运抽奖', '积分大转盘互动营销玩法'],
  ['enablePrivilegePass', '特权卡 / 省钱卡', '储值抵扣卡购买与下单抵现'],
  ['enableReviews', '商品评价', '已购顾客多维度评分与带图晒单'],
  ['enableBusinessCard', '门店名片', '店主名片展示与一键拨号/导航'],
  ['enableOfficialSite', '品牌官网', '品牌故事、服务承诺与门店介绍'],
  ['enableInquiries', '企采咨询', '顾客留言与企业大宗采购咨询入口']
];

let loadingPresets = false;
let applyingPreset = false;
let savingStorefront = false;
let livePreviewDirty = false;
let eventsBound = false;
let activeUploadTarget = '';

function splitCommaList(raw) {
  return String(raw || '')
    .split(/[,，\n]/)
    .map(s => s.trim())
    .filter(Boolean);
}

function splitLines(raw) {
  return String(raw || '')
    .split('\n')
    .map(s => s.trim())
    .filter(Boolean);
}

function renderMediaThumb(val, fallbackText = '无图') {
  const v = String(val || '').trim();
  if (!v) return `<span>${esc(fallbackText)}</span>`;
  if (isImageUrl(v)) {
    return `<img src="${esc(resolveImgUrl(v))}" alt="" data-fallback="1">`;
  }
  const p = findPreset(v);
  if (p) {
    return `<div style="width:100%;height:100%;display:grid;place-items:center;background:${p[2]}22;color:${p[2]};font-weight:700;font-size:12px">${esc(p[1])}</div>`;
  }
  return `<span>${esc(v.slice(0, 6))}</span>`;
}

function renderPresetCards(sf) {
  if (loadingPresets && !state.presets) {
    return '<div class="empty-state" style="padding:20px">正在加载行业模板预设…</div>';
  }
  const data = state.presets;
  const items = Array.isArray(data) ? data : (Array.isArray(data?.items) ? data.items : []);
  if (!items.length) {
    return `<div class="empty-state" style="padding:20px">
      <div>暂未获取到行业预设模板</div>
      <button type="button" class="btn-ghost btn-sm" data-action="sf-reload-presets">重新加载预设</button>
    </div>`;
  }
  const currentId = (!Array.isArray(data) && data?.currentPresetId) || sf.presetId || '';
  return `<div class="sf-preset-grid">${items.map(p => {
    const isActive = p.id === currentId;
    const t = p.storefront?.theme || {};
    const primary = normalizeHex(t.primary, '#1668DC');
    const primaryDark = normalizeHex(t.primaryDark, mixHex(primary, '#000000', 0.24));
    const accent = normalizeHex(t.accent, '#FF5D22');
    const cats = Array.isArray(p.sampleCategories) ? p.sampleCategories : [];
    return `<article class="sf-preset-card ${isActive ? 'is-active' : ''}">
      <div class="sf-preset-banner" style="background:linear-gradient(135deg, ${esc(primary)} 0%, ${esc(primaryDark)} 100%)">
        <div style="min-width:0">
          <div class="sf-preset-banner-title">${esc(p.name || p.id)}</div>
          ${p.subtitle ? `<div class="sf-preset-banner-sub">${esc(p.subtitle)}</div>` : ''}
        </div>
        ${isActive ? '<span class="sf-preset-active-pill">当前启用</span>' : ''}
      </div>
      <div class="sf-preset-body">
        ${p.description ? `<p class="sf-preset-desc">${esc(p.description)}</p>` : ''}
        <div class="sf-preset-swatches">
          <span class="sf-swatch" style="background:${esc(primary)}" title="主色 ${esc(primary)}"></span>
          <span class="sf-swatch" style="background:${esc(primaryDark)}" title="深主色 ${esc(primaryDark)}"></span>
          <span class="sf-swatch" style="background:${esc(accent)}" title="强调色 ${esc(accent)}"></span>
          <span>默认店名：<b>${esc(p.defaultStoreName || '未命名')}</b></span>
        </div>
        ${cats.length ? `<div class="sf-preset-cats">${cats.map(c => `<span class="sf-preset-cat">${esc(c)}</span>`).join('')}</div>` : ''}
        <div class="sf-preset-meta">含 ${cats.length} 个示例分类 · ${Number(p.sampleProductCount || 0)} 款示例商品</div>
        <div class="sf-preset-actions">
          <button type="button" class="btn-green btn-sm" data-action="sf-apply-preset" data-preset-id="${esc(p.id)}" data-preset-name="${esc(p.name || p.id)}" data-replace="false" ${applyingPreset ? 'disabled' : ''}>
            仅切换主题与话术
          </button>
          <button type="button" class="btn-ghost btn-sm" data-action="sf-apply-preset" data-preset-id="${esc(p.id)}" data-preset-name="${esc(p.name || p.id)}" data-replace="true" ${applyingPreset ? 'disabled' : ''}>
            切换并导入示例商品库
          </button>
        </div>
      </div>
    </article>`;
  }).join('')}</div>`;
}

function buildPresetChipsHtml(targetField, currentVal, presetId) {
  const presets = getPresetsForIndustry(presetId);
  return presets.map(([k, n, color]) =>
    `<button type="button" class="preset-chip ${currentVal === k ? 'chosen' : ''}" data-action="sf-pick-media-preset" data-target="${esc(targetField)}" data-key="${esc(k)}"><span class="preset-dot" style="background:${color}"></span>${esc(n)}</button>`
  ).join('');
}

function syncLivePreviewFromForm() {
  const root = document.getElementById('storefrontRoot');
  if (!root) return;
  const readHex = (key, fallback) => {
    const el = root.querySelector(`[data-sf-hex="${key}"]`);
    return el ? normalizeHex(el.value, fallback) : fallback;
  };
  const sf = getStorefront(state.store);
  const draftStore = {
    ...(state.store || {}),
    storefront: {
      ...sf,
      theme: {
        ...sf.theme,
        primary: readHex('primary', sf.theme.primary),
        primaryDark: readHex('primaryDark', sf.theme.primaryDark),
        accent: readHex('accent', sf.theme.accent),
        brandBadgeText: (document.getElementById('sfBrandBadgeText')?.value || '').trim() || sf.theme.brandBadgeText,
        logoUrl: (document.getElementById('sfLogoUrl')?.value || '').trim()
      }
    }
  };
  livePreviewDirty = true;
  document.getElementById('sfLiveBanner')?.classList.remove('hidden');
  appHooks.applyStorefrontTheme(draftStore);
}

function syncMediaPreview(target) {
  const map = {
    logoUrl: ['sfLogoUrl', 'sfLogoPreview', '无Logo'],
    heroImage: ['sfHeroImage', 'sfHeroPreview', '无主图', 'sfHeroPresetBar'],
    siteHeroImage: ['sfSiteHeroImage', 'sfSiteHeroPreview', '无主图', 'sfSiteHeroPresetBar']
  };
  const cfg = map[target];
  if (!cfg) return;
  const val = (document.getElementById(cfg[0])?.value || '').trim();
  const box = document.getElementById(cfg[1]);
  if (box) box.innerHTML = renderMediaThumb(val, cfg[2]);
  if (cfg[3]) {
    const bar = document.getElementById(cfg[3]);
    if (bar) {
      bar.querySelectorAll('.preset-chip').forEach(btn => {
        btn.classList.toggle('chosen', btn.dataset.key === val);
      });
    }
  }
  if (target === 'logoUrl') {
    syncLivePreviewFromForm();
  }
}

export async function loadPresets(manual = false) {
  loadingPresets = true;
  try {
    const res = await api('/admin/presets');
    state.presets = res;
    renderStorefront();
    if (manual) toast('行业预设已刷新', 'info');
    return res;
  } catch (e) {
    if (manual) toast(e.message || '加载行业预设失败', 'error');
    renderStorefront();
    return null;
  } finally {
    loadingPresets = false;
  }
}

export function renderStorefront() {
  const root = document.getElementById('storefrontRoot');
  if (!root) return;
  const sf = getStorefront(state.store);
  const t = sf.theme;
  const term = sf.terminology;
  const mod = sf.modules;
  const priv = sf.privilege;
  const ana = sf.analyticsDefaults;

  const promises = [];
  for (let i = 0; i < 4; i++) {
    promises.push(t.promises[i] || { title: '', desc: '', icon: '' });
  }

  const paletteChipsHtml = QUICK_PALETTES.map((pal, idx) => `
    <button type="button" class="sf-palette-chip" data-action="sf-pick-palette" data-idx="${idx}">
      <span class="sf-palette-dots">
        <span style="background:${esc(pal.primary)}"></span>
        <span style="background:${esc(pal.accent)}"></span>
      </span>
      <span>${esc(pal.name)}</span>
    </button>
  `).join('');

  const colorFieldsHtml = COLOR_FIELDS.map(([key, label]) => {
    const hex = normalizeHex(t[key], '#1668DC');
    return `<div class="sf-color-field">
      <label for="sfColorHex-${esc(key)}">${esc(label)}</label>
      <div class="sf-color-input-wrap">
        <input type="color" id="sfColorPick-${esc(key)}" data-sf-color="${esc(key)}" value="${esc(hex)}" aria-label="${esc(label)}取色器">
        <input type="text" id="sfColorHex-${esc(key)}" data-sf-hex="${esc(key)}" value="${esc(hex.toUpperCase())}" maxlength="7" placeholder="#1668DC">
      </div>
    </div>`;
  }).join('');

  const promiseRowsHtml = promises.map((p, idx) => `
    <div class="sf-promise-item" data-promise-idx="${idx}">
      <div class="sf-promise-head">服务承诺 ${idx + 1}</div>
      <div class="grid-2" style="gap:8px">
        <div class="field" style="margin-bottom:6px">
          <label for="sfPromiseTitle-${idx}">标题</label>
          <input id="sfPromiseTitle-${idx}" class="sf-promise-title" maxlength="16" placeholder="如：正品保障" value="${esc(p.title)}">
        </div>
        <div class="field" style="margin-bottom:6px">
          <label for="sfPromiseIcon-${idx}">图标代号（选填）</label>
          <input id="sfPromiseIcon-${idx}" class="sf-promise-icon" maxlength="20" placeholder="如：shield / truck" value="${esc(p.icon)}">
        </div>
      </div>
      <div class="field" style="margin-bottom:0">
        <label for="sfPromiseDesc-${idx}">说明文案</label>
        <input id="sfPromiseDesc-${idx}" class="sf-promise-desc" maxlength="40" placeholder="如：源头直采严控品质" value="${esc(p.desc)}">
      </div>
    </div>
  `).join('');

  const modulesHtml = MODULE_ITEMS.map(([key, title, desc]) => {
    const checked = mod[key] !== false;
    return `<label class="sf-switch-card ${checked ? 'is-on' : ''}" for="sfMod-${esc(key)}">
      <div style="min-width:0">
        <div class="sf-switch-title">${esc(title)}</div>
        <div class="sf-switch-desc">${esc(desc)}</div>
      </div>
      <span class="sf-toggle">
        <input type="checkbox" id="sfMod-${esc(key)}" data-sf-module="${esc(key)}" ${checked ? 'checked' : ''}>
        <span class="sf-toggle-track"></span>
      </span>
    </label>`;
  }).join('');

  root.innerHTML = `
    <input type="file" id="sfImageUploadInput" accept="image/jpeg,image/png,image/webp" hidden>

    <div id="sfLiveBanner" class="sf-live-banner ${livePreviewDirty ? '' : 'hidden'}">
      <span>正在实时预览未保存的视觉配色，点击「保存店铺装修配置」后同步至小程序全端。</span>
      <button type="button" class="btn-ghost btn-sm" data-action="sf-reset">还原已保存配置</button>
    </div>

    <!-- Card 1: Industry Presets -->
    <div class="card">
      <div class="card-title">
        <div class="card-title-left">
          <div class="icon-badge"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/></svg></div>
          <span>1. 行业模板预设</span>
        </div>
        <button type="button" class="btn-ghost btn-sm" data-action="sf-reload-presets">刷新模板</button>
      </div>
      ${renderPresetCards(sf)}
    </div>

    <!-- Card 2: Theme & Hero -->
    <div class="card">
      <div class="card-title">
        <div class="card-title-left">
          <div class="icon-badge orange"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="13.5" cy="6.5" r=".5" fill="currentColor"/><circle cx="17.5" cy="10.5" r=".5" fill="currentColor"/><circle cx="8.5" cy="7.5" r=".5" fill="currentColor"/><circle cx="6.5" cy="12.5" r=".5" fill="currentColor"/><path d="M12 2C6.5 2 2 6.5 2 12s4.5 10 10 10c.926 0 1.648-.746 1.648-1.688 0-.437-.18-.835-.437-1.125-.29-.289-.438-.652-.438-1.125a1.64 1.64 0 0 1 1.668-1.668h1.996c3.051 0 5.555-2.503 5.555-5.554C21.965 6.012 17.461 2 12 2Z"/></svg></div>
          <span>2. 品牌视觉与首页装修</span>
        </div>
        <span class="pill pill-green">调色实时预览</span>
      </div>

      <div class="sf-section-label"><span>快捷精选配色方案</span></div>
      <div class="sf-palette-bar">${paletteChipsHtml}</div>

      <div class="sf-color-grid">${colorFieldsHtml}</div>

      <div class="sf-section-label"><span>品牌标识与 Logo</span></div>
      <div class="grid-2">
        <div class="field">
          <label for="sfBrandBadgeText">品牌徽章短字（1–2 字，未上传 Logo 时展示）</label>
          <input id="sfBrandBadgeText" maxlength="4" placeholder="如：超 / 鲜 / 序" value="${esc(t.brandBadgeText)}">
        </div>
        <div class="field">
          <label for="sfLogoUrl">品牌 Logo 图片</label>
          <div class="sf-media-row">
            <div class="sf-media-preview" id="sfLogoPreview">${renderMediaThumb(t.logoUrl, '无Logo')}</div>
            <div class="sf-media-controls">
              <div class="row" style="gap:6px">
                <input id="sfLogoUrl" style="flex:1" placeholder="图片地址或点击上传" value="${esc(t.logoUrl)}">
                <button type="button" class="btn-ghost btn-sm" data-action="sf-upload-image" data-target="logoUrl">上传 Logo</button>
                <button type="button" class="btn-ghost btn-sm" data-action="sf-clear-media" data-target="logoUrl">清除</button>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="sf-section-label"><span>小程序首页主图与文案</span></div>
      <div class="field">
        <label for="sfHeroImage">首页主图（支持上传真实图或选择内置行业图）</label>
        <div class="sf-media-row">
          <div class="sf-media-preview wide" id="sfHeroPreview">${renderMediaThumb(t.heroImage, '无主图')}</div>
          <div class="sf-media-controls">
            <div class="row" style="gap:6px">
              <input id="sfHeroImage" style="flex:1" placeholder="图片地址或内置代号（如 market-hero）" value="${esc(t.heroImage)}">
              <button type="button" class="btn-ghost btn-sm" data-action="sf-upload-image" data-target="heroImage">上传主图</button>
            </div>
          </div>
        </div>
        <div class="preset-bar" id="sfHeroPresetBar">${buildPresetChipsHtml('heroImage', t.heroImage, sf.presetId)}</div>
      </div>

      <div class="grid-3">
        <div class="field">
          <label for="sfHeroBadge">首页角标文案</label>
          <input id="sfHeroBadge" maxlength="20" placeholder="如：品质直供" value="${esc(t.heroBadge)}">
        </div>
        <div class="field">
          <label for="sfHeroTitle">首页主标题</label>
          <input id="sfHeroTitle" maxlength="32" placeholder="如：每日精选好物" value="${esc(t.heroTitle)}">
        </div>
        <div class="field">
          <label for="sfHeroSubtitle">首页副标题</label>
          <input id="sfHeroSubtitle" maxlength="50" placeholder="如：同城极速送达 · 到店便捷自提" value="${esc(t.heroSubtitle)}">
        </div>
      </div>

      <div class="sf-section-label"><span>品牌官网主图与标语</span></div>
      <div class="grid-2">
        <div class="field">
          <label for="sfSiteHeroImage">官网主图</label>
          <div class="sf-media-row">
            <div class="sf-media-preview wide" id="sfSiteHeroPreview">${renderMediaThumb(t.siteHeroImage, '无主图')}</div>
            <div class="sf-media-controls">
              <div class="row" style="gap:6px">
                <input id="sfSiteHeroImage" style="flex:1" placeholder="图片地址或内置代号" value="${esc(t.siteHeroImage)}">
                <button type="button" class="btn-ghost btn-sm" data-action="sf-upload-image" data-target="siteHeroImage">上传</button>
              </div>
            </div>
          </div>
          <div class="preset-bar" id="sfSiteHeroPresetBar">${buildPresetChipsHtml('siteHeroImage', t.siteHeroImage, sf.presetId)}</div>
        </div>
        <div class="field">
          <label for="sfSiteTagline">品牌官网 Slogan</label>
          <textarea id="sfSiteTagline" rows="3" maxlength="100" placeholder="如：用心严选每一件日常好物">${esc(t.siteTagline)}</textarea>
        </div>
      </div>

      <div class="sf-section-label"><span>服务承诺卡片（首页 / 官网展示 4 项）</span></div>
      <div class="sf-promise-grid">${promiseRowsHtml}</div>
    </div>

    <!-- Card 3: Terminology & Reviews -->
    <div class="card">
      <div class="card-title">
        <div class="card-title-left">
          <div class="icon-badge"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z"/></svg></div>
          <span>3. 行业术语与评价定制</span>
        </div>
      </div>

      <div class="grid-3">
        <div class="field"><label for="sfMemberTerm">会员称呼</label><input id="sfMemberTerm" maxlength="16" placeholder="如：邻里会员 / 会员" value="${esc(term.memberTerm)}"></div>
        <div class="field"><label for="sfAnonymousAuthor">匿名评价称呼</label><input id="sfAnonymousAuthor" maxlength="16" placeholder="如：匿名顾客" value="${esc(term.anonymousAuthor)}"></div>
        <div class="field"><label for="sfDefaultCity">默认城市</label><input id="sfDefaultCity" maxlength="20" placeholder="如：长沙市" value="${esc(term.defaultCity)}"></div>
        <div class="field"><label for="sfOriginLabel">商品来源/属性标签</label><input id="sfOriginLabel" maxlength="16" placeholder="如：品牌 / 产地" value="${esc(term.originLabel)}"></div>
        <div class="field"><label for="sfOriginFallback">来源兜底文案</label><input id="sfOriginFallback" maxlength="24" placeholder="如：门店严选" value="${esc(term.originFallback)}"></div>
        <div class="field"><label for="sfHomeRecommendTitle">首页推荐区标题</label><input id="sfHomeRecommendTitle" maxlength="24" placeholder="如：门店热销推荐" value="${esc(term.homeRecommendTitle)}"></div>
      </div>

      <div class="grid-2">
        <div class="field"><label for="sfSearchPlaceholder">搜索框占位文案</label><input id="sfSearchPlaceholder" maxlength="40" value="${esc(term.searchPlaceholder)}"></div>
        <div class="field"><label for="sfHotKeywords">热门搜索词（逗号分隔）</label><input id="sfHotKeywords" placeholder="如：鲜奶,抽纸,矿泉水,零食" value="${esc((term.hotKeywords || []).join(', '))}"></div>
        <div class="field"><label for="sfB2bBannerText">企业采购 / 团购横幅文案</label><input id="sfB2bBannerText" maxlength="80" value="${esc(term.b2bBannerText)}"></div>
        <div class="field"><label for="sfEmptyShippingTip">未达包邮提示文案</label><input id="sfEmptyShippingTip" maxlength="60" value="${esc(term.emptyShippingTip)}"></div>
        <div class="field"><label for="sfReferralTitle">分享邀请标题</label><input id="sfReferralTitle" maxlength="40" value="${esc(term.referralTitle)}"></div>
        <div class="field"><label for="sfReferralSubtitle">分享邀请副标题</label><input id="sfReferralSubtitle" maxlength="60" value="${esc(term.referralSubtitle)}"></div>
        <div class="field"><label for="sfOrderNotePlaceholder">下单备注占位提示</label><input id="sfOrderNotePlaceholder" maxlength="60" value="${esc(term.orderNotePlaceholder)}"></div>
        <div class="field"><label for="sfDefaultGoodsDesc">商品默认描述兜底</label><input id="sfDefaultGoodsDesc" maxlength="60" value="${esc(term.defaultGoodsDesc)}"></div>
        <div class="field"><label for="sfDeliveredNote">同城送达默认备注</label><input id="sfDeliveredNote" maxlength="60" value="${esc(term.deliveredNote)}"></div>
        <div class="field"><label for="sfSkuUnitTemplates">SKU 规格单位推荐模板（逗号分隔）</label><input id="sfSkuUnitTemplates" placeholder="如：500ml, 1L, 整箱, 1提" value="${esc((term.skuUnitTemplates || []).join(', '))}"></div>
      </div>

      <div class="sf-section-label"><span>商品评价维度与快捷话术</span></div>
      <div class="grid-3">
        <div class="field"><label for="sfRevDim0">评价维度 1</label><input id="sfRevDim0" maxlength="10" placeholder="如：商品品质" value="${esc(term.reviewDimensions[0] || '')}"></div>
        <div class="field"><label for="sfRevDim1">评价维度 2</label><input id="sfRevDim1" maxlength="10" placeholder="如：包装外观" value="${esc(term.reviewDimensions[1] || '')}"></div>
        <div class="field"><label for="sfRevDim2">评价维度 3</label><input id="sfRevDim2" maxlength="10" placeholder="如：物流服务" value="${esc(term.reviewDimensions[2] || '')}"></div>
      </div>

      <div class="grid-2">
        <div class="field"><label for="sfReviewQuickTags">顾客评价快捷标签（逗号分隔）</label><input id="sfReviewQuickTags" placeholder="如：品质很赞, 包装完好, 配送很快" value="${esc((term.reviewQuickTags || []).join(', '))}"></div>
        <div class="field"><label for="sfReviewPlaceholder">评价输入框提示文案</label><input id="sfReviewPlaceholder" maxlength="80" value="${esc(term.reviewPlaceholder)}"></div>
      </div>

      <div class="field">
        <label for="sfMerchantQuickReplies">商家快捷回复话术（每行一条，用于评价管理一键填入）</label>
        <textarea id="sfMerchantQuickReplies" rows="4" placeholder="每行输入一条快捷回复话术">${esc((term.merchantQuickReplies || []).join('\n'))}</textarea>
      </div>

      <div class="sf-section-label"><span>微信即时配送货物类目</span></div>
      <div class="grid-2">
        <div class="field" style="margin-bottom:0"><label for="sfCargoFirst">货物一级类目 (cargoFirstClass)</label><input id="sfCargoFirst" maxlength="24" placeholder="如：食品饮料" value="${esc(term.cargoFirstClass)}"></div>
        <div class="field" style="margin-bottom:0"><label for="sfCargoSecond">货物二级类目 (cargoSecondClass)</label><input id="sfCargoSecond" maxlength="24" placeholder="如：商超百货" value="${esc(term.cargoSecondClass)}"></div>
      </div>
    </div>

    <!-- Card 4: Modules -->
    <div class="card">
      <div class="card-title">
        <div class="card-title-left">
          <div class="icon-badge"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><rect width="20" height="12" x="2" y="6" rx="6" ry="6"/><circle cx="16" cy="12" r="2"/></svg></div>
          <span>4. 功能模块开关</span>
        </div>
        <span class="pill pill-gray">按需裁剪小程序入口</span>
      </div>
      <div class="sf-switch-grid">${modulesHtml}</div>
    </div>

    <!-- Card 5: Privilege Pass & Analytics Defaults -->
    <div class="card">
      <div class="card-title">
        <div class="card-title-left">
          <div class="icon-badge orange"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><rect width="20" height="14" x="2" y="5" rx="2"/><line x1="2" x2="22" y1="10" y2="10"/></svg></div>
          <span>5. 特权卡与 BI 经营参数</span>
        </div>
      </div>

      <div class="sf-section-label"><span>特权卡 / 省钱卡配置</span></div>
      <div class="grid-2">
        <div class="field"><label for="sfPrivTitle">特权卡名称</label><input id="sfPrivTitle" maxlength="24" placeholder="如：邻里省钱卡" value="${esc(priv.title)}"></div>
        <div class="field"><label for="sfPrivDays">有效期（天）</label><input id="sfPrivDays" type="number" min="1" max="3650" value="${Number(priv.days || 365)}"></div>
        <div class="field"><label for="sfPrivPrice">售卖价格（元）</label><input id="sfPrivPrice" type="number" step="0.01" min="0" value="${esc(yuan(priv.price))}"></div>
        <div class="field"><label for="sfPrivValue">可用抵扣面值（元）</label><input id="sfPrivValue" type="number" step="0.01" min="0" value="${esc(yuan(priv.value))}"></div>
      </div>
      <div class="field">
        <label for="sfPrivRules">使用规则说明</label>
        <textarea id="sfPrivRules" rows="2" maxlength="300" placeholder="说明特权卡抵扣方式、适用商品及叠加规则">${esc(priv.rules)}</textarea>
      </div>

      <div class="sf-section-label"><span>经营分析与智能补货默认参数</span></div>
      <div class="grid-3">
        <div class="field" style="margin-bottom:0">
          <label for="sfDefaultMarginPct">默认参考毛利率 (%)</label>
          <input id="sfDefaultMarginPct" type="number" min="1" max="95" step="1" value="${Number(ana.defaultMarginPct || 28)}">
        </div>
        <div class="field" style="margin-bottom:0">
          <label for="sfDefaultSafetyDays">默认安全库存天数（天）</label>
          <input id="sfDefaultSafetyDays" type="number" min="1" max="180" step="1" value="${Number(ana.defaultSafetyDays || 15)}">
        </div>
        <div class="field" style="margin-bottom:0">
          <label for="sfLowStockThreshold">低库存预警阈值（件）</label>
          <input id="sfLowStockThreshold" type="number" min="1" max="9999" step="1" value="${Number(ana.lowStockThreshold || 10)}">
        </div>
      </div>
    </div>

    <div class="sf-save-footer">
      <button type="button" class="btn-ghost" data-action="sf-reset">还原已保存配置</button>
      <button type="button" class="btn-primary" data-action="save-storefront" ${savingStorefront ? 'disabled' : ''}>
        ${savingStorefront ? '正在保存…' : '保存店铺装修配置'}
      </button>
    </div>
  `;
}

function collectStorefrontPayload() {
  const sf = getStorefront(state.store);
  const root = document.getElementById('storefrontRoot');
  const getVal = id => (document.getElementById(id)?.value || '').trim();
  const getHex = (key, fallback) => {
    const inp = root?.querySelector(`[data-sf-hex="${key}"]`);
    return normalizeHex(inp?.value, fallback).toUpperCase();
  };

  const promises = [];
  for (let i = 0; i < 4; i++) {
    const title = getVal(`sfPromiseTitle-${i}`);
    const desc = getVal(`sfPromiseDesc-${i}`);
    const icon = getVal(`sfPromiseIcon-${i}`);
    if (title || desc) {
      promises.push({ title, desc, icon });
    }
  }

  const dims = [
    getVal('sfRevDim0') || sf.terminology.reviewDimensions[0],
    getVal('sfRevDim1') || sf.terminology.reviewDimensions[1],
    getVal('sfRevDim2') || sf.terminology.reviewDimensions[2]
  ];

  const modules = {};
  for (const [key] of MODULE_ITEMS) {
    modules[key] = !!document.getElementById(`sfMod-${key}`)?.checked;
  }

  const privPriceYuan = Number(getVal('sfPrivPrice'));
  const privValueYuan = Number(getVal('sfPrivValue'));
  const privDays = parseInt(getVal('sfPrivDays'), 10);
  const defaultMarginPct = parseInt(getVal('sfDefaultMarginPct'), 10);
  const defaultSafetyDays = parseInt(getVal('sfDefaultSafetyDays'), 10);
  const lowStockThreshold = parseInt(getVal('sfLowStockThreshold'), 10);

  if (!Number.isFinite(privPriceYuan) || privPriceYuan < 0) {
    throw new Error('特权卡售价不能为负数');
  }
  if (!Number.isFinite(privValueYuan) || privValueYuan < 0) {
    throw new Error('特权卡可用面值不能为负数');
  }
  if (!Number.isInteger(privDays) || privDays < 1 || privDays > 3650) {
    throw new Error('特权卡有效期应为 1–3650 天');
  }
  if (!Number.isInteger(defaultMarginPct) || defaultMarginPct < 1 || defaultMarginPct > 95) {
    throw new Error('默认参考毛利率应为 1–95 的整数');
  }
  if (!Number.isInteger(defaultSafetyDays) || defaultSafetyDays < 1 || defaultSafetyDays > 180) {
    throw new Error('默认安全库存天数应为 1–180 的整数');
  }
  if (!Number.isInteger(lowStockThreshold) || lowStockThreshold < 1 || lowStockThreshold > 9999) {
    throw new Error('低库存预警阈值应为 1–9999 的整数');
  }

  return {
    presetId: sf.presetId,
    theme: {
      primary: getHex('primary', sf.theme.primary),
      primaryDark: getHex('primaryDark', sf.theme.primaryDark),
      accent: getHex('accent', sf.theme.accent),
      headerBgLight: getHex('headerBgLight', sf.theme.headerBgLight),
      headerBgDark: getHex('headerBgDark', sf.theme.headerBgDark),
      meHeaderLight: getHex('meHeaderLight', sf.theme.meHeaderLight),
      meHeaderDark: getHex('meHeaderDark', sf.theme.meHeaderDark),
      brandBadgeText: getVal('sfBrandBadgeText'),
      logoUrl: getVal('sfLogoUrl'),
      heroImage: getVal('sfHeroImage'),
      heroBadge: getVal('sfHeroBadge'),
      heroTitle: getVal('sfHeroTitle'),
      heroSubtitle: getVal('sfHeroSubtitle'),
      siteHeroImage: getVal('sfSiteHeroImage'),
      siteTagline: getVal('sfSiteTagline'),
      promises
    },
    terminology: {
      memberTerm: getVal('sfMemberTerm'),
      anonymousAuthor: getVal('sfAnonymousAuthor'),
      originLabel: getVal('sfOriginLabel'),
      originFallback: getVal('sfOriginFallback'),
      searchPlaceholder: getVal('sfSearchPlaceholder'),
      hotKeywords: splitCommaList(getVal('sfHotKeywords')),
      homeRecommendTitle: getVal('sfHomeRecommendTitle'),
      emptyShippingTip: getVal('sfEmptyShippingTip'),
      b2bBannerText: getVal('sfB2bBannerText'),
      referralTitle: getVal('sfReferralTitle'),
      referralSubtitle: getVal('sfReferralSubtitle'),
      orderNotePlaceholder: getVal('sfOrderNotePlaceholder'),
      defaultGoodsDesc: getVal('sfDefaultGoodsDesc'),
      deliveredNote: getVal('sfDeliveredNote'),
      defaultCity: getVal('sfDefaultCity'),
      reviewDimensions: dims,
      reviewQuickTags: splitCommaList(getVal('sfReviewQuickTags')),
      merchantQuickReplies: splitLines(document.getElementById('sfMerchantQuickReplies')?.value || ''),
      reviewPlaceholder: getVal('sfReviewPlaceholder'),
      skuUnitTemplates: splitCommaList(getVal('sfSkuUnitTemplates')),
      cargoFirstClass: getVal('sfCargoFirst'),
      cargoSecondClass: getVal('sfCargoSecond')
    },
    modules,
    privilege: {
      id: sf.privilege.id || 'vip-pass',
      title: getVal('sfPrivTitle') || '特权卡',
      price: Math.round(privPriceYuan * 100),
      value: Math.round(privValueYuan * 100),
      days: privDays,
      rules: getVal('sfPrivRules')
    },
    analyticsDefaults: {
      defaultMarginPct,
      defaultSafetyDays,
      lowStockThreshold
    }
  };
}

export async function saveStorefront() {
  if (savingStorefront) return;
  let storefront;
  try {
    storefront = collectStorefrontPayload();
  } catch (e) {
    return toast(e.message, 'error');
  }

  savingStorefront = true;
  const topBtn = document.getElementById('saveStorefrontBtn');
  if (topBtn) {
    topBtn.disabled = true;
    topBtn.textContent = '正在保存…';
  }
  try {
    const baseStore = state.store || {};
    const payload = {
      ...baseStore,
      storefront
    };
    const updated = await api('/admin/store', 'PUT', payload);
    state.store = (updated && typeof updated === 'object' && updated.name) ? updated : payload;
    livePreviewDirty = false;
    if (!state.replenishDaysManual) {
      state.replenishDays = storefront.analyticsDefaults.defaultSafetyDays;
    }
    appHooks.applyStorefrontTheme(state.store);
    toast('店铺装修配置已保存并生效', 'success');
    await appHooks.refreshAll(false);
  } catch (e) {
    toast(e.message || '保存装修配置失败', 'error');
  } finally {
    savingStorefront = false;
    if (topBtn) {
      topBtn.disabled = false;
      topBtn.textContent = '保存店铺装修配置';
    }
    renderStorefront();
  }
}

async function applyPreset(presetId, presetName, replaceCatalog) {
  if (!presetId || applyingPreset) return;
  const ok = await askConfirm({
    title: replaceCatalog ? `切换「${presetName}」并导入示例商品库` : `切换「${presetName}」主题与话术`,
    message: replaceCatalog
      ? `确定切换至「${presetName}」并导入示例商品库吗？该操作将替换现有的商品分类、商品和营销活动（历史订单、会员与评价数据将被保留）。`
      : `确定应用「${presetName}」的主题配色、行业话术、模块开关、配送及经营默认参数吗？现有商品分类与商品库将完整保留。`,
    okText: replaceCatalog ? '确认切换并导入' : '确认切换',
    danger: replaceCatalog
  });
  if (!ok) return;

  applyingPreset = true;
  renderStorefront();
  try {
    const res = await api('/admin/presets/apply', 'POST', {
      presetId,
      applyTheme: true,
      applyTerminology: true,
      applyDelivery: true,
      applyModules: true,
      applyPrivilege: true,
      applyAnalytics: true,
      applyStoreCopy: true,
      replaceCatalog: !!replaceCatalog
    });
    if (res && res.store) {
      state.store = res.store;
    }
    if (state.presets && !Array.isArray(state.presets)) {
      state.presets.currentPresetId = presetId;
    }
    livePreviewDirty = false;
    state.replenishDaysManual = false;
    appHooks.applyStorefrontTheme(state.store);
    const msg = (res?.catalogReplaced ?? res?.replacedCatalog)
      ? `已切换至「${presetName}」，导入 ${Number(res.categoryCount || 0)} 个分类、${Number(res.productCount || 0)} 款商品、${Number(res.campaignCount || 0)} 个活动`
      : `已切换至「${presetName}」主题与行业话术`;
    toast(msg, 'success');
    await Promise.all([
      appHooks.refreshAll(false),
      loadPresets(false)
    ]);
  } catch (e) {
    toast(e.message || '应用行业预设失败', 'error');
  } finally {
    applyingPreset = false;
    renderStorefront();
  }
}

async function handleImageUpload(file) {
  if (!file || !activeUploadTarget) return;
  const target = activeUploadTarget;
  const inputMap = {
    logoUrl: 'sfLogoUrl',
    heroImage: 'sfHeroImage',
    siteHeroImage: 'sfSiteHeroImage'
  };
  const inputId = inputMap[target];
  try {
    toast('正在上传图片…', 'info');
    const url = await uploadSingleFile(file);
    const inp = document.getElementById(inputId);
    if (inp) inp.value = url;
    syncMediaPreview(target);
    toast('图片上传成功，别忘了保存装修配置', 'success');
  } catch (e) {
    toast(e.message || '图片上传失败', 'error');
  } finally {
    const fileInput = document.getElementById('sfImageUploadInput');
    if (fileInput) fileInput.value = '';
    activeUploadTarget = '';
  }
}

export function handleStorefrontAction(act, btn) {
  switch (act) {
    case 'save-storefront':
      saveStorefront();
      return true;
    case 'sf-reload-presets':
      loadPresets(true);
      return true;
    case 'sf-apply-preset':
      applyPreset(btn.dataset.presetId, btn.dataset.presetName || btn.dataset.presetId, btn.dataset.replace === 'true');
      return true;
    case 'sf-reset':
      livePreviewDirty = false;
      appHooks.applyStorefrontTheme(state.store);
      renderStorefront();
      toast('已还原为当前已保存配置', 'info');
      return true;
    case 'sf-pick-palette': {
      const pal = QUICK_PALETTES[Number(btn.dataset.idx)];
      if (!pal) return true;
      const root = document.getElementById('storefrontRoot');
      if (root) {
        for (const [key] of COLOR_FIELDS) {
          const val = normalizeHex(pal[key], '#1668DC');
          const picker = root.querySelector(`[data-sf-color="${key}"]`);
          const hexInp = root.querySelector(`[data-sf-hex="${key}"]`);
          if (picker) picker.value = val;
          if (hexInp) hexInp.value = val.toUpperCase();
        }
      }
      syncLivePreviewFromForm();
      toast(`已预览「${pal.name}」配色方案`, 'info');
      return true;
    }
    case 'sf-upload-image': {
      activeUploadTarget = btn.dataset.target || '';
      document.getElementById('sfImageUploadInput')?.click();
      return true;
    }
    case 'sf-clear-media': {
      const target = btn.dataset.target || '';
      const idMap = { logoUrl: 'sfLogoUrl', heroImage: 'sfHeroImage', siteHeroImage: 'sfSiteHeroImage' };
      const inp = document.getElementById(idMap[target]);
      if (inp) inp.value = '';
      syncMediaPreview(target);
      return true;
    }
    case 'sf-pick-media-preset': {
      const target = btn.dataset.target || '';
      const key = btn.dataset.key || '';
      const idMap = { heroImage: 'sfHeroImage', siteHeroImage: 'sfSiteHeroImage' };
      const inp = document.getElementById(idMap[target]);
      if (inp) inp.value = key;
      syncMediaPreview(target);
      return true;
    }
    default:
      return false;
  }
}

export function bindStorefrontEvents() {
  if (eventsBound) return;
  eventsBound = true;

  document.addEventListener('input', e => {
    const el = e.target;
    if (!el || !el.closest('#storefrontRoot')) return;

    if (el.dataset.sfColor) {
      const key = el.dataset.sfColor;
      const hexInp = document.getElementById(`sfColorHex-${key}`);
      if (hexInp) hexInp.value = el.value.toUpperCase();
      if (key === 'primary' || key === 'primaryDark' || key === 'accent') {
        syncLivePreviewFromForm();
      }
      return;
    }

    if (el.dataset.sfHex) {
      const key = el.dataset.sfHex;
      const raw = el.value.trim();
      if (/^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(raw)) {
        const norm = normalizeHex(raw);
        const picker = document.getElementById(`sfColorPick-${key}`);
        if (picker) picker.value = norm;
        if (key === 'primary' || key === 'primaryDark' || key === 'accent') {
          syncLivePreviewFromForm();
        }
      }
      return;
    }

    if (el.id === 'sfBrandBadgeText') {
      syncLivePreviewFromForm();
      return;
    }
    if (el.id === 'sfLogoUrl') {
      syncMediaPreview('logoUrl');
      return;
    }
    if (el.id === 'sfHeroImage') {
      syncMediaPreview('heroImage');
      return;
    }
    if (el.id === 'sfSiteHeroImage') {
      syncMediaPreview('siteHeroImage');
    }
  });

  document.addEventListener('change', e => {
    const el = e.target;
    if (!el || !el.closest('#storefrontRoot')) return;

    if (el.id === 'sfImageUploadInput' && el.files?.[0]) {
      handleImageUpload(el.files[0]);
      return;
    }
    if (el.dataset.sfModule) {
      const card = el.closest('.sf-switch-card');
      if (card) card.classList.toggle('is-on', !!el.checked);
    }
  });
}
