// Thin fetch wrapper. Session is an httpOnly cookie; the custom header is the CSRF guard.

export class ApiError extends Error {
  constructor(status, message, code = '') {
    super(message);
    this.status = status;
    this.code = code;
  }
}

let onUnauthorized = () => {};
export const setUnauthorizedHandler = (fn) => (onUnauthorized = fn);

// Called when the server says a feature needs Pro (HTTP 402), so the upgrade sheet can open.
let onProRequired = () => {};
export const setProRequiredHandler = (fn) => (onProRequired = fn);

async function request(method, url, body) {
  const opts = { method, credentials: 'same-origin', headers: { 'X-Everpair': '1' } };
  if (body instanceof FormData) {
    opts.body = body;
  } else if (body !== undefined) {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(body);
  }
  let res;
  try {
    res = await fetch('/api' + url, opts);
  } catch {
    throw new ApiError(0, 'اتصال اینترنت برقرار نیست');
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    if (res.status === 401 && !url.startsWith('/auth/')) onUnauthorized();
    // Background reads (GET) show an inline upsell instead of popping the sheet.
    if (res.status === 402 && method !== 'GET') onProRequired(data.code?.split(':')[1] ?? '');
    throw new ApiError(res.status, data.error || 'خطایی رخ داد', data.code ?? '');
  }
  return data;
}

export const api = {
  get: (url) => request('GET', url),
  post: (url, body = {}) => request('POST', url, body),
  patch: (url, body) => request('PATCH', url, body),
  put: (url, body) => request('PUT', url, body),
  del: (url, body) => request('DELETE', url, body),
  upload: (file) => {
    const fd = new FormData();
    fd.append('file', file);
    return request('POST', '/uploads', fd);
  },
};

export const fileUrl = (id) => (id ? `/api/files/${id}` : '');
