---
name: gortex-sn-4-dirs
description: "Work in the sn +4 dirs area — 470 symbols across 17 files (62% cohesion)"
---

# sn +4 dirs

470 symbols | 17 files | 62% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/sn/completion.go`
- `cmd/sn/completion_test.go`
- `cmd/sn/config_test.go`
- `cmd/sn/export_test.go`
- `cmd/sn/history.go`
- `cmd/sn/history_test.go`
- `cmd/sn/main.go`
- `cmd/sn/main_test.go`
- `cmd/sn/revision.go`
- `cmd/sn/revision_test.go`
- `cmd/sn/version_test.go`
- `gui/viewer_test.go`
- `router/apilevel_test.go`
- `router/web_login_hint_test.go`
- `router/web_phone_html_test.go`
- `types/settings_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | WriteString, Fprint, Contains, NewReader, NewFlagSet, ... |
| `cmd/sn/completion.go` | shell, err, w, shell, args, ... |
| `cmd/sn/completion_test.go` | TestRunCompletionWithoutToken, tc, t, err, t, ... |
| `cmd/sn/config_test.go` | t, t, out, err, err, ... |
| `cmd/sn/export_test.go` | ctx, err, err, err, n, ... |
| `cmd/sn/history.go` | err, ctx, err, rev, in, ... |
| `cmd/sn/history_test.go` | err, tc, n, vs, c, ... |
| `cmd/sn/main.go` | printList, err, c, w, want, ... |
| `cmd/sn/main_test.go` | l, out, newClient, t, err, ... |
| `cmd/sn/revision.go` | parseRevision, String, err, s, revision, ... |
| `cmd/sn/revision_test.go` | got, want, TestParseRevision, err, in, ... |
| `cmd/sn/version_test.go` | TestCmdVersionWithoutSchema, t, out, want, err, ... |
| `gui/viewer_test.go` | TestSelectAllCoversRichContent, ui, got, t, want |
| `router/apilevel_test.go` | closure@78, r, t, cases, TestTooOldClientGets426, ... |
| `router/web_login_hint_test.go` | t, TestLoginHintIsShownUnderTheCodeField, hint, w, e, ... |
| `router/web_phone_html_test.go` | tok, n, req, e, t, ... |
| `types/settings_test.go` | TestAppSettingsValidate_Web, closure@139, closure@138, closure@135, closure@144, ... |

## Entry Points

- `cmd/sn/history_test.go::TestCmdRestore`
- `cmd/sn/export_test.go::TestCmdImportZip`

## Connected Communities

- **sn +6 dirs** (28 cross-edges)
- **router +6 dirs** (26 cross-edges)
- **client +8 dirs** (22 cross-edges)
- **gui +10 dirs** (15 cross-edges)
- **fmsodata +7 dirs** (15 cross-edges)
- **. +8 dirs · Errorf** (14 cross-edges)
- **. +3 dirs · cmdImport** (14 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (10 cross-edges)
- **. +8 dirs · loadSettings** (8 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (8 cross-edges)
- **handlers +8 dirs · noteError** (6 cross-edges)
- **notes +7 dirs** (4 cross-edges)
- **gui +16 dirs** (4 cross-edges)
- **sn +1 dirs** (3 cross-edges)
- **router +1 dirs** (2 cross-edges)
- **. +1 dirs · parseFlags** (2 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (2 cross-edges)
- **replica +6 dirs** (2 cross-edges)
- **gui +9 dirs** (2 cross-edges)
- **sn +3 dirs** (2 cross-edges)
- **router · postLogin** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **auth +5 dirs** (1 cross-edges)
- **sn · saveTokens** (1 cross-edges)
- **gui +4 dirs · int** (1 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-20")
explore(operation:"context", task:"understand sn +4 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"cmd/sn/history_test.go::TestCmdRestore"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
