DROP INDEX IF EXISTS product_search_text_trgm_idx;
ALTER TABLE product DROP COLUMN IF EXISTS search_text;
