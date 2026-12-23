#!/usr/bin/env bash
# Installs a published GitHub release of the scribble server in every instance
# on this machine and restarts their services. The Deploy workflow
# (.github/workflows/deploy.yml) runs it over SSH; see docs/deploy-vps.md for
# the setup.
#
# The main server is /opt/scribble, with the service scribble-server. It goes
# first. Then comes every /opt/scribble-<name> that holds a scribble-server,
# such as the public demo (docs/demo.md), with the service scribble-<name>.
#
# If /healthz does not answer on the PORT in an instance's .env, that instance
# gets its previous binary back. The others are still updated, and the deploy
# ends with an error.
#
# Usage: deploy.sh vX.Y.Z
set -euo pipefail

# The folder that holds the instances, and how many seconds a service gets to
# answer. The tests change them in the environment.
ROOT="${ROOT:-/opt}"
HEALTH_TIMEOUT="${HEALTH_TIMEOUT:-30}"
BIN=scribble-server
REPO=johansundell/scribble

TAG="${1:-}"
if [[ ! "$TAG" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
	echo "usage: deploy.sh vX.Y.Z (got: '$TAG')" >&2
	exit 2
fi

case "$(uname -m)" in
	x86_64) ARCH=amd64 ;;
	aarch64 | arm64) ARCH=arm64 ;;
	*) echo "unsupported architecture: $(uname -m)" >&2; exit 2 ;;
esac

NAME="scribble_${TAG}_linux_${ARCH}"
URL="https://github.com/${REPO}/releases/download/${TAG}"

WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
cd "$WORK"

# make release publishes the release before it uploads the files, so a deploy
# started by the release event may have to wait for them. Each attempt is cut
# off after 2 minutes and the retries stop after 10, so a stalled connection
# can't hold up later deploys.
for f in "$NAME.tar.gz" "$NAME.sha512"; do
	curl -fsSL --connect-timeout 10 --max-time 120 \
		--retry 20 --retry-delay 15 --retry-max-time 600 --retry-all-errors \
		-o "$f" "$URL/$f"
done
sha512sum -c "$NAME.sha512"
# The archive also holds the CLI (and on amd64 the GUI). The server is
# installed, and sn beside every instance but the main server: the demo's
# nightly reset uses it.
tar -xzf "$NAME.tar.gz" "$BIN" sn

# port_of dir prints the port from PORT in dir/.env, which is host:port or
# :port, perhaps quoted. The last one wins, as in the server.
port_of() {
	sed -nE "s/^[[:space:]]*(export[[:space:]]+)?PORT[[:space:]]*=[[:space:]]*[\"']?[^\"'#[:space:]]*:([0-9]+).*/\2/p" "$1/.env" | tail -n 1
}

# deploy_to dir service [file...] installs the server, and the other files,
# into dir and restarts the service. If the service doesn't answer /healthz,
# the previous files are put back (a file that had none is removed) and it
# fails. Without a port to check, it fails before it changes anything.
deploy_to() {
	local dir=$1 service=$2 port health_url
	shift 2
	port=$(port_of "$dir")
	if [[ -z "$port" ]]; then
		echo "no PORT=host:port in $dir/.env; $service is not updated" >&2
		return 1
	fi
	health_url="http://127.0.0.1:$port/healthz"
	# The server goes last, so a failed swap of another file leaves the
	# running server as it was.
	local files=("$@" "$BIN") f

	# Swap each file with a rename, which is safe while the old one is running.
	for f in "${files[@]}"; do
		install -m 0755 "$f" "$dir/$f.new"
		rm -f "$dir/$f.prev"
		if [[ -e "$dir/$f" ]]; then
			cp -p "$dir/$f" "$dir/$f.prev"
		fi
	done
	for f in "${files[@]}"; do
		mv "$dir/$f.new" "$dir/$f"
	done

	if systemctl restart "$service"; then
		# Each request gets at most 5 seconds of the time to answer.
		local deadline=$((SECONDS + HEALTH_TIMEOUT))
		while ((SECONDS < deadline)); do
			if curl -fsS --max-time 5 -H 'Accept: application/json' "$health_url"; then
				echo
				echo "deployed $TAG to $service"
				return 0
			fi
			sleep 2
		done
		echo "$health_url did not answer after deploying $TAG; rolling back $service" >&2
	else
		echo "systemctl restart $service failed after deploying $TAG; rolling back" >&2
	fi

	for f in "${files[@]}"; do
		if [[ -e "$dir/$f.prev" ]]; then
			mv "$dir/$f.prev" "$dir/$f"
		else
			rm -f "$dir/$f"
		fi
	done
	systemctl restart "$service" || echo "restarting $service with the previous binary failed too" >&2
	return 1
}

results=()
failed=0

# deploy_instance dir service [file...] runs deploy_to and notes the result.
# The subshell stops at the first error without ending the deploy. It must not
# be part of an if or ||, because bash ignores set -e in there.
deploy_instance() {
	local status
	echo "--- $2"
	set +e
	(
		set -e
		deploy_to "$@"
	)
	status=$?
	set -e
	if ((status == 0)); then
		results+=("$2: ok")
	else
		results+=("$2: FAILED")
		failed=1
	fi
}

deploy_instance "$ROOT/scribble" scribble-server
for dir in "$ROOT"/scribble-*; do
	if [[ -e "$dir/$BIN" ]]; then
		deploy_instance "$dir" "${dir##*/}" sn
	fi
done

echo "--- results for $TAG"
printf '%s\n' "${results[@]}"
if ((failed)); then
	echo "deploying $TAG failed for at least one instance" >&2
	exit 1
fi
echo "deployed $TAG"
