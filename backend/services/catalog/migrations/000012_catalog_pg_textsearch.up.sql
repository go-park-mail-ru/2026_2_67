CREATE EXTENSION IF NOT EXISTS pg_textsearch;

CREATE INDEX product_search_bm25_idx ON product
    USING bm25 ((coalesce(name, '') || ' ' || coalesce(description, '')))
    WITH (text_config = 'catalog.ru');

CREATE INDEX product_name_search_bm25_idx ON product
    USING bm25 (name)
    WITH (text_config = 'catalog.ru');

CREATE INDEX product_description_search_bm25_idx ON product
    USING bm25 ((coalesce(description, '')))
    WITH (text_config = 'catalog.ru');

CREATE INDEX product_keyword_search_bm25_idx ON product_keyword
    USING bm25 (keyword)
    WITH (text_config = 'catalog.ru');

CREATE INDEX seller_search_bm25_idx ON seller
    USING bm25 ((coalesce(name, '') || ' ' || coalesce(description, '')))
    WITH (text_config = 'catalog.ru');

CREATE INDEX category_search_bm25_idx ON category
    USING bm25 (category)
    WITH (text_config = 'catalog.ru');
