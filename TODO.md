# TODO

## Go-live (needs the operator)

- Push the branch `rebuild` of this repo and open the pull request. Push the branch `rahoff` of the infra repo.
- Create the SOPS secret `rahoff-secrets` with one random value in the key `ip-hash-key` (skill `k8s-sops-secrets`). Then enable the line `rahoff-secrets.secret.yaml` in `kubernetes/apps/hydra/rahoff/kustomization.yaml`.
- Run `task deploy` in the infra repo for the Cloudflare entry of `rahoff.thetillhoff.de`.
- Run `rahoff import` once on the cluster, then create the first invites. Switch off Netlify after the check.
- Check the Impressum and Datenschutz texts (legal check by the operator).

## Open questions

- Passkey user verification is "preferred". Test the first real login and registration with Bitwarden. If it reports the user-verified flag, switch login and registration to "required" (`server/webauthn.go`). Reason for the wait: "required" can block a user whose authenticator does not report the flag.

## Known gaps

- `frontend-verify` ran on the visitor pages only. Run it on the edit pages and the tool pages with a login (`--storage-state`).
- Upload the original photos: the imported photos are about 450 px wide, which is too small for a banner.
- The browser test (`server/e2e/edit.js`) does not cover crop, move dialog, force unlock and trash restore.
- The Besucher numbers count unique visitors only for the last 90 days: the hash is deleted after that.
