#!/usr/bin/env bash
# Bump VERSION in the Makefile, run the tests, commit and push to the default
# branch, and run make release.
#
# Usage:
#   ./scripts/bump-release.sh [patch|minor|major|vX.Y.Z] [--dry-run]
#   make bump-release [BUMP=patch|minor|major|vX.Y.Z] [DRY_RUN=1]
#
# A dry run checks everything and runs the tests, but changes nothing.
set -euo pipefail

usage() {
	echo "Usage: $0 [patch|minor|major|vX.Y.Z] [--dry-run]"
	echo "       make bump-release [BUMP=patch|minor|major|vX.Y.Z] [DRY_RUN=1]"
}
die() {
	echo "Error: $1" >&2
	exit "${2:-1}"
}
# problem stops a release; a dry run only warns, so it works on any branch.
problem() {
	[[ -n "$dry_run" ]] || die "$1"
	echo "Warning: $1 (dry run)" >&2
}

dry_run=""
case "${DRY_RUN:-}" in
1 | true) dry_run=1 ;;
"" | 0 | false) ;;
*) die "DRY_RUN is '$DRY_RUN', want 1 or 0" 2 ;;
esac
bump=""
for arg in "$@"; do
	case "$arg" in
	--dry-run | -n) dry_run=1 ;;
	--help | -h)
		usage
		exit 0
		;;
	-*) die "unknown option: $arg" 2 ;;
	*)
		[[ -z "$bump" ]] || die "unexpected extra argument: $arg" 2
		bump="$arg"
		;;
	esac
done
bump="${bump:-patch}"

root="$(git rev-parse --show-toplevel)" || exit 1
cd "$root"

# Fail before anything is pushed, not halfway through make release. Only the
# tools this Makefile uses are needed.
for tool in gox github-release; do
	if grep -q "$tool" Makefile && ! command -v "$tool" >/dev/null; then
		problem "$tool is not on PATH (run: make deps)"
	fi
done
if grep -q wait-for-ci Makefile && ! command -v gh >/dev/null; then
	problem "gh is not on PATH; make release waits for CI with it (see https://cli.github.com)"
fi
if grep -q github-release Makefile && [[ -z "${GITHUB_TOKEN:-}" ]]; then
	problem "GITHUB_TOKEN is not set; github-release needs it"
fi

branch="$(git ls-remote --symref origin HEAD | sed -n 's#^ref: refs/heads/\(.*\)[[:space:]]HEAD$#\1#p')"
[[ -n "$branch" ]] || die "cannot tell the default branch of origin"
current_branch="$(git rev-parse --abbrev-ref HEAD)"
[[ "$current_branch" == "$branch" ]] || problem "on branch '$current_branch', but releases are made from '$branch'"
[[ -z "$(git status --porcelain)" ]] || problem "the working directory has uncommitted or untracked changes"

# Pull before reading the version, so a release made elsewhere is counted.
if [[ -z "$dry_run" ]]; then
	git pull --ff-only --tags origin "$branch"
	[[ "$(git rev-parse HEAD)" == "$(git rev-parse FETCH_HEAD)" ]] || die "'$branch' has commits that are not on origin; push them first"
fi

current="$(sed -n 's/^VERSION := //p' Makefile)"
[[ "$current" =~ ^v([0-9]+)\.([0-9]+)\.([0-9]+)$ ]] || die "VERSION in Makefile is '$current', want vMAJOR.MINOR.PATCH"
major="${BASH_REMATCH[1]}" minor="${BASH_REMATCH[2]}" patch="${BASH_REMATCH[3]}"
case "$bump" in
patch) new="v$major.$minor.$((patch + 1))" ;;
minor) new="v$major.$((minor + 1)).0" ;;
major) new="v$((major + 1)).0.0" ;;
*)
	new="v${bump#v}"
	[[ "$new" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "invalid bump '$bump', want patch, minor, major or vX.Y.Z" 2
	;;
esac
[[ "$new" != "$current" ]] || die "the version is already $current"
if git rev-parse -q --verify "refs/tags/$new" >/dev/null; then
	die "tag $new already exists"
fi

echo "Running tests (go test ./...)..."
go test ./... || die "tests failed; nothing was changed"

if [[ -n "$dry_run" ]]; then
	echo "[DRY RUN] $current -> $new. A release would commit and push that to $branch, then run make release."
	exit 0
fi

# sed -i.bak works in both GNU and BSD (macOS) sed; plain -i does not.
sed -i.bak "s/^VERSION := .*/VERSION := $new/" Makefile
rm Makefile.bak
git add Makefile
git commit -m "chore: bump version to $new"
git push origin "$branch"

# A release target can hide a failed upload behind its last command, so look
# for the tag that a published release has.
if ! make release || ! git ls-remote --exit-code origin "refs/tags/$new" >/dev/null; then
	die "make release failed, but the commit for $new is already pushed: fix the cause and run 'make release', not bump-release"
fi
echo "Released $new"
