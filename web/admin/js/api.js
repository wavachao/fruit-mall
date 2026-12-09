export const BASE_PREFIX = location.pathname.replace(/\/admin\/?.*$/, '');
export const API_BASE = BASE_PREFIX + '/api';

let adminToken = sessionStorage.getItem('mall.adminToken') || sessionStorage.getItem('mall.adminKey') || '';

export function getAdminToken() {
  return adminToken;
}

export function setAdminToken(token) {
  adminToken = token || '';
  if (adminToken) {
    sessionStorage.setItem('mall.adminToken', adminToken);
    sessionStorage.removeItem('mall.adminKey');
  } else {
    sessionStorage.removeItem('mall.adminToken');
    sessionStorage.removeItem('mall.adminKey');
  }
}

export function resolveImgUrl(img) {
  if (!img) return '';
  if (img.startsWith('http://') || img.startsWith('https://')) return img;
  if (img.startsWith('/api/uploads/')) return BASE_PREFIX + img;
  return img;
}

export async function api(path, method = 'GET', body) {
  const opts = { method, headers: {} };
  if (adminToken) opts.headers['Authorization'] = 'Bearer ' + adminToken;
  if (body !== undefined) {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(body);
  }
  const res = await fetch(API_BASE + path, opts);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const err = new Error(data.error || ('请求失败 (' + res.status + ')'));
    err.status = res.status;
    throw err;
  }
  return data;
}
