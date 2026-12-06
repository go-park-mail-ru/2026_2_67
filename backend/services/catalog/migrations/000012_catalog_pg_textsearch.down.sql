DROP INDEX IF EXISTS category_search_bm25_idx;
DROP INDEX IF EXISTS seller_search_bm25_idx;
DROP INDEX IF EXISTS product_keyword_search_bm25_idx;
DROP INDEX IF EXISTS product_description_search_bm25_idx;
DROP INDEX IF EXISTS product_name_search_bm25_idx;
DROP INDEX IF EXISTS product_search_bm25_idx;

DROP EXTENSION IF EXISTS pg_textsearch;
