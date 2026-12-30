---
name: gortex-offline-3-dirs
description: "Work in the offline +3 dirs area — 633 symbols across 9 files (86% cohesion)"
---

# offline +3 dirs

633 symbols | 9 files | 86% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `gui/export_test.go`
- `gui/pin.go`
- `notes/note.go`
- `offline/lock.go`
- `offline/restore_test.go`
- `offline/share_test.go`
- `offline/store.go`
- `offline/store_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | FormatInt, Clone, Insert |
| `gui/export_test.go` | id, ui, PendingForTest |
| `gui/pin.go` | text, index, text, text, n, ... |
| `notes/note.go` | Edit, ViewExpiresAt, ID, EditExpiresAt, ShareMarks, ... |
| `offline/lock.go` | Error, e |
| `offline/restore_test.go` | n, fresh, err, TestSyncAfterARestoreDropsTheNotesItRemoved, archive, ... |
| `offline/share_test.go` | g, s, t, i, t, ... |
| `offline/store.go` | shared, edits, err, m, replaced, ... |
| `offline/store_test.go` | err, ctx, g, r, got, ... |

## Connected Communities

- **router +6 dirs** (29 cross-edges)
- **sn +8 dirs** (22 cross-edges)
- **client +7 dirs** (17 cross-edges)
- **gui +15 dirs** (14 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (11 cross-edges)
- **replica +4 dirs** (8 cross-edges)
- **. +12 dirs** (7 cross-edges)
- **gui +10 dirs** (6 cross-edges)
- **sn +4 dirs** (5 cross-edges)
- **gui +6 dirs · UI** (5 cross-edges)
- **. +1 dirs · put** (2 cross-edges)
- **notes · TitleOf** (2 cross-edges)
- **router +15 dirs** (2 cross-edges)
- **notes +3 dirs** (2 cross-edges)
- **sn +13 dirs** (2 cross-edges)
- **gui +18 dirs** (1 cross-edges)
- **notes · Links** (1 cross-edges)
- **notes +1 dirs · HasProject** (1 cross-edges)
- **store +8 dirs** (1 cross-edges)
- **handlers +9 dirs** (1 cross-edges)
- **. +1 dirs · restoreShown** (1 cross-edges)
- **client +2 dirs** (1 cross-edges)
- **offline +1 dirs** (1 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-127")
explore(operation:"context", task:"understand offline +3 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
