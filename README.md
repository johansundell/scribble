[![Go](https://github.com/johansundell/scribble/actions/workflows/go.yml/badge.svg)](https://github.com/johansundell/scribble/actions/workflows/go.yml)
# scribble

A small self-hosted notes system in the spirit of Tomboy: plain Markdown notes,
`[[wiki-links]]` between them, a central server, and a command line that can
create and update notes over an HTTP API.

- **Server** (repo root): Go + Gin + SQLite, built on
  [template-service](https://github.com/johansundell/template-service).
  Runs as a system service or in Docker.
- **CLI** (`cmd/sn`): `sn new / show / edit / append / ls / search / ...`
- **Desktop GUI** (`cmd/scribble-gui`): Fyne app to browse, search, view
  (rendered Markdown), edit, create, rename, delete and share notes.
  `[[links]]` and bare web and email addresses are clickable, and each note
  shows the notes that link to it. It keeps a copy of the notes on disk, so it
  starts instantly and keeps working while the server is unreachable.
- **Client library** (`client/`): Go API client shared by the CLI and the GUI.

## Try the demo

A public demo runs at **<https://demo1.sudde.net>**. Open it in a browser
and scan the QR code beside the login form with Google Authenticator or
another authenticator app (on a phone, tap **open it in the app**). Then log
in with the 6-digit code the app shows. Anyone can read and change what is
there, and **every note is reset every night** at 04:00 (Stockholm time), so
don't put anything private in it.

To try `sn` against it ([install it](#quick-start) first), log in with a
code from the same authenticator app:

```sh
sn login https://demo1.sudde.net
```

Then `sn ls`, `sn show "Welcome to the demo"` or `sn history "Work log"`.
For the desktop app, open **File > Settings…** and enter the same URL and a
code from the app.

The sample notes are in [`demo/notes`](demo/notes), and the server's setup
is in [`docs/demo.md`](docs/demo.md) (nginx beside the real site:
[`docs/demo-nginx.md`](docs/demo-nginx.md)).

## Notes model

- A note is Markdown text. Its **title is the first non-empty line**
  (leading `#` ignored), so `# Groceries` and `Groceries` are the same title.
  Titles are unique, ignoring case. For titles, links and search that means
  the case of all letters, not only A–Z: `Öl` and `öl` are the same title
  (but `ß` is not `ss`).
- `[[Another Note]]` links to a note by title, ignoring case. The server stays
  simple: it only stores text, answers backlink queries, and rewrites links
  when you rename.
- `#project` puts a note in a project; a note can be in several. A tag is
  `#` plus an ASCII letter and then letters, digits, `_` or `-`, at the start
  of a line or after whitespace. The title line is never read for tags, and
  names are case-insensitive (stored lowercase), so `#42` and `page#anchor`
  are not projects. Tags live in the text only: no extra tables.
- Every note has a `revision` (for edit-conflict detection) and a `seq` (a
  global change counter, for sync). Deleting leaves a tombstone so synced
  clients learn about it.
- **History** ([ADR 7](docs/adr/0007-note-history.md)): every write keeps a
  full copy of the note's new text as a version, with the reason (create,
  edit, rename, link-rewrite, restore, delete, undelete), in the same
  database, so backups cover it. Versions are kept forever, deleted notes
  included. Edits within 5 minutes of the edit before them replace that
  version instead of adding one, so a burst of saves is one version and the
  text before the burst is kept; the kept revisions therefore have gaps.
  `/notes/:id/versions` lists them, a version can be restored as a new
  revision, and deleted notes can be listed and undeleted.

## Quick start

```sh
# server: it needs an authenticator secret, because the API logs in with
# its codes (keep the two secrets in .env to reuse them)
export WEB_TOTP_SECRET=$(head -c 20 /dev/urandom | base32)
export SESSION_SECRET=$(openssl rand -base64 33)
SETUP_TOKEN=change-me PORT=:8080 SQLITE_PATH=./scribble.db go run .
#   (or: make build && ./scribble-server, or: make docker-run)
# then open http://localhost:8080/totp-setup, enter change-me, and add the
# secret to your authenticator app

# CLI: install the latest sn on Linux or macOS (needs no Go; sudo if
# /usr/local/bin isn't writable), or build it here with make build-cli
curl -fsSL https://raw.githubusercontent.com/johansundell/scribble/master/scripts/install-sn.sh | sh
# (on Windows: see docs/install-sn-windows.md)
sn login http://localhost:8080   # asks for a code from your authenticator app
sn new "Ideas" "first thought"
git log --oneline -5 | sn append "Work log"
sn edit Ideas
sn projects            # every #project; `projects <name>` lists its notes
sn export              # every note as <title>.md in scribble-notes-YYYY-MM-DD.zip
sn import notes.zip    # skips titles that exist; --overwrite replaces them

# GUI: File > Settings… (Ctrl+, / Cmd+,) logs in with the server URL and a
# code from your authenticator app, and saves the login to a .env next to
# the scribble-gui binary. Optional SCRIBBLE_HOTKEY (default Ctrl+Alt+N) and
# SCRIBBLE_SHOW_HOTKEY (default Ctrl+Alt+S) are read from it too, and
# View > Appearance… saves FYNE_THEME and SCRIBBLE_STYLE there; the
# environment wins, but the saved login is used only for the server it is
# for. sn may share that .env (see cmd/sn/README.md): a login
# either one renews is used by the other, also while the app is open. After
# sn logout, an open app stays logged in until it is closed.
make build-gui
./scribble-gui
```

`scribble-gui` registers a system tray icon (**New Note**, **Open Scribble**,
**Quit**) so closing the main window keeps the app resident in the tray, and a
global hotkey (`Ctrl+Alt+N` by default; override with `SCRIBBLE_HOTKEY`, or set
`SCRIBBLE_HOTKEY=none` to disable) that opens or focuses a new-note editor from
anywhere. A second global hotkey (`Ctrl+Alt+S` by default, Ctrl+Option+S on
macOS; override with `SCRIBBLE_SHOW_HOTKEY`, or set it to `none` to disable)
only brings the window forward: it shows it from the tray, restores it if
minimised and focuses it, without opening a note. Both use the same syntax and
are set in `.env` or the environment. If a hotkey can't be used (bad syntax,
taken by another app, or both set to the same keys), the status bar says so
and the app keeps running.

The window has a menu bar (on macOS, the system menu bar; there Ctrl is Cmd):

| Menu | Item | Shortcut |
|------|------|----------|
| File | New note | `Ctrl+N` |
| File | Save | `Ctrl+S` (saves and stays in the editor; the Save button returns to view mode) |
| File | Auto-link | none (see [Auto-link](#web-app); also a toolbar button) |
| File | History… | none (see [History](#web-app); also a toolbar button) |
| File | Rename… | `F2` (when the note list or nothing has focus) |
| File | Delete… | none |
| File | Deleted notes… | none (see [Deleted notes](#web-app)) |
| File | Export notes… / Import notes… | none (a ZIP archive of Markdown files, see [Export and import](#export-and-import)) |
| File | News… | none (sets or removes the news, see [News](#web-app)) |
| File | Quit | `Ctrl+Q` (quits fully, even with a tray, after asking about unsaved changes) |
| Edit | Undo / Redo | `Ctrl+Z` / `Ctrl+Y` (`Cmd+Shift+Z` on macOS) |
| Edit | Cut / Copy / Paste / Select all | `Ctrl+X` / `Ctrl+C` / `Ctrl+V` / `Ctrl+A` |
| Edit | Find (focus the search box) | `Ctrl+F` |
| Edit | Link to note… | `Ctrl+Shift+K` (in edit mode) |
| View | Edit note / View note | `Ctrl+E` |
| View | Appearance… | none (see below) |
| Help | Markdown help | none (the web editor's table of Markdown syntax) |
| Help | Keyboard shortcuts | `F1` (also while typing in the editor or the search box); lists these shortcuts and the two global hotkeys, and whether those work |
| Help | Full help | none (opens the server's `/help` page in the browser) |
| Help | About Scribble | none |
| (editor) | Bold / Italic / Link | `Ctrl+B` / `Ctrl+I` / `Ctrl+K` |

**View > Appearance…** picks System, Light or Dark, and one of the web app's
15 styles (see [Appearance](#web-app)). A click applies at once and is saved
in the `.env` next to the program: `FYNE_THEME` is `light`, `dark` or empty
for the system's, and `SCRIBBLE_STYLE` is the style's ID, such as `rose`. If
the environment sets one of them, it wins and can't be changed in the dialog.
Code and the Markdown editor keep their font in every style. (#280)

In edit mode a GitHub-style formatting toolbar sits above the editor:
heading, bold, italic, quote, code block, link, link to note, image, and
bulleted, numbered and task lists, with GitHub's Octicons. Lists continue on
Enter (Enter on an empty item ends the list, Shift+Enter is a plain
newline), a URL pasted over selected text makes a link, and cells pasted
from a spreadsheet make a table. The rules are the web editor's, and one
`Ctrl+Z` undoes one formatting change.

`scribble-gui` keeps its copy of the notes in the user config directory
(`scribble/<host>-<hash of the server URL>.json`) and syncs every 30 seconds through
`/changes?since=N`, so only what changed is downloaded. While the server is
unreachable you can still browse, search and edit: saves are queued on disk
and sent when it is back. If the server refuses a queued edit (someone else
changed the note meanwhile), opening the note brings the edit back into the
editor. Renaming, deleting and undeleting need the server. The status bar shows real-time
connection status (Connected with a green dot, or Offline with a red dot);
clicking it retries the connection immediately.

The GUI is built with [Fyne](https://fyne.io), so it needs CGO and a C
compiler. On Linux it also needs the GL, X11, Wayland and xkbcommon
development headers (Debian/Ubuntu: `libgl1-mesa-dev xorg-dev libwayland-dev
libxkbcommon-dev`).

[Releases](https://github.com/johansundell/scribble/releases) have prebuilt
desktop apps for **Windows** and **macOS** only. Linux releases hold the
server and the `sn` CLI; on Linux, build the GUI from source with
`make build-gui`.

- **Windows:** `scribble-gui.exe` is in `scribble_<tag>_windows_amd64.tar.gz`.
  `make compile` / `make dist` cross-compiles it in Docker via
  [fyne-cross](https://github.com/fyne-io/fyne-cross) (`make deps` installs
  it), then gives the exe every icon size with `cmd/winicon`.
- **macOS:** `scribble-gui.app` is in
  `scribble-gui_<tag>_darwin_<arm64|amd64>.tar.gz`. The "Release macOS GUI"
  workflow (`.github/workflows/release-macos-gui.yml`) builds it on GitHub's
  Mac runners when a release is published and uploads it to the release. The
  app is not signed, so the first time, open it with right-click → **Open**
  (or run `xattr -dr com.apple.quarantine scribble-gui.app`). A `.env` for
  it goes in `scribble-gui.app/Contents/MacOS/`, next to the binary.

These apps update themselves (#370). When the server runs a newer release,
"Scribble vX.Y.Z is available · Update and restart" is in the status bar and
in Help → About. One click downloads that release from GitHub, checks its
SHA-512, replaces the app and starts it again. The login and edits not yet
sent are kept. Nothing is updated without a click.

- The first version with this must be installed by hand, as above. So must
  every update of an app built from source, which only links to the release.
- The app's folder must be writable. If it isn't, the app says so.
- The macOS app is ready some minutes after a release is published. Until
  then, updating says to try again.
- The version before stays beside the app as `scribble-gui.exe.old` or
  `scribble-gui.app.old` until the new one has run for some seconds. If it
  can't be removed then, the next start tries again.

You can also cross-compile for Windows directly from Linux with MinGW:

```sh
GOOS=windows CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc \
  go build -ldflags "-H=windowsgui" -o scribble-gui.exe ./cmd/scribble-gui
```

See `docs/service-template.md` for all server settings (`WEB_TOTP_SECRET`,
`SETUP_TOKEN`, `PORT`, `SQLITE_PATH`, ...), installing as a system service,
and Docker. `docs/install-vps.md` installs the server on a new VPS behind
nginx, with the web app, the authenticator login and `TRUSTED_PROXIES` set
up.
`docs/deploy-vps.md` then sets up automatic deploys: each published
release is installed by `scripts/deploy.sh` in every instance on the VPS. An
instance whose `/healthz` does not answer is rolled back.
`docs/install-instance.md` adds an instance for another person on the same
VPS.

## API

All note endpoints need `Authorization: Bearer <token>` with an OAuth2
access token (see [API login](#api-login)). Since v4.0.0 the static
`AUTH_TOKEN` is no longer accepted (see
[Upgrading to v4.0.0](#upgrading-to-v400)). They are
deliberately **not** request-logged (the template's request log stores full
bodies, which would copy every note into it). Errors are plain-text status
text, like the rest of the service.

`GET /healthz` needs no token. It reports the version, the
API level (`"api"`), the database schema version (`"schema"`, the number of
migrations the database has run) and the storage status, as JSON when the
request sends `Accept: application/json`, and answers **503** when the
storage does not respond.

### API level and old clients

Every response carries `X-Version` (the release, such as `v0.0.12`) and
`X-Scribble-API` (the API level, an integer; 10 since image upload over the API,
#279). The policy
([ADR 8](docs/adr/0008-api-level-and-minimum-client-level.md)):

- **The API only grows.** Adding endpoints or fields raises the API level by
  one. There are no versioned paths.
- **A breaking change raises the minimum client level.** Renaming or
  removing an endpoint or field, or changing what one means, raises `minClientAPI` in
  `router/apilevel.go` to the new API level.

Clients say who they are in `X-Scribble-Client: <name>/<api level>
<version>`, such as `cli/1 v0.0.12` or `gui/1 v0.0.12`. A request without
it counts as level 1, which covers clients released before the header.
A client below the minimum gets **426 Upgrade Required** from the note
endpoints, `/changes` and `/projects`, with this plain-text body:

```
This Scribble client is too old for this server. Download the latest release: https://github.com/johansundell/scribble/releases/latest
```

Old clients print it as it is. The server logs each refusal as a warning
with the client string and IP, at most once per client string per hour.
`/healthz`, the web app and `/assets` are never refused.

The CLI then exits with an upgrade message. The desktop app shows the
message with **Update and restart**, sets its indicator to "Update needed",
stops syncing and goes read-only; edits still queued on this computer
stay there for a newer version to send. When the server runs a newer
release than the app, the app shows "Scribble vX.Y.Z is available", also
with **Update and restart**, in the status bar and in Help → About;
`sn version` says "update available". A desktop app that can't update
itself, such as one built from source, links to the release page instead.

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/notes` | list, pinned notes first, then newest first. `?q=` searches title and body; `?project=` keeps notes tagged `#project` (combinable with `?q=`); `?title=` is an exact lookup returning `[]` or one note |
| GET | `/projects` | the `#project` names in use, lowercase and sorted |
| POST | `/notes` | `{"body": "# Title\n..."}` -> 201. **409** if the title exists |
| GET | `/notes/:id` | one note |
| PUT | `/notes/:id` | `{"body": "...", "base_revision": 3}` -> **412** if the note changed since that revision (omit or 0 to overwrite). **409** if the new title is taken |
| DELETE | `/notes/:id` | 204; leaves a tombstone |
| GET | `/notes/:id/backlinks` | notes containing `[[Title]]` for this note |
| POST | `/notes/:id/rename` | `{"title": "New"}`; rewrites `[[links]]` in other notes in one transaction |
| POST | `/notes/:id/pin` | `{"pinned": true}` pins the note, `false` unpins it, and no body toggles; returns the note, with `"pinned": true` while pinned. Takes a new seq, so it reaches `/changes`, but keeps the revision, `updated_at` and history |
| POST | `/notes/:id/autolink` | `{"base_revision": 3}` (**412** as for `PUT`); turns bare mentions of other notes' titles in the note into `[[links]]` and returns `{"note": {…}, "linked": 2}`. The new version's `reason` is `autolink`; with `"linked": 0` nothing is saved (#240, API level 9) |
| GET | `/notes/:id/share` | the note's live [share link](#web-app): `{"token": "…", "url": "https://…/s/<token>", "expires_at": "…"}` (`expires_at` left out for never), and its [edit link](#web-app) as `edit_url` and `edit_expires_at` (#195); empty `token`, `url` and `edit_url` while the note has no such link, the link has expired, or the web app is off |
| POST | `/notes/:id/share` | body (optional) `{"ttl": "1h"\|"1d"\|"7d"\|"30d"\|"never", "style": "rose"}`; shares the note with a view link that expires after `ttl` (left out: never, #157, API level 8) and whose page is in `style`, a style's ID (left out: the default, #323, API level 12), keeping a live link's token and style, and returns both links as for `GET`. **400** for another `ttl` or `style`; **501** while the web app is off (`WEB_TOTP_SECRET` unset), since it serves the links |
| DELETE | `/notes/:id/share` | 204; revokes the view link, which answers 404 at once; the edit link stays |
| POST | `/notes/:id/share/edit` | as `POST /notes/:id/share`, for the [edit link](#web-app) (#157, API level 8) |
| DELETE | `/notes/:id/share/edit` | 204; revokes the edit link; the view link stays |
| GET | `/changes?since=N` | everything changed after seq N (deleted ones flagged) plus `latest_seq` to use next time, and `database_id`, which changes when the database is replaced (#167). `shared` lists every note with a working share link, whatever N is: `{"id": 1, "view": true, "view_expires_at": "…", "edit": true, "edit_expires_at": "…"}`, each field left out when it doesn't apply (no expiry: never), and never the links themselves; empty while the web app is off (#282, API level 11) |
| GET | `/notes/:id/versions` | the note's kept versions, newest first, without bodies: `revision, title, reason, deleted, created_at, updated_at`. Works for deleted notes too |
| GET | `/notes/:id/versions/:rev` | one version with its `body`. **404** if that revision wasn't kept |
| POST | `/notes/:id/versions/:rev/restore` | optional `{"base_revision": 3}` (**412** as for `PUT`); sets the note's text to that version as a new revision and returns the note. **409** if the old title now belongs to another note, or if the note is deleted (undelete it first) |
| GET | `/notes/deleted` | deleted notes, most recently deleted first: `id, title, deleted_at` |
| POST | `/notes/:id/undelete` | brings a deleted note back with its last text and returns it. If a live note has its title `X`, it comes back as `X (revived)`, or `X (revived 2)` and so on. **404** if the id isn't a deleted note |
| GET | `/export` | every live note as a ZIP archive (`application/zip`, `scribble-notes-YYYY-MM-DD.zip`); see [Export and import](#export-and-import) |
| POST | `/import` | `multipart/form-data` with the archive as `file` and optional `overwrite=true`; returns `{"imported": 2, "skipped": 1}`. **400** if it isn't a ZIP archive, a note in it is over 4 MB or an image in it is refused (see [Images](#images)), **413** over 512 MB |
| POST | `/images` | stores an [image](#images) for a note: `multipart/form-data` with the image as `file`; returns `{"url": "/images/<sha256>.<ext>"}`. **415** if it isn't PNG, JPEG, GIF or WebP, **413** over 10 MB, **400** without a file, each with `{"error": "…"}`, as the editors' uploads below, instead of plain text (#279, API level 10). The web app serves the image |
| GET | `/news` | the [news](#web-app) (#347, API level 13): `{"text": "Pizza on Friday", "name": "Johan", "time": "…"}`, with `name` left out when it isn't known; **204** when there is none, or it was posted 5 days ago or more. All three answer **501** while `NEWS_FILE` is set but empty, and on a public demo |
| PUT | `/news` | `{"text": "…"}` replaces the news, on every instance that shares it, and returns it; the server sets the name (`NEWS_NAME`) and the time. **400** unless it is one line of plain text of at most 200 characters |
| DELETE | `/news` | 204; removes the news |

The web app adds these, which are 404 while it is off (#201, see
[Images](#images)):

| Method | Path | Notes |
| --- | --- | --- |
| GET | `/images/<sha256>.<ext>` | an image, with no login. Sent with `Cache-Control: public, max-age=31536000, immutable`, `X-Content-Type-Options: nosniff`, `X-Robots-Tag: noindex` and `Content-Security-Policy: sandbox`. **404** if unknown, or if the extension isn't the image's type |
| POST | `/app/images` | the web app's upload, with its session: `multipart/form-data` with the image as `file`; returns `{"url": "/images/<sha256>.<ext>"}`. **415** if it isn't PNG, JPEG, GIF or WebP, **413** over 10 MB, each with `{"error": "…"}` |
| POST | `/e/<token>/images` | the same through an edit link, with no session; **404** once the link is revoked or expired |

The server keeps the notes, request logs and API login tokens in SQLite. To
keep the notes in FileMaker too, use the
[FileMaker replica](#filemaker-replica).

## Web app

The server can also serve a web app at its root, `/`, for a browser or a
phone. It logs in with a 6-digit code from an authenticator app (TOTP,
RFC 6238: Google Authenticator, Aegis, 1Password and others)
([ADR 13](docs/adr/0013-web-totp-authenticator-login.md)). Its note
pages are at `/note/<id>`, apart from the JSON API at `/notes/<id>`. With the
web app off, `/` redirects to `/healthz`.

It is off until `WEB_TOTP_SECRET` is set. Since v4.0.0 the server does not
start without it, because the API logs in with the same codes. Add to the
server's `.env`:

```sh
WEB_TOTP_SECRET=<the output of: head -c 20 /dev/urandom | base32>
SESSION_SECRET=<the output of: openssl rand -base64 33>
TRUSTED_PROXIES=127.0.0.1   # behind nginx on the same host
```

The server refuses to start if `WEB_TOTP_SECRET` isn't base32 of at least
16 bytes (26 characters), or if `SESSION_SECRET` is missing, shorter than 32
characters or the same as `SETUP_TOKEN`. `WEB_PIN`, which this replaced, is
ignored.
See `docs/service-template.md` for `WEB_SESSION_TIMEOUT` and
`COOKIE_SECURE`. For a whole new server, follow
[`docs/install-vps.md`](docs/install-vps.md).

To add the server to an authenticator app, open **Set up authenticator**
under the login form (`/totp-setup`) and enter `SETUP_TOKEN`. The page shows
a QR code to scan, a link that opens the app on a phone, and the secret as
text with a Copy button. Test a code from the app there before logging in.
`/totp-setup?token=<SETUP_TOKEN>` opens it directly. Wrong tokens count
towards the per-address limit below. `SETUP_TOKEN` opens this page and
nothing else. If it is not set, the server makes a random one at each start
and logs it. `AUTH_TOKEN` is its deprecated old name: the server uses it when
`SETUP_TOKEN` is not set, and logs a warning.

`WEB_LOGIN_HINT` is a line of plain text under the login code field, such
as how to log in to a demo server (#168). `WEB_SETUP_HINT` is the same
under the heading of `/totp-setup` (#220). Both are escaped, never read
as HTML or Markdown. Unset, they show a built-in text; set but empty (or only
spaces), they hide the line:

| Variable | Default text |
|----------|--------------|
| `WEB_LOGIN_HINT` | Open your authenticator app and enter the 6-digit code for Scribble. |
| `WEB_SETUP_HINT` | Keep the secret private: anyone who has it can log in. |

```sh
WEB_LOGIN_HINT="Demo: scan the QR code with your authenticator app. Notes are reset every night."
# Empty: no hint on the setup page.
WEB_SETUP_HINT=
```

`PUBLIC_DEMO=true` is for a public demo only (#175). The login screen then
shows the secret itself, as on the setup page, beside the code field (below
it on a phone), and has no link to `/totp-setup`. Wrong codes never lock web
login for everyone, so one visitor can't lock out the rest; the per-address
limit stays. Never set it on a server with notes of your own.

- **Codes also log in the apps.** The CLI and the desktop app trade a code
  for OAuth2 tokens (see [API login](#api-login)); the note endpoints never
  accept a code itself. Whoever has the authenticator can read and change
  every note.
- **Codes** change every 30 seconds. The server also takes the code before
  and after the current one, for a phone whose clock is a little off. A code
  logs in once: the same code, or an older one, is refused after a login.
- **Sessions** end after 7 days without use (`WEB_SESSION_TIMEOUT`). Each
  use renews the session, at most once an hour, so a web app used at least
  once a week stays logged in
  ([ADR 18](docs/adr/0018-web-sessions-roll-on-use.md)). Logging out ends
  the session on that device only. Changing `SESSION_SECRET` ends every
  session.
- **Per-address limit:** after 5 wrong codes (or setup tokens) from one
  address within 15 minutes, that address gets 429, without the code being
  checked, until 15 minutes after its first wrong one.
- **Login Alert and lockout:** after 20 wrong codes within 24 hours from any
  addresses, the service logs a warning, every logged-in page shows "N wrong
  login codes since …", and web login is locked for everyone with 429.
  Sessions that already exist keep working. The lock lifts after 24 hours or
  when the service restarts; the alert stays until the restart. With
  `PUBLIC_DEMO=true` there is no alert and no lock.
- **Behind nginx**, set `TRUSTED_PROXIES=127.0.0.1` so the per-address limit
  sees the visitor's address from `X-Forwarded-For`. Without it, every
  visitor shares nginx's address. The header is believed only from the listed
  proxies, so nobody else can pick their own address.
- Web pages are never request-logged and are sent with
  `Cache-Control: no-store`.
- **The editor** is live: headings, bold, lists, links and so on look
  formatted as you type, and the Markdown marks are hidden unless the cursor
  is on them. A click on a task's box ticks it. The note is still plain
  Markdown, and opening it never changes its text. **⚙️ Settings** at the top
  of the page switches between this editor, **Gen Z**, and the plain one,
  **OG**, which shows the Markdown as text; the choice is saved in the
  browser. The live editor is
  [CodeMirror 6](https://codemirror.net/) (MIT), vendored in
  `assets/js/vendor/codemirror/` and updated with
  `scripts/build-codemirror.sh`. (#301)
- **Both editors** are GitHub-style: a formatting toolbar, Write / Preview
  tabs, `Ctrl+B` / `Ctrl+I` / `Ctrl+K` (Cmd on macOS) for bold, italic and
  link, `Ctrl+Shift+P` to switch tabs, lists that continue on Enter, and
  smart paste (a URL over selected text makes a link, spreadsheet cells make
  a table). "Link to note" on the toolbar, or `Ctrl+Shift+K`, searches the
  other notes (starting from any selected text) and puts a `[[link]]` to the
  chosen one in place of the selection; `Ctrl+Z` takes it out again.
  Preview renders the text the way the saved note shows. Without
  JavaScript it is a plain textarea, and saving still works. The toolbar and
  paste come from GitHub's `markdown-toolbar-element` and `paste-markdown`
  (MIT), vendored in `assets/js/vendor/`. **Markdown help** under the
  editor's buttons opens a short table of the syntax, with `[[links]]` and
  `#project` tags in the logged-in editor. (#197) The same table shows in
  the note pane while no note is open. **`/help`** (no login needed) is the
  full guide, with each example rendered, and lists every language a code
  block can be highlighted in, read from the built-in Chroma. Both link to
  it. (#229)
- **Keyboard shortcuts** follow the desktop menu bar where browsers allow (on
  macOS, Ctrl is Cmd). Single keys work only when the focus isn't in a text
  field, so typing `n` or `/` into a note just types it. New, leaving the
  editor and Rename ask about unsaved changes first. `?`, or "Keyboard
  shortcuts" at the bottom of the page, lists them:

  | Web | Desktop | Action |
  |---|---|---|
  | `Ctrl+S` | `Ctrl+S` | Save and stay in the editor (not the browser's "Save page") |
  | `Ctrl+E` | `Ctrl+E` | Edit or view the open note |
  | `Alt+N`, or `n` | `Ctrl+N` | New note (browsers keep `Ctrl+N` for a new window) |
  | `/` | `Ctrl+F` | Focus the search box (`Ctrl+F` stays the browser's find) |
  | `F2` | `F2` | Rename the open note |
  | `Ctrl+B` / `Ctrl+I` / `Ctrl+K` | | Bold / italic / link, in the editor |
  | `Ctrl+Shift+P` | | Switch Write / Preview, in the editor |
  | `Ctrl+Shift+K` | `Ctrl+Shift+K` | Link to another note, in the editor |
  | `Alt+T`, or `t` | | Switch theme: system, light, dark |
  | `?` | | Show the shortcuts |
  | `Esc` | | Close the shortcuts, or leave the search box |
- **Appearance:** the Settings dialog, opened with **⚙️ Settings** at the top
  of the app and the login page (only ⚙️ on phones), picks System, Light or
  Dark, and one of 15 styles. A style sets the colours, the font and
  the corner roundness, and works in light and dark. `t` or `Alt+T` cycles
  system, light and dark. Both choices are saved in the browser, not on the
  server, and `/help` follows them; a share link's pages keep the style it was made
  in (#323). The styles are in `assets/css/styles.css`, and their names in
  `styles/styles.go`; the desktop app has the same ones, with their colours in
  `gui/palette.go`. The rounded font is Nunito (SIL Open Font
  License), kept in `assets/fonts/nunito/` and fetched only by the styles
  that use it. The styles need a browser from May 2024 or later (CSS
  `light-dark()`). (#87, #270, #338)
- **On a phone** (below 700 px wide, or a short touch screen: a phone in
  landscape) the app shows one screen at a time: the
  list, or the open note with "← Notes" to go back (the search and project
  filter stay). New and Edit are at the top; History, Pin note, Auto-link, Share,
  Rename and Delete are under **⋯**. In the editor, Save, Done and Cancel sit in a bar
  at the bottom, above the on-screen keyboard. The keyboard shortcuts are simply not used on touch
  screens.
- **News:** one line under the logo, such as `Pizza on Friday · Johan, 30 Dec`,
  the same on every instance on the server. Set it with `sn news`. It shows on
  logged-in pages only, for 5 days after it was posted. Add `NEWS_NAME` to `.env` to show who posted it
  ([setup](docs/install-instance.md#news)). (#347, #351)
  The desktop app shows the same row at the top of its window, and sets it in
  File → News…, with an emoji picker. It has the emoji that the app draws
  correctly, and shows `�` for others in news from elsewhere. (#377)
- **Share links:** Share on a note creates a public, read-only link
  (`/s/<token>`, 128 random bits) and shows it with a Copy link button and a
  QR code, drawn on the server as inline SVG (`rsc.io/qr`), so a phone can
  open the note without logging in. Anyone with the link can read the note, and
  nothing else: no list, search or editing, and its `[[links]]` and
  `#project` tags lead to the login screen. Stop sharing clears the token, and
  the old link answers 404 at once; sharing again makes a new one. Notes are
  private until shared. The page is sent with `Referrer-Policy: no-referrer`,
  so the link doesn't leak to sites the note links to. Share links are part
  of the web app: with `WEB_TOTP_SECRET` unset they answer 404. Deleting a note
  revokes its link. (#83) A link can expire in 1 hour, 1 day, 7 days or 30
  days, or never (the default); the pane and the public page show when, and
  an expired link answers 410. (#145) The page is in the style you use when
  you make the link, light or dark as the reader's system is. To change the
  style, stop sharing and share again. (#323) The desktop app
  has the same in its **Share** button and File → Share note…: Create
  public link, Copy link, a QR code and Revoke link. (#142) Against a
  server at API level 8 its dialog has a **View link** tab and an **Edit
  link** tab, each with an expiry picker, and a tab's label is marked ●
  while its link is live. (#157) From the command line, `sn share` prints,
  makes and stops both links. (#355) Both note lists mark a note with a working
  view link 🔗 and one with a working edit link ✏️. (#208, #282)
- **Shared links page:** **Shared links** above the note list opens `/shared`,
  which lists every working view link and edit link, whatever the filter: the
  note, when the link expires, Copy link, and Stop sharing, which asks first
  and stops only that link. (#324)
- **Deleted notes page:** **Deleted notes** above the note list opens
  `/deleted`, which lists every deleted note, most recently deleted first,
  whatever the filter. **Undelete** brings the note back and opens it, by the
  same rules as `sn undelete`: if a live note has its title `X`, it comes back
  as `X (revived)`. (#344) The desktop app has the same in File → Deleted
  notes…, while the server is reachable and the open note has no unsaved
  text. (#346)
- **Edit links:** the Share pane has a second section, **Edit link**, with
  its own expiry (1 day by default; #157), Copy link, QR code and Stop sharing edit link. Anyone with an edit link
  (`/e/<token>`) can, without logging in, read the note, edit it in the web
  editor (with its Markdown toolbar, Preview and Markdown help, but no Link
  to note; #197),
  and see the versions made since the link was made. They can't
  change the title line (renaming would break `[[links]]` to the note),
  restore, rename, delete, pin or share. Each save is its own version
  (ticks are merged),
  labelled "Edited via link" in the history. The two links are independent;
  deleting the note clears both. (#195, ADR 15)
- **Ticking tasks:** click a task's box on the note page, or on an edit
  link's page, to tick or untick it. It is saved at once, without a reload,
  and only the `[ ]` in the Markdown changes. If the note was changed
  elsewhere since the page was loaded, nothing is saved and the latest version
  shows. Ticks within 5 minutes become one version in the history, also
  through an edit link. A task on the title line can't be ticked, and boxes
  are read-only on view links and in History, Preview and Help. It needs
  JavaScript. (#329)
- **Bling:** a small burst comes out of a task's box when you tick it, on the
  note page and in the live editor. It is on by default; **⚙️ Settings**
  turns it off, and the choice is saved in the browser. On an edit link's
  pages it is always on. It never shows when the system asks for reduced
  motion. (#334, #336)
- **Images:** see [Images](#images).
- **Pinned notes:** **Pin note** on a note (under **⋯** on phones) keeps it
  at the top of the list, marked 📌; **Unpin note** lets it sort by date
  again. Pinning isn't an edit, so it doesn't change the note's revision or
  history. The desktop app has File → Pin note and the same item on a right
  click in its note list, and `sn pin` / `sn unpin` do it from the command
  line. (#140)
- **Auto-link:** **Auto-link** on a note (under **⋯** on phones) turns bare
  mentions of other notes' titles into `[[links]]` (`notes.AutoLink`, as
  `sn autolink` does) and saves straight away, as a version labelled
  "Auto-linked"; History is the undo. The page then says "Linked N
  mention(s)." or "No mentions to link.", and with none nothing is saved.
  If the note changed since the page was loaded, nothing is linked. Edit
  links don't get it. (#239) The desktop app has the same in its
  **Auto-link** button and File → Auto-link, with the result in the status
  line. It needs the server, and a note without unsaved or unsent changes.
  If the note changed elsewhere, nothing is linked and the latest version
  opens. Undo it with History, as in the web app. (#241)
- **History:** a note shows its revision and how many changes its history
  keeps ("Revision 4 (3 edits)"), and **History (r4)** opens the note's
  kept versions ([ADR 7](docs/adr/0007-note-history.md)), newest first, each
  with what changed it: Created, Edited, Renamed, Links updated, Restored,
  Auto-linked or Sync conflict. It opens on the version before the current one, rendered as
  Markdown; `?rev=<n>` picks another. **Restore this version** makes it the
  note's text again, as a new revision, after a confirm() (without
  JavaScript it restores straight away), and is refused if the note changed
  since the page was loaded. (#110) The desktop app has the same in its
  **History** button and File → History…: a dialog with the versions on the
  left and the selected one on the right, where `[[links]]` and `#project`
  tags do nothing. It needs the server, and a note without unsaved or unsent
  changes. If the note changed elsewhere, nothing is restored and the list
  is loaded again. (#277) Above an open note it shows the revision and when
  it was updated ("Revision 7 · Updated Dec 24, 14:30"), and says so when
  changes are waiting to be sent. That comes from the offline copy, so it
  works offline too, and leaves out the number of edits. (#283)
- **Reminders:** **Remind me** on a note's page (on a phone, under **More**)
  sends a notification to your phone at the time you pick: in 1 hour, this
  evening, tomorrow morning, or any date and time. Tapping it opens the note.
  A note can have several, and has a ⏰ in the list while it has one. They go
  to every device with notifications on, also while Scribble is closed. If no
  device can get one, Scribble keeps it, says so at the top of every page, and
  sends it once a device can. The notification has the note's title, never its
  text. Not on a public demo. (#361,
  [ADR 20](docs/adr/0020-reminders-with-web-push.md))

  **Repeat** makes a reminder come back every day, week, 2 weeks, month or
  year until you remove it. The first time sets the weekday, the day of the
  month and the time of day, on the clock where you set it, also when summer
  time starts or ends. In a month without that day it comes on the last one.
  If several were missed, only the latest is sent. A repeating reminder has a
  **Done** box at the top of the note and in the pane: ticking it saves when
  you did it ("Last done 28 Dec, 09:14"), and it clears when the reminder
  next comes. Unticking it takes back a mistaken tap. (#363)

  To set up an Android phone, with Chrome:
  1. Open Scribble over HTTPS and log in. Add it to the home screen (below)
     if you want reminders to open there; a normal Chrome tab works too.
  2. Open a note, tap **More** → **Remind me** → **Turn on notifications**,
     and allow them. The same switch is in **Settings**, for each device.
  3. On a Samsung phone, if reminders come late, add Chrome to **Never
     sleeping apps** in the phone's battery settings.

  Logging out turns notifications off on that device.
- **Add to Home Screen:** in Safari on iPhone, Share → *Add to Home Screen*;
  in Chrome on Android, ⋮ → *Add to Home screen* (or *Install app*). The
  Scribble icon then opens the web app without the browser bars. The app is
  online only ([ADR 6](docs/adr/0006-web-app-is-online-only.md)): it needs a
  connection to the server, and opened without one it shows the browser's
  offline page. Every app icon (web, `scribble-gui` and the Windows `.ico`)
  is rendered from `assets/img/icon.svg` with `make icons` (librsvg and
  ImageMagick).

Why it works this way: [ADR 4](docs/adr/0004-web-app-is-server-rendered.md)
and [ADR 5](docs/adr/0005-web-pin-login-and-shared-api-token.md).

## Images

The web editor adds images to a note (#201,
[ADR 16](docs/adr/0016-images-live-in-the-database.md)): with the **Image**
button in its toolbar, by dropping a file on the text, or by pasting one,
such as a screenshot. Each works behind an edit link too. While the image
uploads, `![Uploading <name>…]()` holds its place at the cursor; then it
becomes `![<file name>](/images/<sha256>.<ext>)`. If the upload fails, the
placeholder goes and the editor says why.

- PNG, JPEG, GIF and WebP up to 10 MB. The type is read from the file's
  bytes, not its name; SVG and anything else is refused. A JPEG loses its
  EXIF and XMP data, such as where the photo was taken, before it is stored.
- Each image is stored once in the SQLite database (table `images`), under
  the SHA-256 of its bytes, so backups hold it. Nothing deletes images.
- **Anyone with an image's URL can open it,** without logging in: the hash
  can't be guessed, which is what keeps it private. So an image in a shared
  note stays reachable for whoever saw it after the link is revoked.
- Notes may show images from `http(s)` URLs and from `/images/`; any other
  source is shown as its text. Images are never wider than the note.
- **The desktop app** shows the images in its notes and their history (#278).
  A click on one opens it in the browser, or follows the link the note puts
  around it. In a table cell it is a link with the alt text, and in a task
  item it shows below the item. Uploaded images
  you have looked at or added are kept on the computer, up to 500 MB in the user's
  cache folder (`scribble/images`), so they show offline too. SVG and
  animated WebP, images over 10 MB or 50 megapixels, and any that can't be
  loaded show their alt text.
- **Adding them in the desktop app** (#279) works while editing: with the
  **Image** button in the toolbar, by dropping files anywhere on the window,
  or by pasting copied files or a picture, such as a screenshot. They go in
  at the text cursor, several on a line each. A paste takes copied files if
  one is an image, else text, else a picture. A dialog shows the progress
  and can cancel it. An image that can't be added is named in the status
  line with the reason; it needs the server, so nothing is queued while
  offline.
- `sn`, offline copies and the FileMaker replica show the `![…](/images/…)`
  text as it is.

## Export and import

Every note can be exported to a ZIP archive and imported from one (#117),
with `sn export [file.zip]` and `sn import [--overwrite]
<path...>`, File → Export notes… / Import notes… in the desktop app, or
Export notes / Import notes at the bottom of the web app (the import opens a
dialog with a file picker and the overwrite box). All of them go through
the server's `GET /export` and `POST /import`; the web app uses
`/export-notes` and `/import-notes` with its session.

- **The archive** has one `<title>.md` per note holding its Markdown
  as it is. In file names, `/ \ : * ? " < > |` become `_`, and titles that
  make the same name (ignoring case) get `-2`, `-3`, ...; the oldest note
  keeps the plain name. Every [image](#images) is in `images/<sha256>.<ext>`.
  The default name is `scribble-notes-YYYY-MM-DD.zip`.
- **Images** in an `images` folder whose names are `<sha256>.<ext>` are
  checked as an upload is, and must have the name their bytes give them;
  one that doesn't fails the import before any note is added. Other files
  there are ignored. Up to 10 MB per image, and 512 MB per archive.
- **Importing** reads every `.md` and `.txt` file as Markdown and every
  `.note` file as Tomboy XML, in any folder of the archive; other files are
  ignored. A text file that doesn't start with a heading gets its file name
  as a `# Title` line, unless it is an export of a note whose title line has
  no `#`.
- **Notes that exist** (same title, ignoring case) are skipped, and counted
  ("imported 3 notes, skipped 1"). With overwrite they get the archive's
  text as a new revision, so the old text stays in their history; one that
  already has that text counts as skipped.
- `sn import` also takes Tomboy `.note` files and directories, as
  before; `--overwrite` works for them too.

## Backups

`scribble-server backup` takes a consistent snapshot of the database while the service keeps running, checks it with `PRAGMA integrity_check` and stores it gzipped as `scribble_<timestamp>.db.gz`. The timestamp is UTC, for example `scribble_20261019T030000Z.db.gz`. It then deletes archives older than the retention, but always keeps the newest one. It prints the new archive's path, and lists deleted archives on stderr.

```bash
./scribble-server backup                               # SQLITE_PATH, BACKUP_DIR and RETENTION_DAYS from .env
./scribble-server backup -dir /srv/backups -retention-days 14
make backup ARGS="-dir /srv/backups"                   # builds first, then runs ./scribble-server backup
```

| Flag | Variable | Default |
|---|---|---|
| `-db` | `SQLITE_PATH` | the service's database |
| `-dir` | `BACKUP_DIR` | `backups` beside the database |
| `-retention-days` | `RETENTION_DAYS` | `7` |

If the backup fails, nothing is deleted. If the retention value is wrong, the backup is still stored, nothing is deleted, and the command exits 1.

Backups in the same folder as the database don't survive a lost disk or server. Copy them somewhere else as well, for example [to S3](docs/deploy-vps.md#10-copy-the-backups-to-s3) or with `rsync` from another machine. Copying `scribble-server.db` directly while the service runs is not enough: SQLite runs in WAL mode, so recent changes can still be in the `-wal` file next to it.

**Daily backups.** `./scribble-server backup -cron-snippet` prints a crontab line that runs the backup every day at 03:00, with any other flags you give. The line changes to the binary's folder first, so the backup reads the same `.env` as the service, and `-db` and `-dir` become absolute paths. Output goes to the system log (`journalctl -t scribble-backup`). On a VPS, see [docs/deploy-vps.md](docs/deploy-vps.md#9-schedule-daily-backups). With Docker, run the backup in the container from the host's crontab:

```cron
0 3 * * * cd /path/to/scribble && docker compose exec -T scribble-server ./scribble-server backup 2>&1 | logger -t scribble-backup
```

**Restoring a backup.** Stop the service, unpack the archive next to the database and move it into its place, delete the old database's `-wal` and `-shm` files so SQLite doesn't mix them in, and start the service again. The commands below unpack to a separate file first, and keep a copy of the current database in case you picked the wrong archive.

On a VPS (systemd service, database at `/opt/scribble/scribble-server.db`). Put the archive's name in `ARCHIVE`:

```bash
ARCHIVE=/opt/scribble/backups/scribble_20261019T030000Z.db.gz
sudo systemctl stop scribble-server
sudo sh -ec '
  cd /opt/scribble
  trap "rm -f scribble-server.db.restore" EXIT
  gunzip -c "$1" > scribble-server.db.restore
  if [ -f scribble-server.db ]; then
    cp -p scribble-server.db scribble-server.db.before-restore
    chown --reference=scribble-server.db scribble-server.db.restore
    chmod --reference=scribble-server.db scribble-server.db.restore
  fi
  mv scribble-server.db.restore scribble-server.db
  rm -f scribble-server.db-wal scribble-server.db-shm
' sh "$ARCHIVE"
sudo systemctl start scribble-server
```

With Docker, from an archive on the host:

```bash
docker compose stop scribble-server
docker compose run --rm -T --no-deps scribble-server sh -ec '
  cd /app/data
  trap "rm -f restore.db.gz scribble-server.db.restore" EXIT
  cat > restore.db.gz
  gunzip -c restore.db.gz > scribble-server.db.restore
  if [ -f scribble-server.db ]; then cp scribble-server.db scribble-server.db.before-restore; fi
  mv scribble-server.db.restore scribble-server.db
  rm -f scribble-server.db-wal scribble-server.db-shm
' < ./backups/scribble_20261019T030000Z.db.gz
docker compose start scribble-server
```

If the archive is damaged, `gunzip` stops the restore with an error before the database is touched. Otherwise the previous database is kept as `scribble-server.db.before-restore`.

Then check `/healthz` and that notes are what you expect. The desktop app notices the restore at its next sync and downloads every note again; edits it had not sent yet become new notes.

Archives made by v4.0.16 or earlier still contain the old database ID, so the desktop app does not notice when one is restored. After restoring one, quit the app and delete its copy file (`scribble/<host>-<hash of the server URL>.json` in the user config directory). That loses its unsent edits.

**Going back to an older release.** Database migrations only go forward. An older `scribble-server` refuses to start on a database that a newer release has migrated, with `database schema version N is newer than this binary (M)`. To go back, stop the service, put the older binary in place and restore an archive taken before the upgrade, as above.

## FileMaker replica

The server can keep a copy of the notes in a FileMaker file, so people can browse and edit them next to other FileMaker data (#66, [ADR 10](docs/adr/0010-sqlite-master-filemaker-replica.md)).

- **SQLite is the master.** The API, the CLI, the desktop app and the web app only use SQLite. They never wait on FileMaker, and keep working while it is down.
- A background sync **pushes** every note change to FileMaker's `Notes` table in `seq` order, about 2 seconds after a write and every 30 seconds. After an outage it catches up from where it stopped.
- It **pulls** edits made in FileMaker from the `PendingEdits` table and applies them as normal saves, with history.
- **If a note changed in both places, the app wins.** The FileMaker text is kept in the note's history, so it can be restored, and the `PendingEdits` row says why the edit wasn't applied.

Turn it on with `NOTES_REPLICA=filemaker` and the `FMS_HOST`, `FMS_DATABASE`, `FMS_USERNAME` and `FMS_PASSWORD` settings. `FMS_NOTES_TABLE`, `FMS_PENDING_TABLE`, `FMS_INFO_TABLE` and `NOTES_REPLICA_INTERVAL` change the defaults ([settings](docs/service-template.md#configuration)). A FileMaker developer creates the tables once from [docs/filemaker/notes.md](docs/filemaker/notes.md), or `FMS_CREATE_REPLICA_TABLES=true` lets the sync create the missing ones, if the account has schema privileges ([ADR 14](docs/adr/0014-service-may-create-the-filemaker-replica-tables.md)); a developer still has to make `PendingEdits::ID` an auto-enter serial before edits made in FileMaker are applied. If the setup is missing or wrong, the server logs an error and runs without the replica. `/healthz` shows the replica's state, and `scribble-server replica resync` pushes every note again after the FileMaker file was replaced.

To browse and edit the notes inside FileMaker, add the layouts, scripts and privilege set from [docs/filemaker/editing.md](docs/filemaker/editing.md) (#67). Edits made there go to `PendingEdits`, never straight to `Notes`, and show up in the apps after the next sync.

## API login

API clients log in with a code from the same authenticator app
([ADR 14](docs/adr/0014-oauth2-api-authentication.md), #184): `sn login`
on the command line, File > Settings… in the desktop app. This is the only
API login since v4.0.0 ([ADR 17](docs/adr/0017-no-static-api-token.md),
#223). They use OAuth2's
Resource Owner Password Credentials Grant at `POST /oauth/token`
(form-encoded, as RFC 6749 has it):

```sh
curl -s https://notes.example.com/oauth/token \
  -d grant_type=password -d client_id=scribble-cli \
  -d username=me -d password=123456
# {"access_token":"…","expires_in":86400,"refresh_token":"…","refresh_token_expires_in":31536000,"token_type":"Bearer"}

curl -s https://notes.example.com/oauth/token \
  -d grant_type=refresh_token -d client_id=scribble-cli -d refresh_token=…
```

- **Clients** are `scribble-cli` and `scribble-gui`, public, with no secret.
  Others are refused with `invalid_client`.
- **The password is the code.** The username is ignored. The code is checked
  as the web login checks it: it logs in once, and wrong codes count towards
  the same per-address limit, Login Alert and lock; while blocked, the
  answer is **429**. A wrong code is **400** `invalid_grant`.
- **Access tokens** last 24 hours, **refresh tokens** a year. A refresh
  issues a new pair, ends the old one, and restarts the year. The answer
  gives both lifetimes in seconds: `expires_in` and
  `refresh_token_expires_in` (#193). The tokens are
  kept in the `oauth_tokens` table, so a restart or deploy logs nobody out;
  restoring an older backup forgets the tokens issued since.
- **Never request-logged**, like the web app: the log would copy codes and
  tokens. API level 7 added the endpoint.
- **Scripts and CI** can set `SCRIBBLE_TOKEN` to an access token from
  `sn login`. `sn` and the desktop app send it as it is and don't renew it,
  so it stops working after 24 hours.

### Upgrading to v4.0.0

v4.0.0 removes the static API token (#223,
[ADR 17](docs/adr/0017-no-static-api-token.md)). What breaks:

- `Authorization: Bearer <AUTH_TOKEN>` gets **401** on every API route.
  Only OAuth2 access tokens work, and only as `Authorization: Bearer
  <token>`; the bare `Authorization: <token>` form is gone.
- The server refuses to start without `WEB_TOTP_SECRET` (and
  `SESSION_SECRET`).

What to do:

1. On the server, set `WEB_TOTP_SECRET` and `SESSION_SECRET` (see
   [Web app](#web-app)).
2. Rename `AUTH_TOKEN` to `SETUP_TOKEN`. It now only opens `/totp-setup`.
   The old name still works, with a warning in the log.
3. Log in every client again with a code from the authenticator app:
   `sn login` on the command line, File > Settings… in the desktop app.
   A client that still sends `AUTH_TOKEN` as `SCRIBBLE_TOKEN` gets 401.

## Layout

```
main.go, service.go, config.go   service lifecycle (from the template)
router/, handlers/, store/       routes, handlers, storage (notes: handlers/notes.go, store/notes.go)
auth/                            the web app's TOTP login, session cookie and guessing limits
oauth/                           OAuth2 token endpoint for API clients (code login, token refresh)
envfile/                         edits .env files in place (the GUI's settings, sn login)
reminders/                       sends the notes' reminders with Web Push
replica/                         the FileMaker replica's sync (push, pull, conflicts)
docs/filemaker/                  the FileMaker tables for the replica, and the layouts and scripts for editing in FileMaker
tmpl/, assets/                   page templates (web app: app.html), CSS and scripts
styles/                          names and IDs of the styles, for the web app and the GUI
notes/                           Note type, [[link]] and #project helpers (no server deps)
client/                          Go API client
offline/                         the GUI's local copy of the notes and its sync
selfupdate/                      replaces the installed GUI with another release
cmd/sn/                          CLI
gui/                             Fyne GUI: windows and widgets (gui/fonts/: the styles' fonts and their licences)
cmd/scribble-gui/                GUI entry point (reads SCRIBBLE_URL / SCRIBBLE_TOKEN / SCRIBBLE_REFRESH_TOKEN / SCRIBBLE_HOTKEY / SCRIBBLE_SHOW_HOTKEY / SCRIBBLE_STYLE / FYNE_THEME)
demo/notes/, scripts/demo-reset.sh  the public demo's sample notes and nightly reset (docs/demo.md)
docs/service-template.md         the template's own docs
GLOSSARY.md                      the words used for notes, sync, history and the replica
docs/adr/                        why things are as they are: one short decision record each
```

See [`GLOSSARY.md`](GLOSSARY.md) and [`docs/adr/`](docs/adr/).

## Development

```sh
go test ./...
```

Tests cover the link and project helpers, the SQLite note store (conflicts,
tombstones, rename, backlinks and projects), the whole API over HTTP, and the
Go client and the CLI against a real server. GUI tests drive the window headlessly with Fyne's test driver,
also against a real server.

The web app's phone checks (`router/web_phone_browser_test.go`) open the login,
list, note, editor and rename pages in Chrome's phone emulation (360×780,
412×915 and, in landscape, 780×360, light and dark). They check that no page
scrolls sideways, that tap targets are at least 44 px, that the back link works
and that the editor's action bar is on screen. They also check that a touch
tablet keeps both panes, with tap targets as large. They need a WebDriver server and are skipped
without one; CI starts chromedriver. With Chrome in Docker
(`selenium/standalone-chrome` on port 4444):

```sh
SCRIBBLE_WEBDRIVER=http://localhost:4444 SCRIBBLE_WEBDRIVER_HOST=host.docker.internal go test ./router -run TestWebPhoneBrowser
```

The app icons are committed, so building needs no image tools. After changing
`assets/img/icon.svg`, run `make icons` to render them again. It needs
`rsvg-convert` (librsvg) and ImageMagick 7 (`magick`), which `make deps` does
not install (Debian/Ubuntu: `librsvg2-bin imagemagick`; macOS: `brew install
librsvg imagemagick`). Older distributions ship ImageMagick 6, which has
`convert` but no `magick`.

## Roadmap

- [x] `cmd/scribble-gui`: Fyne desktop client (Windows first): browse,
      search, view, edit, create and delete
- [x] `#project` tags: `/projects`, `?project=`, `sn projects`, and a
      project filter with clickable tags in the GUI
- [x] Opt-in auto-linking: `sn autolink <title>` turns mentions of
      other notes' titles into `[[links]]` (`notes.AutoLink`)
- [x] Web: an Auto-link button on the open note (#239)
- [x] Web: note reminders sent to the phone with Web Push (#361)
- [x] Web: repeating reminders, with a Done checkbox (#363)
- [x] GUI: an Auto-link button and menu item (#241)
- [x] GUI: a note's history, with restore (#277)
- [x] GUI: revision and last updated above a note (#283)
- [x] GUI: add images with a button, by dropping files or by pasting (#279)
- [x] GUI: Markdown help and keyboard shortcuts in the Help menu (#281)
- [x] GUI: clickable `[[links]]` (a link to a missing note creates it), a
      "Linked from" backlinks panel, and rename that rewrites incoming links
- [x] GUI: a local cache synced through `/changes`, with offline edits
- [ ] GUI: conflict resolution
- [x] Global hotkey / tray icon for "instant new note"
- [x] Import from Tomboy `.note` XML (`sn import <path...>`)
- [x] Export and import every note as a ZIP archive of Markdown files, in
      the CLI, the web app and the desktop app (#117)
- [x] Automatic deploys: each published release is installed on the VPS,
      with a rollback if `/healthz` doesn't answer (#44)
- [x] Backups: `scribble-server backup` snapshots the database while it
      runs, keeps 7 days, and runs daily from cron (#62)
- [x] API level and minimum client version, so the server can tell
      desktop apps and CLIs that are too old to upgrade (#57)
- [x] Note history: every change keeps the old text, with restore and
      undelete on the server (#55) and `sn history / diff / restore /
      undelete` in the CLI (#56)
- [ ] Web app at `/`: log in with an authenticator code, then browse, search, read,
      edit, rename and delete notes like in the desktop app (#46), on
      phones too, with "Add to Home Screen" (#65)
- [x] GitHub-style Markdown editing (toolbar, `Ctrl+B` / `Ctrl+I` /
      `Ctrl+K`, lists that continue on Enter, smart paste) in the web app
      (#53) and the desktop app (#54)
- [ ] FileMaker replica: SQLite stays the master, and a two-way sync keeps
      a FileMaker copy of the notes up to date, also after FileMaker has
      been down (#66). Notes can be browsed in FileMaker, and edits made
      there are queued for the sync (#67)
