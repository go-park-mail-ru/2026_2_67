ALTER DEFAULT PRIVILEGES IN SCHEMA catalog REVOKE USAGE, SELECT, UPDATE ON SEQUENCES FROM vibe_catalog;
ALTER DEFAULT PRIVILEGES IN SCHEMA catalog REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM vibe_catalog;
REVOKE USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA catalog FROM vibe_catalog;
REVOKE SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA catalog FROM vibe_catalog;

GRANT SELECT ON catalog.product_keyword, catalog.category, catalog.seller, catalog.product_picture, catalog.promocode TO vibe_catalog;
GRANT SELECT, UPDATE (available_count, updated_at) ON catalog.product TO vibe_catalog;
GRANT SELECT, INSERT, UPDATE ON catalog.product_review, catalog.stock_reservation TO vibe_catalog;
GRANT SELECT, INSERT ON catalog.stock_reservation_item TO vibe_catalog;
