# 4. The web app is server-rendered

- **Status:** Accepted (not built yet)
- **Tickets:** #46, #47, #92, #107
- **Update (#92):** the web app moved from `/app` to the root, `/`. Its note pages are at `/note/<id>`, apart from the JSON API's `/notes/<id>`; the health check stays at `/healthz`.
- **Update (#107):** opening a note from the list, a backlink or a [[link]] swaps in only the note pane (with `pushState`), so the page doesn't go blank. Every page is still rendered by the server, and anything else loads in full. The news row (#347) and the alert about reminders that could not be sent (#361) are swapped too, so they stay current.

## Context

The web app at `/app` should work like the desktop app in a browser, on phones too. One person maintains it, next to a Go server, a Go CLI and a Go desktop app.

## Decision

- Pages are **Go templates** served under `/app`, embedded in the binary like the existing `tmpl/` templates. The web handlers call the store directly.
- A little **plain JavaScript** is used only where it is needed: live search, the unsaved-changes check, saving without losing the text, asking before a delete, a restore or a logout (#340), ticking tasks on a note's page (#329), showing times in the reader's time zone (#110), keyboard shortcuts, the editor toolbar, the Copy button on code blocks (#160) and the Settings dialog (#270, #338; an inline script in `<head>` sets the saved theme and style before the page paints), and reminders (#361): turning on notifications, sending the picked time in UTC, saving a repeating reminder's Done box when it is ticked (#363), and the service worker that shows them ([ADR 20](0020-reminders-with-web-push.md)). Setting a reminder needs JavaScript. The one use that is only for fun is Bling (#334), which can be turned off in the app and is always on behind an edit link (#336). There is no build step, no JavaScript framework and no SPA. The live editor (#301) is the largest piece of JavaScript: `live.js` is ours, on top of CodeMirror 6, which is loaded only on an editor page.
- Markdown is rendered **in Go** with goldmark, with raw HTML escaped, so a note can't put scripts into the page.
- No external fonts or scripts. Copied third-party code (GitHub's MIT-licensed `markdown-toolbar-element` and `paste-markdown`, the MIT-licensed CodeMirror 6, and the font Nunito under the SIL Open Font License) lives in the repo. CodeMirror comes as many small packages, so `scripts/build-codemirror.sh` bundles them into one file with npm. That file is committed: only updating CodeMirror needs npm, not building Scribble.

## Consequences

- The web app is part of the Go codebase and its tests, and ships in the same binary.
- The PIN screen works without JavaScript.
- Rich client features, like an offline mode, would be hard to add later. That is accepted ([ADR 6](0006-web-app-is-online-only.md)).
