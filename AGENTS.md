# rahoff website - agent instructions

Showcase site for a hobby artist and goldsmith. He edits all content live in the browser. Visitor and editor text is German. Code and docs are English.

## Stack

- One Go binary, flat `package main` in `server/`. `modernc.org/sqlite` (pure Go, no cgo). Distroless image, user 65532, port 80.
- `CGO_ENABLED=0` everywhere, and build tag `nodynamic` for every `go` command: the WebP library then uses its pure Go code and never a system libwebp. A dependency that needs cgo is not allowed.
- Edit mode is plain JavaScript with a JSON API. No Node build step, no htmx.
- Pattern source: `~/code/wedding-website` (Dockerfile, CI, Flux image automation).

## Run

```sh
make test   # go vet + go test
make up     # build image, run at http://localhost:8080
make down
```

- The image embeds the templates and assets. After a template or CSS change, run `make down && make up`.
- Create an invite: `docker exec rahoff /rahoff invite <name>` (local) or the same through `kubectl exec ... --context=admin@hydra` (cluster).

## Database and files

- One connection (`SetMaxOpenConns(1)`) and `PRAGMA foreign_keys=ON`. One replica: the PVC is ReadWriteOnce.
- The database tracks every file on disk. A file gets its row before it is written. Never delete a file without its row.

## Deployment

- CI builds on every push to `main` and tags the image with the plain run number.
- Manifests: `~/code/infra/kubernetes/apps/hydra/rahoff/`. Flux image automation commits tag bumps there.
- Passkeys are bound to the domain in `ORIGIN`. After a domain change, every user needs a new invite.

## Vendored JavaScript

Versions are pinned here because Renovate does not see them.

| Library | Version | File |
| ------- | ------- | ---- |
| SortableJS | 1.15.7 | `server/web/static/vendor/sortable.min.js` |
| Cropper.js | 1.7.0 | `server/web/static/vendor/cropper.min.js`, `cropper.min.css` |

## Browser tests

`server/e2e/edit.js` tests the edit mode with a virtual passkey. It is not part of `go test`.

1. Seed a data directory, start the binary with `ORIGIN=http://localhost:8099`, and create an invite: `rahoff invite <name>`.
2. Run the script in the Playwright image (skill `playwright-bazzite`) with `INVITE_URL` set and the photo folder mounted at `/photos/Trauer`.
3. Use a fresh data directory for each run: the script changes content.
