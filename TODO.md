# TODO

## Go-live (needs the operator)

- Run `task deploy` in the infra repo: `rahoff.thetillhoff.de` has no DNS record yet. Then check the site from outside.
- Create the first invites. Switch off Netlify after the check.
- Check the Impressum and Datenschutz texts (legal check by the operator).

## Open questions

- Should removing a passkey also end the sign-ins that used it?
- Before the move to `rahoff-web.de`: accept two origins, or send everyone a new invite.

## Known gaps

- `server/e2e/edit.js` needs seed data (pieces such as `/4-eichenstein`) that no command in the repo creates.
- `frontend-verify` ran on the visitor pages, "Benutzer" and "Mein Konto" only. Run it on the edit pages and the other tool pages with a login (`--storage-state`).
- Upload the original photos: the imported photos are about 450 px wide, which is too small for a banner.
- The browser test (`server/e2e/edit.js`) does not cover crop, move dialog, force unlock and trash restore.
- The Besucher numbers count unique visitors only for the last 90 days: the hash is deleted after that.
