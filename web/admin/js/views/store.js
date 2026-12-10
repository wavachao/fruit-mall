import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import { toast, esc, yuan } from '../utils.js';

function fenFromInput(id, fallback = 0) {
  const el = document.getElementById(id);
  if (!el) return fallback;
  const n = Number(el.value);
  if (!Number.isFinite(n) || n < 0) return fallback;
  return Math.round(n * 100);
}

function numFromInput(id, fallback = 0) {
  const el = document.getElementById(id);
  if (!el) return fallback;
  const n = Number(el.value);
  if (!Number.isFinite(n) || n < 0) return fallback;
  return n;
}

export function renderStore() {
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

  const cfg = s.deliveryConfig || {};
  const setVal = (id, v) => { const el = document.getElementById(id); if (el) el.value = v; };
  const setChk = (id, v) => { const el = document.getElementById(id); if (el) el.checked = !!v; };

  setChk('dlLocalEnabled', cfg.localEnabled !== false);
  setChk('dlPickupEnabled', cfg.pickupEnabled !== false);
  setChk('dlExpressEnabled', cfg.expressEnabled !== false);
  setVal('dlLocalMin', yuan(cfg.localMinOrder != null ? cfg.localMinOrder : 2900));
  setVal('dlLocalBaseFee', yuan(cfg.localBaseFee != null ? cfg.localBaseFee : 500));
  setVal('dlLocalFree', yuan(cfg.localFreeThreshold != null ? cfg.localFreeThreshold : 9900));
  setVal('dlLocalMaxRadius', cfg.localMaxRadiusKm != null ? cfg.localMaxRadiusKm : 5);
  setVal('dlLocalBaseDist', cfg.localBaseDistanceKm != null ? cfg.localBaseDistanceKm : 3);
  setVal('dlLocalExtraFee', yuan(cfg.localExtraFeePerKm != null ? cfg.localExtraFeePerKm : 200));
  setVal('dlExpressFee', yuan(cfg.expressBaseFee != null ? cfg.expressBaseFee : 800));
  setVal('dlExpressFree', yuan(cfg.expressFreeThreshold != null ? cfg.expressFreeThreshold : 9900));
  setVal('dlPickupNote', cfg.pickupNote || '到店后请向店员出示订单中的 6 位自提核销码');
  setVal('dlTimeSlots', Array.isArray(cfg.timeSlots) ? cfg.timeSlots.join('\n') : '');

  const caps = state.deliveryCapabilities;
  const badgeEl = document.getElementById('deliveryCapBadges');
  if (badgeEl) {
    if (!caps) {
      badgeEl.innerHTML = '';
    } else {
      const items = [
        [caps.wechatInstantReady, '微信即时配送：已接入', '微信即时配送：未配密钥（默认门店自配）'],
        [caps.kuaidi100Ready, '快递100 轨迹：已接入', '快递100 轨迹：未配密钥'],
        [caps.tencentLbsReady, '腾讯位置服务：骑行算距已启用', '距离计算：Haversine 球面兜底'],
        [caps.wechatShippingUploadReady, '微信发货合规上报：已开启', '微信发货合规上报：未开启']
      ];
      badgeEl.innerHTML = items.map(([ok, yesLbl, noLbl]) =>
        `<span class="pill ${ok ? 'pill-green' : 'pill-gray'}">${esc(ok ? yesLbl : noLbl)}</span>`
      ).join('');
    }
  }
}

export async function saveStore() {
  const btn = document.getElementById('saveStoreBtn');
  if (btn.disabled) return;
  const name = document.getElementById('stName').value.trim();
  if (!name) return toast('店铺名称不能为空', 'error');

  const localEnabled = !!document.getElementById('dlLocalEnabled')?.checked;
  const pickupEnabled = !!document.getElementById('dlPickupEnabled')?.checked;
  const expressEnabled = !!document.getElementById('dlExpressEnabled')?.checked;
  if (!localEnabled && !pickupEnabled && !expressEnabled) {
    return toast('请至少开启一种配送 / 自提方式', 'error');
  }
  const timeSlots = (document.getElementById('dlTimeSlots')?.value || '')
    .split('\n')
    .map(s => s.trim())
    .filter(Boolean);

  btn.disabled = true;
  try {
    const payload = {
      ...(state.store || {}),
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
      description: document.getElementById('stDesc').value.trim(),
      deliveryConfig: {
        configured: true,
        localEnabled,
        localMinOrder: fenFromInput('dlLocalMin', 2900),
        localBaseFee: fenFromInput('dlLocalBaseFee', 500),
        localFreeThreshold: fenFromInput('dlLocalFree', 9900),
        localMaxRadiusKm: numFromInput('dlLocalMaxRadius', 5),
        localBaseDistanceKm: numFromInput('dlLocalBaseDist', 3),
        localExtraFeePerKm: fenFromInput('dlLocalExtraFee', 200),
        pickupEnabled,
        pickupNote: (document.getElementById('dlPickupNote')?.value || '').trim(),
        expressEnabled,
        expressBaseFee: fenFromInput('dlExpressFee', 800),
        expressFreeThreshold: fenFromInput('dlExpressFree', 9900),
        timeSlots
      }
    };
    if (state.store && state.store.storefront) {
      payload.storefront = state.store.storefront;
    }
    const updated = await api('/admin/store', 'PUT', payload);
    state.store = (updated && typeof updated === 'object' && updated.name) ? updated : payload;
    appHooks.applyStorefrontTheme(state.store);
    toast('店铺与配送规则已保存', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export function handleStoreAction(act) {
  switch (act) {
    case 'save-store':
      saveStore();
      return true;
    default:
      return false;
  }
}
