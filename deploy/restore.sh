#!/usr/bin/env bash
# Replaces the database with a backup snapshot. Videos are not in backups:
# posts whose video is missing fail and say so.
# Usage: deploy/restore.sh latest | SNAPSHOT_ID   (list: see docs/DEPLOY.md)
set -euo pipefail
cd "$(dirname "$0")"
snapshot=${1:?usage: restore.sh latest|SNAPSHOT_ID}

read -rp "Replace the database with snapshot '$snapshot'? Type RESTORE: " answer
[ "$answer" = RESTORE ] || { echo "Stopped, nothing changed."; exit 1; }

dump=$(mktemp -d)
trap 'rm -rf "$dump"' EXIT
tools() { docker compose run --rm --no-deps "$@"; }

# fetch the dump before touching anything, so a bad snapshot changes nothing
tools -T backup dump --host postinone "$snapshot" /backup/db/postinone.dump > "$dump/postinone.dump"
test -s "$dump/postinone.dump"

docker compose stop app
docker compose up -d --wait db
docker compose exec -T db dropdb -U postinone --force --if-exists postinone
docker compose exec -T db createdb -U postinone postinone
docker compose exec -T db pg_restore -U postinone -d postinone --no-owner --exit-on-error < "$dump/postinone.dump"

echo "Restored. Start the app with deploy/up.sh"
