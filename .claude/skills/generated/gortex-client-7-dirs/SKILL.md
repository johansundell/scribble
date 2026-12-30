---
name: gortex-client-7-dirs
description: "Work in the client +7 dirs area — 514 symbols across 15 files (68% cohesion)"
---

# client +7 dirs

514 symbols | 15 files | 68% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/client.go`
- `client/client_test.go`
- `client/images_test.go`
- `client/oauth.go`
- `client/oauth_test.go`
- `client/version_test.go`
- `cmd/sn/main.go`
- `external-call::dep:fyne.io/fyne/v2/storage`
- `gui/export_test.go`
- `gui/gui.go`
- `gui/zip_test.go`
- `news/news.go`
- `notes/note.go`
- `offline/store.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | error |
| `client/client.go` | IsStale, ctx, in, Expiry, ok, ... |
| `client/client_test.go` | list, upd, err, t, got, ... |
| `client/images_test.go` | err, TestClientDeadlineOverridesTheDefaultTimeout, t, cancel, err, ... |
| `client/oauth.go` | refreshLocked, ctx, err, renew, c, ... |
| `client/oauth_test.go` | closure@347, t, TestRefusedLoginNotRenewedElsewhere, n, saved, ... |
| `client/version_test.go` | srv, want, TestClientSaysWhoItIs, got, err, ... |
| `cmd/sn/main.go` | changed, n, err, n, overwriteNote, ... |
| `external-call::dep:fyne.io/fyne/v2/storage` | fyne.io/fyne/v2/storage |
| `gui/export_test.go` | closure@72, closure@74, save, pickSaveFile, oldOpen, ... |
| `gui/gui.go` | serverTrouble, ui, explain, err, ui, ... |
| `gui/zip_test.go` | pickFiles, path, closure@24, closure@28, suggested, ... |
| `news/news.go` | Name, Item, Time, Text |
| `notes/note.go` | Share, URL, EditURL, ExpiresAt, Token, ... |
| `offline/store.go` | e, err, n, n, c, ... |

## Connected Communities

- **router +6 dirs** (19 cross-edges)
- **gui +15 dirs** (14 cross-edges)
- **fmsodata +3 dirs** (8 cross-edges)
- **client +2 dirs** (7 cross-edges)
- **sn +13 dirs** (5 cross-edges)
- **replica +4 dirs** (5 cross-edges)
- **offline +3 dirs** (5 cross-edges)
- **gui +18 dirs** (5 cross-edges)
- **router +15 dirs** (3 cross-edges)
- **gui +6 dirs · UI** (2 cross-edges)
- **client +3 dirs** (2 cross-edges)
- **. +1 dirs · run** (2 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (2 cross-edges)
- **client +1 dirs · Tokens** (2 cross-edges)
- **sn +4 dirs** (2 cross-edges)
- **gui +10 dirs** (2 cross-edges)
- **fmsodata +4 dirs** (2 cross-edges)
- **store +8 dirs** (1 cross-edges)
- **router +3 dirs** (1 cross-edges)
- **. +1 dirs · GetRecords** (1 cross-edges)
- **. +1 dirs · put** (1 cross-edges)
- **notes · TitleOf** (1 cross-edges)
- **. +12 dirs** (1 cross-edges)
- **types +1 dirs · TestUsageLog_NonJSONBodiesEncode** (1 cross-edges)
- **. +2 dirs · newFakeReleaseOf** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-10")
explore(operation:"context", task:"understand client +7 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
