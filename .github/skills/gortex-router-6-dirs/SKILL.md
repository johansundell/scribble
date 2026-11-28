---
name: gortex-router-6-dirs
description: "Work in the router +6 dirs area — 1213 symbols across 35 files (84% cohesion)"
---

# router +6 dirs

1213 symbols | 35 files | 84% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/sn/diff.go`
- `cmd/winicon/main_test.go`
- `external-call::dep:github.com/tc-hib/winres`
- `images/image_test.go`
- `router/export_test.go`
- `router/notes_test.go`
- `router/pin_api_test.go`
- `router/router_test.go`
- `router/versions_test.go`
- `router/web_code_test.go`
- `router/web_edit_test.go`
- `router/web_filter_test.go`
- `router/web_footer_test.go`
- `router/web_history_test.go`
- `router/web_images_test.go`
- `router/web_login_hint_test.go`
- `router/web_nav_browser_test.go`
- `router/web_note_link_test.go`
- `router/web_notes_test.go`
- `router/web_phone_html_test.go`
- `router/web_pin_test.go`
- `router/web_preview_test.go`
- `router/web_public_demo_test.go`
- `router/web_rename_test.go`
- `router/web_share_edit_editor_test.go`
- `router/web_share_edit_test.go`
- `router/web_share_test.go`
- `router/web_shared_flag_test.go`
- `router/web_shortcuts_test.go`
- `router/web_test.go`
- `router/web_theme_test.go`
- `router/web_totp_setup_test.go`
- `store/notes.go`
- `store/share.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | maps, Unmarshal, MustCompile, Sorted, Index, ... |
| `cmd/sn/diff.go` | before, hunkRange, n |
| `cmd/winicon/main_test.go` | id, err, rs, err, err, ... |
| `external-call::dep:github.com/tc-hib/winres` | github.com/tc-hib/winres |
| `images/image_test.go` | TestParseFileName, mime, want, t, name, ... |
| `router/export_test.go` | req, req, api, w, req, ... |
| `router/notes_test.go` | err, alpha, decode, w, wantStatus, ... |
| `router/pin_api_test.go` | e, TestPinAPI, n, closure@35, n, ... |
| `router/router_test.go` | routes, expected, msg, mockStore, h, ... |
| `router/versions_test.go` | path, err, w, w, restored, ... |
| `router/web_code_test.go` | w, e, w, c, w, ... |
| `router/web_edit_test.go` | w, err, e, t, got, ... |
| `router/web_filter_test.go` | c, w, TestWebFilter_Project, filter, w, ... |
| `router/web_footer_test.go` | TestWebFooter, t, c, path, n, ... |
| `router/web_history_test.go` | t, err, TestWebHistory_Restore, n, c, ... |
| `router/web_images_test.go` | t, mw, fw, w, req, ... |
| `router/web_login_hint_test.go` | TestNoLoginHintByDefault, t, body, t, e, ... |
| `router/web_nav_browser_test.go` | e, c, w, t, TestWebNav_Script, ... |
| `router/web_note_link_test.go` | TestWebCodeBlock_Markup, TestWebNoteLink_Markup, w, n, t, ... |
| `router/web_notes_test.go` | w, w, w, target, target, ... |
| `router/web_phone_html_test.go` | t, TestWebPhoneHTML_Head, path, n, w, ... |
| `router/web_pin_test.go` | t, TestWebPin, w, w, w, ... |
| `router/web_preview_test.go` | w, t, t, w, e, ... |
| `router/web_public_demo_test.go` | t, status, newPublicDemoEnv, body, t, ... |
| `router/web_rename_test.go` | w, e, w, TestWebRename_Buttons, w, ... |
| `router/web_share_edit_editor_test.go` | t, w, w, e, w, ... |
| `router/web_share_edit_test.go` | got, tok, sh, t, TestWebShareEdit_Editor, ... |
| `router/web_share_test.go` | w, c, sh, n, w, ... |
| `router/web_shared_flag_test.go` | t, edit, body, li, err, ... |
| `router/web_shortcuts_test.go` | e, c, w, e, TestWebShortcuts_Overlay, ... |
| `router/web_test.go` | good, w, t, c, name, ... |
| `router/web_theme_test.go` | e, closure@53, body, req, w, ... |
| `router/web_totp_setup_test.go` | w, form, uri, e, err, ... |
| `store/notes.go` | GetNoteByTitle, title, ctx |
| `store/share.go` | UnshareNoteEdit, ctx, id |

## Entry Points

- `router/web_images_test.go::TestWebImages_UploadAndServe`
- `router/notes_test.go::TestNotesAPI`
- `router/versions_test.go::TestNoteHistoryAPI`
- `router/web_share_edit_test.go::TestWebShareEdit_Pane`
- `router/web_share_edit_test.go::TestWebShareEdit_Editor`

## Connected Communities

- **sn +4 dirs** (137 cross-edges)
- **fmsodata +7 dirs** (41 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (34 cross-edges)
- **gui +10 dirs** (27 cross-edges)
- **router +1 dirs** (16 cross-edges)
- **router · postLogin** (13 cross-edges)
- **auth +4 dirs** (10 cross-edges)
- **images +2 dirs** (8 cross-edges)
- **store · TestShareNoteEdit** (7 cross-edges)
- **replica +6 dirs** (7 cross-edges)
- **client +8 dirs** (6 cross-edges)
- **handlers +8 dirs · noteError** (6 cross-edges)
- **gui +16 dirs** (5 cross-edges)
- **gui +9 dirs** (4 cross-edges)
- **notes +7 dirs** (3 cross-edges)
- **store · TestShareNote** (3 cross-edges)
- **sn +6 dirs** (3 cross-edges)
- **store · TestUpdateEditSharedNote** (2 cross-edges)
- **store +2 dirs · TestImages_PutGetList** (2 cross-edges)
- **router · TestShareAPI** (2 cross-edges)
- **. +1 dirs · gifBytes** (1 cross-edges)
- **scribble-gui +1 dirs · TestNewAppSetsTheAppIcon** (1 cross-edges)
- **store +1 dirs · scanNote** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (1 cross-edges)
- **. +3 dirs · readAll** (1 cross-edges)
- **store · sharedNote** (1 cross-edges)
- **. +1 dirs · buildZip** (1 cross-edges)
- **store +3 dirs** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-136")
explore(operation:"context", task:"understand router +6 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"router/web_images_test.go::TestWebImages_UploadAndServe"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
