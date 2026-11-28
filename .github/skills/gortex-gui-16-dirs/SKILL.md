---
name: gortex-gui-16-dirs
description: "Work in the gui +16 dirs area — 459 symbols across 43 files (49% cohesion)"
---

# gui +16 dirs

459 symbols | 43 files | 49% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/totp.go`
- `backup_cmd.go`
- `backup_cmd_test.go`
- `client/client.go`
- `cmd/scribble-gui/settings.go`
- `cmd/sn/diff.go`
- `cmd/sn/main.go`
- `cmd/sn/version_test.go`
- `envfile/envfile.go`
- `external-call::dep:github.com/yuin/goldmark`
- `external-call::dep:github.com/yuin/goldmark/ast`
- `external-call::dep:github.com/yuin/goldmark/text`
- `gui/code.go`
- `gui/code_test.go`
- `gui/export_test.go`
- `gui/gui.go`
- `gui/gui_test.go`
- `gui/mdedit_test.go`
- `gui/offline_test.go`
- `gui/settings.go`
- `gui/viewer.go`
- `handlers/handlers.go`
- `handlers/images.go`
- `handlers/markdown.go`
- `handlers/web.go`
- `handlers/web_history.go`
- `handlers/web_rename.go`
- `handlers/web_share.go`
- `handlers/web_share_edit.go`
- `logging/logging_test.go`
- `notes/note.go`
- `notes/note_test.go`
- `notes/tomboy.go`
- `oauth/oauth.go`
- `router/web_filter_test.go`
- `router/web_phone_browser_test.go`
- `store/oauth.go`
- `store/sqlite.go`
- `types/usagelog.go`
- `types/usagelog_test.go`
- `utils/utils.go`
- `utils/utils_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | EvalSymlinks, Trim, Fields, WalkDir, string, ... |
| `auth/totp.go` | err, key, s, s, DecodeSecret |
| `backup_cmd.go` | words, cronSnippet, a, words, s, ... |
| `backup_cmd_test.go` | closure@53, tests, tests, tt, t, ... |
| `client/client.go` | baseURL, token, New |
| `cmd/scribble-gui/settings.go` | tok, saveVars, url, url, path, ... |
| `cmd/sn/diff.go` | s, s, splitLines |
| `cmd/sn/main.go` | title, files, text, err, err, ... |
| `cmd/sn/version_test.go` | goos, TestInstallHint, cmd, h, got, ... |
| `envfile/envfile.go` | Write, f, out, data, tmp, ... |
| `external-call::dep:github.com/yuin/goldmark` | github.com/yuin/goldmark |
| `external-call::dep:github.com/yuin/goldmark/ast` | github.com/yuin/goldmark/ast |
| `external-call::dep:github.com/yuin/goldmark/text` | github.com/yuin/goldmark/text |
| `gui/code.go` | copied, replace, segs, closure@173, withCodeBlocks, ... |
| `gui/code_test.go` | b, g, v, tc, ok, ... |
| `gui/export_test.go` | old, parseMarkdown, closure@21, SetParseMarkdownForTest, fn |
| `gui/gui.go` | hooks, content, closure@420, parseMarkdownSafe |
| `gui/gui_test.go` | ts, findSegment, text, s, segs |
| `gui/mdedit_test.go` | text, TestPrefixLines, t, closure@122, start, ... |
| `gui/offline_test.go` | suffix, method, unplugAfter, cb, closure@395 |
| `gui/settings.go` | validateCode, normalizeCode, s, s, c |
| `gui/viewer.go` | b, SelectedText, a |
| `handlers/handlers.go` | hint, closure@43, WithLoginHint |
| `handlers/images.go` | token, EditSharedImagesPath |
| `handlers/markdown.go` | source, next, c, renderSharedNote, exists, ... |
| `handlers/web.go` | TitlePath, title, next, project, LoginTo, ... |
| `handlers/web_history.go` | rev, title, restoreQuestion |
| `handlers/web_rename.go` | title, deleteQuestion |
| `handlers/web_share.go` | SharedPath, token |
| `handlers/web_share_edit.go` | EditSharedPath, EditSharedPreviewPath, token, token, token, ... |
| `logging/logging_test.go` | Infof, recorder, Warningf, Errorf, n |
| `notes/note.go` | RewriteLinks, HasProject, LinkifyForView, LinkifyProjectsForView, s, ... |
| `notes/note_test.go` | want, body, p, t, t, ... |
| `notes/tomboy.go` | s, fence, formatCodeSpan, fence |
| `oauth/oauth.go` | RemoveByAccess, ctx, access |
| `router/web_filter_test.go` | listPart, start, end, body, t |
| `router/web_phone_browser_test.go` | b, jsString, s |
| `store/oauth.go` | access, query, DeleteOAuthTokenByAccess, deleteOAuthToken, ctx, ... |
| `store/sqlite.go` | FileURI, path |
| `types/usagelog.go` | RawJSON, MarshalJSON, UnmarshalJSON, data |
| `types/usagelog_test.go` | closure@25, t, cases, err, t, ... |
| `utils/utils.go` | query, r, GetUrl, path |
| `utils/utils_test.go` | t, TestGetUrl, tc, tests, closure@56 |

## Connected Communities

- **gui +9 dirs** (16 cross-edges)
- **gui +10 dirs** (14 cross-edges)
- **notes +7 dirs** (12 cross-edges)
- **handlers +8 dirs · noteError** (7 cross-edges)
- **. +8 dirs · loadSettings** (7 cross-edges)
- **router +6 dirs** (6 cross-edges)
- **router +1 dirs** (5 cross-edges)
- **sn +6 dirs** (4 cross-edges)
- **. +8 dirs · Errorf** (4 cross-edges)
- **gui +7 dirs** (4 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (3 cross-edges)
- **auth +5 dirs** (3 cross-edges)
- **offline +3 dirs** (3 cross-edges)
- **sn +4 dirs** (3 cross-edges)
- **fmsodata +7 dirs** (2 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (2 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (2 cross-edges)
- **gui · parseState** (2 cross-edges)
- **client +8 dirs** (1 cross-edges)
- **store +2 dirs · CreateNote** (1 cross-edges)
- **offline +2 dirs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (1 cross-edges)
- **. · parseBackupArgs** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **handlers +3 dirs** (1 cross-edges)
- **gui +4 dirs · int** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-57")
explore(operation:"context", task:"understand gui +16 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
