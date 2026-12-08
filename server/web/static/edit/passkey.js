// The passkey prompt that confirms an account action.

import { toast } from './ui.js';
import { api } from './api.js';

// confirmPasskey returns the signed answer that the server accepts once, for this action and target.
export async function confirmPasskey(action, target) {
  const options = await api('POST', '/api/webauthn/confirm', { action, target });
  const credential = await navigator.credentials.get({ publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey) });
  return credential.toJSON();
}

export const showError = (err) => toast(err.name === 'NotAllowedError' ? 'Die Bestätigung wurde abgebrochen.' : err.message, { error: true });
