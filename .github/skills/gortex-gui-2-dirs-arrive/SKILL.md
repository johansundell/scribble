---
name: gortex-gui-2-dirs-arrive
description: "Work in the gui +2 dirs · arrive area — 453 symbols across 6 files (80% cohesion)"
---

# gui +2 dirs · arrive

453 symbols | 6 files | 80% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `gui/addimage_test.go`
- `gui/export_test.go`
- `gui/gui_test.go`
- `gui/noteimage_test.go`
- `images/image_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | close, color, Size, gif, Key, ... |
| `gui/addimage_test.go` | newAdding, c, err, uris, t, ... |
| `gui/export_test.go` | SetImageCacheForTest, imageTimeout, old, closure@151, SetOnUIForTest, ... |
| `gui/gui_test.go` | TestHotkeyEventOpensFocusedNewNoteEditor, t, ch, w, done, ... |
| `gui/noteimage_test.go` | t, tc, closure@201, n, img, ... |
| `images/image_test.go` | err, gifBytes, buf, t |

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (97 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (45 cross-edges)
- **gui +15 dirs** (24 cross-edges)
- **sn +8 dirs** (15 cross-edges)
- **gui +10 dirs** (13 cross-edges)
- **gui +18 dirs** (4 cross-edges)
- **gui +4 dirs · decodePicture** (4 cross-edges)
- **images +1 dirs** (3 cross-edges)
- **sn +4 dirs** (3 cross-edges)
- **router +6 dirs** (2 cross-edges)
- **gui · TextField** (2 cross-edges)
- **router +3 dirs** (2 cross-edges)
- **client +7 dirs** (2 cross-edges)
- **images +4 dirs** (1 cross-edges)
- **gui +6 dirs · UI** (1 cross-edges)
- **. +1 dirs · touch** (1 cross-edges)
- **logqueue +2 dirs** (1 cross-edges)
- **replica +4 dirs** (1 cross-edges)
- **. +12 dirs** (1 cross-edges)
- **fmsodata +3 dirs** (1 cross-edges)
- **winicon +2 dirs** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **store +8 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-32")
explore(operation:"context", task:"understand gui +2 dirs · arrive", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
