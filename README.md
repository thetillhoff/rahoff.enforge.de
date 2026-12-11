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

## Invite on the cluster

```sh
make invite NAME=<name>    # print a one-time invite link from the k8s deployment
```

The command needs the kubeconfig of the infra repo.

## Add a user or recover a lost passkey

In edit mode, open "Benutzer": enter a name, create the invite and send the link. Every change on this page needs a confirmation with your own passkey. For other users the page offers:

- "Deaktivieren" / "Aktivieren": blocks sign-in and keeps the passkeys.
- "Passkey zurücksetzen": for a lost or stolen device. It removes all passkeys and sessions and gives a new link.
- "Entfernen": deletes the account.

Three refused attempts of one user from one address (IPv4, or the IPv6 /64) block that user there for up to 10 minutes. The address as a whole has 3 refused attempts, plus 3 for each user signed in from it, at most 30. An address holds at most 10 unfinished sign-ins. The link works once and for 7 days. A used link cancels all other open links of that person. The page refuses the name of another user who has a passkey, so nobody can take over an account: for a lost passkey, use "Passkey zurücksetzen". Names that differ only in case are the same name, with 40 characters at most. The command line allows every existing name.

Every passkey asks for a PIN, fingerprint or face. Under "Mein Konto" each user adds, renames and removes their own passkeys and ends other sign-ins. Removing a passkey ends every sign-in that used it; the last passkey stays. A sign-in ends after 24 hours without use, at the latest after 30 days. The server log records every change of users, passkeys and sessions, never a link token.

The first user, or a recovery when nobody can log in, needs the command line: `make invite NAME=<name>` (cluster, with the kubeconfig of the infra repo). `rahoff remove-user <name>` removes a user.

## Change the domain

A passkey belongs to the domain of `ORIGIN`. To move from `rahoff.thetillhoff.de` to `rahoff-web.de`:

1. Add the host to the HTTPRoutes and to `cloudflareProxiedDnsNames` in the infra repo.
2. Set `ORIGIN` in the Deployment to the new address.
3. Create a new invite for each user.
