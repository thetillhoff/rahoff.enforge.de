// The users page: who can edit, new invite links and account actions.
// Every action asks for the passkey first.

import { $, h, toast, confirmDialog } from './ui.js';
import { api } from './api.js';

const STATES = { active: 'aktiv', invited: 'eingeladen', disabled: 'deaktiviert' };

const list = $('#user-list');
const result = $('#invite-result');
const name = $('#invite-name');

const showError = (err) => toast(err.name === 'NotAllowedError' ? 'Die Bestätigung wurde abgebrochen.' : err.message, { error: true });

// confirmPasskey returns the signed answer that the server accepts once, for this action and target.
async function confirmPasskey(action, target) {
  const options = await api('POST', '/api/webauthn/confirm', { action, target });
  const credential = await navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey) });
  return credential.toJSON();
}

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

const ACTIONS = {
  disable: {
    label: 'Deaktivieren',
    ask: (u) => [`${u.name} deaktivieren?`, 'Die Anmeldung ist dann gesperrt, bis das Konto wieder aktiviert wird.'],
    done: 'Deaktiviert.',
  },
  enable: { label: 'Aktivieren', done: 'Aktiviert.' },
  reset: {
    label: 'Passkey zurücksetzen',
    ask: (u) => [`Passkey von ${u.name} zurücksetzen?`, 'Für ein verlorenes Gerät: Alle Passkeys und Anmeldungen werden ungültig. Danach gibt es einen neuen Einladungslink.'],
  },
  remove: {
    label: 'Entfernen',
    ask: (u) => [`${u.name} entfernen?`, 'Das Konto wird gelöscht. Inhalte der Webseite bleiben erhalten.'],
    done: 'Entfernt.',
  },
};

async function run(key, user) {
  const action = ACTIONS[key];
  if (action.ask && !(await confirmDialog(...action.ask(user), action.label, true))) return;
  const passkey = await confirmPasskey(key, String(user.id));
  const path = key === 'remove' ? `/api/users/${user.id}` : `/api/users/${user.id}/${key}`;
  const answer = await api(key === 'remove' ? 'DELETE' : 'POST', path, { passkey });
  result.replaceChildren();
  if (answer.url) showLink(user.name, answer.url);
  else toast(action.done);
  await render();
}

function buttons(user) {
  if (user.self) return [];
  const keys = [user.state === 'disabled' ? 'enable' : 'disable', 'reset', 'remove'];
  return keys.map((key) => h('button', {
    type: 'button', class: 'button button--plain', 'aria-label': `${user.name}: ${ACTIONS[key].label}`,
    onclick: () => run(key, user).catch(showError),
  }, ACTIONS[key].label));
}

async function render() {
  const { users } = await api('GET', '/api/users');
  list.replaceChildren(h('ul', { class: 'user-list', role: 'list' }, users.map((u) => h('li', {},
    h('span', { class: 'user-name' }, u.name),
    h('span', {}, u.self ? 'angemeldet' : STATES[u.state]),
    buttons(u)))));
}

$('#invite-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const who = name.value.trim();
  if (!who) return;
  try {
    const passkey = await confirmPasskey('invite', who);
    const { url } = await api('POST', '/api/users/invite', { name: who, passkey });
    showLink(who, url);
    name.value = '';
    await render();
  } catch (err) {
    showError(err);
  }
});

render().catch((err) => list.replaceChildren(h('p', { role: 'alert' }, err.message)));
