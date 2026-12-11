# TODO

## Go-live (needs the operator)

- Create the first invites. Switch off Netlify after the check.
- Check the Impressum and Datenschutz texts (legal check by the operator).

## Open questions


- Alert when the Cloudflare ranges in `server/upstream.go` differ from the published list (a weekly CI check)?
- Before the move to `rahoff-web.de`: accept two origins, or send everyone a new invite.

## Known gaps

- The automatic save after a new sign-in can overwrite a change that a second editor made in between.
- The old `v0` branch holds photos of a ring "Germania" that the import does not include. Upload them in edit mode and write the text.
- The reworked edit mode is not tested on a real phone or tablet.

- `server/e2e/edit.js` needs seed data (pieces such as `/4-eichenstein`) that no command in the repo creates. After `rahoff import` that piece is `/9-eichenstein`.
- `frontend-verify` ran on the visitor pages, "Benutzer" and "Mein Konto" only. Run it on the edit pages and the other tool pages with a login (`--storage-state`).
- Upload the original photos: the imported photos are about 450 px wide, which is too small for a banner.
- The browser test (`server/e2e/edit.js`) does not cover crop, move dialog, force unlock and trash restore.
- The Besucher numbers count unique visitors only for the last 90 days: the hash is deleted after that.
