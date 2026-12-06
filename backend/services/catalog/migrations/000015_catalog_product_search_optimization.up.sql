CREATE INDEX product_keyword_fts_idx
    ON product_keyword
    USING GIN (to_tsvector('ru', keyword));

CREATE INDEX product_description_trgm_idx
    ON product
    USING GIN (COALESCE(description, '') gin_trgm_ops);

CREATE INDEX product_keyword_trgm_idx
    ON product_keyword
    USING GIN (keyword gin_trgm_ops);

CREATE INDEX product_picture_product_created_idx
    ON product_picture (product_id, created_at, id)
    INCLUDE (picture_url);
