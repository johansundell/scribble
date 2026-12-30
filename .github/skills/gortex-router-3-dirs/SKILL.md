---
name: gortex-router-3-dirs
description: "Work in the router +3 dirs area — 510 symbols across 25 files (85% cohesion)"
---

# router +3 dirs

510 symbols | 25 files | 85% cohesion

## When to Use

Use this skill when working on files in:
- ``
- `external-call::dep:fyne.io/fyne/v2/driver`
- `gui/hotkey_darwin.go`
- `gui/hotkey_windows.go`
- `gui/hotkey_x11.go`
- `router/news_test.go`
- `router/web_bling_browser_test.go`
- `router/web_code_block_browser_test.go`
- `router/web_code_test.go`
- `router/web_deleted_test.go`
- `router/web_history_browser_test.go`
- `router/web_images_browser_test.go`
- `router/web_live_editor_browser_test.go`
- `router/web_nav_browser_test.go`
- `router/web_note_link_browser_test.go`
- `router/web_note_look_browser_test.go`
- `router/web_phone_browser_test.go`
- `router/web_public_demo_browser_test.go`
- `router/web_share_edit_browser_test.go`
- `router/web_share_test.go`
- `router/web_shared_flag_browser_test.go`
- `router/web_shared_links_browser_test.go`
- `router/web_theme_browser_test.go`
- `router/web_tick_browser_test.go`
- `router/web_totp_setup_browser_test.go`

## Key Files

| File | Symbols |
|------|---------|
| `` | Sleep, Equal, Clone, maps, any |
| `external-call::dep:fyne.io/fyne/v2/driver` | fyne.io/fyne/v2/driver |
| `gui/hotkey_darwin.go` | ctx, r, restoreNativeWindow, ok |
| `gui/hotkey_windows.go` | ok, restoreNativeWindow, r, ok, ctx, ... |
| `gui/hotkey_x11.go` | ctx, r, ok, restoreNativeWindow |
| `router/news_test.go` | board, closure@152, size, TestNewsBrowser, srv, ... |
| `router/web_bling_browser_test.go` | link, TestWebBlingBrowser, atRevision, closure@44, box, ... |
| `router/web_code_block_browser_test.go` | srv, c, t, ns, closure@54, ... |
| `router/web_code_test.go` | code, wd, TestWebCodeBrowser, beta, alpha, ... |
| `router/web_deleted_test.go` | size, closure@140, wd, TestWebDeletedBrowser, title, ... |
| `router/web_history_browser_test.go` | t, d, sel, n, wantText, ... |
| `router/web_images_browser_test.go` | ns, waitRefs, TestWebImagesBrowser, closure@24, closure@50, ... |
| `router/web_live_editor_browser_test.go` | d, s, t, srv, n, ... |
| `router/web_nav_browser_test.go` | t, waitNote, err, n, bodies, ... |
| `router/web_note_link_browser_test.go` | t, closure@27, waitFor, titles, d, ... |
| `router/web_note_look_browser_test.go` | diff, page, styles, got, lookDiff, ... |
| `router/web_phone_browser_test.go` | i, try, body, s, ok, ... |
| `router/web_public_demo_browser_test.go` | wd, err, err, Setup, Client, ... |
| `router/web_share_edit_browser_test.go` | wd, srv, t, closure@65, n, ... |
| `router/web_share_test.go` | n, notePath |
| `router/web_shared_flag_browser_test.go` | wd, n, i, srv, got, ... |
| `router/web_shared_links_browser_test.go` | TestWebSharedLinksBrowser, wd, closure@22, title, size, ... |
| `router/web_theme_browser_test.go` | TestWebThemeBrowser, wantPicked, closure@152, TestWebLogoutAsksBrowser, got, ... |
| `router/web_tick_browser_test.go` | t, closure@35, closure@30, other, long, ... |
| `router/web_totp_setup_browser_test.go` | wd, d, t, srv, TestTOTPSetupBrowser |

## Entry Points

- `router/web_bling_browser_test.go::TestWebBlingBrowser`
- `router/web_tick_browser_test.go::TestWebTickBrowser`
- `router/web_live_editor_browser_test.go::TestWebLiveEditorBrowser`
- `router/web_theme_browser_test.go::TestWebThemeBrowser`
- `router/web_nav_browser_test.go::TestWebNavBrowser`

## Connected Communities

- **router +6 dirs** (123 cross-edges)
- **. +12 dirs** (20 cross-edges)
- **gui +4 dirs · fyne.io/fyne/v2/test** (16 cross-edges)
- **gui +10 dirs** (16 cross-edges)
- **gui +15 dirs** (10 cross-edges)
- **gui +18 dirs** (8 cross-edges)
- **router +15 dirs** (6 cross-edges)
- **auth +1 dirs** (6 cross-edges)
- **. +3 dirs · TestNews** (5 cross-edges)
- **sn +13 dirs** (3 cross-edges)
- **sn +4 dirs** (3 cross-edges)
- **types +1 dirs · TestUsageLog_NonJSONBodiesEncode** (2 cross-edges)
- **. +1 dirs · styleColours** (2 cross-edges)
- **notes +3 dirs** (2 cross-edges)
- **handlers +9 dirs** (2 cross-edges)
- **sn +8 dirs** (2 cross-edges)
- **client +3 dirs** (1 cross-edges)
- **gui +6 dirs · fyne.io/fyne/v2** (1 cross-edges)
- **gui +2 dirs · arrive** (1 cross-edges)
- **replica +4 dirs** (1 cross-edges)
- **. +1 dirs · serveToBrowser** (1 cross-edges)
- **. +1 dirs · webHandlerOptions** (1 cross-edges)
- **fmsodata +4 dirs** (1 cross-edges)

## How to Explore

```
analyze(operation:"communities", id:"community-139")
explore(operation:"context", task:"understand router +3 dirs", format:"gcx")
relations(operation:"usages", target:{symbol:"router/web_bling_browser_test.go::TestWebBlingBrowser"}, format:"gcx")
```

_`format: "gcx"` returns the [GCX1 compact wire format](../../docs/wire-format.md) — round-trippable, ~27% fewer tokens than JSON. Drop it for JSON output; agents using `@gortex/wire` or the Go `github.com/gortexhq/gcx-go` package decode either._
