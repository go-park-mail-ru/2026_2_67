SET search_path TO "order";

DROP TABLE IF EXISTS stock_operation_journal;
ALTER TABLE "order" DROP COLUMN IF EXISTS stock_operation_id;
