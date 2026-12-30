---
name: gortex-12-dirs
description: "Work in the . +12 dirs area — 476 symbols across 34 files (74% cohesion)"
---

# . +12 dirs

476 symbols | 34 files | 74% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `backup_cmd_test.go`
- `client/client.go`
- `client/client_test.go`
- `cmd/scribble-gui/main.go`
- `cmd/scribble-gui/main_test.go`
- `cmd/scribble-gui/other_server_test.go`
- `cmd/scribble-gui/settings.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/config_test.go`
- `cmd/sn/history.go`
- `cmd/sn/history_test.go`
- `cmd/sn/main.go`
- `cmd/winicon/main.go`
- `config.go`
- `config_test.go`
- `envfile/envfile.go`
- `external-call::dep:github.com/joho/godotenv`
- `gui/export_test.go`
- `gui/imageload.go`
- `gui/look.go`
- `handlers/share.go`
- `handlers/web_help.go`
- `news/news.go`
- `offline/store.go`
- `offline/store_test.go`
- `service.go`
- `service_oauth_test.go`
- `service_replica_test.go`
- `service_start_test.go`
- `service_stop_test.go`
- `types/settings.go`
- `utils/utils.go`
- `utils/utils_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Or, Values, AppendSeq, ParseBool, CreateTemp, ... |
| `backup_cmd_test.go` | t, entries, dir, stdout, origDir, ... |
| `client/client.go` | u, ServerURL |
| `client/client_test.go` | got, t, got, want, want, ... |
| `cmd/scribble-gui/main.go` | savedFor, closure@92, readEnv, overridden, envPathNextToExecutable, ... |
| `cmd/scribble-gui/main_test.go` | err, err, got, t, t, ... |
| `cmd/scribble-gui/other_server_test.go` | k, err, t, env, startWith, ... |
| `cmd/scribble-gui/settings.go` | envErr, vars, setupMessage, vars, overridden, ... |
| `cmd/scribble-gui/settings_test.go` | tc, k, path, want, k, ... |
| `cmd/sn/config_test.go` | err, got, line, err, t, ... |
| `cmd/sn/history.go` | st, diffColour, err |
| `cmd/sn/history_test.go` | t, TestDiffColour |
| `cmd/sn/main.go` | e, editorCommand, e |
| `cmd/winicon/main.go` | err, in, err, err, exePath, ... |
| `config.go` | token, loadSettings, seconds, trimmedEnv, key, ... |
| `config_test.go` | err, got, got, got, r, ... |
| `envfile/envfile.go` | deadline, err, rename, to, err, ... |
| `external-call::dep:github.com/joho/godotenv` | github.com/joho/godotenv |
| `gui/export_test.go` | LookForTest, ap |
| `gui/imageload.go` | total, data, total, files, files, ... |
| `gui/look.go` | Theme, Appearance, Style |
| `handlers/share.go` | ctx, h, out, closure@70, err, ... |
| `handlers/web_help.go` | Aliases, l, Name, closure@41, cfg, ... |
| `news/news.go` | err, cerr, err, raw, err, ... |
| `offline/store.go` | err, s, tmp, b, closure@202, ... |
| `offline/store_test.go` | TestDefaultPathOfIPv6ServerIsAPortableFileName, p, t, name, err |
| `service.go` | format, err, w, s, Errorf, ... |
| `service_oauth_test.go` | err, o, err, closure@18, webAuth, ... |
| `service_replica_test.go` | t, st, s, path, TestRunReplicaResync, ... |
| `service_start_test.go` | err, err, a, a, t, ... |
| `service_stop_test.go` | Close |
| `types/settings.go` | SessionTimeout, SessionSecret, SetupHint, LoginHint, WebSettings, ... |
| `utils/utils.go` | exe, err, GetBinaryBasePath |
| `utils/utils_test.go` | t, t, closure@27, TestGetBinaryBasePath_Error, osExecutable, ... |

## Entry Points

- `cmd/scribble-gui/main.go::main`

## Connected Communities

- **sn +8 dirs** (33 cross-edges)
- **gui +18 dirs** (18 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (9 cross-edges)
- **sn +13 dirs** (9 cross-edges)
- **notes +4 dirs** (8 cross-edges)
- **gui +15 dirs** (7 cross-edges)
- **gui +10 dirs** (7 cross-edges)
- **router +6 dirs** (6 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (6 cross-edges)
- **router +15 dirs** (4 cross-edges)
- **store +8 dirs** (3 cross-edges)
- **handlers +9 dirs** (3 cross-edges)
- **. +2 dirs · newFakeReleaseOf** (3 cross-edges)
- **winicon +2 dirs** (2 cross-edges)
- **replica +4 dirs** (2 cross-edges)
- **sn +4 dirs** (2 cross-edges)
- **router +3 dirs** (2 cross-edges)
- **scribble-gui +1 dirs** (2 cross-edges)
- **auth +1 dirs** (2 cross-edges)
- **gui +6 dirs · UI** (2 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **gui · MatchTitleBar** (1 cross-edges)
- **scribble-gui · TestTrayIconIsThePNGAppIcon** (1 cross-edges)
- **oauth2/v4 +2 dirs** (1 cross-edges)
- **scribble-gui · NewWindow** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **types +1 dirs · TestUsageLog_NonJSONBodiesEncode** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-149")
explore(operation:"context", task:"understand . +12 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"cmd/scribble-gui/main.go::main"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
