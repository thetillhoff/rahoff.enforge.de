# TODO

## Go-live

- Check the Impressum and Datenschutz texts (legal check by the operator).
- Upload the original photos: the imported photos are about 450 px wide.

## Open questions

- Passkey user verification is "preferred". Test the first real login and registration with Bitwarden. If it reports the user-verified flag, switch login and registration to "required" (`server/webauthn.go`). Reason for the wait: "required" can block a user whose authenticator does not report the flag.
