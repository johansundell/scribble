# 18. Web sessions roll on use

- **Status:** Accepted (replaces the fixed session expiry in [ADR 5](0005-web-pin-login-and-shared-api-token.md) and [ADR 13](0013-web-totp-authenticator-login.md))
- **Tickets:** #246

## Context

A web login lasted 7 days from the moment of login and was never extended, so the web app logged its owner out every week however often it was used. The issue asked for a keep-alive ping every 15 minutes, but under a fixed expiry a ping changes nothing: only a session whose expiry moves forward can be kept alive.

## Decision

- **Use renews the session.** Every logged-in web request (`RequireSession`) checks the session cookie. When the cookie is more than an hour old, the response sets a fresh one that lasts `WEB_SESSION_TIMEOUT` again. The cookie format is unchanged: it still carries only its signed expiry, and its age is the timeout minus the time left. With a timeout of 2 hours or less, half the timeout replaces the hour, so short sessions still roll.
- **`WEB_SESSION_TIMEOUT` is now the idle time.** It keeps its name and its `168h` default: a session ends after 7 days without use, not 7 days after login.
- **No keep-alive ping.** The server renews on any page load or save, from any tab or device. A JS ping would add nothing but keeping a forgotten open tab logged in forever, and phones suspend background tabs, so it would not fire there anyway.
- **No maximum lifetime.** A session used at least once a timeout never ends. Changing `SESSION_SECRET` still ends every session, and logging out ends the session on that device.
- **At most one renewal an hour.** Renewing only cookies older than an hour keeps `Set-Cookie` off almost every response, and moves the idle timeout by at most an hour.

## Consequences

- The owner is no longer logged out while they use the web app every week.
- A stolen session cookie that its thief keeps using no longer dies 7 days after the login. Changing `SESSION_SECRET` is the way to end it.
- Cookies issued before this change are renewed on their first request after they turn an hour old; nothing needs migrating.
