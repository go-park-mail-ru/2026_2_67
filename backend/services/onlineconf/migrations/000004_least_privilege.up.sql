ALTER DEFAULT PRIVILEGES IN SCHEMA onlineconf REVOKE USAGE, SELECT, UPDATE ON SEQUENCES FROM vibe_onlineconf;
ALTER DEFAULT PRIVILEGES IN SCHEMA onlineconf REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM vibe_onlineconf;
REVOKE USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA onlineconf FROM vibe_onlineconf;
REVOKE SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA onlineconf FROM vibe_onlineconf;

GRANT SELECT ON onlineconf.oc_admin TO vibe_onlineconf;
GRANT SELECT, INSERT, UPDATE, DELETE ON onlineconf.oc_config, onlineconf.oc_feature_flag TO vibe_onlineconf;
GRANT SELECT, INSERT ON onlineconf.oc_history TO vibe_onlineconf;
GRANT USAGE ON SEQUENCE onlineconf.oc_config_id_seq, onlineconf.oc_feature_flag_id_seq, onlineconf.oc_history_id_seq TO vibe_onlineconf;
