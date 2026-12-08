// Passkey registration and login. Also used by the edit mode to log in again without a page reload.
(() => {
  const noSupport = 'Dieser Browser unterstützt keine Passkeys. Bitte einen aktuellen Browser nutzen (Firefox, Edge, Chrome, Safari).';

  async function post(url, data) {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data || {}),
      credentials: 'same-origin',
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(body.message || 'Es ist ein Fehler aufgetreten.');
    return body;
  }

  function supported() {
    return window.PublicKeyCredential &&
      PublicKeyCredential.parseCreationOptionsFromJSON &&
      PublicKeyCredential.parseRequestOptionsFromJSON;
  }

  async function login() {
    if (!supported()) throw new Error(noSupport);
    const opts = await post('/api/webauthn/login/begin');
    const cred = await navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(opts.publicKey) });
    return post('/api/webauthn/login/finish', cred.toJSON());
  }

  async function register(token, name) {
    if (!supported()) throw new Error(noSupport);
    const opts = await post('/api/webauthn/register/begin', { token, name });
    const cred = await navigator.credentials.create({ publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(opts.publicKey) });
    return post('/api/webauthn/register/finish', cred.toJSON());
  }

  window.rahoffLogin = login;

  const btn = document.getElementById('go');
  if (!btn) return;
  const msg = document.getElementById('msg');
  btn.addEventListener('click', async () => {
    btn.disabled = true;
    msg.textContent = '';
    try {
      const mode = document.body.dataset.mode;
      // The invite token follows "#": the browser never sends that part to a server.
      const result = mode === 'register' ? await register(location.hash.slice(1), document.getElementById('passkey-name').value) : await login();
      location.href = result.redirect || '/';
    } catch (err) {
      msg.textContent = err.name === 'NotAllowedError' ? 'Die Anmeldung wurde abgebrochen.' : err.message;
      btn.disabled = false;
    }
  });
})();
