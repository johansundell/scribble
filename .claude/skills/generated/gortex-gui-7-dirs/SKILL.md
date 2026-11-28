---
name: gortex-gui-7-dirs
description: "Work in the gui +7 dirs area — 479 symbols across 29 files (73% cohesion)"
---

# gui +7 dirs

479 symbols | 29 files | 73% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/login_alert.go`
- `cmd/scribble-gui/main.go`
- `cmd/scribble-gui/settings.go`
- `external-call::dep:fyne.io/fyne/v2/container`
- `external-call::dep:fyne.io/fyne/v2/dialog`
- `external-call::dep:fyne.io/fyne/v2/layout`
- `external-call::dep:fyne.io/fyne/v2/widget`
- `gui/code.go`
- `gui/connstatus.go`
- `gui/export_test.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/mdedit.go`
- `gui/menu.go`
- `gui/pin.go`
- `gui/settings.go`
- `gui/share.go`
- `gui/titlebar.go`
- `gui/titlebar_other.go`
- `gui/titlebar_test.go`
- `gui/version.go`
- `gui/viewer.go`
- `gui/zip.go`
- `handlers/handlers.go`
- `notes/note.go`
- `notes/note_test.go`
- `notes/tomboy.go`
- `offline/store.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Parse, Compare, bool |
| `auth/login_alert.go` | current |
| `cmd/scribble-gui/main.go` | closure@151, url, cleanup, err, msg, ... |
| `cmd/scribble-gui/settings.go` | overridden, current, w, closure@112, label, ... |
| `external-call::dep:fyne.io/fyne/v2/container` | fyne.io/fyne/v2/container |
| `external-call::dep:fyne.io/fyne/v2/dialog` | fyne.io/fyne/v2/dialog |
| `external-call::dep:fyne.io/fyne/v2/layout` | fyne.io/fyne/v2/layout |
| `external-call::dep:fyne.io/fyne/v2/widget` | fyne.io/fyne/v2/widget |
| `gui/code.go` | code, MinSize, inset, b |
| `gui/connstatus.go` | Cursor, BaseWidget, content, ui, ui, ... |
| `gui/export_test.go` | tt, fg, dark, CodeColorForTest |
| `gui/gui.go` | isSaved, Format, d, d, d, ... |
| `gui/gui_test.go` | Hide, Show |
| `gui/mdedit.go` | r, text, apply, r, op |
| `gui/menu.go` | content, label, newTextField, icon, e, ... |
| `gui/pin.go` | p, id, n, n, CreateRenderer, ... |
| `gui/settings.go` | codeItem, s, current, overridden, showSettings, ... |
| `gui/share.go` | canShare, sh, showShare, ctx, cancel, ... |
| `gui/titlebar.go` | closure@22, s, MatchTitleBar, apply, w, ... |
| `gui/titlebar_other.go` | dark, ctx, setTitleBarDark |
| `gui/titlebar_test.go` | fakeSettings, variant, SetTitleBarDark, Settings, listeners, ... |
| `gui/version.go` | server, setOutdated, noticeNewRelease, closure@26, newVersionWidgets, ... |
| `gui/viewer.go` | ui, e, TypedKey, v, newViewer |
| `gui/zip.go` | cerr, overwrite, f, ctx, err, ... |
| `handlers/handlers.go` | on, WithPublicDemo, closure@49 |
| `notes/note.go` | LinkTitle, u |
| `notes/note_test.go` | ok, md, got, u, ok, ... |
| `notes/tomboy.go` | isTomboyURLLink, name |
| `offline/store.go` | old, id, Server, n, ok, ... |

## Entry Points

- `gui/gui.go::New`
- `gui/zip.go::UI.askImport`

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (52 cross-edges)
- **gui +9 dirs** (16 cross-edges)
- **offline +3 dirs** (15 cross-edges)
- **gui +10 dirs** (12 cross-edges)
- **handlers +8 dirs · noteError** (10 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (8 cross-edges)
- **gui +16 dirs** (7 cross-edges)
- **client +8 dirs** (6 cross-edges)
- **fmsodata +7 dirs** (6 cross-edges)
- **notes +7 dirs** (3 cross-edges)
- **router +6 dirs** (2 cross-edges)
- **client +3 dirs · tokenRequest** (2 cross-edges)
- **gui +1 dirs · SetupTray** (2 cross-edges)
- **gui +2 dirs · main** (2 cross-edges)
- **. +1 dirs · run** (2 cross-edges)
- **sn +6 dirs** (1 cross-edges)
- **gui +4 dirs · int** (1 cross-edges)
- **scribble-gui · TestOpenCacheLocksAndPreventsSe…** (1 cross-edges)
- **scribble-gui · TestTrayIconIsThePNGAppIcon** (1 cross-edges)
- **gui · codeColors** (1 cross-edges)
- **auth +5 dirs** (1 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (1 cross-edges)
- **. +8 dirs · loadSettings** (1 cross-edges)
- **. +2 dirs · Layout** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)
- **replica +6 dirs** (1 cross-edges)
- **. +3 dirs · readAll** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-33")
explore(operation:"context", task:"understand gui +7 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"gui/gui.go::New"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
