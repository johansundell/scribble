---
name: gortex-offline-3-dirs
description: "Work in the offline +3 dirs area — 573 symbols across 7 files (84% cohesion)"
---

# offline +3 dirs

573 symbols | 7 files | 84% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `gui/export_test.go`
- `handlers/health_test.go`
- `offline/lock.go`
- `offline/lock_other.go`
- `offline/store.go`
- `offline/store_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | cmp, Geteuid, IndexFunc, Insert, EqualFold, ... |
| `gui/export_test.go` | ui, id, PendingForTest |
| `handlers/health_test.go` | noSchemaStore, Store |
| `offline/lock.go` | LockedError, Close, PID, Unwrap, Path, ... |
| `offline/lock_other.go` | f, unlockFile |
| `offline/store.go` | b, Sync, BaseRevision, version, out, ... |
| `offline/store_test.go` | ok, t, t, err, s, ... |

## Connected Communities

- **fmsodata +7 dirs** (27 cross-edges)
- **sn +6 dirs** (17 cross-edges)
- **gui +10 dirs** (15 cross-edges)
- **client +8 dirs** (14 cross-edges)
- **replica +6 dirs** (13 cross-edges)
- **gui +9 dirs** (11 cross-edges)
- **handlers +8 dirs · noteError** (9 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (6 cross-edges)
- **. +8 dirs · loadSettings** (3 cross-edges)
- **router +6 dirs** (3 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (3 cross-edges)
- **notes +7 dirs** (2 cross-edges)
- **offline +2 dirs** (2 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (1 cross-edges)
- **gui +16 dirs** (1 cross-edges)
- **auth +5 dirs** (1 cross-edges)
- **store +2 dirs · CreateNote** (1 cross-edges)
- **gui +7 dirs** (1 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **. +3 dirs · readAll** (1 cross-edges)
- **offline** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-121")
explore(operation:"context", task:"understand offline +3 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
