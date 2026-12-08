# TODO

## Go-live (needs the operator)

- `rahoff.thetillhoff.de` does not resolve. In the infra repo: add it to `clusterDnsNames` (`pulumi/index.ts`) and add a listener in `https-gateway-thetillhoff-de.yaml`, push, then run `task deploy`. Check the site from outside.
- Create the first invites. Switch off Netlify after the check.
- Check the Impressum and Datenschutz texts (legal check by the operator).

## Open questions

- Passkey user verification is "preferred". Test the first real login and registration with Bitwarden. If it reports the user-verified flag, switch login and registration to "required" (`server/webauthn.go`). Reason for the wait: "required" can block a user whose authenticator does not report the flag.

## Sign-in hardening (proposed, not yet decided)

- First: the finish calls of sign-in and registration (`server/webauthn.go`) read a request body of any size without a login. Limit it.
- Move the invite token from the path behind `#`, so no proxy log holds it. Give the session cookie the `__Host-` prefix.
- Redeem an invite and store the passkey in one transaction. Rate limit IPv6 per /64. Make user names unique regardless of case, with a length limit.
- Tie the drafts in `localStorage` to the user and clear them on sign-out.
- Before the move to `rahoff-web.de`: accept two origins, or send everyone a new invite.

## Known gaps

- `server/e2e/edit.js` needs seed data (pieces such as `/4-eichenstein`) that no command in the repo creates.
- `frontend-verify` ran on the visitor pages and the Benutzer page only. Run it on the edit pages and the other tool pages with a login (`--storage-state`).
- Upload the original photos: the imported photos are about 450 px wide, which is too small for a banner.
- The browser test (`server/e2e/edit.js`) does not cover crop, move dialog, force unlock and trash restore.
- The Besucher numbers count unique visitors only for the last 90 days: the hash is deleted after that.
