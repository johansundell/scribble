---
name: gortex-client-8-dirs
description: "Work in the client +8 dirs area — 483 symbols across 17 files (65% cohesion)"
---

# client +8 dirs

483 symbols | 17 files | 65% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/totp.go`
- `client/client.go`
- `client/client_test.go`
- `client/export_test.go`
- `client/oauth.go`
- `client/oauth_test.go`
- `client/version_test.go`
- `cmd/sn/main.go`
- `gui/export_test.go`
- `handlers/web_pin.go`
- `notes/note.go`
- `notes/zip.go`
- `notes/zip_test.go`
- `offline/store.go`
- `router/export_test.go`
- `service.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | NewSectionReader, io, NewWriter, Pipe, Copy, ... |
| `auth/totp.go` | now, code, t, ok, m, ... |
| `client/client.go` | w, err, req, mu, in, ... |
| `client/client_test.go` | err, newSharingClient, got, del, ctx, ... |
| `client/export_test.go` | err, archive, ctx, n, err, ... |
| `client/oauth.go` | err, tok, ctx, ctx, ctx, ... |
| `client/oauth_test.go` | err, TestStaticTokenNoRefresh, c, err, TestRefreshWithoutRefreshToken, ... |
| `client/version_test.go` | TestHealth, c, err, h, t |
| `cmd/sn/main.go` | title, plural, path, c, err, ... |
| `gui/export_test.go` | closure@52, oldSave, closure@61, pickOpenFile, SetFilePickersForTest, ... |
| `handlers/web_pin.go` | PinPath, id |
| `notes/note.go` | CreatedAt, UpdatedAt, Version, Title, Body, ... |
| `notes/zip.go` | err, size, r, list, ReadZip |
| `notes/zip_test.go` | t, err, err, b, t, ... |
| `offline/store.go` | to, from, ack, id |
| `router/export_test.go` | b, n, list, unzip, t, ... |
| `service.go` | s, wrapStore, err, T |

## Connected Communities

- **fmsodata +7 dirs** (19 cross-edges)
- **gui +10 dirs** (18 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (15 cross-edges)
- **handlers +8 dirs · noteError** (8 cross-edges)
- **router +6 dirs** (4 cross-edges)
- **offline +3 dirs** (4 cross-edges)
- **gui +16 dirs** (3 cross-edges)
- **notes +7 dirs** (2 cross-edges)
- **client +3 dirs · tokenRequest** (2 cross-edges)
- **auth +4 dirs** (2 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (2 cross-edges)
- **. +8 dirs · Errorf** (2 cross-edges)
- **replica +6 dirs** (2 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (1 cross-edges)
- **. +1 dirs · buildZip** (1 cross-edges)
- **. +1 dirs · GetRecords** (1 cross-edges)
- **httperror +2 dirs** (1 cross-edges)
- **router +4 dirs** (1 cross-edges)
- **gui +7 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-7")
explore(operation:"context", task:"understand client +8 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
