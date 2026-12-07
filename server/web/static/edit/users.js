// The users page: who can edit, new invite links and removal.

import { $, h, toast, confirmDialog } from './ui.js';
import { api } from './api.js';

const list = $('#user-list');
const result = $('#invite-result');
const name = $('#invite-name');

const showError = (err) => toast(err.message, { error: true });

async function copy(input) {
  try {
    await navigator.clipboard.writeText(input.value);
    toast('Link kopiert.');
  } catch {
    input.select();
    toast('Bitte den markierten Link von Hand kopieren.', { error: true });
  }
}

function showLink(who, url) {
  const input = h('input', { id: 'invite-url', class: 'field', type: 'text', value: url, readonly: true });
  result.replaceChildren(
    h('label', { for: 'invite-url' }, `Einladungslink für ${who}`),
    h('div', { class: 'invite-row' }, input,
      h('button', { type: 'button', class: 'button button--plain', onclick: () => copy(input) }, 'Kopieren')),
    h('p', { class: 'prose' }, 'Bitte den Link nur an diese Person senden: Wer ihn zuerst öffnet, erhält den Zugang.'));
}

async function remove(user) {
  const ok = await confirmDialog(`${user.name} entfernen?`,
    'Die Anmeldung und alle Passkeys dieser Person werden sofort ungültig. Inhalte der Webseite bleiben erhalten.',
    'Entfernen', true);
  if (!ok) return;
  await api('DELETE', `/api/users/${user.id}`);
  result.replaceChildren();
  toast('Entfernt.');
  await render();
}

async function render() {
  const { users } = await api('GET', '/api/users');
  list.replaceChildren(h('ul', { class: 'user-list', role: 'list' }, users.map((u) => h('li', {},
    h('span', { class: 'user-name' }, u.name),
    h('span', {}, u.self ? 'angemeldet' : u.active ? 'aktiv' : 'eingeladen'),
    u.self ? null : h('button', {
      type: 'button', class: 'button button--plain', 'aria-label': `${u.name} entfernen`,
      onclick: () => remove(u).catch(showError),
    }, 'Entfernen')))));
}

$('#invite-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const who = name.value.trim();
  if (!who) return;
  try {
    const { url } = await api('POST', '/api/users/invite', { name: who });
    showLink(who, url);
    name.value = '';
    await render();
  } catch (err) {
    showError(err);
  }
});

render().catch((err) => list.replaceChildren(h('p', { role: 'alert' }, err.message)));
