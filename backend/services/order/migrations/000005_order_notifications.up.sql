CREATE TRIGGER order_status_notification
AFTER UPDATE OF order_status_id ON "order"."order"
FOR EACH ROW WHEN (OLD.order_status_id IS DISTINCT FROM NEW.order_status_id)
EXECUTE FUNCTION "order".create_order_notification();

ALTER FUNCTION "order".create_order_notification() SET search_path = "order", pg_catalog;
CREATE INDEX order_notification_order_id_idx ON "order".order_notification (order_id, id DESC);
CREATE INDEX order_notification_unread_idx ON "order".order_notification (order_id) WHERE NOT is_read;
CREATE INDEX order_product_product_order_idx ON "order".order_product (product_id, order_id);
CREATE INDEX order_buyer_recent_idx ON "order"."order" (buyer_id, id DESC);
