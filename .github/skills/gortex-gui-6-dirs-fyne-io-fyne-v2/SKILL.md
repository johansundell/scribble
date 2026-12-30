---
name: gortex-gui-6-dirs-fyne-io-fyne-v2
description: "Work in the gui +6 dirs · fyne.io/fyne/v2 area — 917 symbols across 32 files (79% cohesion)"
---

# gui +6 dirs · fyne.io/fyne/v2

917 symbols | 32 files | 79% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/scribble-gui/tray_windows.go`
- `external-call::dep:fyne.io/fyne/v2`
- `external-call::dep:fyne.io/fyne/v2/canvas`
- `external-call::dep:fyne.io/fyne/v2/theme`
- `gui/appearance.go`
- `gui/appearance_test.go`
- `gui/code.go`
- `gui/code_test.go`
- `gui/connstatus_test.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/help_test.go`
- `gui/history_test.go`
- `gui/look.go`
- `gui/look_test.go`
- `gui/mdfield.go`
- `gui/menu.go`
- `gui/menu_test.go`
- `gui/noteimage.go`
- `gui/noteimage_test.go`
- `gui/notelink.go`
- `gui/notelink_test.go`
- `gui/pin.go`
- `gui/revision.go`
- `gui/revision_test.go`
- `gui/share.go`
- `gui/titlebar_test.go`
- `gui/viewer.go`
- `gui/viewer_test.go`
- `handlers/web_history.go`
- `router/web_theme_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Shortcutable, NewStaticResource, PointEvent, SecondaryTappable, min, ... |
| `cmd/scribble-gui/tray_windows.go` | trayIcon |
| `external-call::dep:fyne.io/fyne/v2` | fyne.io/fyne/v2 |
| `external-call::dep:fyne.io/fyne/v2/canvas` | fyne.io/fyne/v2/canvas |
| `external-call::dep:fyne.io/fyne/v2/theme` | fyne.io/fyne/v2/theme |
| `gui/appearance.go` | l, i, l, tick, MinSize, ... |
| `gui/appearance_test.go` | svg, got, v, got, want, ... |
| `gui/code.go` | dark, bg, r, Scrolled, r, ... |
| `gui/code_test.go` | s, got, ui, ok, ui, ... |
| `gui/connstatus_test.go` | c, ok, ok, t, closure@59, ... |
| `gui/gui.go` | ui, icon, desk, SetupTray, menu, ... |
| `gui/gui_test.go` | tray, icon, ui, ui, TestSystemTrayFallsBackToDocumentIconWithoutAppIcon, ... |
| `gui/help_test.go` | ok, scroll, scroll, w, size, ... |
| `gui/history_test.go` | o, t, ui, w, c, ... |
| `gui/look.go` | NewAppearance, name, ok, r, palette, ... |
| `gui/look_test.go` | la, b, a, lb, closure@118, ... |
| `gui/mdfield.go` | c, Content, c, textClipboard, SetContent |
| `gui/menu.go` | ctrl, whenEnabled, shortcut, forwardingItem, label, ... |
| `gui/menu_test.go` | origApp, TestAboutDialogShowsAppAndServerDetails, orig, icon, checkDialog, ... |
| `gui/noteimage.go` | w, i, at, i, i, ... |
| `gui/noteimage_test.go` | got, t, check, closure@585, TestSelectingAroundImages, ... |
| `gui/notelink.go` | f, cut, closure@31, c, menu, ... |
| `gui/notelink_test.go` | ui, o, w, w, want, ... |
| `gui/pin.go` | c, r, Tapped |
| `gui/revision.go` | size, top, MinSize, size, viewer, ... |
| `gui/revision_test.go` | t, TestSyncWithTheRevisionLineKeepsTheSelection, end, y, ui, ... |
| `gui/share.go` | img, code, text, qrImage, err |
| `gui/titlebar_test.go` | want, w, a, s, TestMatchTitleBarFollowsThePickedTheme, ... |
| `gui/viewer.go` | child, x, height, total, size, ... |
| `gui/viewer_test.go` | click, textAt, got, clip, t, ... |
| `handlers/web_history.go` | n, versions, Updated, noteMetaOf, noteMeta, ... |
| `router/web_theme_test.go` | contrast, t, la, closure@269, lum, ... |

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (78 cross-edges)
- **gui +15 dirs** (31 cross-edges)
- **gui +10 dirs** (17 cross-edges)
- **gui +6 dirs · UI** (12 cross-edges)
- **gui +18 dirs** (9 cross-edges)
- **sn +8 dirs** (5 cross-edges)
- **gui +2 dirs · arrive** (5 cross-edges)
- **offline +1 dirs** (4 cross-edges)
- **router +6 dirs** (4 cross-edges)
- **gui +1 dirs · TestOpenNoteFollowsTheTheme** (3 cross-edges)
- **gui +2 dirs · TestStylesMatchTheWeb** (3 cross-edges)
- **gui · TextField** (2 cross-edges)
- **gui · TestMatchTitleBarFollowsThemeVa…** (2 cross-edges)
- **replica +4 dirs** (2 cross-edges)
- **sn +3 dirs** (2 cross-edges)
- **gui +2 dirs · markdownRows** (1 cross-edges)
- **logqueue +2 dirs** (1 cross-edges)
- **alecthomas/chroma +1 dirs** (1 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **gui · TypedKey** (1 cross-edges)
- **sn +13 dirs** (1 cross-edges)
- **gui · update** (1 cross-edges)
- **gui +1 dirs · Color** (1 cross-edges)
- **gui · loadImages** (1 cross-edges)
- **gui · MatchTitleBar** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-59")
explore(operation:"context", task:"understand gui +6 dirs · fyne.io/fyne/v2", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
