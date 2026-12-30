# sn (CLI)

`sn` is the command-line client for a scribble server. It creates,
reads, edits and links notes over the server's HTTP API.

## Install

On Linux and macOS (amd64 or arm64), install or upgrade to the latest
release without Go or a checkout:

```sh
curl -fsSL https://raw.githubusercontent.com/johansundell/scribble/master/scripts/install-sn.sh | sh
```

It downloads the release archive for your system, checks its SHA-512
checksum and installs `sn` to `/usr/local/bin`, with `sudo` if you can't
write there. Settings go on the `sh` side of the pipe: a version as
`... | sh -s v1.0.1` (or `... | VERSION=v1.0.1 sh`), another directory as
`... | INSTALL_DIR=~/.local/bin sh`.

It also installs the man page, so `man sn` works. When the install directory
ends in `/bin`, the page goes in the `share/man/man1` beside it:
`/usr/local/share/man/man1`, or `~/.local/share/man/man1` for
`~/.local/bin`, with `sudo` if you can't write there. Otherwise, or when the
page cannot be installed, the script says so and installs only `sn`.

On Windows, download
`scribble_<version>_windows_amd64.tar.gz` from
https://github.com/johansundell/scribble/releases/latest and put `sn.exe` on
your PATH. [Install sn on Windows](../../docs/install-sn-windows.md) shows
each step, with screenshots.

## Build

From the repo root:

```sh
make build-cli        # writes ./sn, with the version from git
# or
go build -o sn ./cmd/sn
```

## Configuration

Most commands have no flags of their own. Log in once with a code from the authenticator
app you set up for the web app
([ADR 14](../../docs/adr/0014-oauth2-api-authentication.md)):

```sh
$ sn login
Server URL [https://notes.sudde.net]: https://notes.example.com
Authenticator code: 123456
Logged in to https://notes.example.com; saved in ~/.scribble
```

