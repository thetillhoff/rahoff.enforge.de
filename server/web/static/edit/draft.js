// Every change is saved at once. Until the server confirms it, the change also lives in localStorage,
// so a crash, a lost connection or a login that ended does not lose it.

import { api, ApiError, NetworkError, LoginCancelled } from './api.js';

let pageId = 0;
let session = ''; // a draft belongs to one sign-in and ends with it
let base = 0; // updated_at of the page when the page state was last confirmed by the server
const pending = new Map(); // key -> { method, path, body, el }
const chains = new Map(); // key -> promise of the last save for that key
let onError = (err) => console.error(err);

export function init(sessionKey, id, updatedAt, errorHandler) {
  session = sessionKey;
  dropDrafts(`rahoff:draft:${session}:`);
  pageId = id;
  base = updatedAt;
  onError = errorHandler;
  window.addEventListener('online', retryPending);
  setInterval(retryPending, 20000);
  window.addEventListener('beforeunload', (e) => {
    if (pending.size) {
      e.preventDefault();
      e.returnValue = '';
    }
  });
}

export function setBase(updatedAt) { base = updatedAt; }
export const hasPending = () => pending.size > 0;

const storageKey = (id = pageId) => `rahoff:draft:${session}:${id}`;

// dropDrafts removes the stored drafts, except those that start with keep.
export function dropDrafts(keep) {
  for (const key of Object.keys(localStorage)) {
    if (key.startsWith('rahoff:draft:') && !(keep && key.startsWith(keep))) localStorage.removeItem(key);
  }
}

// hasUnsaved is true when a change did not reach the server.
export const hasUnsaved = () => [...pending.values()].some((v) => v.failed);

function showDiscard() {
  const el = document.getElementById('draft-discard');
  if (el) el.hidden = !hasUnsaved();
}

// discardAll drops every change that did not reach the server.
export function discardAll() {
  pending.clear();
  persist();
}

function persist() {
  showDiscard();
  if (!pending.size) {
    localStorage.removeItem(storageKey());
    return;
  }
  const items = [...pending].map(([key, v]) => ({ key, method: v.method, path: v.path, body: v.body }));
  localStorage.setItem(storageKey(), JSON.stringify({ base, saved: Date.now(), items }));
}

export function loadDraft(id) {
  try {
    const d = JSON.parse(localStorage.getItem(storageKey(id)));
    return d && d.items && d.items.length ? d : null;
  } catch {
    return null;
  }
}

export function discardDraft(id) {
  localStorage.removeItem(storageKey(id));
}

export function setStatus(text, kind = '') {
  const el = document.getElementById('edit-status');
  if (!el) return;
  el.textContent = text;
  el.dataset.kind = kind;
}

function mark(el, unsaved) {
  if (el && el.isConnected) el.classList.toggle('unsaved', unsaved);
}

async function attempt(key) {
  const item = pending.get(key);
  if (!item) return null;
  setStatus('Speichert …');
  try {
    const result = await api(item.method, item.path, item.body);
    if (pending.get(key) === item) pending.delete(key);
    persist();
    mark(item.el, false);
    setStatus(pending.size ? 'Speichert …' : 'Gespeichert');
    return result ?? {};
  } catch (err) {
    const keep = err instanceof NetworkError || err instanceof LoginCancelled || (err instanceof ApiError && err.status >= 500);
    if (keep) {
      item.failed = true;
      showDiscard();
      mark(item.el, true);
      setStatus('noch nicht gespeichert', 'warn');
      return null;
    }
    if (pending.get(key) === item) pending.delete(key);
    persist();
    mark(item.el, false);
    setStatus('Nicht gespeichert', 'error');
    onError(err);
    return null;
  }
}

// track writes a change to localStorage without sending it yet (for text that is still being typed).
export function track(key, method, path, body, el) {
  pending.set(key, { method, path, body, el });
  persist();
}

// save sends a change and keeps it in localStorage until the server confirms it.
// The result is null when the change is still pending or was refused.
export function save(key, method, path, body, el) {
  track(key, method, path, body, el);
  const run = (chains.get(key) || Promise.resolve()).then(() => attempt(key));
  chains.set(key, run);
  return run;
}

export async function retryPending() {
  for (const [key, it] of [...pending]) await save(key, it.method, it.path, it.body, it.el);
}

// replay sends the items of a draft that an earlier visit left behind.
export async function replay(draft) {
  for (const item of draft.items) await save(item.key, item.method, item.path, item.body);
}
