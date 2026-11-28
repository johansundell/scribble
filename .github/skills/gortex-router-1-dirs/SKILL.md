---
name: gortex-router-1-dirs
description: "Work in the router +1 dirs area — 273 symbols across 13 files (80% cohesion)"
---

# router +1 dirs

273 symbols | 13 files | 80% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `router/web_code_block_browser_test.go`
- `router/web_code_test.go`
- `router/web_history_browser_test.go`
- `router/web_images_browser_test.go`
- `router/web_nav_browser_test.go`
- `router/web_note_link_browser_test.go`
- `router/web_phone_browser_test.go`
- `router/web_share_edit_browser_test.go`
- `router/web_share_test.go`
- `router/web_shared_flag_browser_test.go`
- `router/web_test.go`
- `router/web_totp_setup_browser_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Sleep, Join |
| `router/web_code_block_browser_test.go` | srv, closure@53, wd, ns, closure@35, ... |
| `router/web_code_test.go` | TestWebCodeBrowser, beta, color, alpha, d, ... |
| `router/web_history_browser_test.go` | history, got, acts, wantText, down, ... |
| `router/web_images_browser_test.go` | TestWebImagesBrowser, closure@27, link, closure@101, text, ... |
| `router/web_nav_browser_test.go` | i, bodies, step, wantSamePage, ok, ... |
| `router/web_note_link_browser_test.go` | ns, closure@26, waitFor, closure@100, wd, ... |
| `router/web_phone_browser_test.go` | page, method, wide, checkPhone, err, ... |
| `router/web_share_edit_browser_test.go` | srv, link, share, path, link, ... |
| `router/web_share_test.go` | n, notePath |
| `router/web_shared_flag_browser_test.go` | got, i, title, wd, TestWebSharedFlagBrowser, ... |
| `router/web_test.go` | opts, trustedProxies, a, r, l, ... |
| `router/web_totp_setup_browser_test.go` | wd, d, srv, TestTOTPSetupBrowser, t |

## Entry Points

- `router/web_nav_browser_test.go::TestWebNavBrowser`
- `router/web_share_edit_browser_test.go::TestWebShareEditBrowser`
- `router/web_note_link_browser_test.go::TestWebNoteLinkBrowser`
- `router/web_images_browser_test.go::TestWebImagesBrowser`
- `router/web_history_browser_test.go::TestWebHistoryBrowser`

## Connected Communities

- **router +6 dirs** (74 cross-edges)
- **sn +4 dirs** (12 cross-edges)
- **. +8 dirs · loadSettings** (10 cross-edges)
- **gui +9 dirs** (8 cross-edges)
- **gui +16 dirs** (7 cross-edges)
- **gui +10 dirs** (6 cross-edges)
- **handlers +8 dirs · github.com/gin-gonic/gin** (6 cross-edges)
- **auth +4 dirs** (5 cross-edges)
- **. +8 dirs · Errorf** (3 cross-edges)
- **fmsodata +7 dirs** (2 cross-edges)
- **replica +6 dirs** (2 cross-edges)
- **handlers +8 dirs · noteError** (1 cross-edges)
- **. +3 dirs · readAll** (1 cross-edges)
- **sn +6 dirs** (1 cross-edges)
- **client +8 dirs** (1 cross-edges)
- **. +1 dirs · serveToBrowser** (1 cross-edges)
- **notes +7 dirs** (1 cross-edges)
- **images +2 dirs** (1 cross-edges)
- **gui +1 dirs · SetupTray** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-134")
explore(operation:"context", task:"understand router +1 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"router/web_nav_browser_test.go::TestWebNavBrowser"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
