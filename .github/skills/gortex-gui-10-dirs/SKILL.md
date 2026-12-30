---
name: gortex-gui-10-dirs
description: "Work in the gui +10 dirs area — 525 symbols across 32 files (62% cohesion)"
---

# gui +10 dirs

525 symbols | 32 files | 62% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `auth/auth_test.go`
- `cmd/sn/config.go`
- `cmd/sn/config_test.go`
- `cmd/sn/install_test.go`
- `cmd/sn/main.go`
- `external-call::dep:github.com/yuin/goldmark/util`
- `gui/addimage.go`
- `gui/code_test.go`
- `gui/export_test.go`
- `gui/format_test.go`
- `gui/gui.go`
- `gui/help.go`
- `gui/help_test.go`
- `gui/history_test.go`
- `gui/hotkey.go`
- `gui/noteimage.go`
- `gui/noteimage_test.go`
- `gui/settings.go`
- `gui/share.go`
- `gui/version_test.go`
- `gui/viewer.go`
- `handlers/handlers.go`
- `handlers/markdown.go`
- `handlers/markdown_test.go`
- `handlers/web.go`
- `images/image_test.go`
- `replica/fake_test.go`
- `router/router_test.go`
- `scripts/install_instance_test.go`
- `store/storage.go`
- `store/storage_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | template, Fields, append, UserConfigDir, FuncMap, ... |
| `auth/auth_test.go` | v, l, Warningf, format |
| `cmd/sn/config.go` | files, home, err, configFiles, dir, ... |
| `cmd/sn/config_test.go` | got, t, home, want, TestConfigFiles, ... |
| `cmd/sn/install_test.go` | out, args, dir, err, f, ... |
| `cmd/sn/main.go` | paths, p, files, info, pos, ... |
| `external-call::dep:github.com/yuin/goldmark/util` | github.com/yuin/goldmark/util |
| `gui/addimage.go` | verb, why, out, f, why, ... |
| `gui/code_test.go` | codeButtons, ok, o, ui, out, ... |
| `gui/export_test.go` | out, o, ui, out, out, ... |
| `gui/format_test.go` | TestFormatBarShowsItsActionsInEditModeOnly, c, ui, ok, t, ... |
| `gui/gui.go` | projects, projects, ui, projectOptions, extra |
| `gui/help.go` | item, f, super, clipKeys, parts, ... |
| `gui/help_test.go` | pair, s, table, ok, style, ... |
| `gui/history_test.go` | TestAutoLinkAndHistorySitBetweenShareAndRename, buttons, buttons, b, s, ... |
| `gui/hotkey.go` | spec, hotkeyState, String, working, h |
| `gui/noteimage.go` | s, out, i, place, ok, ... |
| `gui/noteimage_test.go` | closure@268, chunk, frame, t, animatedWebP, ... |
| `gui/settings.go` | s, normalizeCode |
| `gui/share.go` | about, tab, body, mark, cancel, ... |
| `gui/version_test.go` | own, TestNoReleaseNoticeForDevOrSameVersion, closure@64, t, setGUIVersion, ... |
| `gui/viewer.go` | objs, inner, o, objs, o, ... |
| `handlers/handlers.go` | withBase, tmplFile, files, files, files, ... |
| `handlers/markdown.go` | BaseInline, Kind, imageLink, noAlt, dest |
| `handlers/markdown_test.go` | found, TestDesktopLinksTheAddressesTheWebAppDoes, md, t, closure@115, ... |
| `handlers/web.go` | postedCode, c |
| `images/image_test.go` | s, out, out, withSegments, segs, ... |
| `replica/fake_test.go` | f, names, err, names, fd, ... |
| `router/router_test.go` | Enqueue, Warningf, format, msg, testLogEntry, ... |
| `scripts/install_instance_test.go` | bodies, raw, err, script, body, ... |
| `store/storage.go` | err, err, l, Page, logs, ... |
| `store/storage_test.go` | closure@207, got, cases, TestGetLogs_Page, batch, ... |

## Connected Communities

- **gui +4 dirs · fyne.io/fyne/v2/test** (30 cross-edges)
- **gui +15 dirs** (27 cross-edges)
- **gui +18 dirs** (20 cross-edges)
- **gui +6 dirs · UI** (18 cross-edges)
- **sn +8 dirs** (12 cross-edges)
- **router +6 dirs** (12 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (10 cross-edges)
- **client +7 dirs** (4 cross-edges)
- **store +8 dirs** (3 cross-edges)
- **gui +2 dirs · markdownRows** (3 cross-edges)
- **offline +3 dirs** (3 cross-edges)
- **. +1 dirs · GetRecords** (2 cross-edges)
- **router +15 dirs** (2 cross-edges)
- **handlers +9 dirs** (2 cross-edges)
- **gui +2 dirs · arrive** (1 cross-edges)
- **. +3 dirs · TestGetLogs_UTCDayBoundaries** (1 cross-edges)
- **sn +4 dirs** (1 cross-edges)
- **gui · TestShareExpiryText** (1 cross-edges)
- **notes +3 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-65")
explore(operation:"context", task:"understand gui +10 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
