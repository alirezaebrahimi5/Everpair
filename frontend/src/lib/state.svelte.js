// App-wide reactive state: session, router, toasts, dialogs and a tiny SWR cache.
import { api, setUnauthorizedHandler, setProRequiredHandler } from './api.js';

// ---------------- session ----------------

export const session = $state({ ready: false, me: null, partner: null, couple: null });

export function setSession(data) {
  session.me = data?.user ?? null;
  session.partner = data?.partner ?? null;
  session.couple = data?.couple ?? null;
  applyTheme(session.couple?.theme);
}

export async function loadSession() {
  try {
    setSession(await api.get('/me'));
  } catch {
    setSession(null);
  }
  session.ready = true;
}

// ---------------- Pro ----------------

export const isPro = () => !!session.couple?.pro?.active;

// Global upgrade sheet; `feature` highlights why it opened.
export const paywall = $state({ open: false, feature: '' });
export function openPaywall(feature = '') {
  paywall.feature = feature;
  paywall.open = true;
}
setProRequiredHandler(openPaywall);

setUnauthorizedHandler(() => {
  setSession(null);
  clearCache();
  navigate('/welcome', { replace: true });
});

export function applyTheme(theme) {
  const root = document.documentElement;
  const t = theme || 'rose';
  root.dataset.theme = t;
  const meta = document.querySelector('meta[name="theme-color"]');
  if (meta) meta.content = getComputedStyle(root).getPropertyValue('--bg').trim() || '#f7efec';
}

// ---------------- router ----------------

export const route = $state({ path: location.pathname, query: new URLSearchParams(location.search) });

export function navigate(to, { replace = false } = {}) {
  if (to === location.pathname + location.search) return;
  history[replace ? 'replaceState' : 'pushState']({ inApp: true }, '', to);
  sync();
  window.scrollTo({ top: 0 });
}

export function back(fallback = '/') {
  if (history.state?.inApp) history.back();
  else navigate(fallback, { replace: true });
}

function sync() {
  route.path = location.pathname;
  route.query = new URLSearchParams(location.search);
}
window.addEventListener('popstate', sync);

// Intercept same-origin <a> clicks so links never reload the app.
document.addEventListener('click', (e) => {
  const a = e.target.closest?.('a[href]');
  if (!a || a.target || a.hasAttribute('download') || e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0) return;
  const url = new URL(a.href);
  if (url.origin !== location.origin || url.pathname.startsWith('/api/')) return;
  e.preventDefault();
  navigate(url.pathname + url.search);
});

// match('/memories/:id') -> { id } | null
export function match(pattern, path = route.path) {
  const p = pattern.split('/').filter(Boolean);
  const s = path.split('/').filter(Boolean);
  if (p.length !== s.length) return null;
  const params = {};
  for (let i = 0; i < p.length; i++) {
    if (p[i].startsWith(':')) params[p[i].slice(1)] = decodeURIComponent(s[i]);
    else if (p[i] !== s[i]) return null;
  }
  return params;
}

// ---------------- toasts ----------------

export const toasts = $state([]);
let toastId = 0;

export function toast(message, { type = 'info', action = null, duration = 3200 } = {}) {
  const id = ++toastId;
  toasts.push({ id, message, type, action });
  setTimeout(() => dismissToast(id), duration);
}
// 402 means Pro is required; the upgrade sheet already explains that, so no error toast.
export const toastError = (err) => err?.status !== 402 && toast(err?.message || String(err), { type: 'error', duration: 4500 });
export function dismissToast(id) {
  const i = toasts.findIndex((t) => t.id === id);
  if (i >= 0) toasts.splice(i, 1);
}

// ---------------- confirm dialog ----------------

export const dialog = $state({ open: false, title: '', body: '', confirm: '', danger: false, resolve: null });

export function confirmDialog({ title, body = '', confirm = 'تأیید', danger = false }) {
  return new Promise((resolve) => Object.assign(dialog, { open: true, title, body, confirm, danger, resolve }));
}
export function closeDialog(result) {
  dialog.resolve?.(result);
  dialog.open = false;
  dialog.resolve = null;
}

// ---------------- SWR query cache ----------------
// query(url) returns a shared reactive entry; cached data renders instantly on
// revisits while a fresh copy loads in the background.

const cache = new Map();
const inflight = new Set();

export function query(url) {
  let entry = cache.get(url);
  if (!entry) {
    const fresh = $state({ data: undefined, error: null, loading: true, at: 0 });
    cache.set(url, fresh);
    entry = fresh;
  }
  // Deferred so query() is safe to call while rendering or inside $derived.
  if (!inflight.has(url) && Date.now() - entry.at > 1500) {
    inflight.add(url);
    queueMicrotask(() => refresh(url));
  }
  return entry;
}

export async function refresh(url) {
  const entry = cache.get(url);
  if (!entry) return;
  inflight.add(url);
  entry.loading = true;
  try {
    entry.data = await api.get(url);
    entry.error = null;
  } catch (e) {
    entry.error = e;
  } finally {
    entry.loading = false;
    entry.at = Date.now();
    inflight.delete(url);
  }
}

// Optimistically patch cached data for a url.
export function mutate(url, fn) {
  const entry = cache.get(url);
  if (entry && entry.data !== undefined) entry.data = fn(entry.data);
}

// Refetch every cached url starting with one of the prefixes.
export function invalidate(...prefixes) {
  for (const url of cache.keys()) {
    if (prefixes.some((p) => url.startsWith(p))) refresh(url);
  }
}

export function clearCache() {
  cache.clear();
}

// Coming back to the app: pick up partner/theme changes and refresh visible data.
document.addEventListener('visibilitychange', async () => {
  if (document.visibilityState !== 'visible' || !session.me) return;
  try {
    setSession(await api.get('/me'));
  } catch {}
  for (const url of cache.keys()) refresh(url);
});
