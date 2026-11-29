CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TEXT SEARCH DICTIONARY russian_hunspell (
    TEMPLATE = ispell,
    DictFile = ru_RU,
    AffFile = ru_RU,
    StopWords = russian
);
CREATE TEXT SEARCH CONFIGURATION ru_hunspell (COPY = russian);
ALTER TEXT SEARCH CONFIGURATION ru_hunspell
    ALTER MAPPING FOR hword, hword_part, word
    WITH russian_hunspell, russian_stem;
ALTER TEXT SEARCH CONFIGURATION ru_hunspell RENAME TO ru;

ALTER TABLE product ADD COLUMN fts TSVECTOR;
UPDATE product SET fts =
      setweight(to_tsvector('ru', name), 'A')
   || setweight(to_tsvector('ru', coalesce(description, '')), 'B');
ALTER TABLE product ALTER COLUMN fts SET NOT NULL;
CREATE INDEX product_fts_idx ON product USING GIN (fts);
CREATE INDEX idx_product_available_id ON product (id DESC) WHERE available_count > 0;
CREATE INDEX idx_product_name_trgm ON product USING GIN (name gin_trgm_ops);

CREATE FUNCTION product_fts_update() RETURNS trigger AS $$
BEGIN
    NEW.fts := setweight(to_tsvector('ru', NEW.name), 'A')
        || setweight(to_tsvector('ru', coalesce(NEW.description, '')), 'B');
    RETURN NEW;
END
$$ LANGUAGE plpgsql;
CREATE TRIGGER product_fts_trg
BEFORE INSERT OR UPDATE OF name, description ON product
FOR EACH ROW EXECUTE FUNCTION product_fts_update();

ALTER TABLE seller ADD COLUMN fts TSVECTOR;
UPDATE seller SET fts =
      setweight(to_tsvector('ru', name), 'A')
   || setweight(to_tsvector('ru', coalesce(description, '')), 'B');
ALTER TABLE seller ALTER COLUMN fts SET NOT NULL;
CREATE INDEX seller_fts_idx ON seller USING GIN (fts);
CREATE INDEX seller_name_trgm_idx ON seller USING GIN (name gin_trgm_ops);

CREATE FUNCTION seller_fts_update() RETURNS trigger AS $$
BEGIN
    NEW.fts := setweight(to_tsvector('ru', NEW.name), 'A')
        || setweight(to_tsvector('ru', coalesce(NEW.description, '')), 'B');
    RETURN NEW;
END
$$ LANGUAGE plpgsql;
CREATE TRIGGER seller_fts_trg
BEFORE INSERT OR UPDATE OF name, description ON seller
FOR EACH ROW EXECUTE FUNCTION seller_fts_update();

ALTER TABLE category ADD COLUMN fts TSVECTOR;
UPDATE category SET fts = setweight(to_tsvector('ru', category), 'A');
ALTER TABLE category ALTER COLUMN fts SET NOT NULL;
CREATE INDEX category_fts_idx ON category USING GIN (fts);

CREATE FUNCTION category_fts_update() RETURNS trigger AS $$
BEGIN
    NEW.fts := setweight(to_tsvector('ru', NEW.category), 'A');
    RETURN NEW;
END
$$ LANGUAGE plpgsql;
CREATE TRIGGER category_fts_trg
BEFORE INSERT OR UPDATE OF category ON category
FOR EACH ROW EXECUTE FUNCTION category_fts_update();
