---
name: gortex-fmsodata-7-dirs
description: "Work in the fmsodata +7 dirs area — 430 symbols across 17 files (70% cohesion)"
---

# fmsodata +7 dirs

430 symbols | 17 files | 70% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/client.go`
- `client/oauth_test.go`
- `client/version_test.go`
- `cmd/sn/install_test.go`
- `external-call::dep:github.com/stretchr/testify/assert`
- `fmsodata/batch.go`
- `fmsodata/client.go`
- `fmsodata/client_test.go`
- `fmsodata/container.go`
- `fmsodata/crud.go`
- `fmsodata/schema_integration_test_disabled.go`
- `fmsodata/scripts.go`
- `fmsodata/types.go`
- `images/image.go`
- `router/router.go`
- `store/filemaker_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | sha512, NewEncoder, Error, NewReader, LimitReader, ... |
| `client/client.go` | ServerVersion |
| `client/oauth_test.go` | t, closure@223, d, tok, TestLoginOlderServerAssumesRefreshExpiry, ... |
| `client/version_test.go` | v, got, TestServerVersion, c, api, ... |
| `cmd/sn/install_test.go` | closure@52, name, srv, mux, script, ... |
| `external-call::dep:github.com/stretchr/testify/assert` | github.com/stretchr/testify/assert |
| `fmsodata/batch.go` | err, err, data, b, req, ... |
| `fmsodata/client.go` | DeleteIndex, baseURL, DeleteTable, err, payload, ... |
| `fmsodata/client_test.go` | closure@397, query, TestCreateRecords_BatchResponses, closure@363, closure@234, ... |
| `fmsodata/container.go` | tableName, content, ctx, err, resp, ... |
| `fmsodata/crud.go` | err, err, key, seen, CreateRecord, ... |
| `fmsodata/schema_integration_test_disabled.go` | closure@44, tableName, t, client, closure@61, ... |
| `fmsodata/scripts.go` | scriptResp, resp, parameter, RunScript, scriptName, ... |
| `fmsodata/types.go` | TableDefinition, ResultParameter, Context, NextLink, ScriptResult, ... |
| `images/image.go` | Path |
| `router/router.go` | Write, b |
| `store/filemaker_test.go` | batch, i, status, err, err, ... |

## Entry Points

- `fmsodata/client_test.go::TestCreateRecords_BatchResponses`

## Connected Communities

- **router +6 dirs** (16 cross-edges)
- **gui +9 dirs** (9 cross-edges)
- **. +3 dirs · cmdImport** (6 cross-edges)
- **gui +16 dirs** (6 cross-edges)
- **. +1 dirs · checkBatchParts** (5 cross-edges)
- **client +8 dirs** (5 cross-edges)
- **gui +10 dirs** (5 cross-edges)
- **. +8 dirs · Errorf** (4 cross-edges)
- **sn +4 dirs** (4 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (3 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (3 cross-edges)
- **replica +6 dirs** (2 cross-edges)
- **notes +7 dirs** (1 cross-edges)
- **. +1 dirs · TestBashCompletionSyntaxAndBeha…** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)
- **. +1 dirs · tarGz** (1 cross-edges)
- **handlers +8 dirs · noteError** (1 cross-edges)
- **images +2 dirs** (1 cross-edges)
- **httperror +2 dirs** (1 cross-edges)
- **sn +6 dirs** (1 cross-edges)
- **client +3 dirs · tokenRequest** (1 cross-edges)
- **gui +7 dirs** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)
- **images +3 dirs** (1 cross-edges)
- **store · Error** (1 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-23")
explore(operation:"context", task:"understand fmsodata +7 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"fmsodata/client_test.go::TestCreateRecords_BatchResponses"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
