// Small DOM helpers: element builder, toasts and modal dialogs.

export const $ = (sel, root = document) => root.querySelector(sel);
export const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));

export function h(tag, attrs = {}, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs)) {
    if (v === false || v == null) continue;
    if (k === 'class') el.className = v;
    else if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'text') el.textContent = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  for (const kid of kids.flat()) {
    if (kid == null || kid === false) continue;
    el.append(kid.nodeType ? kid : document.createTextNode(kid));
  }
  return el;
}

let live;
function liveRegion() {
  if (!live) {
    live = h('div', { class: 'toasts', role: 'status', 'aria-live': 'polite' });
    document.body.append(live);
  }
  return live;
}

// toast shows a message for a few seconds. An action (for example "Rückgängig") keeps it a little longer.
export function toast(message, { action, onAction, error = false, timeout } = {}) {
  const t = h('div', { class: 'toast' + (error ? ' toast--error' : '') }, h('span', { text: message }));
  if (action) {
    t.append(h('button', { type: 'button', class: 'link-button', onclick: () => { t.remove(); onAction(); } }, action));
  }
  liveRegion().append(t);
  setTimeout(() => t.remove(), timeout ?? (action ? 12000 : error ? 10000 : 4000));
  return t;
}

// dialog shows a modal and resolves with the value of the clicked button, or null when it was dismissed.
export function dialog({ title, text, body, buttons, dismissible = true, wide = false }) {
  return new Promise((resolve) => {
    const dlg = h('dialog', { class: 'modal' + (wide ? ' modal--wide' : ''), 'aria-labelledby': 'dlg-title' });
    const form = h('form', { method: 'dialog' },
      h('h2', { id: 'dlg-title', text: title }),
      text ? h('p', { text }) : null,
      body || null,
      h('div', { class: 'modal-buttons' },
        buttons.map((b) => h('button', {
          type: 'submit', value: b.value, class: b.primary ? 'button' : b.danger ? 'button button--danger' : 'button button--plain',
          formnovalidate: b.noValidate ? true : null,
        }, b.label))));
    dlg.append(form);
    if (!dismissible) dlg.addEventListener('cancel', (e) => e.preventDefault());
    dlg.addEventListener('close', () => {
      const value = dlg.returnValue || null;
      dlg.remove();
      resolve(value);
    });
    document.body.append(dlg);
    dlg.showModal();
    const first = dlg.querySelector('input, select, textarea') || dlg.querySelector('button.button');
    if (first) first.focus();
  });
}

export async function askText(title, label, initial = '', okLabel = 'OK') {
  const input = h('input', { type: 'text', value: initial, required: true, 'aria-label': label, class: 'field' });
  const value = await dialog({
    title,
    body: h('label', {}, label, input),
    buttons: [{ label: 'Abbrechen', value: 'cancel', noValidate: true }, { label: okLabel, value: 'ok', primary: true }],
  });
  return value === 'ok' ? input.value.trim() : null;
}

export async function confirmDialog(title, text, okLabel, danger = false) {
  const v = await dialog({
    title, text,
    buttons: [{ label: 'Abbrechen', value: 'cancel' }, { label: okLabel, value: 'ok', primary: !danger, danger }],
  });
  return v === 'ok';
}

// formatTimeUTC shows the time of this browser, with UTC in brackets.
export function formatTimeUTC(unixSeconds) {
  const utc = new Date(unixSeconds * 1000).toLocaleString('de-DE', { dateStyle: 'medium', timeStyle: 'short', timeZone: 'UTC' });
  return `${formatTime(unixSeconds)} (${utc} UTC)`;
}

export function formatTime(unixSeconds) {
  return new Date(unixSeconds * 1000).toLocaleString('de-DE', { dateStyle: 'medium', timeStyle: 'short' });
}