`sn login` saves the server's address and the login's tokens in the
[config file](#config-file), and renews them as they expire; see
[login, logout](#login-logout). The settings are:

| Variable | Default | Meaning |
| --- | --- | --- |
| `SCRIBBLE_URL` | `https://notes.sudde.net` | address of the scribble server |
| `SCRIBBLE_TOKEN` | none (required) | the access token `sn login` saved |
| `SCRIBBLE_REFRESH_TOKEN` | none | renews the access token; only read from the config file |
| `SCRIBBLE_TOKEN_EXPIRY` | none | when the access token expires; only read from the config file |
| `SCRIBBLE_REFRESH_EXPIRY` | none | when the refresh token expires (RFC 3339, UTC); only read from the config file |

For scripts and CI, `SCRIBBLE_TOKEN` in the environment can hold an access
token from `sn login`. It wins over the saved login, and `sn` sends it as it
is and does not renew it, so it stops working when it expires (after 24
hours). Use `sn login` otherwise.

```sh
export SCRIBBLE_URL=https://notes.example.com
export SCRIBBLE_TOKEN=<access token from sn login>
```

Since v4.0.0 the server no longer accepts its `AUTH_TOKEN` (now
`SETUP_TOKEN`) as an API login, so `SCRIBBLE_TOKEN=<AUTH_TOKEN>` gets
`the server rejected SCRIBBLE_TOKEN` ([ADR 17](../../docs/adr/0017-no-static-api-token.md)).

### Config file

Instead of exporting the variables in every shell, put them in
`~/.scribble`, one `KEY=VALUE` per line. Blank lines and lines starting
with `#` are ignored, values may be quoted, and the keys may also be
written `url`, `token`, `refresh_token`, `token_expiry` and
`refresh_expiry`, in any case.
`sn login` writes it for you:

```sh
# ~/.scribble
url=https://notes.example.com
token=<access token>
refresh_token=<refresh token>
```

The file holds the token, so only you should be able to read it. `sn
login` sets that; for a file you write yourself:

```sh
chmod 600 ~/.scribble
```

Each setting is taken from the first of these that has it:

1. the environment (`SCRIBBLE_URL`, `SCRIBBLE_TOKEN`; empty counts as unset)
2. `~/.scribble`
3. if there is no `~/.scribble`: `scribble/.env` in your config folder
   (`~/.config/scribble/.env` on Linux, `~/Library/Application Support/scribble/.env`
   on macOS, `%AppData%\scribble\.env` on Windows)
4. the default above

The saved login is used only for the server the file is for. If
`SCRIBBLE_URL` in the environment is another address, `sn` sends neither the
access token nor the refresh token there, and fails with:

```
sn: not logged in to https://a.example.com: ~/.scribble holds the login to https://b.example.com. Unset SCRIBBLE_URL to use that one, or run sn login to replace it
```

Only a `/` at the end is ignored when comparing the addresses, so `http://` and
`https://` are different servers. A file without an address is for the default
server. To use a second server without replacing the login, set both
`SCRIBBLE_URL` and `SCRIBBLE_TOKEN`.

Only one file is read: when `~/.scribble` exists, the other is ignored.
A file that exists but cannot be read is an error. `sn version` prints
which file was used (see [version](#version)).

If `SCRIBBLE_TOKEN` is not set in any of them, every command except `help`,
`completion`, `man`, `version`, `login` and `logout` fails with
`not logged in: run sn login, or set SCRIBBLE_TOKEN (in the environment or in ~/.scribble)`.
If the server does not accept the token, and a saved refresh token cannot
renew it, the error is `the server rejected the token; run sn login`.

`sn edit` also reads `VISUAL`, then `EDITOR`, to choose the editor
(fallback: `vi`, or `notepad` on Windows). `sn diff` reads `NO_COLOR`
(see [diff](#diff)).

## Usage

```
sn <command> [arguments]
```

Titles that contain spaces must be quoted: `sn show "Work log"`.
Title lookups ignore case, and a leading `#` in a note's first line is not
part of its title.

Each command exits with status 0 on success and 1 on error. Errors go to
stderr as `sn: <message>`.

### Commands

| Command | What it does |
| --- | --- |
| `help`, `-h`, `--help` | print usage and the version |
| `new <title> [text...]` | create a note |
| `show <title> [-r <rev>]`, `cat <title> [-r <rev>]` | print a note's Markdown, or that of an old version |
| `edit <title>` | edit a note in your editor |
| `append <title> [text...]` | add text at the end of a note; creates it if missing |
| `appendcode <title> [text...]` | the same as `append`, with the text in a code block |
| `ls` | list all notes, pinned ones first |
| `search <text>` | list notes whose title or body contains the text |
| `links <title>` | list the `[[links]]` in a note |
| `backlinks <title>` | list the notes that link to a note |
| `projects [<name>]` | list `#projects`, or the notes in one |
| `pin <title>`, `unpin <title>` | keep a note at the top of lists, or stop |
| `rename <title> <new>` | retitle a note and fix `[[links]]` to it |
| `autolink <title>` | turn mentions of other note titles into `[[links]]` |
| `share <title> [--edit] [--expires <time>]`, or with `--stop` | print, make or stop a note's public link |
| `export [file.zip]` | save every note as `<title>.md` in a ZIP archive |
| `import [--overwrite] <path...>` | import ZIP archives of notes, and Tomboy `.note` XML files or directories |
| `rm <title>` | delete a note |
| `history <title>` | list a note's versions, newest first |
| `diff <title> [<rev> [<rev2>]]` | show what changed between two versions of a note |
| `restore [-y] <title> <rev>` | make an old version of a note its current text |
| `deleted` | list deleted notes, most recently deleted first |
| `undelete <title>` or `--id <id>` | bring back a deleted note |
| `news [<text...>]` or `--clear` | show, set or remove the news under the web app's logo |
| `completion [bash]` | output shell completion script |
| `man` | output the man page (man source) |
| `version` | print the client's and the server's versions and API levels, and the server's schema version |
| `login [<url>]` | log in with a code from your authenticator app and save the login |
| `logout` | remove the saved login |

Lists (`ls`, `search`, `backlinks`, `projects <name>`) print one title per
line, so they work with `grep`, `head`, `xargs` and so on. `ls` and `search`
show pinned notes first, then the most recently changed. In `ls` only, a
pinned note's title starts with `📌 `; strip it (`sed 's/^📌 //'`) before
passing titles on.

### help

```sh
sn help
sn            # no arguments does the same
sn new --help # so does -h or --help right after any command
```

Only the first argument after the command counts, so
`sn append "Work log" --help` adds that text to the note. A title that is
`-h` or `--help` goes after `--`: `sn new -- --help`. `--` works this way
before the title in every command that takes one.

### new

Creates a note titled `<title>`. The body is `# <title>`, then a blank line
and the text. The text comes from the remaining arguments, or from stdin when
it is piped and there are no more arguments.

```sh
sn new Ideas
sn new "Shopping list" "milk, eggs, bread"
date | sn new "Build $(git rev-parse --short HEAD)"
```

If a note with that title already exists, the command fails with
`a note titled "..." already exists`.

### show, cat

Prints the note's Markdown to stdout. `cat` is another name for `show`. With `-r <rev>`, prints the Markdown
of that version of the note instead (see [history](#history)). A revision
may be written `12` or `r12`, and `-r` may come before or after the title.

```sh
sn show Ideas
sn show "Work log" | less
sn show Ideas -r 3
sn show -r r3 Ideas > ideas-r3.md
```

If the note has no such revision, the error is
`no revision r3 of "Ideas" (see: sn history Ideas)`.

Because `show`, `cat`, `restore`, `share` and `undelete` take flags, a title that starts with `-` goes
after `--`: `sn show -- -todo`.

### edit

Writes the note to a temporary `.md` file, opens it in your editor, and saves
it when the editor exits. If you made no changes, it prints `no changes`.

```sh
sn edit Ideas
EDITOR="code --wait" sn edit Ideas
```

If someone else changed the note while you were editing, the save is refused
and your edit stays in the temporary file. If the editor exits with an error,
the note is not saved either, and the file is kept if you changed the text.
The error message gives its path.

### append

Adds text at the end of a note, after a blank line. If the note does not
exist, it is created. The text comes from the arguments, or from piped stdin.
If another client saves the note at the same time, `append` reads it again and
retries (up to three times).

```sh
sn append "Work log" "Fixed the login bug"
git log --oneline -5 | sn append "Work log"
echo "- call the dentist" | sn append Todo
```

### appendcode

Works like [append](#append), but puts the text in a code block, between
` ``` ` lines. Each run adds its own block.

```sh
sn appendcode Commands "systemctl restart scribble"
df -h | sn appendcode "Server log"
```

The text is saved as it is. If it contains three or more backticks in a
row, the lines around the block get one backtick more than the longest run,
so the text cannot end the block.

### ls

Lists every note title, pinned notes first, marked `📌 `.

```sh
sn ls
sn ls | wc -l
```

### search

Lists the notes whose title or body contains the text. Multiple arguments
are joined with spaces.

```sh
sn search nginx
sn search release notes
```

### links

Prints the `[[link]]` targets in a note, one per line.

```sh
sn links Ideas
```

### backlinks

Lists the notes that contain a `[[link]]` to this note.

```sh
sn backlinks Ideas
```

### projects

With no argument, lists every `#project` name in use (lowercase, sorted).
With a name, lists the notes tagged with that project.

```sh
sn projects
sn projects scribble
```

### pin, unpin

`pin` keeps a note at the top of every note list: in `sn ls`, the web app and
the desktop app. `unpin` lets it sort by date again. Pinning isn't an edit: the
note's revision and history stay as they were.

```sh
sn pin "Shopping list"
sn unpin "Shopping list"
```

### rename

Gives a note a new title, and rewrites `[[Old title]]` links in other notes
to point to the new one. The two arguments are the current and the new title.

```sh
sn rename Ideas "Project ideas"
```

It fails if a note with the new title already exists.

### autolink

Finds plain mentions of other notes' titles in one note, turns them into
`[[links]]`, and saves the note as a version with the reason `autolink` in
its [history](#history). It prints how many mentions it linked, or
`no mentions to link`. If the note is changed elsewhere at the same time,
nothing is linked.

```sh
sn autolink "Work log"
```

### share

Prints a note's view link: anyone with it can read the note without logging
in. If the note has no working link, `share` makes one that never expires. A
link that works already is printed as it is, with the expiry it has.

```sh
$ sn share "Shopping list" --expires 7d
https://notes.example.com/s/32f7…
expires 2027-01-06 14:02
```

- `--expires 1h`, `1d`, `7d`, `30d` or `never` sets when the link expires,
  from now. If the note has a working link, the link stays the same and only
  its expiry changes.
- `--edit` does the same for the edit link, with which anyone can also change
  the note. A new edit link expires after 1 day unless you give `--expires`.
  The two links don't affect each other.
- `--stop` stops the view link, and `--stop --edit` the edit link, so it no
  longer opens. Sharing the note again makes a new link. With no working link,
  it says so.

The flags may come before or after the title. Only the link goes to stdout;
the expiry (local time) and other messages go to stderr, so you can pipe the
link:

```sh
sn share Ideas | clip             # copy the link, on Windows
sn share Ideas --edit --expires 1h
sn share Ideas --stop
```

Pages shared from `sn` have the default style. If the server's web app is off,
making a link fails with `sharing is not available on this server`.

### export

Saves every note in a ZIP archive, each as `<title>.md` with its Markdown as
it is, and the images in the folder `images`. Characters that file names
can't have become `_`, and titles that give the same file name get `-2`,
`-3` and so on. Without a file name, it writes
`scribble-notes-YYYY-MM-DD.zip` in the current directory. A file that already
exists is replaced, but only once the export has succeeded.

```sh
sn export
sn export ~/backups/notes.zip
```

### import

Imports notes from the paths given, which can be:

- ZIP archives, such as one from `sn export`: every `.md`, `.txt` and `.note`
  file in them, in any folder, and an export's images. Other files are
  skipped. A `.md` or `.txt` file that doesn't start with a heading is titled
  after its file name.
- Tomboy `.note` XML files.
- Directories, searched recursively for `.note` files. A `.md` or `.txt` file
  is only imported from a ZIP archive.

A note whose title already exists is skipped. With `--overwrite`, its text is
replaced instead, unless it is the same already. At the end, it prints how
many notes it imported and skipped.

```sh
sn import notes.zip
sn import --overwrite notes.zip
sn import ~/.local/share/tomboy
sn import old/Groceries.note old/Ideas.note
```

### rm

Deletes a note.

```sh
sn rm "Shopping list"
```

### history

Lists the versions the server keeps of a note, newest first, one per line:
the revision, the local time it was saved, why it was saved, and the title
it had then. The current version is marked `(current)`.

```sh
$ sn history Ideas
r7  2026-10-20 14:02  edit  Ideas  (current)
r5  2026-10-20 13:40  rename  Ideas
r4  2026-10-19 09:12  edit  Draft
r1  2026-10-18 21:30  create  Draft
```

The reason is `create`, `edit`, `rename`, `link-rewrite` (another note was
renamed and a `[[link]]` in this one was fixed), `autolink`, `share-edit`
(edited through an edit link), `restore`, `delete`, `undelete`, or
`filemaker-conflict` or `conflict-kept-app` (a sync conflict with
FileMaker). Saves made within a few minutes of each other are kept as one
version, so revision numbers can have gaps.

### diff

Prints a unified diff between two versions of a note, with three lines of
context:

- `sn diff <title>` compares the version before the current one with
  the current text.
- `sn diff <title> <rev>` compares that version with the current text.
- `sn diff <title> <rev> <rev2>` compares the first version with the
  second.

```sh
$ sn diff Ideas 4
--- Draft r4
+++ Ideas r7
@@ -1,3 +1,4 @@
-# Draft
+# Ideas
 one
 two
+three
```

The headers name each version's title and revision. The diff is coloured
only when stdout is a terminal, and never when `NO_COLOR` is set. It prints
nothing when the versions are the same, and exits with 0 either way.

### restore

Makes an old version of a note its current text, as a new revision, and
prints `restored "<title>" to r<rev>`. The old version's title comes back
with it. When that changes the title, the message ends with
`(now titled "<new title>")`.
Nothing is lost: the text it replaces stays in the history.

When stdin is a terminal, it asks `Restore "Ideas" to r4? [y/N]` first, or
`Restore "Ideas" to r4 (renames it to "Draft")? [y/N]` when the old version
had another title.
`-y` skips the question. When stdin is piped, it does not ask, so scripts
work.

```sh
sn restore Ideas 4
sn restore -y Ideas r4
```

It fails with:

- `a note titled "..." already exists` when another note now has the old
  version's title;
- `the note was changed elsewhere since you started` when someone saved the
  note after `restore` read it, for example while the question was shown.
  Run it again to restore anyway.

### deleted

Lists deleted notes, most recently deleted first, with the local time each
was deleted and its ID, for `undelete --id`.

```sh
$ sn deleted
2026-12-30 13:55  30  Shopping list
2026-12-28 08:03  12  Shopping list
```

### undelete

Brings back the most recently deleted note with that title (ignoring case),
with the text it had when it was deleted. To choose another one, give its ID
from `sn deleted` with `--id` instead of a title.

```sh
sn undelete "Shopping list"
sn undelete --id 12
```

When a live note has taken the title, the deleted one comes back with
`(revived)` after its title, or `(revived 2)` and so on when that is taken
too. The live note, and links to it, stay as they are.

```sh
$ sn undelete --id 12
undeleted "Shopping list" (now titled "Shopping list (revived)")
```

It fails with `no deleted note titled "..."` or `no deleted note with ID ...`
when there is none.

### news

With no argument, shows the news: one line of text under the logo of the web
app, the same on every instance on the server. It ends with the name of who
posted it, if known, and the local time. With text, sets the news, whoever
posted the old one. Multiple arguments are joined with spaces. `--clear`
removes it.

```sh
$ sn news "Pizza on Friday"
Pizza on Friday · Johan, 2026-12-30 14:02
$ sn news
Pizza on Friday · Johan, 2026-12-30 14:02
$ sn news --clear
removed the news
```

The text is one line of at most 200 characters. The news is gone 5 days after
it was posted; post it again to show it longer. Text that starts with `-`
goes after `--`. If the server has the news turned off, or is a
public demo, the error is `news is not set up on this server`.

### completion

Outputs the shell completion script for bash. Does not require `SCRIBBLE_TOKEN`.

It completes commands, note titles (also after `show -r <rev>` and
`restore -y`), deleted notes' titles for `undelete`, the flags and expiries of
`share`, and projects.

```sh
# Load in your current shell:
source <(sn completion)

# Install permanently for the current user:
mkdir -p ~/.local/share/bash-completion/completions
sn completion > ~/.local/share/bash-completion/completions/sn

# Or system-wide (requires root):
sudo sn completion > /etc/bash_completion.d/sn
```

### man

Outputs the man page as man source, with the version of `sn` in it. Does not
need a login or a server. The [installer](#install) installs it for you. To
read it without installing it, or to install it yourself, on Linux:

```sh
sn man | man -l -

mkdir -p ~/.local/share/man/man1
sn man > ~/.local/share/man/man1/sn.1
```

### login, logout

```
sn login [<url>]
sn logout
```

`sn login` asks for the server's address, offering the current one (press
Enter to keep it), unless it is given as `<url>`, and then for a 6-digit
code from the authenticator app you set up for the web app. Both can be
piped in, one per line. It trades the code for an access token, which
lasts 24 hours, and a refresh token, which lasts a year
([ADR 14](../../docs/adr/0014-oauth2-api-authentication.md)). It saves them,
with the address, in the config file `sn` read its settings from, or
`~/.scribble` when there was none, replacing any token there, and makes the
file readable only by you. Other lines in the file are kept.

When the access token is about to expire, or the server refuses it, `sn`
renews it with the refresh token, saves the new pair and carries on; each
renewal also restarts the refresh token's year. After a year without use,
or once the server has forgotten the tokens, run `sn login` again.

Several `sn` commands can run at the same time. If one renews the login
while another is running, the other uses the new tokens from the config
file. To allow for that, `sn` waits up to 2 seconds before it says that the
server rejected the token.

If you log in again, log out or delete the config file while an `sn` command
is running, that command leaves the file as it is when it renews its own
login. It says `did not save the renewed login` on stderr and carries on.

A code logs in once, and wrong codes count towards the same limit as the
web app's: after 5 wrong codes from one address it is refused for 15
minutes. A server without `WEB_TOTP_SECRET` does not start, since v4.0.0;
an older one may have no such login, and `sn login` then says the server
has no authenticator code login.

`sn logout` removes the tokens from the config file and keeps the address. It
does so whichever server the login is for, also when `SCRIBBLE_URL` names
another, and says which: `Logged out of https://notes.example.com; removed the
tokens from ~/.scribble`.
It does not revoke them on the server, where they expire.

### version

Prints the CLI's version and API level, then the server's (with the
server's database schema version when it has one), followed by the
server URL, the state of the login (never the token itself) and the
config file they were read from (`config: none (environment / defaults)`
when none was), and says `update available` when the server
runs a newer release, with the command that installs it on Linux and
macOS. `dev` builds never say so. It asks `/healthz`, so it does not need
`SCRIBBLE_TOKEN`.
It is the only command that checks for a newer release, so scripts using
the others see no extra output.

The login is shown as one of:

| Login | Shown |
| --- | --- |
| none | `token: (not logged in)` |
| none for the server in `SCRIBBLE_URL`; the config file is for another | `token: (not logged in; the config file holds the login to https://notes.example.com)` |
| `SCRIBBLE_TOKEN` in the environment, with no refresh token | `token: access token (no refresh token, so not renewed)` |
| `sn login` | `access token expires: 2026-11-13 09:30:00 UTC (in 23 hours)`<br>`refresh token expires: 2027-11-12 09:30:00 UTC (in 364 days)` |
| `sn login`, and renewing the expired access token fails, or the refresh token has expired | `access token: expired`<br>`refresh token: expired (run sn login to re-authenticate)` |

When the access token has expired, `sn version` first renews it with the
refresh token and saves the new tokens, as any command would. A login saved
by an older `sn`, without the refresh token's expiry, shows it as
`unknown` until the next renewal.

```sh
$ sn version
client v0.0.11 (API level 1)
server v0.0.12 (API level 2, schema 3)
url: https://notes.sudde.net
access token expires: 2026-11-13 09:30:00 UTC (in 23 hours)
refresh token expires: 2027-11-12 09:30:00 UTC (in 364 days)
config: ~/.scribble
update available: https://github.com/johansundell/scribble/releases/latest
run: curl -fsSL https://raw.githubusercontent.com/johansundell/scribble/master/scripts/install-sn.sh | sh
```

If the server answers 426 because this CLI is too old for it, every
command fails with (the `or run:` part on Linux and macOS only):

```
sn: this version (v0.0.11) is too old for the server; download the latest from https://github.com/johansundell/scribble/releases/latest or run: curl -fsSL https://raw.githubusercontent.com/johansundell/scribble/master/scripts/install-sn.sh | sh
```

## Saving shell commands to a note

`appendcode` creates the note the first time and adds a code block to its end
after that, so it is a simple way to keep commands you ran for later.

### With a key binding (Ctrl+R, then Ctrl+X S)

Add this to `~/.bashrc`:

```bash
# Save the current input line to the "Commands" note without running it.
bind -x '"\C-xs": printf "%s\n" "$READLINE_LINE" | sn appendcode Commands'
```

Press Ctrl+R to find a command in your history, then press Ctrl+X S. Bash
gives the line to the binding in `$READLINE_LINE`, so nothing is quoted or
expanded. The line stays on your prompt: run it, edit it, or clear it with
Ctrl+C. The first time, when the note does not exist yet, `sn` prints
`created "Commands"` above your prompt.

### With the editor (Ctrl+X Ctrl+E)

Ctrl+X Ctrl+E opens the current line in `$EDITOR`. When you save and quit,
bash runs the edited text. Wrap the command in a quoted heredoc, so that bash
saves it exactly as written:

```bash
sn appendcode Commands <<'EOF'
awk '{print $1}' access.log | sort | uniq -c | sort -rn | head
EOF
```

Do not wrap it in `echo "..."`. In double quotes, bash expands `$(...)`,
backticks and `$VARS`, so parts of the command can run, and the note gets
the expanded text. `echo '...'` breaks on commands that contain a `'`.
