CREATE EXTENSION IF NOT EXISTS pg_stat_statements WITH SCHEMA public;
REVOKE CONNECT, TEMPORARY ON DATABASE vibe_market FROM PUBLIC;
GRANT CONNECT ON DATABASE vibe_market TO vibe_auth, vibe_catalog, vibe_order, vibe_onlineconf;
DO $$
DECLARE
    service_role text;
BEGIN
    FOREACH service_role IN ARRAY ARRAY['vibe_auth','vibe_catalog','vibe_order','vibe_onlineconf']
    LOOP
        EXECUTE format('ALTER ROLE %I SET statement_timeout = %L', service_role, '2s');
        EXECUTE format('ALTER ROLE %I SET lock_timeout = %L', service_role, '400ms');
    END LOOP;
END $$;
