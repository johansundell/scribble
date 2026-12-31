#!/usr/bin/env bash
# Wait until the Go workflow (.github/workflows/go.yml) has passed for a commit
# pushed to GitHub. make release runs it before it publishes (#375).
#
# Usage: ./scripts/wait-for-ci.sh <full commit SHA>
#
# Exits with 1 if the run did not succeed, did not start or takes too long.
# CI_START_TIMEOUT, CI_TIMEOUT and CI_POLL are in seconds.
set -euo pipefail

sha="${1:?usage: $0 <full commit SHA>}"
start_timeout="${CI_START_TIMEOUT:-180}"
timeout="${CI_TIMEOUT:-1800}"
poll="${CI_POLL:-10}"

die() {
	echo "Error: $1" >&2
	exit 1
}
command -v gh >/dev/null || die "gh is not on PATH (see https://cli.github.com)"

echo "Waiting for CI on ${sha:0:12}..."
url="" # of the run, once there is one
while true; do
	# A failed request is tried again, like a run that is not there yet.
	run="$(gh run list --workflow go.yml --event push --commit "$sha" --limit 1 \
		--json status,url,conclusion --jq '.[] | "\(.status) \(.url) \(.conclusion)"')" || run=""
	if [[ -n "$run" ]]; then
		read -r status run_url conclusion <<<"$run"
		[[ -n "$url" ]] || echo "$run_url"
		url="$run_url"
		if [[ "$status" == completed ]]; then
			[[ "$conclusion" == success ]] || die "CI ended with '$conclusion', so nothing is published: $url"
			echo "CI passed."
			exit 0
		fi
	fi
	[[ -n "$url" ]] || ((SECONDS < start_timeout)) || die "no CI run found for $sha after ${start_timeout}s, so nothing is published. Is the commit pushed, and may gh read the workflow runs?"
	((SECONDS < timeout)) || die "CI has not finished after ${timeout}s, so nothing is published: $url"
	sleep "$poll"
done
