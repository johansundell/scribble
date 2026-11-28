---
name: gortex-logqueue-1-dirs
description: "Work in the logqueue +1 dirs area — 214 symbols across 3 files (84% cohesion)"
---

# logqueue +1 dirs

214 symbols | 3 files | 84% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `logqueue/logqueue.go`
- `logqueue/logqueue_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | NewTicker, Since |
| `logqueue/logqueue.go` | closure@144, ctx, writeTimeout, stopOnce, flush, ... |
| `logqueue/logqueue_test.go` | t, tweak, snapshot, deadline, i, ... |

## Connected Communities

- **gui +10 dirs** (20 cross-edges)
- **fmsodata +7 dirs** (13 cross-edges)
- **replica +6 dirs** (7 cross-edges)
- **gui +9 dirs** (5 cross-edges)
- **sn +4 dirs** (5 cross-edges)
- **auth +5 dirs** (4 cross-edges)
- **. +1 dirs · run** (4 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (3 cross-edges)
- **gui +1 dirs · SetupTray** (3 cross-edges)
- **router +6 dirs** (2 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (2 cross-edges)
- **. +8 dirs · Errorf** (1 cross-edges)
- **store +3 dirs** (1 cross-edges)
- **client +3 dirs · tokenRequest** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-63")
explore(operation:"context", task:"understand logqueue +1 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
