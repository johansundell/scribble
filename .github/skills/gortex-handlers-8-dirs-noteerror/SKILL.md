---
name: gortex-handlers-8-dirs-noteerror
description: "Work in the handlers +8 dirs · noteError area — 915 symbols across 32 files (83% cohesion)"
---

# handlers +8 dirs · noteError

915 symbols | 32 files | 83% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/oauth.go`
- `external-call::dep:fyne.io/fyne/v2/storage`
- `external-call::dep:github.com/johansundell/scribble/handlers`
- `external-call::dep:github.com/johansundell/scribble/httperror`
- `external-call::dep:github.com/johansundell/scribble/images`
- `external-call::dep:github.com/johansundell/scribble/notes`
- `external-call::dep:github.com/johansundell/scribble/types`
- `external-call::dep:github.com/skip2/go-qrcode`
- `gui/zip_test.go`
- `handlers/export.go`
- `handlers/handlers.go`
- `handlers/health.go`
- `handlers/health_test.go`
- `handlers/images.go`
- `handlers/logs.go`
- `handlers/markdown.go`
- `handlers/notes.go`
- `handlers/share.go`
- `handlers/web.go`
- `handlers/web_edit.go`
- `handlers/web_history.go`
- `handlers/web_manifest.go`
- `handlers/web_pin.go`
- `handlers/web_preview.go`
- `handlers/web_rename.go`
- `handlers/web_share.go`
- `handlers/web_share_edit.go`
- `handlers/web_totp_setup.go`
- `router/router.go`
- `router/routes.go`
- `store/notes.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | As, ParseInt, MaxBytesReader, errors, New, ... |
| `client/oauth.go` | IsWrongCode, err, e |
| `external-call::dep:fyne.io/fyne/v2/storage` | fyne.io/fyne/v2/storage |
| `external-call::dep:github.com/johansundell/scribble/handlers` | github.com/johansundell/scribble/handlers |
| `external-call::dep:github.com/johansundell/scribble/httperror` | github.com/johansundell/scribble/httperror |
| `external-call::dep:github.com/johansundell/scribble/images` | github.com/johansundell/scribble/images |
| `external-call::dep:github.com/johansundell/scribble/notes` | github.com/johansundell/scribble/notes |
| `external-call::dep:github.com/johansundell/scribble/types` | github.com/johansundell/scribble/types |
| `external-call::dep:github.com/skip2/go-qrcode` | github.com/skip2/go-qrcode |
| `gui/zip_test.go` | closure@28, path, suggested, closure@24, t, ... |
| `handlers/export.go` | ImportResult, perr, imgs, overwrite, overwrite, ... |
| `handlers/handlers.go` | templates, auth, publicDemo, replica, nameOfService, ... |
| `handlers/health.go` | RootToHealth, c |
| `handlers/health_test.go` | st, Status, fakeReplica |
| `handlers/images.go` | ok, imageStore, err, err, mime, ... |
| `handlers/logs.go` | err, GetLogs, next, q, err, ... |
| `handlers/markdown.go` | exists, body, renderNote, closure@39 |
| `handlers/notes.go` | NoteBacklinks, cur, err, ctx, err, ... |
| `handlers/share.go` | err, resp, UnshareNote, err, err, ... |
| `handlers/web.go` | title, err, p, p, body, ... |
| `handlers/web_edit.go` | status, shown, webNoteID, p, formBody, ... |
| `handlers/web_history.go` | Revision, rev, ok, e, BaseRevision, ... |
| `handlers/web_manifest.go` | AppManifest, c |
| `handlers/web_pin.go` | err, n, c, AppPin, err, ... |
| `handlers/web_preview.go` | err, c, err, out, err, ... |
| `handlers/web_rename.go` | titleTaken, err, renderRename, err, p, ... |
| `handlers/web_share.go` | View, n, err, c, t, ... |
| `handlers/web_share_edit.go` | sh, EditSharedForm, expires, base, sh, ... |
| `handlers/web_totp_setup.go` | CodeOK, c, status, TOTPSetup, msg, ... |
| `router/router.go` | Routes, Name, Web, HandlerFunc, Method, ... |
| `router/routes.go` | GetRoutes, handler |
| `store/notes.go` | NoteStore |

## Entry Points

- `handlers/web_share_edit.go::Handler.EditSharedHistory`
- `router/routes.go::GetRoutes`
- `handlers/web_share_edit.go::Handler.EditSharedSave`
- `handlers/web_history.go::Handler.AppRestore`
- `handlers/web_share.go::Handler.AppShare`

## Connected Communities

- **gui +16 dirs** (18 cross-edges)
- **gui +10 dirs** (14 cross-edges)
- **auth +5 dirs** (8 cross-edges)
- **router +6 dirs** (7 cross-edges)
- **gui +9 dirs** (6 cross-edges)
- **auth +4 dirs** (6 cross-edges)
- **fmsodata +7 dirs** (6 cross-edges)
- **offline +3 dirs** (5 cross-edges)
- **client +8 dirs** (4 cross-edges)
- **store · TestShareNoteEdit** (4 cross-edges)
- **gui +4 dirs · int** (4 cross-edges)
- **store · TestShareNote** (3 cross-edges)
- **replica +6 dirs** (3 cross-edges)
- **. +8 dirs · Errorf** (3 cross-edges)
- **store +2 dirs · TestImages_PutGetList** (3 cross-edges)
- **notes +7 dirs** (3 cross-edges)
- **. +8 dirs · loadSettings** (2 cross-edges)
- **. +3 dirs · readAll** (2 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (2 cross-edges)
- **store +1 dirs · scanNote** (2 cross-edges)
- **sn +4 dirs** (2 cross-edges)
- **router +4 dirs** (2 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (2 cross-edges)
- **handlers +1 dirs** (1 cross-edges)
- **store · TestUpdateEditSharedNote** (1 cross-edges)
- **gui +2 dirs · restoreNativeWindow** (1 cross-edges)
- **handlers +3 dirs** (1 cross-edges)
- **store +2 dirs · CreateNote** (1 cross-edges)
- **gui +7 dirs** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-58")
explore(operation:"context", task:"understand handlers +8 dirs · noteError", format:"gcx")
relations(operation:"usages", target:{symbol:"handlers/web_share_edit.go::Handler.EditSharedHistory"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
