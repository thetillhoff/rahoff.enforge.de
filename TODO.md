# TODO

## Go-live (needs the operator)

- Create the first invites. Switch off Netlify after the check.
- Check the Impressum and Datenschutz texts (legal check by the operator).

## Open questions

- Show a "new page" card with the hidden subpages in a grid in edit mode?
- Rename the badge "versteckt" to "unsichtbar", to match the switch "Sichtbar"?

- Alert when the Cloudflare ranges in `server/upstream.go` differ from the published list (a weekly CI check)?
- Before the move to `rahoff-web.de`: accept two origins, or send everyone a new invite.

## Known gaps

- After a sign-in ends during editing, the new sign-in does not save the open text change: the page asks to repeat it. Step 9 of `server/e2e/edit.js` expects an automatic save and fails.
- A link in a text block cannot be removed, only deleted with its text.
- A grid does not show hidden subpages in edit mode, so their card picture cannot be changed there.
- The old `v0` branch holds photos of a ring "Germania" that the import does not include.
- The reworked edit mode is not tested on a real phone or tablet.

- `server/e2e/edit.js` needs seed data (pieces such as `/4-eichenstein`) that no command in the repo creates. After `rahoff import` that piece is `/9-eichenstein`.
- `frontend-verify` ran on the visitor pages, "Benutzer" and "Mein Konto" only. Run it on the edit pages and the other tool pages with a login (`--storage-state`).
- Upload the original photos: the imported photos are about 450 px wide, which is too small for a banner.
- The browser test (`server/e2e/edit.js`) does not cover crop, move dialog, force unlock and trash restore.
- The Besucher numbers count unique visitors only for the last 90 days: the hash is deleted after that.
