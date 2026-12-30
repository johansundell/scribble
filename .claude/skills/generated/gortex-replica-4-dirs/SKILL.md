---
name: gortex-replica-4-dirs
description: "Work in the replica +4 dirs area — 601 symbols across 12 files (84% cohesion)"
---

# replica +4 dirs

601 symbols | 12 files | 84% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `fmsodata/crud.go`
- `fmsodata/missing_table_test.go`
- `fmsodata/types.go`
- `replica/client.go`
- `replica/client_test.go`
- `replica/fake_test.go`
- `replica/filemaker_integration_test.go`
- `replica/replica.go`
- `replica/replica_test.go`
- `store/storage.go`
- `types/settings.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | SystemCertPool, WithCancel, NewTLSServer, x509, delete, ... |
| `fmsodata/crud.go` | se, StatusError, StatusCode, IsMissingTable, body, ... |
| `fmsodata/missing_table_test.go` | got, t, c, name, TestIsMissingTable, ... |
| `fmsodata/types.go` | Global, Name, FieldDefinition, Default, Primary, ... |
| `replica/client.go` | pool, tlsConfig, cfg, err, err, ... |
| `replica/client_test.go` | certPEM, closure@21, TestNewFileMakerClient_TLS, srv, closure@55, ... |
| `replica/fake_test.go` | table, f, fail, ok, err, ... |
| `replica/filemaker_integration_test.go` | cfg, i, gone, rows, err, ... |
| `replica/replica.go` | se, Info, recovered, n, ctx, ... |
| `replica/replica_test.go` | closure@316, want, seqs, n, err, ... |
| `store/storage.go` | IsPermanent, p, err |
| `types/settings.go` | CAFile, Timeout, Username, InsecureSkipVerify, Database, ... |

## Entry Points

- `replica/filemaker_integration_test.go::TestFileMakerIntegration`

## Connected Communities

- **gui +15 dirs** (29 cross-edges)
- **sn +13 dirs** (16 cross-edges)
- **sn +8 dirs** (10 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (10 cross-edges)
- **router +6 dirs** (8 cross-edges)
- **sn +4 dirs** (8 cross-edges)
- **gui +10 dirs** (7 cross-edges)
- **store +8 dirs** (7 cross-edges)
- **. +12 dirs** (5 cross-edges)
- **gui +2 dirs · arrive** (4 cross-edges)
- **fmsodata +3 dirs** (4 cross-edges)
- **replica** (4 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (3 cross-edges)
- **router +15 dirs** (3 cross-edges)
- **handlers +9 dirs** (3 cross-edges)
- **gui +18 dirs** (2 cross-edges)
- **offline +3 dirs** (2 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **router +3 dirs** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **. +2 dirs · newFakeReleaseOf** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-130")
explore(operation:"context", task:"understand replica +4 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"replica/filemaker_integration_test.go::TestFileMakerIntegration"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
