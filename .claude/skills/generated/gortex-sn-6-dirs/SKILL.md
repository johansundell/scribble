---
name: gortex-sn-6-dirs
description: "Work in the sn +6 dirs area — 648 symbols across 23 files (75% cohesion)"
---

# sn +6 dirs

648 symbols | 23 files | 75% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `backup/backup.go`
- `backup/backup_test.go`
- `backup/prune_test.go`
- `backup_cmd.go`
- `backup_cmd_test.go`
- `cmd/scribble-gui/main.go`
- `cmd/scribble-gui/main_test.go`
- `cmd/scribble-gui/settings_test.go`
- `cmd/sn/config.go`
- `cmd/sn/config_test.go`
- `cmd/sn/demo_reset_test.go`
- `cmd/sn/export_test.go`
- `cmd/sn/install_test.go`
- `cmd/sn/login.go`
- `cmd/sn/login_test.go`
- `cmd/sn/main.go`
- `cmd/sn/main_test.go`
- `envfile/envfile_test.go`
- `external-call::dep:github.com/johansundell/scribble/backup`
- `external-call::dep:github.com/johansundell/scribble/envfile`
- `replica_cmd.go`
- `store/sqlite_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ReadFile, os, WriteFile, filepath, Join, ... |
| `backup/backup.go` | Options, DBPath, Now, Dir |
| `backup/backup_test.go` | err, dir, err, err, backups, ... |
| `backup/prune_test.go` | err, err, dir, err, others, ... |
| `backup_cmd.go` | runBackup, exe, s, args, opts, ... |
| `backup_cmd_test.go` | now, entries, err, settings, archive, ... |
| `cmd/scribble-gui/main.go` | create, exe, loadEnv, newApp, envPathNextToExecutable, ... |
| `cmd/scribble-gui/main_test.go` | ico, t, TestNewAppStillCreatesTheAppWhenDotEnvIsUnreadable, dir, envErr, ... |
| `cmd/scribble-gui/settings_test.go` | closure@145, tok, err, err, t, ... |
| `cmd/sn/config.go` | name, path, err, home, err, ... |
| `cmd/sn/config_test.go` | t, tc, closure@73, got, closure@101, ... |
| `cmd/sn/demo_reset_test.go` | err, err, n, err, calls, ... |
| `cmd/sn/export_test.go` | c, err, left, err, b, ... |
| `cmd/sn/install_test.go` | dir, out, tc, err, want, ... |
| `cmd/sn/login.go` | vars, cfg, tok, saveLogin, remove, ... |
| `cmd/sn/login_test.go` | exp, err, TestResolveConfigReadsOAuthTokens, want, path, ... |
| `cmd/sn/main.go` | err, f, w, ctx, path, ... |
| `cmd/sn/main_test.go` | wantOut, subDir, ideasNote, wantSecond, err, ... |
| `envfile/envfile_test.go` | env, t, want, err, env, ... |
| `external-call::dep:github.com/johansundell/scribble/backup` | github.com/johansundell/scribble/backup |
| `external-call::dep:github.com/johansundell/scribble/envfile` | github.com/johansundell/scribble/envfile |
| `replica_cmd.go` | runReplica, err, db, ctx, stdout, ... |
| `store/sqlite_test.go` | dbPath, err, s, TestNewSQLitePathsWithURICharacters, err, ... |

## Entry Points

- `cmd/sn/demo_reset_test.go::TestDemoReset`
- `cmd/sn/main_test.go::TestCmdImport`
- `cmd/sn/export_test.go::TestCmdExport`

## Connected Communities

- **gui +10 dirs** (23 cross-edges)
- **. +8 dirs · loadSettings** (19 cross-edges)
- **sn +4 dirs** (18 cross-edges)
- **fmsodata +7 dirs** (17 cross-edges)
- **gui +16 dirs** (16 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (12 cross-edges)
- **gui +9 dirs** (10 cross-edges)
- **. +3 dirs · cmdImport** (9 cross-edges)
- **. +8 dirs · Errorf** (8 cross-edges)
- **notes +7 dirs** (7 cross-edges)
- **handlers +8 dirs · noteError** (7 cross-edges)
- **replica +6 dirs** (6 cross-edges)
- **offline +3 dirs** (6 cross-edges)
- **store +3 dirs** (6 cross-edges)
- **client +8 dirs** (5 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (4 cross-edges)
- **backup +1 dirs** (3 cross-edges)
- **store +2 dirs · CreateNote** (3 cross-edges)
- **router +6 dirs** (2 cross-edges)
- **store +1 dirs · scanNote** (2 cross-edges)
- **. · parseBackupArgs** (2 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (2 cross-edges)
- **. +1 dirs · TestBashCompletionSyntaxAndBeha…** (2 cross-edges)
- **images +2 dirs** (1 cross-edges)
- **auth +4 dirs** (1 cross-edges)
- **client +3 dirs · tokenRequest** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)
- **gui +4 dirs · int** (1 cross-edges)
- **sn · saveTokens** (1 cross-edges)
- **scribble-gui · TestTrayIconIsThePNGAppIcon** (1 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (1 cross-edges)
- **sn +3 dirs** (1 cross-edges)
- **. · TestRetentionPeriod** (1 cross-edges)
- **store +1 dirs · NewFileMaker** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-159")
explore(operation:"context", task:"understand sn +6 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"cmd/sn/demo_reset_test.go::TestDemoReset"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
