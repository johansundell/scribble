# 17. No static API token

- **Status:** Accepted (replaces the `AUTH_TOKEN` part of [ADR 14](0014-oauth2-api-authentication.md))
- **Tickets:** #223

## Context

ADR 14 added OAuth2 login for API clients and deprecated the static `AUTH_TOKEN`, but the server still accepted it: `Authorization: Bearer <AUTH_TOKEN>` opened every API route. A static token never expires, can't be revoked per client, and is shared by everyone who has it. No outside callers depend on it anymore.

## Decision

- **OAuth access tokens are the only API login.** Every API route answers 401 to anything but `Authorization: Bearer <access token>`. The bare `<token>` header without `Bearer` is no longer read.
- **No OAuth, no start.** OAuth needs the web app's authenticator code (`WEB_TOTP_SECRET`) and SQLite to keep its tokens. When either is missing, the server refuses to start with an error that names the missing setting. With `STORAGE=filemaker` the notes API already answered 501, so nothing useful is lost.
- **`SETUP_TOKEN` opens `/totp-setup`.** That is the static token's one remaining job ([ADR 13](0013-web-totp-authenticator-login.md)). `AUTH_TOKEN` stays as a deprecated alias: if both are set, `SETUP_TOKEN` wins, and the server logs a warning either way. If neither is set, the server makes a random token at each start and logs it.
- **One release.** The change ships in v4.0.0, with no warning-only release first.
- **Clients keep their variables.** `SCRIBBLE_TOKEN` in the environment is still sent as a bearer token, for scripts and CI. It is an OAuth access token that is used as it is and not renewed, not a static token.
- **Tests use a stub.** `router.Config.Tokens` takes a token validator. Tests pass `routertest.Token("tok")` instead of a static token, and a few keep a real OAuth login with a generated code.
- **The demo reset logs in like a visitor.** `scripts/demo-reset.sh` makes a code from `WEB_TOTP_SECRET` with `oathtool` and runs `sn login`. The restart clears the used codes (#172), so it doesn't need to wait.

## Consequences

- A leaked token stops working when it expires (access) or is refreshed away, and one client's login can be removed without touching the others.
- A server with `STORAGE=filemaker`, or without `WEB_TOTP_SECRET`, no longer starts. Its operator sets up the web app and SQLite before upgrading.
- Operators rename `AUTH_TOKEN` to `SETUP_TOKEN`; until they do, a warning in the log reminds them.
- The public demo needs `oathtool` on the VPS.
