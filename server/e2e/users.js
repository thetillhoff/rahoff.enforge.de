// Browser test of the account actions. Needs a running server on an empty database and a fresh invite.
// Run: see the "Browser tests" section of AGENTS.md.
const { chromium } = require('playwright');
const base = 'http://localhost:8099';
async function authenticator(page) {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('WebAuthn.enable');
  await cdp.send('WebAuthn.addVirtualAuthenticator', { options: { protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true } });
}
async function register(browser, url) {
  const ctx = await browser.newContext();
  const page = await ctx.newPage();
  await authenticator(page);
  await page.goto(url);
  const done = page.waitForResponse((r) => r.url().includes('/api/webauthn/register/finish'));
  await page.locator('button').first().click();
  if (!(await done).ok()) throw new Error('register failed');
  await page.waitForURL((u) => !u.pathname.startsWith('/einladung'));
  if (!url.includes('/einladung#')) throw new Error('the token is not behind #');
  return { ctx, page };
}
(async () => {
  const browser = await chromium.launch();
  const errors = [];
  const admin = await register(browser, process.env.INVITE_URL);
  const p = admin.page;
  p.on('pageerror', (e) => errors.push(e.message));
  const state = async (text) => p.locator('.user-list li', { hasText: 'Zweite Person' }).getByText(text, { exact: true }).waitFor();
  const act = async (label, confirm) => {
    await p.getByRole('button', { name: `Zweite Person: ${label}` }).click();
    if (confirm) await p.getByRole('dialog').getByRole('button', { name: label }).click();
  };
  const loggedOut = async (s) => { await s.page.goto(base + '/bearbeiten/benutzer'); if (!s.page.url().endsWith('/anmelden')) throw new Error('still logged in'); };

  await p.goto(base + '/bearbeiten/benutzer');
  await p.getByLabel('Name').fill('Zweite Person');
  await p.getByRole('button', { name: 'Einladung erstellen' }).click();
  const link = await p.locator('#invite-url').inputValue();
  await state('eingeladen');
  console.log('PASS invite with passkey confirmation');
  let second = await register(browser, link);
  await p.reload(); await state('aktiv');
  console.log('PASS second user registered');

  await act('Deaktivieren', true); await state('deaktiviert');
  await loggedOut(second);
  await second.page.getByRole('button', { name: 'Mit Passkey anmelden' }).click();
  await second.page.getByText('fehlgeschlagen').waitFor();
  console.log('PASS disabled user is logged out and cannot sign in');
  await act('Aktivieren', false); await state('aktiv');
  await second.page.getByRole('button', { name: 'Mit Passkey anmelden' }).click();
  await second.page.waitForURL(base + '/');
  console.log('PASS enabled user signs in again');

  await act('Passkey zurücksetzen', true);
  const fresh = await p.locator('#invite-url').inputValue();
  await state('eingeladen');
  await loggedOut(second);
  second = await register(browser, fresh);
  console.log('PASS reset: old session ended, new link registers');

  await p.reload(); await state('aktiv');
  await p.setViewportSize({ width: 320, height: 700 });
  console.log('overflow at 320px:', await p.evaluate(() => document.documentElement.scrollWidth - window.innerWidth));
  await act('Entfernen', true);
  await p.getByText('Zweite Person', { exact: true }).waitFor({ state: 'detached' });
  await loggedOut(second);
  console.log('PASS removed user is logged out');
  console.log('page errors:', errors.length ? errors : 'none');
  await browser.close();
})().catch((e) => { console.error('FAIL', e.message); process.exit(1); });
