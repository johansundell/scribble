---
name: gortex-store-2-dirs-createnote
description: "Work in the store +2 dirs · CreateNote area — 362 symbols across 16 files (70% cohesion)"
---

# store +2 dirs · CreateNote

362 symbols | 16 files | 70% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `notes/note.go`
- `store/images.go`
- `store/migrations_test.go`
- `store/notes.go`
- `store/notes_test.go`
- `store/oauth.go`
- `store/pin_test.go`
- `store/replica.go`
- `store/replica_test.go`
- `store/share.go`
- `store/sqlite.go`
- `store/storage.go`
- `store/storage_test.go`
- `store/versions.go`
- `store/versions_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Compact, NewReplacer |
| `notes/note.go` | DeletedNote, ID, Title, DeletedAt |
| `store/images.go` | ImageStore |
| `store/migrations_test.go` | s, file, again, err, sh, ... |
| `store/notes.go` | n, err, ctx, id, ctx, ... |
| `store/notes_test.go` | err, a, TestNotesDeleteLeavesTombstone, n, err, ... |
| `store/oauth.go` | OAuthTokenStore |
| `store/pin_test.go` | t, err, n, out, n, ... |
| `store/replica.go` | st, LastAppliedPendingID, ReplicaState, LastPushedSeq, err, ... |
| `store/replica_test.go` | st, t, s, TestPushBacklog, a, ... |
| `store/share.go` | id, ctx, rows, SharedNotes, err, ... |
| `store/sqlite.go` | ms, db, dbID, file, file, ... |
| `store/storage.go` | schema, db, tx, e, ctx, ... |
| `store/storage_test.go` | busyTimeout, s, t, err, journalMode, ... |
| `store/versions.go` | at, id, err, n, now, ... |
| `store/versions_test.go` | err, err, err, err, t, ... |

## Connected Communities

- **gui +10 dirs** (21 cross-edges)
- **handlers +8 dirs · noteError** (17 cross-edges)
- **fmsodata +7 dirs** (14 cross-edges)
- **gui +9 dirs** (9 cross-edges)
- **store · TestRapidEditsMerge** (7 cross-edges)
- **store +1 dirs · NewFileMaker** (6 cross-edges)
- **sn +6 dirs** (5 cross-edges)
- **. +8 dirs · Errorf** (4 cross-edges)
- **store · sharedNote** (4 cross-edges)
- **replica +6 dirs** (3 cross-edges)
- **store +1 dirs · scanNote** (3 cross-edges)
- **store · RenameNote** (3 cross-edges)
- **store +3 dirs** (3 cross-edges)
- **store · applyPending** (3 cross-edges)
- **store · Error** (2 cross-edges)
- **gui +16 dirs** (2 cross-edges)
- **router +6 dirs** (1 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **store · applyEdit** (1 cross-edges)
- **store · TestMigrate_FailureRollsBack** (1 cross-edges)
- **store · TestAdvancePushIsCompareAndSet** (1 cross-edges)
- **store · TestShareNote** (1 cross-edges)
- **store · TestMigrate_AppliesPendingInOrd…** (1 cross-edges)
- **store · TestMigrate_RunsSQLBeforeFn** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-171")
explore(operation:"context", task:"understand store +2 dirs · CreateNote", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
