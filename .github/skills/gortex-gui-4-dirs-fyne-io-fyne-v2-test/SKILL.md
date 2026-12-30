---
name: gortex-gui-4-dirs-fyne-io-fyne-v2-test
description: "Work in the gui +4 dirs · fyne.io/fyne/v2/test area — 1727 symbols across 30 files (85% cohesion)"
---

# gui +4 dirs · fyne.io/fyne/v2/test

1727 symbols | 30 files | 85% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/oauth.go`
- `cmd/scribble-gui/settings_test.go`
- `external-call::dep:fyne.io/fyne/v2/test`
- `gui/appearance.go`
- `gui/appearance_test.go`
- `gui/autolink_test.go`
- `gui/connstatus_test.go`
- `gui/export_test.go`
- `gui/format_test.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/help_test.go`
- `gui/history_test.go`
- `gui/mdfield.go`
- `gui/menu_test.go`
- `gui/noteimage_test.go`
- `gui/notelink_test.go`
- `gui/offline_test.go`
- `gui/pin_test.go`
- `gui/reset_dialog_test.go`
- `gui/reset_test.go`
- `gui/revision_test.go`
- `gui/save_menu_test.go`
- `gui/settings_test.go`
- `gui/share_marks_test.go`
- `gui/share_test.go`
- `gui/version_test.go`
- `gui/viewer_test.go`
- `gui/zip_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | HasSuffix, Equal, Contains, DeleteFunc, Collect |
| `client/oauth.go` | SetTokens, c, tok |
| `cmd/scribble-gui/settings_test.go` | started, closure@430, b, entries, closure@431, ... |
| `external-call::dep:fyne.io/fyne/v2/test` | fyne.io/fyne/v2/test |
| `gui/appearance.go` | Disabled, c |
| `gui/appearance_test.go` | text, themes, w, t, tc, ... |
| `gui/autolink_test.go` | t, ui, TestAutoLinkIsDisabledInAnOutdatedApp, t, cb, ... |
| `gui/connstatus_test.go` | path, cb, ui, TestConnectionStatusImmediateFailureReactivity, w, ... |
| `gui/export_test.go` | parseMarkdown, closure@40, s, SetParseMarkdownForTest, old, ... |
| `gui/format_test.go` | t, f, TestLinkSelectsURLToTypeOver, ui, ok, ... |
| `gui/gui.go` | CloseStore, Sync, ui, ui |
| `gui/gui_test.go` | label, got, t, TestSaveRefusedWhenNoteChangedElsewhere, h, ... |
| `gui/help_test.go` | closure@236, o, TestF1OpensTheShortcuts, c, keys, ... |
| `gui/history_test.go` | ui, c, TestHistoryRestoresAVersion, body, c, ... |
| `gui/mdfield.go` | text, f, SetText |
| `gui/menu_test.go` | tapped, TestMenuItemsGreyOutWithToolbar, c, s, TestAboutDialogShowsTheAppIcon, ... |
| `gui/noteimage_test.go` | got, v, t, abs, it, ... |
| `gui/notelink_test.go` | TestLinkToNoteLeavesOutTitlesALinkCannotHold, w, TestLinkToNoteFromTheToolbar, w, w, ... |
| `gui/offline_test.go` | w, ui, got, TestOfflineEditRefusedOnSyncReturnsToTheEditor, ui, ... |
| `gui/pin_test.go` | w, t, TestPinNeedsAServerWithPinnedNotes, ui, cb, ... |
| `gui/reset_dialog_test.go` | closure@43, t, closure@41, testDialogsAfterAReset, TestDialogsChangeNothingAfterAReset, ... |
| `gui/reset_test.go` | TestSaveThatMeetsAResetShowsTheSavedNote, t, got, err, c, ... |
| `gui/revision_test.go` | n, n, saveText, path, err, ... |
| `gui/save_menu_test.go` | t, ui, theirs, row, got, ... |
| `gui/settings_test.go` | e, out, code, fresh, w, ... |
| `gui/share_marks_test.go` | first, TestShareDialogChangesTheMarksAtOnce, ui, cb, w, ... |
| `gui/share_test.go` | sh, w, TestShareDialogAgainstAnOlderServer, shareEnabled, sh, ... |
| `gui/version_test.go` | ok, current, TestTooOldAppGoesReadOnlyAndKeepsQueuedEdits, e, restore, ... |
| `gui/viewer_test.go` | top, t, got, ui, TestDraggingFromALinkSelectsInsteadOfFollowing, ... |
| `gui/zip_test.go` | o, l, o, t, dialogText, ... |

## Entry Points

- `gui/gui_test.go::TestNewNoteFromFreshStart`
- `gui/help_test.go::TestF1OpensTheShortcuts`
- `gui/save_menu_test.go::TestMenuSaveSavesAndStaysInTheEditor`
- `gui/zip_test.go::TestFileMenuImportsNotes`

## Connected Communities

- **gui +6 dirs · fyne.io/fyne/v2** (69 cross-edges)
- **gui +15 dirs** (32 cross-edges)
- **gui +10 dirs** (24 cross-edges)
- **sn +8 dirs** (16 cross-edges)
- **router +6 dirs** (15 cross-edges)
- **gui +6 dirs · UI** (13 cross-edges)
- **client +7 dirs** (13 cross-edges)
- **gui +18 dirs** (11 cross-edges)
- **router +15 dirs** (8 cross-edges)
- **gui +2 dirs · arrive** (8 cross-edges)
- **client +2 dirs** (8 cross-edges)
- **gui · TextField** (6 cross-edges)
- **offline +3 dirs** (3 cross-edges)
- **sn +13 dirs** (3 cross-edges)
- **gui · TestAppearanceDialogAppliesAndS…** (3 cross-edges)
- **store +8 dirs** (3 cross-edges)
- **offline +1 dirs** (2 cross-edges)
- **notes +1 dirs · WriteZip** (2 cross-edges)
- **client +3 dirs** (1 cross-edges)
- **notes +1 dirs · unzip** (1 cross-edges)
- **notes +3 dirs** (1 cross-edges)
- **router +2 dirs** (1 cross-edges)
- **gui · row** (1 cross-edges)
- **notes +1 dirs · HasProject** (1 cross-edges)
- **. +12 dirs** (1 cross-edges)
- **router +3 dirs** (1 cross-edges)
- **gui +1 dirs · TestOpenNoteFollowsTheTheme** (1 cross-edges)
- **. +1 dirs · styleColours** (1 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **gui +2 dirs · TestStylesMatchTheWeb** (1 cross-edges)
- **. +3 dirs · main** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-43")
explore(operation:"context", task:"understand gui +4 dirs · fyne.io/fyne/v2/test", format:"gcx")
relations(operation:"usages", target:{symbol:"gui/gui_test.go::TestNewNoteFromFreshStart"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
