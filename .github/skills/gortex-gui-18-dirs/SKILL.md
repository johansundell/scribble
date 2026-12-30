---
name: gortex-gui-18-dirs
description: "Work in the gui +18 dirs area — 908 symbols across 64 files (54% cohesion)"
---

# gui +18 dirs

908 symbols | 64 files | 54% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `backup/prune.go`
- `backup_cmd.go`
- `backup_cmd_test.go`
- `client/client.go`
- `client/oauth.go`
- `cmd/scribble-gui/main.go`
- `cmd/scribble-gui/other_server_test.go`
- `cmd/scribble-gui/settings.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/config.go`
- `cmd/sn/diff.go`
- `cmd/sn/diff_test.go`
- `cmd/sn/edit_test.go`
- `cmd/sn/login.go`
- `cmd/sn/main.go`
- `cmd/sn/version_test.go`
- `envfile/envfile.go`
- `external-call::dep:github.com/yuin/goldmark`
- `external-call::dep:github.com/yuin/goldmark/ast`
- `external-call::dep:github.com/yuin/goldmark/parser`
- `external-call::dep:github.com/yuin/goldmark/text`
- `fmsodata/crud.go`
- `gui/addimage.go`
- `gui/code.go`
- `gui/export_test.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/help.go`
- `gui/help_test.go`
- `gui/hotkey.go`
- `gui/imageload.go`
- `gui/mdedit.go`
- `gui/mdedit_test.go`
- `gui/noteimage.go`
- `gui/settings.go`
- `gui/share.go`
- `handlers/markdown.go`
- `handlers/markdown_test.go`
- `handlers/web.go`
- `handlers/web_edit.go`
- `handlers/web_history.go`
- `handlers/web_rename.go`
- `handlers/web_share.go`
- `handlers/web_shared_links.go`
- `images/image.go`
- `images/image_test.go`
- `news/news.go`
- `notes/note.go`
- `notes/note_test.go`
- `notes/task.go`
- `notes/task_test.go`
- `notes/tomboy.go`
- `notes/zip.go`
- `notes/zip_test.go`
- `offline/lock.go`
- `offline/store.go`
- `offline/store_test.go`
- `router/router.go`
- `router/web.go`
- `scripts/deploy_test.go`
- `store/notes.go`
- `store/share.go`
- `types/usagelog_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | url, Duration, NewScanner, CutSuffix, ToValidUTF8, ... |
| `backup/prune.go` | stamp, ok, archiveTime, err, ok, ... |
| `backup_cmd.go` | cronQuote, cronSnippet, args, s, exe, ... |
| `backup_cmd_test.go` | tt, TestCronSnippet, TestBackupOptions, t, closure@53, ... |
| `client/client.go` | a, SameServer, b |
| `client/oauth.go` | e, c, Description, tok, Expiry, ... |
| `cmd/scribble-gui/main.go` | closure@185, closure@172, saveSettings, url, tok, ... |
| `cmd/scribble-gui/other_server_test.go` | file, name, t, TestSavedLoginIsNotSentToAnotherServer, closure@89 |
| `cmd/scribble-gui/settings.go` | saveTokens, url, path, path, tokenVars, ... |
| `cmd/scribble-gui/settings_test.go` | env, err, closure@294, err, k, ... |
| `cmd/sn/config.go` | key, ok, sc, vars, parseConfig, ... |
| `cmd/sn/diff.go` | s, aLen, line, ops, closure@23, ... |
| `cmd/sn/diff_test.go` | cases, name, got, t, want, ... |
| `cmd/sn/edit_test.go` | closure@30, tc, name, TestCmdEdit, t, ... |
| `cmd/sn/login.go` | ok, canonical, vars, saved, url, ... |
| `cmd/sn/main.go` | closure@816, c, args, title, body, ... |
| `cmd/sn/version_test.go` | expired, now, closure@237, tc, cases, ... |
| `envfile/envfile.go` | line, ok, line, envKey, key, ... |
| `external-call::dep:github.com/yuin/goldmark` | github.com/yuin/goldmark |
| `external-call::dep:github.com/yuin/goldmark/ast` | github.com/yuin/goldmark/ast |
| `external-call::dep:github.com/yuin/goldmark/parser` | github.com/yuin/goldmark/parser |
| `external-call::dep:github.com/yuin/goldmark/text` | github.com/yuin/goldmark/text |
| `fmsodata/crud.go` | ref, current, link, err, err, ... |
| `gui/addimage.go` | closure@59, f, altText, imageFile, name, ... |
| `gui/code.go` | replace, doc, hooks, closure@173, copied, ... |
| `gui/export_test.go` | key, goos, HotkeyTextForTest, mod, KeysTextForTest, ... |
| `gui/gui.go` | hooks, baseURL, err, body, md, ... |
| `gui/gui_test.go` | l, text, findLink, s, segs |
| `gui/help.go` | ui, err, err, u, openFullHelp |
| `gui/help_test.go` | got, TestKeyNames, t, c |
| `gui/hotkey.go` | mods, resolveHotkey, spec, hotkeyText, mods, ... |
| `gui/imageload.go` | newImageSource, hashMatches, dest, baseURL, err, ... |
| `gui/mdedit.go` | r, apply, r, e, text, ... |
| `gui/mdedit_test.go` | start, r, c, markState, t, ... |
| `gui/noteimage.go` | inline, p, linkURL, links, raw, ... |
| `gui/settings.go` | u, validateServerURL, err, s, s, ... |
| `gui/share.go` | label, c, ttlOf |
| `handlers/markdown.go` | schemes, doc, closure@230, boxes, next, ... |
| `handlers/markdown_test.go` | err, out, found, t, closure@26, ... |
| `handlers/web.go` | isAppPage, title, LoginTo, prefix, ProjectPath, ... |
| `handlers/web_edit.go` | p, project, projectTag, ps |
| `handlers/web_history.go` | rev, title, restoreQuestion |
| `handlers/web_rename.go` | title, deleteQuestion |
| `handlers/web_share.go` | t, style, id, style, ok, ... |
| `handlers/web_shared_links.go` | stopQuestion, title |
| `images/image.go` | IsPath, name, id, id, p, ... |
| `images/image_test.go` | TestIsPath, got, sum, b, id, ... |
| `news/news.go` | text, notPlain, closure@51, checkText, text |
| `notes/note.go` | s, LinkifyAddressesForView, LinkifyForView, b, prefix, ... |
| `notes/note_test.go` | name, TestLinkTitleReadsBackLinkifiedTitles, t, TestLinkifyProjectsForView, cb, ... |
| `notes/task.go` | title, source, Done, at, Tasks, ... |
| `notes/task_test.go` | TestTasksSurviveLinkify, got, view, task, t, ... |
| `notes/tomboy.go` | fence, fence, s, formatCodeSpan |
| `notes/zip.go` | name, name, name, name, text, ... |
| `notes/zip_test.go` | want, got, TestFileNameFallsBackForEmptyOrDotTitles, title, t |
| `offline/lock.go` | s, b, readPID, f, err, ... |
| `offline/store.go` | baseURL, closure@178, host, dir, err, ... |
| `offline/store_test.go` | b, err, TestDefaultPathsOfDifferentServersDiffer, err, a, ... |
| `router/router.go` | cacheAssets, assets, closure@298 |
| `router/web.go` | method, r, loginURL, isSafeMethod |
| `scripts/deploy_test.go` | cmd, exited, deploy, out, v, ... |
| `store/notes.go` | escapeLike, s |
| `store/share.go` | b, newShareToken |
| `types/usagelog_test.go` | closure@25, t, tc, cases, TestRawJSON_MarshalJSON |

## Connected Communities

- **sn +8 dirs** (38 cross-edges)
- **gui +10 dirs** (36 cross-edges)
- **gui +15 dirs** (31 cross-edges)
- **sn +13 dirs** (27 cross-edges)
- **. +12 dirs** (17 cross-edges)
- **router +6 dirs** (14 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (13 cross-edges)
- **store +8 dirs** (6 cross-edges)
- **fmsodata +4 dirs** (5 cross-edges)
- **router +2 dirs** (5 cross-edges)
- **handlers +9 dirs** (5 cross-edges)
- **sn +4 dirs** (5 cross-edges)
- **notes +4 dirs** (4 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (3 cross-edges)
- **client +1 dirs · Tokens** (3 cross-edges)
- **fmsodata +3 dirs** (3 cross-edges)
- **gui +6 dirs · UI** (3 cross-edges)
- **sn +3 dirs** (2 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **client +2 dirs** (2 cross-edges)
- **notes · TitleOf** (2 cross-edges)
- **gui · parseState** (2 cross-edges)
- **client +7 dirs** (2 cross-edges)
- **router +15 dirs** (2 cross-edges)
- **replica +4 dirs** (2 cross-edges)
- **client +3 dirs** (1 cross-edges)
- **gui +1 dirs · TestParseHotkey** (1 cross-edges)
- **types +1 dirs · TestUsageLog_NonJSONBodiesEncode** (1 cross-edges)
- **auth +1 dirs** (1 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (1 cross-edges)
- **handlers +1 dirs** (1 cross-edges)
- **notes +3 dirs** (1 cross-edges)
- **httperror +1 dirs** (1 cross-edges)
- **gui +2 dirs · TestStylesMatchTheWeb** (1 cross-edges)
- **gui +4 dirs · decodePicture** (1 cross-edges)
- **. +2 dirs · readClipboard** (1 cross-edges)
- **sn · tokenStatus** (1 cross-edges)
- **sn · resolveConfig** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **. · parseBackupArgs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-75")
explore(operation:"context", task:"understand gui +18 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
