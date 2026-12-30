---
name: gortex-gui-6-dirs-ui
description: "Work in the gui +6 dirs · UI area — 759 symbols across 32 files (80% cohesion)"
---

# gui +6 dirs · UI

759 symbols | 32 files | 80% cohesion

## When to Use

Use this skill when working on files in:
- `client/client.go`
- `cmd/scribble-gui/main.go`
- `cmd/scribble-gui/settings.go`
- `external-call::dep:fyne.io/fyne/v2/container`
- `external-call::dep:fyne.io/fyne/v2/dialog`
- `external-call::dep:fyne.io/fyne/v2/driver/desktop`
- `external-call::dep:fyne.io/fyne/v2/layout`
- `external-call::dep:fyne.io/fyne/v2/widget`
- `gui/addimage.go`
- `gui/appearance.go`
- `gui/autolink.go`
- `gui/connstatus.go`
- `gui/format.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/help.go`
- `gui/history.go`
- `gui/hotkey.go`
- `gui/mdedit.go`
- `gui/menu.go`
- `gui/noteimage.go`
- `gui/notelink.go`
- `gui/paste.go`
- `gui/pin.go`
- `gui/revision.go`
- `gui/settings.go`
- `gui/share.go`
- `gui/version.go`
- `gui/viewer.go`
- `gui/zip.go`
- `offline/store.go`
- `styles/styles.go`

## Key Files

| File | Symbols |
|------|---------|
| `client/client.go` | api, c, ServerVersion, version |
| `cmd/scribble-gui/main.go` | msg, closure@125, saveSettings, startUI, tok, ... |
| `cmd/scribble-gui/settings.go` | label, closure@217, setupScreen, w, msg, ... |
| `external-call::dep:fyne.io/fyne/v2/container` | fyne.io/fyne/v2/container |
| `external-call::dep:fyne.io/fyne/v2/dialog` | fyne.io/fyne/v2/dialog |
| `external-call::dep:fyne.io/fyne/v2/driver/desktop` | fyne.io/fyne/v2/driver/desktop |
| `external-call::dep:fyne.io/fyne/v2/layout` | fyne.io/fyne/v2/layout |
| `external-call::dep:fyne.io/fyne/v2/widget` | fyne.io/fyne/v2/widget |
| `gui/addimage.go` | ui, alt, uris, addImages, start, ... |
| `gui/appearance.go` | c, ap, TypedKey, c, top, ... |
| `gui/autolink.go` | ok, ok, ui, n, ui, ... |
| `gui/connstatus.go` | newConnStatus, ui, cs, cs, setOffline, ... |
| `gui/format.go` | name, button, prefix, newFormatBar, prefixWith, ... |
| `gui/gui.go` | ui, then, openFromServer, err, ui, ... |
| `gui/gui_test.go` | Show, s, Hide, s |
| `gui/help.go` | table, showMarkdownHelp, title, ui, note, ... |
| `gui/history.go` | v, h, err, h, rev, ... |
| `gui/hotkey.go` | BindShowHotkey, BindHotkey, done, bindHotkey, closure@167, ... |
| `gui/mdedit.go` | quotePrefix, headingPrefix, taskPrefix, bulletPrefix |
| `gui/menu.go` | content, closure@165, off, pinLabel, ui, ... |
| `gui/noteimage.go` | Cursor, CreateRenderer, Visual, imageTarget, Update, ... |
| `gui/notelink.go` | ui, linkToNote, closure@53 |
| `gui/paste.go` | do, ui, afterPaste |
| `gui/pin.go` | n, togglePinCurrent, e, ok, api, ... |
| `gui/revision.go` | newRevisionLine, now, l, revision, ui, ... |
| `gui/settings.go` | d, closure@48, overrideHint, save, showSettings, ... |
| `gui/share.go` | l, ctx, ui, s, canShare, ... |
| `gui/version.go` | ui, setOutdated, releaseText, server, ui, ... |
| `gui/viewer.go` | v, ui, newViewer |
| `gui/zip.go` | askImport, ui, closure@68, export, importZip, ... |
| `offline/store.go` | ok, ServerID, n, s, id, ... |
| `styles/styles.go` | ID, Name, Style |

## Entry Points

- `gui/zip.go::UI.askImport`
- `gui/history.go::UI.showHistory`

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (54 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (36 cross-edges)
- **gui +15 dirs** (20 cross-edges)
- **client +7 dirs** (16 cross-edges)
- **gui +10 dirs** (15 cross-edges)
- **gui +18 dirs** (13 cross-edges)
- **router +6 dirs** (11 cross-edges)
- **offline +3 dirs** (10 cross-edges)
- **gui · loadImages** (6 cross-edges)
- **. +12 dirs** (5 cross-edges)
- **gui · TextField** (4 cross-edges)
- **client +3 dirs** (4 cross-edges)
- **. +1 dirs · run** (3 cross-edges)
- **sn +13 dirs** (3 cross-edges)
- **replica +4 dirs** (2 cross-edges)
- **store +8 dirs** (2 cross-edges)
- **sn +8 dirs** (2 cross-edges)
- **gui · row** (2 cross-edges)
- **. +1 dirs · restoreShown** (2 cross-edges)
- **images +4 dirs** (2 cross-edges)
- **sn +4 dirs** (2 cross-edges)
- **gui +2 dirs · arrive** (1 cross-edges)
- **notes +1 dirs · unzip** (1 cross-edges)
- **gui · load** (1 cross-edges)
- **scribble-gui · TestOpenCacheLocksAndPreventsSe…** (1 cross-edges)
- **router +3 dirs** (1 cross-edges)
- **. +3 dirs · main** (1 cross-edges)
- **handlers +9 dirs** (1 cross-edges)
- **. +2 dirs · readClipboard** (1 cross-edges)
- **fmsodata +4 dirs** (1 cross-edges)
- **client +1 dirs · parseVersion** (1 cross-edges)
- **notes +1 dirs · HasProject** (1 cross-edges)
- **scribble-gui · TestTrayIconIsThePNGAppIcon** (1 cross-edges)
- **notes · TitleOf** (1 cross-edges)
- **gui +1 dirs · TestOpenNoteFollowsTheTheme** (1 cross-edges)
- **notes · mustDate** (1 cross-edges)
- **gui +2 dirs · markdownRows** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-42")
explore(operation:"context", task:"understand gui +6 dirs · UI", format:"gcx")
relations(operation:"usages", target:{symbol:"gui/zip.go::UI.askImport"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
