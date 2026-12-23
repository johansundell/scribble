#!/usr/bin/env bash
# Copies the backup archives of every scribble server on this machine to an S3
# bucket (#258). Cron runs it each night after the backups; see docs/deploy-vps.md
# for the setup.
#
# The archives in /opt/scribble/backups go to s3://<bucket>/scribble/, and those
# in /opt/scribble-<name>/backups to s3://<bucket>/scribble-<name>/. Nothing is
# deleted from the bucket: its lifecycle rule does that.
#
# If one server's upload fails, the others still run, and the script ends with
# an error.
#
# Usage: backup-to-s3.sh <bucket>
set -euo pipefail

# The folder that holds the servers. The tests change it in the environment.
ROOT="${ROOT:-/opt}"

BUCKET="${1:-}"
if [[ $# -ne 1 || ! "$BUCKET" =~ ^[a-z0-9][a-z0-9.-]+[a-z0-9]$ ]]; then
	echo "usage: backup-to-s3.sh <bucket> (the name only, without s3://)" >&2
	exit 2
fi

found=0
failed=0
for dir in "$ROOT"/scribble "$ROOT"/scribble-*; do
	[ -d "$dir/backups" ] || continue
	found=1
	name=$(basename "$dir")
	if aws s3 sync "$dir/backups" "s3://$BUCKET/$name/" \
		--exclude '*' --include 'scribble_*.db.gz' --no-progress; then
		echo "$name: ok"
	else
		echo "$name: FAILED" >&2
		failed=1
	fi
done

if [ "$found" = 0 ]; then
	echo "no backups folder in $ROOT/scribble or $ROOT/scribble-*" >&2
	exit 1
fi
exit "$failed"
