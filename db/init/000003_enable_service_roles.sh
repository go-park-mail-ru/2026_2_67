#!/bin/sh
set -eu

if [ "${DB_ISOLATION_ENABLED:-false}" != "true" ]; then
    exit 0
fi

: "${AUTH_DB_PASSWORD:?AUTH_DB_PASSWORD is required when DB_ISOLATION_ENABLED=true}"
: "${CATALOG_DB_PASSWORD:?CATALOG_DB_PASSWORD is required when DB_ISOLATION_ENABLED=true}"
: "${ONLINECONF_DB_PASSWORD:?ONLINECONF_DB_PASSWORD is required when DB_ISOLATION_ENABLED=true}"
: "${ORDER_DB_PASSWORD:?ORDER_DB_PASSWORD is required when DB_ISOLATION_ENABLED=true}"

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
    --set=auth_password="$AUTH_DB_PASSWORD" \
    --set=catalog_password="$CATALOG_DB_PASSWORD" \
    --set=onlineconf_password="$ONLINECONF_DB_PASSWORD" \
    --set=order_password="$ORDER_DB_PASSWORD" <<'SQL'
ALTER ROLE vibe_auth LOGIN PASSWORD :'auth_password';
ALTER ROLE vibe_catalog LOGIN PASSWORD :'catalog_password';
ALTER ROLE vibe_onlineconf LOGIN PASSWORD :'onlineconf_password';
ALTER ROLE vibe_order LOGIN PASSWORD :'order_password';
SQL
