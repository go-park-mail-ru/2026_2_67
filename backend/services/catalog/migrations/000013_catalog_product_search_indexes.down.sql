DROP INDEX IF EXISTS product_available_discounted_price_desc_idx;
DROP INDEX IF EXISTS product_available_discounted_price_asc_idx;
DROP INDEX IF EXISTS product_available_created_idx;
ALTER TABLE product DROP COLUMN IF EXISTS discounted_price;
