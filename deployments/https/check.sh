#!/bin/sh
set -eu
cd "$(dirname "$0")/../.."
ip=$(docker compose exec -T app printenv SERVER_IP)
for path in / /service-worker.js /api/v1/onlineconf/runtime/frontend '/api/v1/products/search?query=test&limit=2'; do
    curl -fsS --noproxy '*' --connect-to "$ip:443:127.0.0.1:443" \
        --retry 5 --retry-connrefused --max-time 10 "https://$ip$path" -o /dev/null
done
