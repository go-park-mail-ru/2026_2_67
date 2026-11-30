-- Service roles are deliberately NOLOGIN until isolation is explicitly enabled.
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'vibe_auth') THEN
        CREATE ROLE vibe_auth NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'vibe_catalog') THEN
        CREATE ROLE vibe_catalog NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'vibe_onlineconf') THEN
        CREATE ROLE vibe_onlineconf NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'vibe_order') THEN
        CREATE ROLE vibe_order NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT;
    END IF;
END
$$;

REVOKE ALL ON SCHEMA auth, catalog, "order", onlineconf FROM PUBLIC;
GRANT USAGE ON SCHEMA auth TO vibe_auth;
GRANT USAGE ON SCHEMA catalog TO vibe_catalog;
GRANT USAGE ON SCHEMA onlineconf TO vibe_onlineconf;
GRANT USAGE ON SCHEMA "order" TO vibe_order;
