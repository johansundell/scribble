---
name: gortex-gui-10-dirs
description: "Work in the gui +10 dirs area — 382 symbols across 25 files (55% cohesion)"
---

# gui +10 dirs

382 symbols | 25 files | 55% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/scribble-gui/main_test.go`
- `cmd/scribble-gui/tray_windows_test.go`
- `cmd/sn/config.go`
- `cmd/sn/diff.go`
- `cmd/sn/diff_test.go`
- `cmd/winicon/main_test.go`
- `external-call::dep:fyne.io/fyne/v2/canvas`
- `gui/code.go`
- `gui/code_test.go`
- `gui/gui_test.go`
- `gui/hotkey.go`
- `gui/mdedit.go`
- `gui/menu_test.go`
- `gui/notelink_test.go`
- `gui/titlebar_test.go`
- `gui/viewer.go`
- `handlers/logs_test.go`
- `handlers/web.go`
- `handlers/web_history.go`
- `images/image.go`
- `logqueue/logqueue.go`
- `notes/note.go`
- `notes/zip_test.go`
- `store/migrations_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ContainsFunc, max, runtime, KeepAlive, min, ... |
| `cmd/scribble-gui/main_test.go` | ico, sizes, h, t, w, ... |
| `cmd/scribble-gui/tray_windows_test.go` | TestTrayIconIsAnICOOnWindows, icon, t |
| `cmd/sn/config.go` | i, unquote, v, b, q, ... |
| `cmd/sn/diff.go` | colour, line, start, aName, head, ... |
| `cmd/sn/diff_test.go` | name, t, cases, want, got, ... |
| `cmd/winicon/main_test.go` | w, n, t, i, w, ... |
| `external-call::dep:fyne.io/fyne/v2/canvas` | fyne.io/fyne/v2/canvas |
| `gui/code.go` | d, Scrolled, Textual, h, e |
| `gui/code_test.go` | want, got, TestCopyButtonCopiesTheCode, clip, buttons, ... |
| `gui/gui_test.go` | ui, t, TestShowHotkeySameAsNewNoteHotkeyReportsErrorAndKeepsNewNote, c, c, ... |
| `gui/hotkey.go` | RegisterHotkeys, err, closure@144, unregister, showKey, ... |
| `gui/mdedit.go` | i, end, table, i, r, ... |
| `gui/menu_test.go` | last, TestMainMenuHasItemsWithShortcuts, c, labels, ctrl, ... |
| `gui/notelink_test.go` | t, ok, out, ui, got, ... |
| `gui/titlebar_test.go` | t, a, TestMatchTitleBarIgnoresNonNativeWindow, s |
| `gui/viewer.go` | o, b, t, sep, next, ... |
| `handlers/logs_test.go` | page, TestGetLogs_DefaultLimitAndNext, err, t, ps |
| `handlers/web.go` | p, isAppPage, prefix |
| `handlers/web_history.go` | noteMetaOf, Revision, noteMeta, versions, n, ... |
| `images/image.go` | stripJPEG, i, data, end, out, ... |
| `logqueue/logqueue.go` | batch, batch, ctx, batch, drain |
| `notes/note.go` | i, equalFoldASCII, b, a |
| `notes/zip_test.go` | closure@219, t, ok, want, t, ... |
| `store/migrations_test.go` | t, db, got, db, TestSQLStore_SchemaVersion, ... |

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (34 cross-edges)
- **gui +9 dirs** (23 cross-edges)
- **notes +7 dirs** (7 cross-edges)
- **gui +16 dirs** (7 cross-edges)
- **gui +4 dirs · int** (7 cross-edges)
- **sn +4 dirs** (6 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (5 cross-edges)
- **gui +1 dirs · draw** (3 cross-edges)
- **client +8 dirs** (3 cross-edges)
- **router +6 dirs** (3 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (3 cross-edges)
- **gui +7 dirs** (3 cross-edges)
- **gui · TestLinkToNoteInsertsTheChosenL…** (2 cross-edges)
- **replica +6 dirs** (2 cross-edges)
- **auth +5 dirs** (2 cross-edges)
- **notes · TitleOf** (2 cross-edges)
- **gui · textRun** (1 cross-edges)
- **scribble-gui · TestTrayIconIsThePNGAppIcon** (1 cross-edges)
- **logqueue +1 dirs** (1 cross-edges)
- **gui · leaves** (1 cross-edges)
- **store · TestMigrate_FailureRollsBack** (1 cross-edges)
- **store +3 dirs** (1 cross-edges)
- **. +1 dirs · buildZip** (1 cross-edges)
- **images +3 dirs** (1 cross-edges)
- **. +8 dirs · Errorf** (1 cross-edges)
- **store · TestMigrate_RunsSQLBeforeFn** (1 cross-edges)
- **sn +6 dirs** (1 cross-edges)
- **store +2 dirs · CreateNote** (1 cross-edges)
- **handlers** (1 cross-edges)
- **. +2 dirs · Layout** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-15")
explore(operation:"context", task:"understand gui +10 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
