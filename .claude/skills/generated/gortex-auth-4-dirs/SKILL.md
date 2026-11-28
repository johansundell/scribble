---
name: gortex-auth-4-dirs
description: "Work in the auth +4 dirs area — 359 symbols across 13 files (84% cohesion)"
---

# auth +4 dirs

359 symbols | 13 files | 84% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/auth.go`
- `auth/auth_test.go`
- `auth/limiter.go`
- `auth/login_alert.go`
- `auth/totp.go`
- `auth/totp_test.go`
- `external-call::dep:github.com/johansundell/scribble/auth`
- `router/web.go`
- `router/web_public_demo_browser_test.go`
- `service.go`
- `service_start_test.go`
- `types/settings.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | New, Equal, Unix, hmac, SetCookie |
| `auth/auth.go` | EndSession, c, Setup, Locked, err, ... |
| `auth/auth_test.go` | i, recLogger, err, a, err, ... |
| `auth/limiter.go` | max, pruneLocked, mu, failures, now, ... |
| `auth/login_alert.go` | Count, now, max, alert, log, ... |
| `auth/totp.go` | mu, code, EncodeSecret, used, ok, ... |
| `auth/totp_test.go` | err, in, key, tc, TestCode_RFC6238Vectors, ... |
| `external-call::dep:github.com/johansundell/scribble/auth` | github.com/johansundell/scribble/auth |
| `router/web.go` | closure@18, RequireSession, a |
| `router/web_public_demo_browser_test.go` | Right, a, measure, err, Bottom, ... |
| `service.go` | authToken, w, key, err, newWebAuth |
| `service_start_test.go` | err, i, TestNewWebAuth_PublicDemoNeverLocks, demo, a, ... |
| `types/settings.go` | Enabled, WebSettings, PublicDemo, TOTPSecret, CookieSecure, ... |

## Entry Points

- `auth/auth_test.go::TestLogin_AlertAndLockout`

## Connected Communities

- **handlers +8 dirs · noteError** (20 cross-edges)
- **router +1 dirs** (11 cross-edges)
- **router +6 dirs** (10 cross-edges)
- **gui +10 dirs** (9 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (4 cross-edges)
- **gui +9 dirs** (3 cross-edges)
- **gui +16 dirs** (3 cross-edges)
- **replica +6 dirs** (3 cross-edges)
- **notes +7 dirs** (3 cross-edges)
- **client +8 dirs** (2 cross-edges)
- **. +8 dirs · loadSettings** (2 cross-edges)
- **. +1 dirs · serveToBrowser** (1 cross-edges)
- **sn +6 dirs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **gui +7 dirs** (1 cross-edges)
- **gui +4 dirs · int** (1 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **router +4 dirs** (1 cross-edges)
- **. +8 dirs · Errorf** (1 cross-edges)
- **router · isSafeMethod** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **store +3 dirs** (1 cross-edges)
- **fmsodata +7 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-1")
explore(operation:"context", task:"understand auth +4 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"auth/auth_test.go::TestLogin_AlertAndLockout"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
