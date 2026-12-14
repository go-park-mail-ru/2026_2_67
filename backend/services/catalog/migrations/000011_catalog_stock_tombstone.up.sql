SET search_path TO catalog;

ALTER TABLE stock_reservation
    ALTER COLUMN request_hash DROP NOT NULL;
