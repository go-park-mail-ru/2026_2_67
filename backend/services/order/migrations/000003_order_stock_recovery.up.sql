SET search_path TO "order";

ALTER TABLE "order" ADD COLUMN stock_operation_id TEXT UNIQUE;

CREATE TABLE stock_operation_journal (
    operation_id TEXT PRIMARY KEY,
    request_items JSONB NOT NULL,
    decision TEXT NOT NULL CHECK (decision IN ('pending', 'commit', 'cancel')),
    stock_status TEXT CHECK (stock_status IN ('reserved', 'committed', 'cancelled')),
    order_id BIGINT REFERENCES "order"(id),
    attempts INTEGER NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    lease_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX stock_operation_journal_reconcile_idx
    ON stock_operation_journal (next_attempt_at, lease_until)
    WHERE decision = 'pending'
       OR (decision = 'commit' AND stock_status IS DISTINCT FROM 'committed')
       OR (decision = 'cancel' AND stock_status IS DISTINCT FROM 'cancelled');
