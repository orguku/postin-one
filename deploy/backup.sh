#!/usr/bin/env bash
# Daily off-site backup of the database dump, encrypted by restic before it
# leaves the server. Videos are not backed up: they are short-lived copies the
# users still have. Keeps 14 daily snapshots (Privacy Policy says so).
set -euo pipefail
cd "$(dirname "$0")"

dump=$(mktemp -d)
trap 'rm -rf "$dump"' EXIT
# dump first: a failed dump stops here, before a broken snapshot is saved
docker compose exec -T db pg_dump -U postinone -Fc postinone > "$dump/postinone.dump"
test -s "$dump/postinone.dump"

restic() { docker compose run --rm --no-deps -v "$dump:/backup/db:ro" backup "$@"; }
restic backup --host postinone /backup
restic forget --host postinone --keep-daily 14 --prune
echo "backup done $(date -Is)"
