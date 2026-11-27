#!/usr/bin/env bash
# Builds and starts the stack from the commit checked out here. The commit goes
# into deploy/.env, so the site's source link names exactly the code that runs.
set -euo pipefail
cd "$(dirname "$0")"
if [ -n "$(git status --porcelain --untracked-files=no)" ]; then
	echo "Uncommitted changes: the running code would differ from the published source." >&2
	exit 1
fi
sed -i '/^GIT_COMMIT=/d; /^$/d' .env
printf '\nGIT_COMMIT=%s\n' "$(git rev-parse HEAD)" >> .env
docker compose up -d --build --remove-orphans
