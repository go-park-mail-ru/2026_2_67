CREATE TABLE product_keyword (
    product_id BIGINT NOT NULL REFERENCES product(id) ON DELETE CASCADE,
    keyword TEXT NOT NULL CHECK (LENGTH(TRIM(keyword)) > 0),
    PRIMARY KEY (product_id, keyword)
);
