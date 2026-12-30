---
name: gortex-router-15-dirs
description: "Work in the router +15 dirs area — 849 symbols across 41 files (78% cohesion)"
---

# router +15 dirs

849 symbols | 41 files | 78% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/auth.go`
- `auth/auth_test.go`
- `auth/login_alert.go`
- `client/client_test.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/demo_reset_test.go`
- `cmd/sn/main_test.go`
- `external-call::dep:github.com/gin-gonic/gin`
- `gui/gui_test.go`
- `gui/version_test.go`
- `handlers/handlers.go`
- `handlers/health.go`
- `handlers/health_test.go`
- `handlers/logs.go`
- `handlers/logs_test.go`
- `handlers/ping.go`
- `handlers/ping_test.go`
- `handlers/pong.go`
- `handlers/pong_test.go`
- `httperror/httpError.go`
- `logging/logging.go`
- `logging/logging_test.go`
- `offline/store_test.go`
- `router/apilevel.go`
- `router/apilevel_test.go`
- `router/notes_test.go`
- `router/oauth_test.go`
- `router/router.go`
- `router/router_test.go`
- `router/routertest/routertest.go`
- `router/versions_test.go`
- `router/web.go`
- `router/web_images_test.go`
- `router/web_phone_browser_test.go`
- `router/web_test.go`
- `service_hint_test.go`
- `store/sqlite.go`
- `types/usagelog.go`
- `utils/utils.go`
- `utils/utils_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | fstest, Params, DirFS, NewBufferString, NewRequest, ... |
| `auth/auth.go` | Now, NoLockout, New, SecureCookie, SetupToken, ... |
| `auth/auth_test.go` | closure@100, base, mod, closure@102, closure@103, ... |
| `auth/login_alert.go` | l, newLoginAlerter, max, window |
| `client/client_test.go` | r, a, h, err, srv, ... |
| `cmd/scribble-gui/settings_test.go` | o, h, s, r, newOAuthServerURL, ... |
| `cmd/sn/demo_reset_test.go` | s, err, err, t, newDemoServerURL, ... |
| `cmd/sn/main_test.go` | token, s, srv, err, err, ... |
| `external-call::dep:github.com/gin-gonic/gin` | github.com/gin-gonic/gin |
| `gui/gui_test.go` | err, opts, t, err, err, ... |
| `gui/version_test.go` | version, newServerAt, closure@34, srv, s, ... |
| `handlers/handlers.go` | version, h, opt, useFileSystem, closure@43, ... |
| `handlers/health.go` | ok, h, id, dbStatus, err, ... |
| `handlers/health_test.go` | accept, mockFS, get, accept, mockFS, ... |
| `handlers/logs.go` | Entries, logsPage, Next |
| `handlers/logs_test.go` | err, got, TestGetLogs, c, err, ... |
| `handlers/ping.go` | c, payload, argument, h, Ping |
| `handlers/ping_test.go` | t, closure@17, closure@42, TestPing, h |
| `handlers/pong.go` | h, Pong, err, c, input |
| `handlers/pong_test.go` | t, closure@91, closure@18, closure@64, h, ... |
| `httperror/httpError.go` | statusErr, err, HTTPStatus |
| `logging/logging.go` | OrStd, l, Logger |
| `logging/logging_test.go` | Infof, TestOrStd, ok, r, Warningf, ... |
| `offline/store_test.go` | serve, serve, closure@95, srv, c, ... |
| `router/apilevel.go` | logged, now, closure@68, minLevel, ClientCheck, ... |
| `router/apilevel_test.go` | t, closure@115, cases, t, r, ... |
| `router/notes_test.go` | sawTombstone, list, alpha, beta, wantStatus, ... |
| `router/oauth_test.go` | TestOAuthTokenEndpointOffWithoutOAuth, err, err, setupToken, t, ... |
| `router/router.go` | apiLevel, minClient, router, Handler, OAuth, ... |
| `router/router_test.go` | req, expected, t, handler, newRouter, ... |
| `router/routertest/routertest.go` | Token, tok |
| `router/versions_test.go` | restored, decode, path, alpha, vs, ... |
| `router/web.go` | noStore, RequireSession, inner, a, closure@49, ... |
| `router/web_images_test.go` | TestWebImages_OffWithoutWebApp, t, err, err, h, ... |
| `router/web_phone_browser_test.go` | s, ns, err, t, err, ... |
| `router/web_test.go` | tc, TestWeb_OffWithoutTOTPSecret, a, t, newRouter, ... |
| `service_hint_test.go` | body, err, tc, t, h, ... |
| `store/sqlite.go` | dbID, err, err, schema, file, ... |
| `types/usagelog.go` | RawJSON, data, UnmarshalJSON, r |
| `utils/utils.go` | GetUrl, path, r, query |
| `utils/utils_test.go` | tests, tc, closure@56, TestGetUrl, t |

## Entry Points

- `router/notes_test.go::TestNotesAPI`
- `router/versions_test.go::TestNoteHistoryAPI`
- `handlers/pong_test.go::TestPong`

## Connected Communities

- **router +6 dirs** (58 cross-edges)
- **gui +15 dirs** (42 cross-edges)
- **handlers +9 dirs** (23 cross-edges)
- **sn +13 dirs** (20 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (20 cross-edges)
- **sn +8 dirs** (14 cross-edges)
- **gui +18 dirs** (13 cross-edges)
- **gui +10 dirs** (9 cross-edges)
- **fmsodata +3 dirs** (8 cross-edges)
- **. +12 dirs** (5 cross-edges)
- **client +3 dirs** (4 cross-edges)
- **sn +4 dirs** (4 cross-edges)
- **client +2 dirs** (4 cross-edges)
- **replica +4 dirs** (4 cross-edges)
- **httperror +1 dirs** (3 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (3 cross-edges)
- **oauth2/v4 +2 dirs** (3 cross-edges)
- **auth +1 dirs** (3 cross-edges)
- **. +1 dirs · renderHTMLBlock** (2 cross-edges)
- **store +8 dirs** (2 cross-edges)
- **images +4 dirs** (2 cross-edges)
- **fmsodata +4 dirs** (2 cross-edges)
- **. +1 dirs · run** (2 cross-edges)
- **notes · TitleOf** (1 cross-edges)
- **. +1 dirs · match** (1 cross-edges)
- **. +1 dirs · serveToBrowser** (1 cross-edges)
- **router +2 dirs** (1 cross-edges)
- **. +2 dirs · TestOAuthTokenOpensTheAPI** (1 cross-edges)
- **. +1 dirs · HandleToken** (1 cross-edges)
- **notes +4 dirs** (1 cross-edges)
- **logqueue +2 dirs** (1 cross-edges)
- **store +2 dirs** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **. +1 dirs · webHandlerOptions** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-77")
explore(operation:"context", task:"understand router +15 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"router/notes_test.go::TestNotesAPI"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
