CREATE OR REPLACE FUNCTION catalog.product_search_fts_update() RETURNS trigger AS $$
BEGIN
    NEW.search_text := NEW.name || ' ' || coalesce(NEW.description, '') || ' ' || coalesce((
        SELECT string_agg(pk.keyword, ' ')
        FROM catalog.product_keyword pk
        WHERE pk.product_id = NEW.id
    ), '');
    NEW.search_fts :=
        setweight(to_tsvector('catalog.ru', NEW.name), 'A')
        || setweight(to_tsvector('catalog.ru', coalesce(NEW.description, '')), 'B')
        || coalesce((
            SELECT setweight(to_tsvector('catalog.ru', string_agg(pk.keyword, ' ')), 'C')
            FROM catalog.product_keyword pk
            WHERE pk.product_id = NEW.id
        ), ''::tsvector);
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION catalog.refresh_product_search_fts() RETURNS trigger AS $$
DECLARE
    productID BIGINT;
BEGIN
    productID := CASE WHEN TG_OP = 'DELETE' THEN OLD.product_id ELSE NEW.product_id END;
    UPDATE catalog.product p
    SET search_fts =
        setweight(to_tsvector('catalog.ru', p.name), 'A')
        || setweight(to_tsvector('catalog.ru', coalesce(p.description, '')), 'B')
        || coalesce((
            SELECT setweight(to_tsvector('catalog.ru', string_agg(pk.keyword, ' ')), 'C')
            FROM catalog.product_keyword pk
            WHERE pk.product_id = p.id
        ), ''::tsvector),
        search_text = p.name || ' ' || coalesce(p.description, '') || ' ' || coalesce((
            SELECT string_agg(pk.keyword, ' ')
            FROM catalog.product_keyword pk
            WHERE pk.product_id = p.id
        ), '')
    WHERE p.id = productID;
    RETURN NULL;
END
$$ LANGUAGE plpgsql;
