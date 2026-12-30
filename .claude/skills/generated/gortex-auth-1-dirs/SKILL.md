---
name: gortex-auth-1-dirs
description: "Work in the auth +1 dirs area — 369 symbols across 8 files (86% cohesion)"
---

# auth +1 dirs

369 symbols | 8 files | 86% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/auth.go`
- `auth/auth_test.go`
- `auth/limiter.go`
- `auth/login_alert.go`
- `auth/totp.go`
- `auth/totp_test.go`
- `service_start_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | time, Time, SetCookie, uint64, Unix, ... |
| `auth/auth.go` | token, Secret, a, code, CheckCode, ... |
| `auth/auth_test.go` | err, fresh, t, Errorf, l, ... |
| `auth/limiter.go` | reset, l, window, addr, max, ... |
| `auth/login_alert.go` | log, mu, Count, p, window, ... |
| `auth/totp.go` | n, key, t, EncodeSecret, key, ... |
| `auth/totp_test.go` | tc, TestCode_RFC6238Vectors, got, t, TestDecodeSecret, ... |
| `service_start_test.go` | t, w, a, err, demo, ... |

## Connected Communities

- **handlers +9 dirs** (19 cross-edges)
- **gui +15 dirs** (10 cross-edges)
- **router +15 dirs** (6 cross-edges)
- **router +6 dirs** (5 cross-edges)
- **gui +18 dirs** (4 cross-edges)
- **. +1 dirs · match** (3 cross-edges)
- **sn +13 dirs** (2 cross-edges)
- **replica +4 dirs** (2 cross-edges)
- **router +2 dirs** (2 cross-edges)
- **. +2 dirs · newFakeReleaseOf** (2 cross-edges)
- **. +12 dirs** (2 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (1 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (1 cross-edges)
- **store +8 dirs** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-1")
explore(operation:"context", task:"understand auth +1 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
