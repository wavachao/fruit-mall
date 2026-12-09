import { api } from '../api.js';
import { state, appHooks } from '../store.js';
import { toast } from '../utils.js';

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
}

export async function saveStore() {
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
