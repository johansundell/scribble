---
name: gortex-handlers-8-dirs-github-com-gin-gonic-gin
description: "Work in the handlers +8 dirs · github.com/gin-gonic/gin area — 535 symbols across 24 files (75% cohesion)"
---

# handlers +8 dirs · github.com/gin-gonic/gin

535 symbols | 24 files | 75% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/client_test.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/main_test.go`
- `external-call::dep:github.com/gin-gonic/gin`
- `external-call::dep:github.com/johansundell/scribble/router`
- `external-call::dep:github.com/johansundell/scribble/store`
- `handlers/handlers.go`
- `handlers/health.go`
- `handlers/health_test.go`
- `handlers/logs_test.go`
- `handlers/ping.go`
- `handlers/ping_test.go`
- `handlers/pong.go`
- `handlers/pong_test.go`
- `router/apilevel_test.go`
- `router/oauth_test.go`
- `router/router.go`
- `router/router_test.go`
- `router/versions_test.go`
- `router/web_images_test.go`
- `router/web_test.go`
- `store/sqlite_test.go`
- `store/storage.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | HasPrefix, NewRecorder, NewRequest, DirFS, httptest, ... |
| `client/client_test.go` | err, err, r, srv, t, ... |
| `cmd/scribble-gui/settings_test.go` | t, err, err, s, newOAuthServerURL, ... |
| `cmd/sn/main_test.go` | err, t, r, err, h, ... |
| `external-call::dep:github.com/gin-gonic/gin` | github.com/gin-gonic/gin |
| `external-call::dep:github.com/johansundell/scribble/router` | github.com/johansundell/scribble/router |
| `external-call::dep:github.com/johansundell/scribble/store` | github.com/johansundell/scribble/store |
| `handlers/handlers.go` | embedded, WithReplica, name, version, a, ... |
| `handlers/health.go` | level, err, dbStatus, status, dbStatus, ... |
| `handlers/health_test.go` | w, mockFS, err, accept, c, ... |
| `handlers/logs_test.go` | err, err, c, err, s, ... |
| `handlers/ping.go` | payload, c, Ping, argument |
| `handlers/ping_test.go` | TestPing, closure@17, h, closure@42, t |
| `handlers/pong.go` | err, c, Pong, input |
| `handlers/pong_test.go` | closure@46, TestPong, h, name, closure@77, ... |
| `router/apilevel_test.go` | r, path, w, r, newLevelRouter, ... |
| `router/oauth_test.go` | err, sink, newOAuthRouterWithSink, a, r, ... |
| `router/router.go` | LogSink, Version, Logger, Settings, Handler, ... |
| `router/router_test.go` | closure@517, LogRequests, sink, want, t, ... |
| `router/versions_test.go` | t, TestNoteHistoryAPIWithoutNotes, r, w, req, ... |
| `router/web_images_test.go` | img, h, r, err, err, ... |
| `router/web_test.go` | a, tc, sink, r, closure@608, ... |
| `store/sqlite_test.go` | t, tests, tt, TestFileURI, got |
| `store/storage.go` | SchemaVersion |

## Entry Points

- `handlers/pong_test.go::TestPong`

## Connected Communities

- **router +6 dirs** (66 cross-edges)
- **sn +4 dirs** (43 cross-edges)
- **gui +10 dirs** (23 cross-edges)
- **handlers +8 dirs · noteError** (16 cross-edges)
- **fmsodata +7 dirs** (9 cross-edges)
- **sn +6 dirs** (6 cross-edges)
- **gui +16 dirs** (5 cross-edges)
- **auth +4 dirs** (5 cross-edges)
- **auth +5 dirs** (3 cross-edges)
- **store +3 dirs** (3 cross-edges)
- **gui +9 dirs** (3 cross-edges)
- **images +2 dirs** (2 cross-edges)
- **oauth +1 dirs** (2 cross-edges)
- **router · postLogin** (2 cross-edges)
- **replica +6 dirs** (2 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (2 cross-edges)
- **client +8 dirs** (2 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (1 cross-edges)
- **. +8 dirs · loadSettings** (1 cross-edges)
- **notes +7 dirs** (1 cross-edges)
- **store +2 dirs · TestImages_PutGetList** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **gui +2 dirs · restoreNativeWindow** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-59")
explore(operation:"context", task:"understand handlers +8 dirs · github.com/gin-gonic/gin", format:"gcx")
relations(operation:"usages", target:{symbol:"handlers/pong_test.go::TestPong"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
