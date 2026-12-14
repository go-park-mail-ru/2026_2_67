#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
compose=db/hw3/compose

if [[ ! -f .env.hw3 ]]; then
    if docker volume inspect hw3pg18_postgres_data >/dev/null 2>&1; then
        echo 'У стенда уже есть том PostgreSQL. Восстановите его исходный .env.hw3.' >&2
        exit 1
    fi
    db/hw3/env.sh
fi

"$compose" config -q
"$compose" up -d --build
"$compose" ps -a

wait_http() {
    local url=$1
    for attempt in {1..60}; do
        if curl -fsS --max-time 4 "$url" >/dev/null 2>&1; then
            echo "Доступен $url"
            return
        fi
        sleep 2
    done
    echo "Сервис недоступен по адресу $url" >&2
    return 1
}

api="http://$("$compose" port app 8080)/api/v1"
wait_http "$api/products/4"
wait_http "$api/products/search?query=Apple&limit=2"
wait_http 'http://127.0.0.1:18050/-/ready'
wait_http 'http://127.0.0.1:18051/api/health'
"$compose" exec -T -u postgres db psql -X -v ON_ERROR_STOP=1 -d vibe_market \
    -c 'SHOW shared_preload_libraries' \
    -c 'SELECT extname, extversion FROM pg_extension ORDER BY extname'
