---
name: gortex-sn-8-dirs
description: "Work in the sn +8 dirs area — 824 symbols across 25 files (72% cohesion)"
---

# sn +8 dirs

824 symbols | 25 files | 72% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `backup/backup_test.go`
- `backup/prune_test.go`
- `backup_cmd_test.go`
- `cmd/scribble-gui/main_test.go`
- `cmd/scribble-gui/settings.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/scribble-gui/tray_windows_test.go`
- `cmd/sn/config_test.go`
- `cmd/sn/demo_reset_test.go`
- `cmd/sn/export_test.go`
- `cmd/sn/install_test.go`
- `cmd/sn/login_test.go`
- `cmd/sn/main.go`
- `cmd/sn/main_test.go`
- `cmd/sn/man_test.go`
- `envfile/envfile.go`
- `envfile/envfile_test.go`
- `news/news_test.go`
- `offline/restore_test.go`
- `scripts/backup_to_s3_test.go`
- `scripts/deploy.sh`
- `scripts/deploy_test.go`
- `scripts/install_instance_test.go`
- `store/sqlite_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | strings, Mkdir, ReplaceAll, Split, Create, ... |
| `backup/backup_test.go` | t, dbPath, entries, err, err, ... |
| `backup/prune_test.go` | err, err, dir, err, name, ... |
| `backup_cmd_test.go` | dir, err, err, t, err, ... |
| `cmd/scribble-gui/main_test.go` | closure@66, err, a, TestIconICOIsTheAppIcon, dir, ... |
| `cmd/scribble-gui/settings.go` | Error, otherLoginError, savedFor, server, e |
| `cmd/scribble-gui/settings_test.go` | f, TestRenewedLoginIsNotSavedOverAnother, closure@228, closure@188, t, ... |
| `cmd/scribble-gui/tray_windows_test.go` | icon, err, TestTrayIconIsTrayPNGOnWindows, want, t |
| `cmd/sn/config_test.go` | t, t, text, dot, TestDisplayPath, ... |
| `cmd/sn/demo_reset_test.go` | err, ctx, left, ideas, f, ... |
| `cmd/sn/export_test.go` | t, left, day, err, err, ... |
| `cmd/sn/install_test.go` | out, t, err, t, err, ... |
| `cmd/sn/login_test.go` | TestLoginReplacesOtherRefreshExpirySpellings, written, change, path, old, ... |
| `cmd/sn/main.go` | path, cerr, now, c, err, ... |
| `cmd/sn/main_test.go` | err, t, err, emptyDir, err, ... |
| `cmd/sn/man_test.go` | groff, err, t, err, cmd, ... |
| `envfile/envfile.go` | key, line, drop, err, err, ... |
| `envfile/envfile_test.go` | err, env, err, t, t, ... |
| `news/news_test.go` | closure@88, TestBrokenFile, name, t, content |
| `offline/restore_test.go` | err, file, f, archive, db, ... |
| `scripts/backup_to_s3_test.go` | err, root, want, t, runBackupToS3, ... |
| `scripts/deploy.sh` | deploy_instance, deploy_to, port_of |
| `scripts/deploy_test.go` | t, raw, t, v, lines, ... |
| `scripts/install_instance_test.go` | t, closure@343, mark, env, signal, ... |
| `store/sqlite_test.go` | base, t, err, err, dbPath, ... |

## Entry Points

- `cmd/sn/demo_reset_test.go::TestDemoReset`
- `cmd/sn/main_test.go::TestCmdImport`

## Connected Communities

- **gui +18 dirs** (43 cross-edges)
- **. +12 dirs** (33 cross-edges)
- **sn +13 dirs** (27 cross-edges)
- **gui +15 dirs** (25 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (24 cross-edges)
- **gui +10 dirs** (22 cross-edges)
- **router +6 dirs** (14 cross-edges)
- **sn +4 dirs** (14 cross-edges)
- **router +15 dirs** (5 cross-edges)
- **client +2 dirs** (3 cross-edges)
- **. +2 dirs · newFakeReleaseOf** (3 cross-edges)
- **. +3 dirs · TestNews** (3 cross-edges)
- **auth +1 dirs** (3 cross-edges)
- **backup** (3 cross-edges)
- **store +8 dirs** (2 cross-edges)
- **router +2 dirs** (2 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (2 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (2 cross-edges)
- **handlers +9 dirs** (2 cross-edges)
- **client +3 dirs** (2 cross-edges)
- **client +7 dirs** (2 cross-edges)
- **client +1 dirs · Tokens** (2 cross-edges)
- **sn · resolveConfig** (2 cross-edges)
- **. +1 dirs · styleColours** (2 cross-edges)
- **notes +3 dirs** (1 cross-edges)
- **offline +1 dirs** (1 cross-edges)
- **. +1 dirs · TestRestoredArchiveGetsANewData…** (1 cross-edges)
- **scribble-gui · TestTrayIconIsThePNGAppIcon** (1 cross-edges)
- **notes +2 dirs** (1 cross-edges)
- **replica +4 dirs** (1 cross-edges)
- **notes · mustDate** (1 cross-edges)
- **notes +1 dirs · unzip** (1 cross-edges)
- **store +2 dirs** (1 cross-edges)
- **notes · Links** (1 cross-edges)
- **fmsodata +4 dirs** (1 cross-edges)
- **. · parseBackupArgs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-164")
explore(operation:"context", task:"understand sn +8 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"cmd/sn/demo_reset_test.go::TestDemoReset"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
