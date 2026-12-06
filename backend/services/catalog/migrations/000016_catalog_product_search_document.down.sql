DROP INDEX IF EXISTS product_search_fts_idx;
DROP INDEX IF EXISTS product_search_text_trgm_idx;
DROP TRIGGER IF EXISTS product_keyword_search_fts_trg ON product_keyword;
DROP TRIGGER IF EXISTS product_search_fts_trg ON product;
DROP FUNCTION IF EXISTS refresh_product_search_fts();
DROP FUNCTION IF EXISTS product_search_fts_update();
ALTER TABLE product DROP COLUMN IF EXISTS search_text;
ALTER TABLE product DROP COLUMN IF EXISTS search_fts;
