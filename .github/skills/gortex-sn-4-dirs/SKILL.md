---
name: gortex-sn-4-dirs
description: "Work in the sn +4 dirs area — 258 symbols across 8 files (63% cohesion)"
---

# sn +4 dirs

258 symbols | 8 files | 63% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/oauth.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/login_test.go`
- `cmd/sn/other_server_test.go`
- `cmd/sn/version_test.go`
- `oauth/oauth.go`
- `service_replica_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Buffer, Chmod, Getuid, Now |
| `client/oauth.go` | ctx, useSavedLocked, c, tok, deadline |
| `cmd/scribble-gui/settings_test.go` | c, err, t, err, path, ... |
| `cmd/sn/login_test.go` | t, opened, env, closure@35, dir, ... |
| `cmd/sn/other_server_test.go` | t, b, URL, closure@27, name, ... |
| `cmd/sn/version_test.go` | err, loggedIn, path, path, err, ... |
| `oauth/oauth.go` | Config, RefreshTTL, Tokens, Auth, AccessTTL |
| `service_replica_test.go` | orig, client, closure@93, err, closure@57, ... |

## Connected Communities

- **sn +13 dirs** (43 cross-edges)
- **sn +8 dirs** (26 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (15 cross-edges)
- **gui +18 dirs** (7 cross-edges)
- **. +12 dirs** (7 cross-edges)
- **router +15 dirs** (7 cross-edges)
- **router +6 dirs** (6 cross-edges)
- **fmsodata +3 dirs** (6 cross-edges)
- **router +3 dirs** (3 cross-edges)
- **client +2 dirs** (2 cross-edges)
- **store +8 dirs** (2 cross-edges)
- **. +1 dirs · run** (2 cross-edges)
- **gui +15 dirs** (2 cross-edges)
- **auth +1 dirs** (1 cross-edges)
- **oauth2/v4 +2 dirs** (1 cross-edges)
- **replica +4 dirs** (1 cross-edges)
- **notes +4 dirs** (1 cross-edges)
- **fmsodata +4 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-24")
explore(operation:"context", task:"understand sn +4 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
