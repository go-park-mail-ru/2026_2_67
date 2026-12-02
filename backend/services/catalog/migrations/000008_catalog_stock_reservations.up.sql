SET search_path TO catalog;

CREATE TABLE stock_reservation (
    operation_id TEXT PRIMARY KEY,
    request_hash TEXT,
    status TEXT NOT NULL CHECK (status IN ('reserved', 'committed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE stock_reservation_item (
    operation_id TEXT NOT NULL REFERENCES stock_reservation(operation_id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES product(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL CHECK (quantity > 0),
    snapshot JSONB NOT NULL,
    PRIMARY KEY (operation_id, product_id)
);
