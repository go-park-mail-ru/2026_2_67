#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/../.."
test -s /opt/vibe/frontend/current/index.html
test -s /opt/vibe/frontend/current/service-worker.js
command -v crontab >/dev/null
docker compose config -q
docker compose pull certbot
docker compose build app
docker compose run --rm --no-deps -T app nginx -t
docker compose up -d --no-deps app
docker compose exec -T app test -s /srv/frontend/current/index.html
./deployments/https/certificate.sh issue
./deployments/https/check.sh

job="17 2,14 * * * cd '$PWD' && ./deployments/https/certificate.sh renew >> '$PWD/.certbot-renew.log' 2>&1"
if ! previous=$(LC_ALL=C crontab -l 2>&1); then
    case "$previous" in
        "no crontab for "*) previous="" ;;
        *) echo "$previous" >&2; exit 1 ;;
    esac
fi
if ! grep -Fxq "$job" <<< "$previous"; then
    printf '%s\n%s\n' "$previous" "$job" | crontab -
fi
