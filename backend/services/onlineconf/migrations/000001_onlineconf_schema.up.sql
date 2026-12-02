CREATE SCHEMA IF NOT EXISTS onlineconf;
SET search_path TO onlineconf;

CREATE TABLE oc_config (
    id BIGSERIAL PRIMARY KEY, key TEXT NOT NULL, scope TEXT NOT NULL,
    value_type TEXT NOT NULL, value JSONB NOT NULL, description TEXT NOT NULL DEFAULT '',
    created_by BIGINT NOT NULL, updated_by BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(scope, key)
);
CREATE TABLE oc_feature_flag (
    id BIGSERIAL PRIMARY KEY, key TEXT NOT NULL, scope TEXT NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT FALSE, rollout_percent INT NOT NULL DEFAULT 0,
    whitelist BIGINT[] NOT NULL DEFAULT '{}', blacklist BIGINT[] NOT NULL DEFAULT '{}',
    description TEXT NOT NULL DEFAULT '', created_by BIGINT NOT NULL, updated_by BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(), updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(scope, key)
);
CREATE TABLE oc_history (
    id BIGSERIAL PRIMARY KEY, entity_type TEXT NOT NULL, entity_id BIGINT NOT NULL,
    entity_key TEXT NOT NULL, scope TEXT NOT NULL, action TEXT NOT NULL,
    old_value JSONB, new_value JSONB, changed_by BIGINT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE oc_admin (user_id BIGINT PRIMARY KEY, role TEXT NOT NULL DEFAULT 'admin', created_at TIMESTAMPTZ NOT NULL DEFAULT NOW());
