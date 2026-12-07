# TODO

## Go-live (needs the operator)

- Run `task deploy` in the infra repo for the Cloudflare entry of `rahoff.thetillhoff.de`.
- Create the first invites. Switch off Netlify after the check.
- Check the Impressum and Datenschutz texts (legal check by the operator).

## Open questions

- Passkey user verification is "preferred". Test the first real login and registration with Bitwarden. If it reports the user-verified flag, switch login and registration to "required" (`server/webauthn.go`). Reason for the wait: "required" can block a user whose authenticator does not report the flag.

## Known gaps

- `server/e2e/edit.js` needs seed data (pieces such as `/4-eichenstein`) that no command in the repo creates.
- `frontend-verify` ran on the visitor pages and the Benutzer page only. Run it on the edit pages and the other tool pages with a login (`--storage-state`).
- Upload the original photos: the imported photos are about 450 px wide, which is too small for a banner.
- The browser test (`server/e2e/edit.js`) does not cover crop, move dialog, force unlock and trash restore.
- The Besucher numbers count unique visitors only for the last 90 days: the hash is deleted after that.
