import { api, setAdminToken } from '../api.js';
import { state, appHooks } from '../store.js';
import { toast, esc, askConfirm } from '../utils.js';

export async function reloadStaff() {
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

export function renderAccount() {
  const isAdminKey = !!(state.currentMerchant && state.currentMerchant.id === 'admin-key');
  const isOwner = !!(state.currentMerchant && state.currentMerchant.role === 'owner');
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
  const currentId = state.currentMerchant?.id;
  staffEl.innerHTML = (state.staff || []).map(a => `
    <div class="row between" style="padding:10px 0;border-bottom:1px solid var(--line);gap:8px">
      <div class="row" style="gap:7px;flex:1 1 180px">
        <b>${esc(a.name)}</b>
        <code>${esc(a.username)}</code>
        <span class="pill ${a.role === 'owner' ? 'pill-orange' : 'pill-green'}">${a.role === 'owner' ? '店主' : '店员'}</span>
        ${a.bound ? '<span class="pill pill-green">已绑微信</span>' : ''}
      </div>
      ${a.id !== currentId ? `<button type="button" class="btn-danger btn-sm" data-action="delete-staff" data-id="${esc(a.id)}">删除</button>` : '<span class="pill pill-gray">当前账号</span>'}
    </div>
  `).join('') || `<div class="empty-state" style="padding:20px 12px">
    <div>暂无店员账号</div>
    <button type="button" class="btn-green btn-sm" data-action="focus-new-staff">立即添加店员</button>
  </div>`;
}

export async function changePassword() {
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
    if (res.token) setAdminToken(res.token);
    document.getElementById('oldPwd').value = '';
    document.getElementById('newPwd').value = '';
    document.getElementById('confirmPwd').value = '';
    toast('密码修改成功，其他设备旧会话已下线', 'success');
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function createStaff() {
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
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  } finally {
    btn.disabled = false;
  }
}

export async function deleteStaff(id) {
  const st = state.staff.find(x => x.id === id);
  const ok = await askConfirm({
    title: '删除员工账号',
    message: `确定删除员工「${st ? st.name : id}」并立即吊销其登录状态吗？`,
    okText: '确认删除',
    danger: true
  });
  if (!ok) return;
  try {
    await api('/admin/staff/' + id, 'DELETE');
    toast('账号已删除', 'success');
    appHooks.refreshAll();
  } catch (e) {
    toast(e.message, 'error');
  }
}

export function handleAccountAction(act, btn) {
  switch (act) {
    case 'change-password':
      changePassword();
      return true;
    case 'create-staff':
      createStaff();
      return true;
    case 'delete-staff':
      deleteStaff(btn.dataset.id);
      return true;
    case 'reload-staff':
      reloadStaff();
      return true;
    case 'focus-new-staff': {
      document.getElementById('staffCreateBox')?.scrollIntoView({ behavior: 'smooth', block: 'center' });
      document.getElementById('newStaffUser')?.focus();
      return true;
    }
    default:
      return false;
  }
}
