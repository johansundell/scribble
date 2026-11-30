#!/usr/bin/env bash
# Resets the public demo server (#161): stops it, removes its database, starts
# it again and loads the sample notes from demo/notes with sn. Visitors'
# notes, deleted notes and history all go, and the restart also clears a web
# login lockout. A systemd timer runs it every night; see docs/demo.md.
#
# sn logs in like a visitor (#223): with a code that oathtool makes from the
# demo's WEB_TOTP_SECRET, read from its .env unless it is in the environment.
#
# Usage: demo-reset.sh
#
# The defaults match docs/demo.md. Each can be changed in the environment.
set -euo pipefail

DIR="${DIR:-/opt/scribble-demo}"
SERVICE="${SERVICE:-scribble-demo}"
HEALTH_URL="${HEALTH_URL:-http://127.0.0.1:8083/healthz}"
NOTES="${NOTES:-$DIR/notes}"
SN="${SN:-$DIR/sn}"
export SCRIBBLE_URL="${SCRIBBLE_URL:-http://127.0.0.1:8083}"
if [[ -z "${WEB_TOTP_SECRET:-}" && -r "$DIR/.env" ]]; then
	WEB_TOTP_SECRET=$(sed -n 's/^WEB_TOTP_SECRET=//p' "$DIR/.env" | tail -n 1)
fi
# Base32 as in .env, which may quote it and space it out.
SECRET=$(printf '%s' "${WEB_TOTP_SECRET:-}" | tr -d "\"' ")
if [[ -z "$SECRET" ]]; then
	echo "no WEB_TOTP_SECRET in the environment or in $DIR/.env" >&2
	exit 1
fi
command -v oathtool >/dev/null || { echo "oathtool is not installed (apt install oathtool)" >&2; exit 1; }

# sn keeps its login in a throwaway home, not root's ~/.scribble, and a
# SCRIBBLE_TOKEN from the environment would be used instead of it.
unset SCRIBBLE_TOKEN SCRIBBLE_REFRESH_TOKEN XDG_CONFIG_HOME
HOME=$(mktemp -d)
export HOME
trap 'rm -rf "$HOME"' EXIT

# The database is SQLITE_PATH's default: scribble-server.db beside the binary.
DB="$DIR/scribble-server.db"

shopt -s nullglob
files=("$NOTES"/*.md)
if ((${#files[@]} == 0)); then
	echo "no sample notes in $NOTES" >&2
	exit 1
fi

systemctl stop "$SERVICE"
rm -f "$DB" "$DB-wal" "$DB-shm"
systemctl start "$SERVICE"

# Give the service 30 seconds to answer, each request at most 5 of them.
deadline=$((SECONDS + 30))
until curl -fsS --max-time 5 -o /dev/null -H 'Accept: application/json' "$HEALTH_URL"; do
	if ((SECONDS >= deadline)); then
		echo "$HEALTH_URL did not answer after the reset" >&2
		exit 1
	fi
	sleep 1
done

# The restart forgot the used codes (#172), so the current one is free,
# unless a visitor logs in with it first; then wait for the next one.
for try in 1 2 3; do
	if oathtool --totp -b "$SECRET" | "$SN" login "$SCRIBBLE_URL" >/dev/null; then
		break
	fi
	if ((try == 3)); then
		echo "sn login to $SCRIBBLE_URL failed" >&2
		exit 1
	fi
	sleep 30
done

# Each file is "# Title", then the text. sn new adds the title line itself.
for f in "${files[@]}"; do
	title=$(head -n 1 "$f")
	title="${title#\#}"
	title="${title# }"
	tail -n +2 "$f" | sed '1{/^$/d;}' | "$SN" new "$title"
done

"$SN" pin "Welcome to the demo"

# One edit each, so these notes have an old version to compare and restore.
# A second edit of the same note now would merge into the first: the server
# merges saves within 5 minutes (ADR 7).
"$SN" append "Work log" "**Wednesday:** wrote the sample notes for the demo. Next: the nightly reset, see [[Welcome to the demo]]."
"$SN" append "Shell snippets" "$(printf 'Which process holds a port:\n\n```bash\nss -ltnp '"'"'sport = :8083'"'"'\n```')"

# A deleted note, so the deleted list has something to undelete. It is not a
# file in demo/notes, so the count below leaves it out.
"$SN" new "Old todo" "$(printf -- '- [x] Set up the demo server\n- [x] Write the nightly reset\n\nAll done, so this can go. #work')"
"$SN" rm "Old todo"

echo "demo reset: ${#files[@]} notes loaded"
