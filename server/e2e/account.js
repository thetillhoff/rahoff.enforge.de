// Browser test of the account page and the discard button. Needs a running server on an empty database and a fresh invite.
// Run: see the "Browser tests" section of AGENTS.md.
const { chromium } = require('playwright');
const base = 'http://localhost:8099';
const options = { protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true };

async function authenticator(page) {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('WebAuthn.enable');
  const { authenticatorId } = await cdp.send('WebAuthn.addVirtualAuthenticator', { options });
  return { cdp, id: authenticatorId };
}

(async () => {
  const browser = await chromium.launch();
  const errors = [];
  const ctx = await browser.newContext();
  const p = await ctx.newPage();
  p.on('pageerror', (e) => errors.push(e.message));
  let key = await authenticator(p);
  await p.goto(process.env.INVITE_URL);
  await p.getByLabel('Name für diesen Passkey').fill('Erster Passkey');
  await p.getByRole('button', { name: 'Passkey einrichten' }).click();
  await p.waitForURL(base + '/');

  await p.goto(base + '/bearbeiten/konto');
  const keys = p.locator('#passkey-list li');
  const sessions = p.locator('#session-list li');
  await keys.first().waitFor();
  const first = await keys.first().innerText();
  if (!/Erster Passkey[\s\S]*erstellt .+ \(.+ UTC\)/.test(first)) throw new Error(`first passkey: ${first}`);
  console.log('PASS first passkey has the chosen name and both times');
  if (await p.getByRole('button', { name: /: Entfernen/ }).count()) throw new Error('the last passkey offers removal');

  await p.getByRole('button', { name: /Umbenennen/ }).click();
  await p.getByRole('dialog').getByRole('textbox').fill('Werkstatt-Rechner');
  await p.getByRole('dialog').getByRole('button', { name: 'Speichern' }).click();
  await keys.getByText('Werkstatt-Rechner', { exact: true }).waitFor();
  console.log('PASS passkey renamed');

  // A second device: the same passkey in another browser context.
  const { credentials } = await key.cdp.send('WebAuthn.getCredentials', { authenticatorId: key.id });
  const other = await browser.newContext();
  const o = await other.newPage();
  const otherKey = await authenticator(o);
  await otherKey.cdp.send('WebAuthn.addCredential', { authenticatorId: otherKey.id, credential: { ...credentials[0], signCount: credentials[0].signCount + 100 } });
  await o.goto(base + '/anmelden');
  await o.getByRole('button', { name: 'Mit Passkey anmelden' }).click();
  await o.waitForURL(base + '/');
  await key.cdp.send('WebAuthn.removeCredential', { authenticatorId: key.id, credentialId: credentials[0].credentialId });
  await key.cdp.send('WebAuthn.addCredential', { authenticatorId: key.id, credential: { ...credentials[0], signCount: credentials[0].signCount + 200 } });
  await p.reload();
  await sessions.nth(1).waitFor();
  await p.getByRole('button', { name: 'Alle anderen abmelden' }).click();
  await sessions.nth(1).waitFor({ state: 'detached' });
  await o.goto(base + '/bearbeiten/konto');
  if (!o.url().endsWith('/anmelden')) throw new Error('the other device is still signed in');
  console.log('PASS other sign-ins ended');

  // Add a passkey of a second authenticator: it replaces the first one between the confirmation and the registration.
  await p.route('**/api/account/passkeys/begin', async (route) => {
    const response = await route.fetch();
    await key.cdp.send('WebAuthn.removeVirtualAuthenticator', { authenticatorId: key.id });
    const added = await key.cdp.send('WebAuthn.addVirtualAuthenticator', { options });
    key = { cdp: key.cdp, id: added.authenticatorId };
    await route.fulfill({ response });
  });
  await p.getByRole('button', { name: 'Passkey hinzufügen' }).click();
  await p.getByRole('dialog').getByRole('textbox').fill('Telefon');
  await p.getByRole('dialog').getByRole('button', { name: 'Weiter' }).click();
  await keys.nth(1).getByText('Telefon', { exact: true }).waitFor();
  console.log('PASS second passkey added');
  await p.getByRole('button', { name: 'Werkstatt-Rechner: Entfernen' }).waitFor();

  await p.setViewportSize({ width: 320, height: 700 });
  console.log('overflow at 320px:', await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth));
  await p.setViewportSize({ width: 1200, height: 800 });

  // A change that does not reach the server can be discarded.
  await p.goto(base + '/');
  const page = await p.evaluate(async () => (await fetch('/api/pages', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ parent_id: 1, kind: 'piece', title: 'Alter Titel' }) })).json());
  await p.goto(`${base}/${page.id}`);
  await p.getByRole('button', { name: 'Bearbeiten', exact: true }).click();
  const title = p.getByLabel('Titel der Seite');
  await title.waitFor();
  const discard = p.getByRole('button', { name: 'Ungespeichertes verwerfen' });
  if (await discard.isVisible()) throw new Error('discard shows with nothing unsaved');
  await p.route('**/api/pages/*', (route) => (route.request().method() === 'PATCH' ? route.abort() : route.continue()));
  await title.fill('Neuer Titel');
  await title.press('Tab');
  await discard.waitFor();
  const stored = await p.evaluate(() => Object.keys(localStorage).filter((k) => k.startsWith('rahoff:draft:')));
  if (!/^rahoff:draft:\d+-\d+:\d+$/.test(stored.join())) throw new Error(`draft key: ${stored}`);
  await discard.click();
  await p.getByRole('dialog').getByRole('button', { name: 'Verwerfen' }).click();
  await p.waitForFunction(() => document.querySelector('[aria-label="Titel der Seite"]')?.value === 'Alter Titel');
  await discard.waitFor({ state: 'hidden' });
  if (await p.evaluate(() => Object.keys(localStorage).some((k) => k.startsWith('rahoff:draft:')))) throw new Error('the draft stays');
  console.log('PASS unsaved change discarded');

  console.log('page errors:', errors.length ? errors : 'none');
  await browser.close();
})().catch((e) => { console.error('FAIL', e.message); process.exit(1); });
