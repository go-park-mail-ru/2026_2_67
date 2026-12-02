DROP TRIGGER IF EXISTS category_fts_trg ON category;
DROP FUNCTION IF EXISTS category_fts_update();
DROP INDEX IF EXISTS category_fts_idx;
ALTER TABLE category DROP COLUMN IF EXISTS fts;

DROP TRIGGER IF EXISTS seller_fts_trg ON seller;
DROP FUNCTION IF EXISTS seller_fts_update();
DROP INDEX IF EXISTS seller_name_trgm_idx, seller_fts_idx;
ALTER TABLE seller DROP COLUMN IF EXISTS fts;

DROP TRIGGER IF EXISTS product_fts_trg ON product;
DROP FUNCTION IF EXISTS product_fts_update();
DROP INDEX IF EXISTS idx_product_name_trgm, idx_product_available_id, product_fts_idx;
ALTER TABLE product DROP COLUMN IF EXISTS fts;

DROP TEXT SEARCH CONFIGURATION IF EXISTS ru;
DROP TEXT SEARCH DICTIONARY IF EXISTS russian_hunspell;
