ALTER TABLE product
    ADD COLUMN discounted_price BIGINT GENERATED ALWAYS AS
        (price::BIGINT * (100 - discount) / 100) STORED;

CREATE INDEX product_available_created_idx
    ON product (created_at DESC, id DESC)
    WHERE available_count > 0;

CREATE INDEX product_available_discounted_price_asc_idx
    ON product (discounted_price ASC, id DESC)
    WHERE available_count > 0;

CREATE INDEX product_available_discounted_price_desc_idx
    ON product (discounted_price DESC, id DESC)
    WHERE available_count > 0;
