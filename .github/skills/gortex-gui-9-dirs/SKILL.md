---
name: gortex-gui-9-dirs
description: "Work in the gui +9 dirs area — 249 symbols across 17 files (56% cohesion)"
---

# gui +9 dirs

249 symbols | 17 files | 56% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `cmd/sn/config.go`
- `cmd/sn/install_test.go`
- `external-call::dep:github.com/alecthomas/chroma/v2/lexers`
- `gui/code.go`
- `gui/export_test.go`
- `gui/gui.go`
- `gui/notelink.go`
- `gui/share.go`
- `gui/viewer.go`
- `handlers/handlers.go`
- `images/image_test.go`
- `notes/note.go`
- `notes/note_test.go`
- `replica/fake_test.go`
- `router/router_test.go`
- `store/storage.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | ParseFS, SortFunc, Split, template, RuneCountInString, ... |
| `cmd/sn/config.go` | err, files, err, home, files, ... |
| `cmd/sn/install_test.go` | cmd, args, kv, env, t, ... |
| `external-call::dep:github.com/alecthomas/chroma/v2/lexers` | github.com/alecthomas/chroma/v2/lexers |
| `gui/code.go` | err, line, lines, start, lines, ... |
| `gui/export_test.go` | out, out, AboutTextForTest, o, out, ... |
| `gui/gui.go` | requestContext, projects, projects, projectOptions, extra |
| `gui/notelink.go` | out, n, out, linkTitles |
| `gui/share.go` | show, sh, sh, err, id, ... |
| `gui/viewer.go` | run, align, pos, objs, objs, ... |
| `handlers/handlers.go` | tmplFile, files, files, t, files, ... |
| `images/image_test.go` | segs, out, out, j, withSegments, ... |
| `notes/note.go` | closure@198, doc, body, asWritten, end, ... |
| `notes/note_test.go` | TestAutoLink, t, TestAutoLinkOverlaps, t, t, ... |
| `replica/fake_test.go` | ctx, def, ok, names, names, ... |
| `router/router_test.go` | Infof, v, Enqueue, e, format, ... |
| `store/storage.go` | ctx, err, from, query, query, ... |

## Connected Communities

- **gui +10 dirs** (13 cross-edges)
- **gui +7 dirs** (9 cross-edges)
- **sn +6 dirs** (5 cross-edges)
- **gui +16 dirs** (5 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (4 cross-edges)
- **. +2 dirs · TestStop_DrainsRequestLogs** (3 cross-edges)
- **client +3 dirs · github.com/johansundell/scribbl…** (2 cross-edges)
- **store +2 dirs · CreateNote** (2 cross-edges)
- **notes +7 dirs** (2 cross-edges)
- **gui +4 dirs · int** (2 cross-edges)
- **offline +3 dirs** (2 cross-edges)
- **router +6 dirs** (1 cross-edges)
- **store · sharedNote** (1 cross-edges)
- **gui · textRun** (1 cross-edges)
- **router +1 dirs** (1 cross-edges)
- **. +1 dirs · TestBashCompletionSyntaxAndBeha…** (1 cross-edges)
- **fmsodata +7 dirs** (1 cross-edges)
- **. +3 dirs · cmdImport** (1 cross-edges)
- **. +1 dirs · run** (1 cross-edges)
- **handlers +3 dirs** (1 cross-edges)
- **gui +1 dirs · draw** (1 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (1 cross-edges)
- **notes · TitleOf** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-44")
explore(operation:"context", task:"understand gui +9 dirs", format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
