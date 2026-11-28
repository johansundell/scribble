---
name: gortex-replica-6-dirs
description: "Work in the replica +6 dirs area — 561 symbols across 11 files (79% cohesion)"
---

# replica +6 dirs

561 symbols | 11 files | 79% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/scribble-gui/main_test.go`
- `external-call::dep:github.com/johansundell/scribble/fmsodata`
- `fmsodata/types.go`
- `notes/note_test.go`
- `replica/fake_test.go`
- `replica/filemaker_integration_test.go`
- `replica/replica.go`
- `replica/replica_test.go`
- `scripts/install-sn.sh`
- `service_replica_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | delete, Equal, After, Now, WithCancel, ... |
| `cmd/scribble-gui/main_test.go` | ico, t, TestIconICOHasEverySize, got, want, ... |
| `external-call::dep:github.com/johansundell/scribble/fmsodata` | github.com/johansundell/scribble/fmsodata |
| `fmsodata/types.go` | Type, FieldDefinition, Global, Unique, Name, ... |
| `notes/note_test.go` | TestProjects, got, in, cases, t, ... |
| `replica/fake_test.go` | ok, fail, rec, key, record, ... |
| `replica/filemaker_integration_test.go` | n, err, got, err, rs, ... |
| `replica/replica.go` | cfg, Disable, err, ok, last, ... |
| `replica/replica_test.go` | err, done, seqs, closure@362, TestPushCopiesEveryNoteInSeqOrder, ... |
| `scripts/install-sn.sh` | fail, main, valid_tag |
| `service_replica_test.go` | orig, closure@33, TestStartReplica_CreateTablesWithoutPrivileges, t, syncer, ... |

## Entry Points

- `scripts/install-sn.sh::main`
- `replica/filemaker_integration_test.go::TestFileMakerIntegration`

## Connected Communities

- **gui +10 dirs** (28 cross-edges)
- **. +8 dirs · Errorf** (9 cross-edges)
- **gui +9 dirs** (7 cross-edges)
- **. +8 dirs · loadSettings** (7 cross-edges)
- **handlers +8 dirs · noteError** (7 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (7 cross-edges)
- **fmsodata +7 dirs** (6 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (5 cross-edges)
- **sn +6 dirs** (5 cross-edges)
- **sn +4 dirs** (4 cross-edges)
- **auth +5 dirs** (4 cross-edges)
- **router +6 dirs** (4 cross-edges)
- **gui +16 dirs** (4 cross-edges)
- **gui +1 dirs · SetupTray** (4 cross-edges)
- **store +2 dirs · CreateNote** (4 cross-edges)
- **replica +1 dirs** (4 cross-edges)
- **router +1 dirs** (3 cross-edges)
- **client +8 dirs** (2 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **offline +3 dirs** (2 cross-edges)
- **. +1 dirs · run** (2 cross-edges)
- **store · TestAdvancePushIsCompareAndSet** (1 cross-edges)
- **client +3 dirs · tokenRequest** (1 cross-edges)
- **router +4 dirs** (1 cross-edges)
- **notes +7 dirs** (1 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-124")
explore(operation:"context", task:"understand replica +6 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"scripts/install-sn.sh::main"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
