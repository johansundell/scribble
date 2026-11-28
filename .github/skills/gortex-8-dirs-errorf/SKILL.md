---
name: gortex-8-dirs-errorf
description: "Work in the . +8 dirs · Errorf area — 235 symbols across 11 files (65% cohesion)"
---

# . +8 dirs · Errorf

235 symbols | 11 files | 65% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `backup/backup.go`
- `cmd/sn/main.go`
- `cmd/winicon/main.go`
- `fmsodata/crud.go`
- `notes/zip.go`
- `router/router.go`
- `service_start_test.go`
- `store/filemaker.go`
- `types/settings.go`
- `types/settings_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | NewCertPool, sql, Open, SystemCertPool, Open, ... |
| `backup/backup.go` | err, out, err, ctx, err, ... |
| `cmd/sn/main.go` | readTomboyFile, body, f, path, err, ... |
| `cmd/winicon/main.go` | err, err, err, f, in, ... |
| `fmsodata/crud.go` | err, base, link, resolveNextLink, next, ... |
| `notes/zip.go` | data, data, err, f, out, ... |
| `router/router.go` | fn, debug, apiLevel, closure@128, fn, ... |
| `service_start_test.go` | t, err, settings, TestStart_InvalidTimeoutReturnsError |
| `store/filemaker.go` | pem, cfg, pool, err, pool, ... |
| `types/settings.go` | SqlitePath, AuthToken, when, PendingTable, Timeout, ... |
| `types/settings_test.go` | tests, tc, closure@56, closure@101, TestAppSettingsValidate_FileMaker, ... |

## Entry Points

- `router/router.go::NewRouter`

## Connected Communities

- **handlers +8 dirs · github.com/gin-gonic/gin** (8 cross-edges)
- **sn +6 dirs** (8 cross-edges)
- **router +4 dirs** (4 cross-edges)
- **gui +16 dirs** (4 cross-edges)
- **gui +9 dirs** (4 cross-edges)
- **handlers +8 dirs · noteError** (4 cross-edges)
- **sn +4 dirs** (4 cross-edges)
- **router · HandlerFuncWithError** (3 cross-edges)
- **client +8 dirs** (3 cross-edges)
- **gui +10 dirs** (3 cross-edges)
- **gui +7 dirs** (2 cross-edges)
- **auth +4 dirs** (2 cross-edges)
- **notes +7 dirs** (2 cross-edges)
- **auth +5 dirs** (2 cross-edges)
- **. +8 dirs · loadSettings** (2 cross-edges)
- **fmsodata +7 dirs** (2 cross-edges)
- **. +3 dirs · main** (2 cross-edges)
- **httperror +2 dirs** (2 cross-edges)
- **store +2 dirs · CreateNote** (1 cross-edges)
- **. +3 dirs · readAll** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **. +1 dirs · tarGz** (1 cross-edges)
- **. +1 dirs · zipNames** (1 cross-edges)
- **. +1 dirs · HandleToken** (1 cross-edges)
- **router +6 dirs** (1 cross-edges)
- **backup +1 dirs** (1 cross-edges)
- **notes · TitleOf** (1 cross-edges)
- **router · isSafeMethod** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-146")
explore(operation:"context", task:"understand . +8 dirs · Errorf", format:"gcx")
relations(operation:"usages", target:{symbol:"router/router.go::NewRouter"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
