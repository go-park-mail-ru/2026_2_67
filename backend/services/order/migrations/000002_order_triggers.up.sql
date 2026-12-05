CREATE OR REPLACE FUNCTION update_order_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END
$$ LANGUAGE plpgsql;

CREATE TRIGGER order_updated_at BEFORE UPDATE ON "order"
FOR EACH ROW EXECUTE FUNCTION update_order_updated_at();
CREATE TRIGGER basket_product_updated_at BEFORE UPDATE ON basket_product
FOR EACH ROW EXECUTE FUNCTION update_order_updated_at();

CREATE OR REPLACE FUNCTION create_order_notification() RETURNS trigger AS $$
BEGIN
    INSERT INTO order_notification (order_id, order_status_id, is_read)
    VALUES (NEW.id, NEW.order_status_id, FALSE);
    RETURN NEW;
END
$$ LANGUAGE plpgsql;
CREATE TRIGGER order_create_notification AFTER INSERT ON "order"
FOR EACH ROW EXECUTE FUNCTION create_order_notification();
