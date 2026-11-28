---
name: gortex-8-dirs-loadsettings
description: "Work in the . +8 dirs · loadSettings area — 228 symbols across 19 files (73% cohesion)"
---

# . +8 dirs · loadSettings

228 symbols | 19 files | 73% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `backup_cmd_test.go`
- `client/client.go`
- `cmd/scribble-gui/main_test.go`
- `cmd/scribble-gui/settings.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/history.go`
- `cmd/sn/history_test.go`
- `cmd/sn/main.go`
- `cmd/winicon/main.go`
- `config.go`
- `config_test.go`
- `external-call::dep:github.com/johansundell/scribble/utils`
- `external-call::dep:github.com/joho/godotenv`
- `router/router.go`
- `service.go`
- `service_replica_test.go`
- `service_start_test.go`
- `store/filemaker_integration_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ParseDuration, Println, Getenv, Unsetenv, FS, ... |
| `backup_cmd_test.go` | t, entries, t, line, storage, ... |
| `client/client.go` | ServerURL, u |
| `cmd/scribble-gui/main_test.go` | dir, got, err, err, env, ... |
| `cmd/scribble-gui/settings.go` | tok, overridden, savedLogin |
| `cmd/scribble-gui/settings_test.go` | TestSavedLoginWithAnOverriddenToken, t, got |
| `cmd/sn/history.go` | err, diffColour, st |
| `cmd/sn/history_test.go` | t, TestDiffColour |
| `cmd/sn/main.go` | c, e, closure@733, editorCommand, args, ... |
| `cmd/winicon/main.go` | rewrite, exePath, err, perm, err, ... |
| `config.go` | v, timeoutStr, envPath, key, v, ... |
| `config_test.go` | TestLoadSettings_Precedence, got, closure@23, err, t, ... |
| `external-call::dep:github.com/johansundell/scribble/utils` | github.com/johansundell/scribble/utils |
| `external-call::dep:github.com/joho/godotenv` | github.com/joho/godotenv |
| `router/router.go` | assetDir, fsys, err, getStaticFiles, assets, ... |
| `service.go` | Errorf, v, format |
| `service_replica_test.go` | errOut, out, st, code, code, ... |
| `service_start_test.go` | closure@133, name, orig, TestStoreOpenersMatchStorageBackends, t, ... |
| `store/filemaker_integration_test.go` | t, cfg, integrationSettings, prefix |

## Connected Communities

- **sn +6 dirs** (19 cross-edges)
- **notes +2 dirs** (10 cross-edges)
- **notes +7 dirs** (8 cross-edges)
- **sn +4 dirs** (6 cross-edges)
- **gui +10 dirs** (6 cross-edges)
- **fmsodata +7 dirs** (4 cross-edges)
- **auth +4 dirs** (4 cross-edges)
- **gui +16 dirs** (4 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (4 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (4 cross-edges)
- **. +8 dirs · Errorf** (4 cross-edges)
- **replica +6 dirs** (3 cross-edges)
- **gui +9 dirs** (3 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **auth +5 dirs** (2 cross-edges)
- **offline +3 dirs** (2 cross-edges)
- **router +6 dirs** (2 cross-edges)
- **store +1 dirs · scanNote** (2 cross-edges)
- **offline +2 dirs** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)
- **handlers +8 dirs · noteError** (1 cross-edges)
- **scribble-gui +1 dirs · envOverrides** (1 cross-edges)
- **client +3 dirs · tokenRequest** (1 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (1 cross-edges)
- **winicon +1 dirs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **client +8 dirs** (1 cross-edges)
- **. +1 dirs · TestBashCompletionSyntaxAndBeha…** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-138")
explore(operation:"context", task:"understand . +8 dirs · loadSettings", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
