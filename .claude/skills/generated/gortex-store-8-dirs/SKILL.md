---
name: gortex-store-8-dirs
description: "Work in the store +8 dirs area — 1128 symbols across 32 files (79% cohesion)"
---

# store +8 dirs

1128 symbols | 32 files | 79% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/totp.go`
- `client/client.go`
- `cmd/scribble-gui/settings.go`
- `cmd/sn/main.go`
- `gui/export_test.go`
- `gui/share.go`
- `notes/note.go`
- `notes/note_test.go`
- `offline/store.go`
- `store/autolink.go`
- `store/autolink_test.go`
- `store/images.go`
- `store/migrations.go`
- `store/migrations_test.go`
- `store/notes.go`
- `store/notes_test.go`
- `store/oauth.go`
- `store/pin_test.go`
- `store/replica.go`
- `store/replica_test.go`
- `store/share.go`
- `store/share_style_test.go`
- `store/sqlite.go`
- `store/storage.go`
- `store/storage_test.go`
- `store/tick.go`
- `store/tick_test.go`
- `store/titlekey_test.go`
- `store/versions.go`
- `store/versions_test.go`
- `store/working_links_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | int64, Parse |
| `auth/totp.go` | stepOf, t |
| `client/client.go` | id |
| `cmd/scribble-gui/settings.go` | get, tok, tokensFrom |
| `cmd/sn/main.go` | d, plural, roughly, closure@386 |
| `gui/export_test.go` | id, body, QueueForTest, ui, err, ... |
| `gui/share.go` | timeLeft, closure@314, plural, d |
| `notes/note.go` | Deleted, Pinned, q, Body, Title, ... |
| `notes/note_test.go` | q, n, t, want, got, ... |
| `offline/store.go` | to, from, ack, id, sid, ... |
| `store/autolink.go` | titles, otherTitles, ctx, id, err, ... |
| `store/autolink_test.go` | err, err, s, TestAutoLinkNote, linked, ... |
| `store/images.go` | ImageStore |
| `store/migrations.go` | now, title, err, err, renameForTitleKey, ... |
| `store/migrations_test.go` | file, file, TestNewSQLite_UpgradesUnversionedDatabase, t, old, ... |
| `store/notes.go` | err, pinned, n, DeleteNote, rows, ... |
| `store/notes_test.go` | ch, err, err, err, a2, ... |
| `store/oauth.go` | OAuthTokenStore |
| `store/pin_test.go` | err, s, TestPinNote, upd, list, ... |
| `store/replica.go` | res, id, err, ctx, ctx, ... |
| `store/replica_test.go` | t, TestReplicaStateStartsAtZero, got, out, t, ... |
| `store/share.go` | t, r, err, ctx, t, ... |
| `store/share_style_test.go` | past, edit, v, err, t, ... |
| `store/sqlite.go` | err, err, id, db, err, ... |
| `store/storage.go` | Close, SQLStore, schema, s, db, ... |
| `store/storage_test.go` | journalMode, s, err, err, t, ... |
| `store/tick.go` | cur, n, tick, reason, tx, ... |
| `store/tick_test.go` | err, up, t, err, past, ... |
| `store/titlekey_test.go` | err, all, id, o, list, ... |
| `store/versions.go` | free, now, reason, updated, exists, ... |
| `store/versions_test.go` | ctx, err, mergeWindow, d, gone, ... |
| `store/working_links_test.go` | mk, TestWorkingLinks, tokens, links, expired, ... |

## Connected Communities

- **router +6 dirs** (53 cross-edges)
- **handlers +9 dirs** (34 cross-edges)
- **gui +15 dirs** (27 cross-edges)
- **gui +10 dirs** (20 cross-edges)
- **sn +4 dirs** (17 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (16 cross-edges)
- **gui +18 dirs** (10 cross-edges)
- **sn +8 dirs** (6 cross-edges)
- **store · TestShareNoteEdit** (6 cross-edges)
- **store +2 dirs** (5 cross-edges)
- **router +15 dirs** (5 cross-edges)
- **notes +3 dirs** (3 cross-edges)
- **logging +1 dirs** (3 cross-edges)
- **notes · TitleOf** (3 cross-edges)
- **notes · Links** (2 cross-edges)
- **store · TestMigrate_FailureRollsBack** (2 cross-edges)
- **notes +2 dirs** (2 cross-edges)
- **store · TestTickNote** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)
- **notes +1 dirs · HasProject** (1 cross-edges)
- **. +1 dirs · restoreShown** (1 cross-edges)
- **notes · SetTask** (1 cross-edges)
- **router +3 dirs** (1 cross-edges)
- **store · applyPending** (1 cross-edges)
- **store · TestUpdateEditSharedNote** (1 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-171")
explore(operation:"context", task:"understand store +8 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
