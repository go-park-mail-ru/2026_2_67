DROP INDEX "order".order_buyer_recent_idx;
DROP INDEX "order".order_product_product_order_idx;
DROP INDEX "order".order_notification_unread_idx;
DROP INDEX "order".order_notification_order_id_idx;
DROP TRIGGER order_status_notification ON "order"."order";
ALTER FUNCTION "order".create_order_notification() RESET search_path;
