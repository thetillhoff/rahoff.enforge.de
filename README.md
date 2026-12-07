# rahoff

Website of Rainer Hoffmann (goldsmith, hobby artist). It shows his works. He edits pages, photos and texts himself in the browser. Visitors send an inquiry by e-mail (`mailto`).

See `AGENTS.md` for the stack, the commands and the deployment.

## Run it locally

```sh
make up      # build the image, run it at http://localhost:8080
docker exec rahoff /rahoff import           # fill an empty site with the old content
docker exec rahoff /rahoff invite <name>    # print a one-time link to save a passkey
make down
```

## Add a user or recover a lost passkey

In edit mode, open "Benutzer": enter a name, create the invite and send the link. The same page removes other users with all their passkeys and sessions. The link works once and for 7 days. A used link cancels all other open links of that person. The page refuses the name of another user who has a passkey, so nobody can take over an account: for a lost passkey, remove that user and invite again. Your own name adds another device. The command line allows every name.

The first user, or a recovery when nobody can log in, needs the command line: `make invite NAME=<name>` (cluster, with the kubeconfig of the infra repo). `rahoff remove-user <name>` removes a user.

## Change the domain

A passkey belongs to the domain of `ORIGIN`. To move from `rahoff.thetillhoff.de` to `rahoff-web.de`:

1. Add the host to the HTTPRoutes and to `cloudflareProxiedDnsNames` in the infra repo.
2. Set `ORIGIN` in the Deployment to the new address.
3. Create a new invite for each user.
