---
name: gortex-handlers-9-dirs
description: "Work in the handlers +9 dirs area — 1225 symbols across 36 files (86% cohesion)"
---

# handlers +9 dirs

1225 symbols | 36 files | 86% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `external-call::dep:github.com/skip2/go-qrcode`
- `gui/mdedit.go`
- `handlers/export.go`
- `handlers/handlers.go`
- `handlers/health.go`
- `handlers/health_test.go`
- `handlers/images.go`
- `handlers/logs.go`
- `handlers/news.go`
- `handlers/notes.go`
- `handlers/share.go`
- `handlers/web.go`
- `handlers/web_autolink.go`
- `handlers/web_deleted.go`
- `handlers/web_edit.go`
- `handlers/web_help.go`
- `handlers/web_history.go`
- `handlers/web_manifest.go`
- `handlers/web_pin.go`
- `handlers/web_preview.go`
- `handlers/web_rename.go`
- `handlers/web_share.go`
- `handlers/web_share_edit.go`
- `handlers/web_shared_links.go`
- `handlers/web_tick.go`
- `handlers/web_totp_setup.go`
- `httperror/httpError.go`
- `news/news.go`
- `notes/reason.go`
- `notes/reason_test.go`
- `replica/replica.go`
- `router/router.go`
- `router/routes.go`
- `store/notes.go`
- `store/versions_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | URL, errors, Join, New, Is, ... |
| `external-call::dep:github.com/skip2/go-qrcode` | github.com/skip2/go-qrcode |
| `gui/mdedit.go` | i, numberPrefix |
| `handlers/export.go` | ImportResult, inner, err, fh, cause, ... |
| `handlers/handlers.go` | auth, news, replica, loginHint, publicDemo, ... |
| `handlers/health.go` | h, RootToHealth, c |
| `handlers/health_test.go` | Status, st, fakeReplica, f |
| `handlers/images.go` | EditSharedImagesPath, mime, ok, ServeImage, c, ... |
| `handlers/logs.go` | h, limit, from, name, err, ... |
| `handlers/news.go` | pageNews, it, err, h, PutNews, ... |
| `handlers/notes.go` | err, c, autoLinkResponse, err, ns, ... |
| `handlers/share.go` | unshare, shareJSON, c, err, id, ... |
| `handlers/web.go` | err, ns, msg, ok, NoteHTML, ... |
| `handlers/web_autolink.go` | n, p, c, linked, err, ... |
| `handlers/web_deleted.go` | text, ns, deletedNotes, c, renderDeleted, ... |
| `handlers/web_edit.go` | ed, err, body, n, err, ... |
| `handlers/web_help.go` | HTML, Languages, closure@66, c, Help, ... |
| `handlers/web_history.go` | ns, it, id, h, hv, ... |
| `handlers/web_manifest.go` | c, h, AppManifest |
| `handlers/web_pin.go` | p, AppPin, err, err, c, ... |
| `handlers/web_preview.go` | err, c, err, out, h, ... |
| `handlers/web_rename.go` | AppRename, c, p, webNote, ns, ... |
| `handlers/web_share.go` | expiresText, t, ns, Edit, ctx, ... |
| `handlers/web_share_edit.go` | sharedPage, c, sh, publicHeaders, EditSharedPreviewPath, ... |
| `handlers/web_shared_links.go` | ctx, ctx, stopped, v, ns, ... |
| `handlers/web_tick.go` | h, sh, h, err, msg, ... |
| `handlers/web_totp_setup.go` | uri, Secret, CodeOK, c, KeyURI, ... |
| `httperror/httpError.go` | err, status, ReturnWithHTTPStatus |
| `news/news.go` | err, Clear, b |
| `notes/reason.go` | l, ok, reason, ReasonLabel |
| `notes/reason_test.go` | reason, want, t, TestReasonLabel, got |
| `replica/replica.go` | all, q, readAll, ctx, s, ... |
| `router/router.go` | Route, CheckClient, AllowCrossOrigin, Web, UseLogger, ... |
| `router/routes.go` | handler, GetRoutes |
| `store/notes.go` | NoteStore |
| `store/versions_test.go` | err, TestVersionsOfAMissingNote, err, ctx, t, ... |

## Entry Points

- `handlers/web_share_edit.go::Handler.EditSharedHistory`
- `handlers/web_share_edit.go::Handler.EditSharedSave`
- `handlers/web_history.go::Handler.AppRestore`
- `handlers/web_edit.go::Handler.AppSave`
- `handlers/web_rename.go::Handler.AppRename`

## Connected Communities

- **gui +18 dirs** (24 cross-edges)
- **sn +13 dirs** (17 cross-edges)
- **gui +15 dirs** (12 cross-edges)
- **store +8 dirs** (11 cross-edges)
- **router +6 dirs** (9 cross-edges)
- **gui +10 dirs** (9 cross-edges)
- **store · TestShareNoteEdit** (7 cross-edges)
- **. +12 dirs** (6 cross-edges)
- **auth +1 dirs** (6 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (5 cross-edges)
- **offline +3 dirs** (4 cross-edges)
- **. +1 dirs · GetRecords** (4 cross-edges)
- **replica +4 dirs** (3 cross-edges)
- **images +4 dirs** (3 cross-edges)
- **router +15 dirs** (2 cross-edges)
- **fmsodata +4 dirs** (2 cross-edges)
- **notes · TitleOf** (2 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **notes +3 dirs** (1 cross-edges)
- **sn +8 dirs** (1 cross-edges)
- **store · TestUpdateEditSharedNote** (1 cross-edges)
- **store · TestTickNote** (1 cross-edges)
- **notes · mustDate** (1 cross-edges)
- **handlers · uploadImage** (1 cross-edges)
- **. +3 dirs · TestNews** (1 cross-edges)
- **notes +1 dirs · HasProject** (1 cross-edges)
- **notes +1 dirs · WriteZip** (1 cross-edges)
- **fmsodata +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-76")
explore(operation:"context", task:"understand handlers +9 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"handlers/web_share_edit.go::Handler.EditSharedHistory"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
