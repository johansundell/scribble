#!/bin/sh
# Installs or upgrades sn, the scribble command-line client, from GitHub
# Releases (#130):
#
#   curl -fsSL https://raw.githubusercontent.com/johansundell/scribble/master/scripts/install-sn.sh | sh
#
# A version (vX.Y.Z) as the first argument or in VERSION picks that release
# instead of the latest. INSTALL_DIR (default /usr/local/bin) is where sn
# goes; sudo is used when you can't write there. When INSTALL_DIR ends in
# /bin, the man page goes in the share/man/man1 beside it (#264).
set -eu

GITHUB_URL=${GITHUB_URL:-https://github.com}
INSTALL_DIR=${INSTALL_DIR:-/usr/local/bin}
RELEASES="$GITHUB_URL/johansundell/scribble/releases"

fail() {
	echo "install-sn.sh: $*" >&2
	exit 1
}

# valid_tag accepts vX.Y.Z only. The case rejects a newline, which grep -x
# would let through when one line of a multi-line value matches.
valid_tag() {
	case $1 in
	*[!v0-9.]*) return 1 ;;
	esac
	printf '%s\n' "$1" | grep -Eqx 'v[0-9]+\.[0-9]+\.[0-9]+'
}

# writable succeeds when the directory $1 or, if it doesn't exist yet, its
# nearest existing parent is writable.
writable() {
	dir=$1
	while [ ! -d "$dir" ]; do
		dir=$(dirname "$dir")
	done
	[ -w "$dir" ]
}

# install_man installs the man page the new sn prints. sn works without it,
# so any failure only prints why, and leaves an existing page as it was.
install_man() {
	BIN=${INSTALL_DIR%/}
	case $BIN in
	*/bin) MAN_DIR=${BIN%/bin}/share/man/man1 ;;
	*)
		echo "man page not installed: $INSTALL_DIR does not end in /bin"
		return 0
		;;
	esac
	if ! "$INSTALL_DIR/sn" man </dev/null >sn.1 2>/dev/null; then
		echo "man page not installed: $INSTALL_DIR/sn did not print one (sn $TAG may be too old)"
		return 0
	fi
	SUDO=
	if ! writable "$MAN_DIR" && command -v sudo >/dev/null 2>&1; then
		SUDO=sudo
	fi
	if $SUDO mkdir -p "$MAN_DIR" 2>/dev/null &&
		$SUDO install -m 0644 sn.1 "$MAN_DIR/sn.1.new" 2>/dev/null &&
		$SUDO mv -f "$MAN_DIR/sn.1.new" "$MAN_DIR/sn.1" 2>/dev/null; then
		echo "installed the man page to $MAN_DIR/sn.1"
	else
		echo "man page not installed: cannot write to $MAN_DIR"
	fi
}

# Everything runs from main, called on the last line, so a download cut
# short by `curl | sh` runs nothing.
main() {
	case $(uname -s) in
	Linux) OS=linux ;;
	Darwin) OS=darwin ;;
	*) fail "unsupported system $(uname -s); download sn from $RELEASES/latest" ;;
	esac
	case $(uname -m) in
	x86_64 | amd64) ARCH=amd64 ;;
	aarch64 | arm64) ARCH=arm64 ;;
	*) fail "unsupported architecture $(uname -m); download sn from $RELEASES/latest" ;;
	esac

	TAG=${1:-${VERSION:-}}
	if [ -z "$TAG" ]; then
		url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$RELEASES/latest") ||
			fail "cannot find the latest release at $RELEASES/latest"
		TAG=${url##*/}
		valid_tag "$TAG" || fail "cannot find the latest version in $url"
	fi
	valid_tag "$TAG" || fail "invalid version \"$TAG\" (want vX.Y.Z)"

	# Relative to where we started, not to the temporary directory.
	case $INSTALL_DIR in
	/*) ;;
	*) INSTALL_DIR=$PWD/$INSTALL_DIR ;;
	esac

	NAME="scribble_${TAG}_${OS}_${ARCH}"
	TMP=$(mktemp -d)
	trap 'rm -rf "$TMP"' EXIT
	trap 'exit 1' HUP INT TERM

	cd "$TMP"
	for f in "$NAME.tar.gz" "$NAME.sha512"; do
		curl -fsSL -o "$f" "$RELEASES/download/$TAG/$f" || fail "cannot download $RELEASES/download/$TAG/$f"
	done
	if command -v sha512sum >/dev/null 2>&1; then
		sha512sum -c "$NAME.sha512" >/dev/null 2>&1 || fail "$NAME.tar.gz does not match its SHA-512 checksum"
	else
		shasum -a 512 -c "$NAME.sha512" >/dev/null 2>&1 || fail "$NAME.tar.gz does not match its SHA-512 checksum"
	fi
	tar -xzf "$NAME.tar.gz" sn || fail "no sn in $NAME.tar.gz"

	SUDO=
	if ! writable "$INSTALL_DIR"; then
		command -v sudo >/dev/null 2>&1 || fail "cannot write to $INSTALL_DIR; set INSTALL_DIR or run as root"
		SUDO=sudo
	fi
	$SUDO mkdir -p "$INSTALL_DIR"
	$SUDO install -m 0755 sn "$INSTALL_DIR/sn.new"
	$SUDO mv -f "$INSTALL_DIR/sn.new" "$INSTALL_DIR/sn"
	echo "installed sn $TAG to $INSTALL_DIR/sn"
	install_man
}

main "$@"
