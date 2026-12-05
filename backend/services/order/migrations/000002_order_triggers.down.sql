DROP TRIGGER IF EXISTS order_create_notification ON "order";
DROP FUNCTION IF EXISTS create_order_notification();
DROP TRIGGER IF EXISTS basket_product_updated_at ON basket_product;
DROP TRIGGER IF EXISTS order_updated_at ON "order";
DROP FUNCTION IF EXISTS update_order_updated_at();
