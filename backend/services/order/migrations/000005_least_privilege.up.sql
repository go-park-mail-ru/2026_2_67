ALTER DEFAULT PRIVILEGES IN SCHEMA "order" REVOKE USAGE, SELECT, UPDATE ON SEQUENCES FROM vibe_order;
ALTER DEFAULT PRIVILEGES IN SCHEMA "order" REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM vibe_order;
REVOKE USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA "order" FROM vibe_order;
REVOKE SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA "order" FROM vibe_order;

GRANT SELECT, INSERT ON "order".basket, "order".order_product TO vibe_order;
GRANT SELECT, INSERT, UPDATE, DELETE ON "order".basket_product TO vibe_order;
GRANT SELECT, INSERT, UPDATE ON "order".stock_operation_journal TO vibe_order;
GRANT SELECT, INSERT, UPDATE (order_status_id, updated_at) ON "order"."order" TO vibe_order;
GRANT SELECT ON "order".order_status TO vibe_order;
GRANT INSERT ON "order".order_notification TO vibe_order;
