---
name: gortex-gui-4-dirs-fyne-io-fyne-v2-test
description: "Work in the gui +4 dirs · fyne.io/fyne/v2/test area — 1362 symbols across 27 files (89% cohesion)"
---

# gui +4 dirs · fyne.io/fyne/v2/test

1362 symbols | 27 files | 89% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/scribble-gui/settings_test.go`
- `external-call::dep:fyne.io/fyne/v2/test`
- `external-call::dep:fyne.io/fyne/v2/theme`
- `external-call::dep:github.com/johansundell/scribble/gui`
- `gui/code.go`
- `gui/code_test.go`
- `gui/connstatus.go`
- `gui/connstatus_test.go`
- `gui/format.go`
- `gui/format_test.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/mdfield.go`
- `gui/menu.go`
- `gui/menu_test.go`
- `gui/notelink_test.go`
- `gui/offline_test.go`
- `gui/pin.go`
- `gui/pin_test.go`
- `gui/reset_test.go`
- `gui/save_menu_test.go`
- `gui/settings_test.go`
- `gui/share_test.go`
- `gui/version_test.go`
- `gui/viewer_test.go`
- `gui/zip_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | TrimFunc, Text, Contains, panic |
| `cmd/scribble-gui/settings_test.go` | b, started, ok, o, e, ... |
| `external-call::dep:fyne.io/fyne/v2/test` | fyne.io/fyne/v2/test |
| `external-call::dep:fyne.io/fyne/v2/theme` | fyne.io/fyne/v2/theme |
| `external-call::dep:github.com/johansundell/scribble/gui` | github.com/johansundell/scribble/gui |
| `gui/code.go` | o, copyCode, Update, resetCopy, h, ... |
| `gui/code_test.go` | b, t, o, w, noteScroll, ... |
| `gui/connstatus.go` | retrySync, setConnecting, Tapped |
| `gui/connstatus_test.go` | ok, w, cache, inFlightChecked, TestConnectionStatusLayout, ... |
| `gui/format.go` | name, octicon, err, b |
| `gui/format_test.go` | editing, text, t, closure@121, ok, ... |
| `gui/gui.go` | CloseStore, reloadLatest, r, OpenNewNote, ok, ... |
| `gui/gui_test.go` | out, TestRenameToTakenTitleIsRefused, opts, segs, theirs, ... |
| `gui/mdfield.go` | Content, textClipboard, SetContent, text, SetText |
| `gui/menu.go` | label, whenEnabled, b, ctrl, quit, ... |
| `gui/menu_test.go` | t, t, origApp, t, c, ... |
| `gui/notelink_test.go` | textsOf, got, TestEditorRightClickMenuHasLinkToNote, got, w, ... |
| `gui/offline_test.go` | ui, n, n, ui, c, ... |
| `gui/pin.go` | Tapped, c |
| `gui/pin_test.go` | TestPinFromTheFileMenu, w, TestPinNeedsAServerWithPinnedNotes, c, t, ... |
| `gui/reset_test.go` | got, got, list, got, c, ... |
| `gui/save_menu_test.go` | err, got, w, TestMenuSaveOfNewNoteStaysInTheEditor, text, ... |
| `gui/settings_test.go` | w, ui, settingsFields, code, dialogButton, ... |
| `gui/share_test.go` | b, link, w, sh, text, ... |
| `gui/version_test.go` | version, closure@96, err, opened, closure@34, ... |
| `gui/viewer_test.go` | ui, ui, word, label, width, ... |
| `gui/zip_test.go` | c, got, dialogText, err, w, ... |

## Entry Points

- `gui/gui_test.go::TestNewNoteFromFreshStart`
- `gui/save_menu_test.go::TestMenuSaveSavesAndStaysInTheEditor`
- `gui/zip_test.go::TestFileMenuImportsNotes`

## Connected Communities

- **sn +4 dirs** (39 cross-edges)
- **gui +7 dirs** (20 cross-edges)
- **gui +9 dirs** (18 cross-edges)
- **sn +6 dirs** (17 cross-edges)
- **gui +10 dirs** (17 cross-edges)
- **fmsodata +7 dirs** (13 cross-edges)
- **replica +6 dirs** (13 cross-edges)
- **gui +16 dirs** (12 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (11 cross-edges)
- **gui +1 dirs · SetupTray** (10 cross-edges)
- **handlers +8 dirs · noteError** (10 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (7 cross-edges)
- **gui · TextField** (6 cross-edges)
- **offline +2 dirs** (6 cross-edges)
- **client +8 dirs** (6 cross-edges)
- **gui · TestMouseWheelOverCodeScrollsTh…** (3 cross-edges)
- **router +1 dirs** (3 cross-edges)
- **router +6 dirs** (2 cross-edges)
- **gui +4 dirs · int** (2 cross-edges)
- **notes +7 dirs** (2 cross-edges)
- **gui · Refresh** (1 cross-edges)
- **gui · TestLinkToNoteInsertsTheChosenL…** (1 cross-edges)
- **auth +4 dirs** (1 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (1 cross-edges)
- **gui · TestCodeBlockInAKnownLanguageIs…** (1 cross-edges)
- **gui · TestDoubleClickSelectsWordAndTr…** (1 cross-edges)
- **gui +2 dirs · restoreNativeWindow** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **auth +5 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-35")
explore(operation:"context", task:"understand gui +4 dirs · fyne.io/fyne/v2/test", format:"gcx")
relations(operation:"usages", target:{symbol:"gui/gui_test.go::TestNewNoteFromFreshStart"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
