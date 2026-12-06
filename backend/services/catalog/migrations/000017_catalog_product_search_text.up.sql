ALTER TABLE product
    ADD COLUMN IF NOT EXISTS search_text TEXT NOT NULL DEFAULT '';

CREATE OR REPLACE FUNCTION product_search_fts_update() RETURNS trigger AS $$
BEGIN
    NEW.search_text := NEW.name || ' ' || coalesce(NEW.description, '') || ' ' || coalesce((
        SELECT string_agg(pk.keyword, ' ')
        FROM product_keyword pk
        WHERE pk.product_id = NEW.id
    ), '');
    NEW.search_fts :=
        setweight(to_tsvector('ru', NEW.name), 'A')
        || setweight(to_tsvector('ru', coalesce(NEW.description, '')), 'B')
        || coalesce((
            SELECT setweight(to_tsvector('ru', string_agg(pk.keyword, ' ')), 'C')
            FROM product_keyword pk
            WHERE pk.product_id = NEW.id
        ), ''::tsvector);
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION refresh_product_search_fts() RETURNS trigger AS $$
DECLARE
    productID BIGINT;
BEGIN
    productID := CASE WHEN TG_OP = 'DELETE' THEN OLD.product_id ELSE NEW.product_id END;
    UPDATE product p
    SET search_fts =
        setweight(to_tsvector('ru', p.name), 'A')
        || setweight(to_tsvector('ru', coalesce(p.description, '')), 'B')
        || coalesce((
            SELECT setweight(to_tsvector('ru', string_agg(pk.keyword, ' ')), 'C')
            FROM product_keyword pk
            WHERE pk.product_id = p.id
        ), ''::tsvector),
        search_text = p.name || ' ' || coalesce(p.description, '') || ' ' || coalesce((
            SELECT string_agg(pk.keyword, ' ')
            FROM product_keyword pk
            WHERE pk.product_id = p.id
        ), '')
    WHERE p.id = productID;
    RETURN NULL;
END
$$ LANGUAGE plpgsql;

UPDATE product p
SET search_text = p.name || ' ' || coalesce(p.description, '') || ' ' || coalesce((
        SELECT string_agg(pk.keyword, ' ')
        FROM product_keyword pk
        WHERE pk.product_id = p.id
    ), '');

CREATE INDEX IF NOT EXISTS product_search_text_trgm_idx
    ON product USING GIN (search_text gin_trgm_ops);
