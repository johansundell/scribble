---
name: gortex-sn-13-dirs
description: "Work in the sn +13 dirs area — 991 symbols across 37 files (75% cohesion)"
---

# sn +13 dirs

991 symbols | 37 files | 75% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/totp.go`
- `backup/backup.go`
- `backup_cmd.go`
- `client/client.go`
- `client/oauth.go`
- `cmd/sn/append_test.go`
- `cmd/sn/completion.go`
- `cmd/sn/completion_test.go`
- `cmd/sn/config.go`
- `cmd/sn/config_test.go`
- `cmd/sn/export_test.go`
- `cmd/sn/help_test.go`
- `cmd/sn/history.go`
- `cmd/sn/history_test.go`
- `cmd/sn/login.go`
- `cmd/sn/login_test.go`
- `cmd/sn/main.go`
- `cmd/sn/main_test.go`
- `cmd/sn/man.go`
- `cmd/sn/man_test.go`
- `cmd/sn/news.go`
- `cmd/sn/revision.go`
- `cmd/sn/revision_test.go`
- `cmd/sn/share.go`
- `cmd/sn/share_test.go`
- `cmd/sn/version_test.go`
- `cmd/winicon/main.go`
- `external-call::dep:rsc.io/qr`
- `fmsodata/batch.go`
- `gui/addimage.go`
- `handlers/web_share.go`
- `logqueue/logqueue.go`
- `news/news.go`
- `offline/store_test.go`
- `replica_cmd.go`
- `types/settings.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | New, Fprint, NewReader, SplitN, Bool, ... |
| `auth/totp.go` | err, DecodeSecret, s, key, s |
| `backup/backup.go` | archive, rows, db, msg, err, ... |
| `backup_cmd.go` | removed, exe, keep, err, stdout, ... |
| `client/client.go` | err, IsTitleTaken |
| `client/oauth.go` | IsWrongCode, err, e |
| `cmd/sn/append_test.go` | closure@22, name, old, t, c, ... |
| `cmd/sn/completion.go` | w, err, shell, args, cmdCompletion, ... |
| `cmd/sn/completion_test.go` | err, bashTest, t, TestBashCompletionSyntaxAndBehavior, out, ... |
| `cmd/sn/config.go` | err, loginIsForAnother, rel, Source, config, ... |
| `cmd/sn/config_test.go` | err, t, home, err, path, ... |
| `cmd/sn/export_test.go` | want, ctx, n, err, want, ... |
| `cmd/sn/help_test.go` | err, c, err, token, want, ... |
| `cmd/sn/history.go` | ctx, args, ask, missing, ctx, ... |
| `cmd/sn/history_test.go` | n, TestCmdShowRevision, err, err, err, ... |
| `cmd/sn/login.go` | err, tok, err, r, url, ... |
| `cmd/sn/login_test.go` | err, t, path, TestEditSavesAfterAnotherCommandRenewedTheLogin, out, ... |
| `cmd/sn/main.go` | closure@251, h, err, readTomboyFile, rest, ... |
| `cmd/sn/main_test.go` | err, err, c, err, back, ... |
| `cmd/sn/man.go` | err, w, args, cmdMan |
| `cmd/sn/man_test.go` | err, err, header, Version, old, ... |
| `cmd/sn/news.go` | err, it, it, err, err, ... |
| `cmd/sn/revision.go` | err, n, revision, String, r, ... |
| `cmd/sn/revision_test.go` | err, t, got, in, in, ... |
| `cmd/sn/share.go` | ttl, c, args, closure@72, closure@54, ... |
| `cmd/sn/share_test.go` | t, info, e, n, err, ... |
| `cmd/sn/version_test.go` | t, want, err, closure@102, srv, ... |
| `cmd/winicon/main.go` | err, patch, err, err, icon, ... |
| `external-call::dep:rsc.io/qr` | rsc.io/qr |
| `fmsodata/batch.go` | records, body, batchBoundary, batchCreateBody, tableName, ... |
| `gui/addimage.go` | img, cancel, uploadImage, ui, ctx, ... |
| `handlers/web_share.go` | qrSVG, y, d, err, x, ... |
| `logqueue/logqueue.go` | Writer |
| `news/news.go` | b, raw, err, err, err, ... |
| `offline/store_test.go` | n, RoundTrip, r, status |
| `replica_cmd.go` | ctx, stderr, err, err, args, ... |
| `types/settings.go` | err, err, s, s, when, ... |

## Entry Points

- `cmd/sn/history_test.go::TestCmdRestore`
- `cmd/sn/export_test.go::TestCmdImportZip`

## Connected Communities

- **client +7 dirs** (49 cross-edges)
- **router +6 dirs** (42 cross-edges)
- **sn +8 dirs** (42 cross-edges)
- **gui +15 dirs** (38 cross-edges)
- **gui +18 dirs** (32 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (25 cross-edges)
- **gui +10 dirs** (22 cross-edges)
- **. +12 dirs** (9 cross-edges)
- **sn +4 dirs** (9 cross-edges)
- **handlers +9 dirs** (8 cross-edges)
- **client +2 dirs** (6 cross-edges)
- **router +15 dirs** (6 cross-edges)
- **store +8 dirs** (4 cross-edges)
- **store +2 dirs** (3 cross-edges)
- **fmsodata +3 dirs** (3 cross-edges)
- **replica +4 dirs** (2 cross-edges)
- **sn · tokenStatus** (2 cross-edges)
- **. +3 dirs · main** (2 cross-edges)
- **fmsodata +4 dirs** (2 cross-edges)
- **sn · TestShare_ViewLink** (2 cross-edges)
- **. +3 dirs · TestNews** (2 cross-edges)
- **client +3 dirs** (2 cross-edges)
- **client +1 dirs · Tokens** (2 cross-edges)
- **notes · Links** (2 cross-edges)
- **client +1 dirs · parseVersion** (1 cross-edges)
- **notes · TitleOf** (1 cross-edges)
- **notes +1 dirs · WriteZip** (1 cross-edges)
- **. +1 dirs · touch** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)
- **gui +4 dirs · decodePicture** (1 cross-edges)
- **notes +4 dirs** (1 cross-edges)
- **backup** (1 cross-edges)
- **. · TestRetentionPeriod** (1 cross-edges)
- **. · parseBackupArgs** (1 cross-edges)
- **offline +3 dirs** (1 cross-edges)
- **types +1 dirs · TestUsageLog_NonJSONBodiesEncode** (1 cross-edges)
- **sn · resolveConfig** (1 cross-edges)
- **client · Health** (1 cross-edges)
- **images +1 dirs** (1 cross-edges)
- **handlers +1 dirs** (1 cross-edges)
- **logqueue +2 dirs** (1 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (1 cross-edges)
- **winicon +2 dirs** (1 cross-edges)
- **images +4 dirs** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-26")
explore(operation:"context", task:"understand sn +13 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"cmd/sn/history_test.go::TestCmdRestore"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
