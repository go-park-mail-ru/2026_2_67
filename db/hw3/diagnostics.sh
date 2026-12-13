#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
compose=db/hw3/compose
admin() {
    "$compose" exec -T -u postgres db psql -X -v ON_ERROR_STOP=1 -d vibe_market "$@"
}
catalog() {
    "$compose" exec -T db sh -c 'PGPASSWORD="$CATALOG_DB_PASSWORD" exec psql -X -h db -U vibe_catalog -d vibe_market -v ON_ERROR_STOP=1 -v VERBOSITY=verbose "$@"' sh "$@"
}
expect_error() {
    local output
    if output=$(catalog -c "$2" 2>&1); then
        echo "Ожидалась ошибка $1" >&2
        exit 1
    fi
    echo "$output"
    grep -q "ERROR:  $1:" <<< "$output"
}
admin <<'SQL'
SHOW server_version;
SELECT name, setting, unit, sourcefile, pending_restart FROM pg_settings
WHERE sourcefile LIKE '/etc/hw3/%' ORDER BY name;
SELECT type, database, user_name, address, auth_method, error FROM pg_hba_file_rules;
SELECT usename, application_name, state, count(*) FROM pg_stat_activity
WHERE datname=current_database() GROUP BY 1,2,3;
SELECT rolname, rolsuper, rolcreatedb, rolcreaterole, rolcanlogin
FROM pg_roles WHERE rolname LIKE 'vibe_%';
SELECT r.rolname, s.calls, round(s.mean_exec_time::numeric,2) AS mean_ms,
       left(ltrim(s.query),80) AS sql
FROM pg_stat_statements s JOIN pg_roles r ON r.oid=s.userid
WHERE r.rolname LIKE 'vibe_%' ORDER BY calls DESC LIMIT 15;
SQL
catalog -c 'SELECT current_user' -c 'SHOW statement_timeout' -c 'SHOW lock_timeout'
expect_error 42501 'DELETE FROM catalog.category WHERE false'
expect_error 57014 'SELECT pg_sleep(3)'
admin -c 'BEGIN; SELECT pg_advisory_xact_lock(6731); SELECT pg_sleep(5); ROLLBACK' >/dev/null &
holder=$!
for i in {1..20}; do
    if [[ $(admin -Atc "SELECT EXISTS(SELECT FROM pg_locks WHERE locktype='advisory' AND objid=6731 AND granted)") == t ]]; then
        break
    fi
    sleep 0.1
done
expect_error 55P03 'SELECT pg_advisory_xact_lock(6731)'
wait "$holder"
catalog -c 'SELECT id, name, pg_sleep(0.35) FROM catalog.product ORDER BY id LIMIT 1'
"$compose" exec -T -u postgres db sh -ec '
cd "$PGDATA"
file=$(psql -XAt -d vibe_market -c "SELECT pg_current_logfile()")
grep -E "ERROR:|duration:.*(plan:|pg_sleep)" "$file" | tail -12
grep -A6 "user=vibe_catalog.*plan:" "$file" | tail -7
pgbadger -f stderr --prefix "%t [%p]: user=%u,db=%d,app=%a,client=%h " -o /tmp/hw3.html "$file"
'
"$compose" cp db:/tmp/hw3.html ./pgbadger.html
