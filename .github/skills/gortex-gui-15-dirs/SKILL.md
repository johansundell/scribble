---
name: gortex-gui-15-dirs
description: "Work in the gui +15 dirs area — 610 symbols across 38 files (56% cohesion)"
---

# gui +15 dirs

610 symbols | 38 files | 56% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/limiter.go`
- `auth/login_alert.go`
- `cmd/scribble-gui/main_test.go`
- `cmd/sn/config.go`
- `cmd/sn/diff.go`
- `cmd/sn/history_test.go`
- `cmd/winicon/main_test.go`
- `envfile/envfile_test.go`
- `gui/addimage.go`
- `gui/code_test.go`
- `gui/export_test.go`
- `gui/format.go`
- `gui/gui_test.go`
- `gui/hotkey.go`
- `gui/mdedit.go`
- `gui/mdedit_test.go`
- `gui/menu_test.go`
- `gui/noteimage.go`
- `gui/notelink.go`
- `gui/notelink_test.go`
- `gui/titlebar_test.go`
- `gui/viewer.go`
- `handlers/logs_test.go`
- `handlers/markdown.go`
- `images/image.go`
- `logqueue/logqueue.go`
- `logqueue/logqueue_test.go`
- `notes/note.go`
- `notes/zip.go`
- `notes/zip_test.go`
- `replica/replica.go`
- `router/apilevel.go`
- `scripts/backup_to_s3_test.go`
- `store/migrations_test.go`
- `store/storage.go`
- `store/storage_test.go`
- `types/usagelog.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Repeat, NewTicker, KeepAlive, make, len, ... |
| `auth/limiter.go` | max, start, newLimiter, window, failureWindow, ... |
| `auth/login_alert.go` | now, keep, p, record |
| `cmd/scribble-gui/main_test.go` | sizes, err, ico, t, n, ... |
| `cmd/sn/config.go` | i, unquote, q, b, v, ... |
| `cmd/sn/diff.go` | diffOp, ops, tail, kind, b, ... |
| `cmd/sn/history_test.go` | editingReader, p, edit, Read, r, ... |
| `cmd/winicon/main_test.go` | ids, w, sizes, data, ids, ... |
| `envfile/envfile_test.go` | i, t, closure@222, path, TestWritesAtTheSameTimeKeepEachOther, ... |
| `gui/addimage.go` | imageFiles, paths, p, out, i |
| `gui/code_test.go` | got, buttons, reset, got, t, ... |
| `gui/export_test.go` | closure@82, registerHotkey, fn, SetRegisterHotkeyForTest, old |
| `gui/format.go` | marker, wrapWith, link, closure@38, start, ... |
| `gui/gui_test.go` | want, ui, c, closure@1564, TestShowHotkeyErrorsGoToStatusBar, ... |
| `gui/hotkey.go` | newKey, err, a, newNoteSpec, unregister, ... |
| `gui/mdedit.go` | clip, prefixLines, n, ops, tail, ... |
| `gui/mdedit_test.go` | e, text, t, TestEditOpsRunBackwards, edits, ... |
| `gui/menu_test.go` | dialog, top, TestMenuActionsDoNothingWhileADialogIsOpen, c, item, ... |
| `gui/noteimage.go` | takeTask, endRow, item, f, bullet, ... |
| `gui/notelink.go` | i, f, p, move, query, ... |
| `gui/notelink_test.go` | ui, w, t, TestLinkToNoteReplacesTheSelectionItSearchesFor, got |
| `gui/titlebar_test.go` | s, TestMatchTitleBarIgnoresNonNativeWindow, t, a |
| `gui/viewer.go` | hasPrefix, continues, text, closure@622, next |
| `handlers/logs_test.go` | err, closure@141, TestGetLogs_DefaultLimitAndNext, n, i, ... |
| `handlers/markdown.go` | source, Dump, level, n |
| `images/image.go` | data, i, marker, i, end, ... |
| `logqueue/logqueue.go` | batchSize, batch, q, batch, now, ... |
| `logqueue/logqueue_test.go` | LogRequests, write, f, call, f, ... |
| `notes/note.go` | re, mark, protectedBytes, body, spans, ... |
| `notes/zip.go` | skipped, noun, noun, ImportSummary, imported |
| `notes/zip_test.go` | ok, in, t, t, got, ... |
| `replica/replica.go` | names, i, fieldNames, d, defs |
| `router/apilevel.go` | v, level, closure@97, apiLevelHeader |
| `scripts/backup_to_s3_test.go` | t, args, out, t, calls, ... |
| `store/migrations_test.go` | TestSQLStore_SchemaVersion, t, v, ok, s |
| `store/storage.go` | LogRequests, err, s, e, entries, ... |
| `store/storage_test.go` | t, s, ctx, err, s, ... |
| `types/usagelog.go` | Endpoint, UsageLog, Response, CreatedAt, Request, ... |

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (33 cross-edges)
- **gui +10 dirs** (29 cross-edges)
- **gui +18 dirs** (17 cross-edges)
- **sn +8 dirs** (12 cross-edges)
- **router +6 dirs** (12 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (10 cross-edges)
- **store +8 dirs** (8 cross-edges)
- **sn +13 dirs** (5 cross-edges)
- **router +15 dirs** (4 cross-edges)
- **logqueue +2 dirs** (4 cross-edges)
- **gui +6 dirs · UI** (3 cross-edges)
- **replica +4 dirs** (3 cross-edges)
- **sn +4 dirs** (3 cross-edges)
- **notes +3 dirs** (2 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **handlers +9 dirs** (2 cross-edges)
- **notes +1 dirs · WriteZip** (2 cross-edges)
- **gui +1 dirs · TestParseHotkey** (2 cross-edges)
- **notes · TitleOf** (2 cross-edges)
- **. +1 dirs · buildZip** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **notes +1 dirs · unzip** (1 cross-edges)
- **client +3 dirs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **gui · MatchTitleBar** (1 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (1 cross-edges)
- **gui +2 dirs · arrive** (1 cross-edges)
- **gui · SetAfterFuncForTest** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-23")
explore(operation:"context", task:"understand gui +15 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
