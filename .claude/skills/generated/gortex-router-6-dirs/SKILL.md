---
name: gortex-router-6-dirs
description: "Work in the router +6 dirs area — 1843 symbols across 48 files (86% cohesion)"
---

# router +6 dirs

1843 symbols | 48 files | 86% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `client/client.go`
- `cmd/sn/diff.go`
- `fmsodata/crud.go`
- `images/image_test.go`
- `router/apilevel_test.go`
- `router/autolink_api_test.go`
- `router/changes_shared_test.go`
- `router/export_test.go`
- `router/images_api_test.go`
- `router/news_test.go`
- `router/pin_api_test.go`
- `router/router_test.go`
- `router/web_autolink_test.go`
- `router/web_code_test.go`
- `router/web_deleted_test.go`
- `router/web_edit_test.go`
- `router/web_filter_test.go`
- `router/web_footer_test.go`
- `router/web_help_test.go`
- `router/web_history_test.go`
- `router/web_images_test.go`
- `router/web_login_hint_test.go`
- `router/web_nav_browser_test.go`
- `router/web_note_link_test.go`
- `router/web_notes_test.go`
- `router/web_phone_html_test.go`
- `router/web_pin_test.go`
- `router/web_preview_test.go`
- `router/web_public_demo_browser_test.go`
- `router/web_public_demo_test.go`
- `router/web_rename_test.go`
- `router/web_setup_hint_test.go`
- `router/web_share_edit_editor_test.go`
- `router/web_share_edit_test.go`
- `router/web_share_style_test.go`
- `router/web_share_test.go`
- `router/web_shared_flag_test.go`
- `router/web_shared_links_test.go`
- `router/web_shortcuts_test.go`
- `router/web_test.go`
- `router/web_theme_browser_test.go`
- `router/web_theme_test.go`
- `router/web_tick_test.go`
- `router/web_totp_setup_test.go`
- `store/images.go`
- `store/notes.go`
- `store/share.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Index, NewGray, Encode, UnescapeString, Compare, ... |
| `client/client.go` | Error, e |
| `cmd/sn/diff.go` | n, hunkRange, before |
| `fmsodata/crud.go` | Error, e |
| `images/image_test.go` | TestParseFileName, gotID, id, ok, t, ... |
| `router/apilevel_test.go` | w, w, TestAPILevelHeaderOnEveryResponse, got, r, ... |
| `router/autolink_api_test.go` | again, e, closure@39, t, autolink, ... |
| `router/changes_shared_test.go` | w, latest, got, body, err, ... |
| `router/export_test.go` | w, closure@93, w, name, w, ... |
| `router/images_api_test.go` | closure@18, list, w, big, list, ... |
| `router/news_test.go` | putNews, view, name, e, err, ... |
| `router/pin_api_test.go` | n, closure@35, n, ns, closure@18, ... |
| `router/router_test.go` | expectedRoutes, TestAuthMiddleware_Logs401OnInvalidToken, Errorf, mw, route, ... |
| `router/web_autolink_test.go` | TestWebAutoLink, again, n, got, e, ... |
| `router/web_code_test.go` | c, body, tag, c, e, ... |
| `router/web_deleted_test.go` | t, second, form, deleted, n, ... |
| `router/web_edit_test.go` | body, n, t, w, t, ... |
| `router/web_filter_test.go` | w, end, t, w, w, ... |
| `router/web_footer_test.go` | page, share, err, w, c, ... |
| `router/web_help_test.go` | TestWebHelp_EmptyPane, e, w, names, help, ... |
| `router/web_history_test.go` | TestWebHistory_RequireSessionAndOrigin, got, TestWebHistory_NotePageShowsRevision, target, TestWebHistory_NotFound, ... |
| `router/web_images_test.go` | n, uploaded, e, t, err, ... |
| `router/web_login_hint_test.go` | body, e, want, field, TestLoginHintIsShownUnderTheCodeField, ... |
| `router/web_nav_browser_test.go` | w, TestWebNav_Script, c, n, t, ... |
| `router/web_note_link_test.go` | path, w, c, n, t, ... |
| `router/web_notes_test.go` | body, from2, body, p, body, ... |
| `router/web_phone_html_test.go` | t, t, c, w, t, ... |
| `router/web_pin_test.go` | body, c, a, w, TestWebPin, ... |
| `router/web_preview_test.go` | e, w, got, body, t, ... |
| `router/web_public_demo_browser_test.go` | rows, l, diff, r, d, ... |
| `router/web_public_demo_test.go` | m, e, err, newPublicDemoEnv, on, ... |
| `router/web_rename_test.go` | e, TestWebRename_RequireSessionAndOrigin, title, e, c, ... |
| `router/web_setup_hint_test.go` | hint, t, want, TestSetupHintIsShownUnderTheHeading, TestEmptySetupHintHidesIt, ... |
| `router/web_share_edit_editor_test.go` | got, t, path, err, TestWebShareEdit_Toolbar, ... |
| `router/web_share_edit_test.go` | want, got, t, w, req, ... |
| `router/web_share_style_test.go` | edit, e, c, closure@90, TestWebShareStyle, ... |
| `router/web_share_test.go` | tok, n, past, w, got, ... |
| `router/web_shared_flag_test.go` | ie, expired, err, t, t, ... |
| `router/web_shared_links_test.go` | e, want, body, later, err, ... |
| `router/web_shortcuts_test.go` | TestWebShortcuts_Targets, c, n, w, TestWebShortcuts_Overlay, ... |
| `router/web_test.go` | w, req, t, TestWeb_LoginCodeWithSpaces, got, ... |
| `router/web_theme_browser_test.go` | closure@30, TestWebHeaderButtonsBrowser, t, wd, srv, ... |
| `router/web_theme_test.go` | TestWebTheme_SavedLook, at, got, t, t, ... |
| `router/web_tick_test.go` | t, w, e, t, w, ... |
| `router/web_totp_setup_test.go` | code, m, req, w, w, ... |
| `store/images.go` | rows, ctx, ListImages, img, err, ... |
| `store/notes.go` | s, title, GetNoteByTitle, ctx |
| `store/share.go` | id, s, ctx, UnshareNoteEdit |

## Entry Points

- `router/web_images_test.go::TestWebImages_UploadAndServe`
- `router/web_images_test.go::TestImages_ExportImport`
- `router/web_share_edit_test.go::TestWebShareEdit_Pane`
- `router/web_share_edit_test.go::TestWebShareEdit_Editor`
- `router/web_share_test.go::TestWebShare_Pane`

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (55 cross-edges)
- **gui +15 dirs** (47 cross-edges)
- **router +15 dirs** (42 cross-edges)
- **router +3 dirs** (28 cross-edges)
- **store · TestShareNoteEdit** (16 cross-edges)
- **gui +10 dirs** (16 cross-edges)
- **router · TestShareAPI** (13 cross-edges)
- **sn +4 dirs** (12 cross-edges)
- **gui +18 dirs** (12 cross-edges)
- **images +4 dirs** (10 cross-edges)
- **sn +8 dirs** (9 cross-edges)
- **auth +1 dirs** (9 cross-edges)
- **handlers +9 dirs** (7 cross-edges)
- **sn +13 dirs** (7 cross-edges)
- **store +8 dirs** (6 cross-edges)
- **offline +3 dirs** (4 cross-edges)
- **client +3 dirs** (4 cross-edges)
- **router +2 dirs** (3 cross-edges)
- **store · TestUpdateEditSharedNote** (3 cross-edges)
- **. +1 dirs · webHandlerOptions** (3 cross-edges)
- **. +2 dirs · newFakeReleaseOf** (3 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (2 cross-edges)
- **notes +1 dirs · unzip** (2 cross-edges)
- **client +1 dirs · UploadImage** (2 cross-edges)
- **. +3 dirs · TestNews** (2 cross-edges)
- **. +1 dirs · buildZip** (1 cross-edges)
- **notes +1 dirs · HasProject** (1 cross-edges)
- **. +1 dirs · renderHTMLBlock** (1 cross-edges)
- **notes +1 dirs · WriteZip** (1 cross-edges)
- **. +1 dirs · styleColours** (1 cross-edges)
- **client +2 dirs** (1 cross-edges)
- **. +1 dirs · TestNewAppSetsTheAppIcon** (1 cross-edges)
- **. +12 dirs** (1 cross-edges)
- **router · TestWebStyles_ScribbleIsTheDefa…** (1 cross-edges)
- **gui +4 dirs · decodePicture** (1 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (1 cross-edges)
- **. +2 dirs · TestOAuthTokenOpensTheAPI** (1 cross-edges)
- **images +1 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-140")
explore(operation:"context", task:"understand router +6 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"router/web_images_test.go::TestWebImages_UploadAndServe"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
