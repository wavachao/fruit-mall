import { API_BASE, getAdminToken } from '../api.js';

export const MAX_UPLOAD_BYTES = 5 * 1024 * 1024;
export const ALLOWED_MIME = new Set(['image/jpeg', 'image/png', 'image/webp']);

export async function uploadSingleFile(file) {
  if (!ALLOWED_MIME.has(file.type)) {
    throw new Error(`「${file.name || '图片'}」格式不支持，仅限 JPG / PNG / WebP`);
  }
  if (file.size > MAX_UPLOAD_BYTES) {
    throw new Error(`「${file.name || '图片'}」超过 5MB 大小限制`);
  }
  const fd = new FormData();
  fd.append('file', file);
  const headers = {};
  const token = getAdminToken();
  if (token) headers.Authorization = 'Bearer ' + token;
  const res = await fetch(API_BASE + '/admin/upload', {
    method: 'POST',
    headers,
    body: fd
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || ('图片上传失败 (' + res.status + ')'));
  if (!data.url) throw new Error('上传响应缺少图片地址');
  return data.url;
}
