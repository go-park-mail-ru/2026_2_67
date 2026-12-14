SET search_path TO catalog;

-- Repeat each of the 150 products introduced by migration 000006 five times.
-- The five offers of one product use five different sellers. Seller numbers
-- are also different from the seller of the source offer.
WITH source_products AS (
    SELECT p.*, row_number() OVER (ORDER BY p.created_at, p.id)::integer AS product_number
    FROM product AS p
    JOIN seller AS s ON s.user_id = p.seller_id
    WHERE s.email LIKE 'seed.market-seller.%@example.test'
      AND p.created_at >= '2026-09-02 12:00:00+00'::timestamptz
      AND p.created_at <= '2026-10-28 12:00:00+00'::timestamptz
), offers AS (
    SELECT source_products.*, offer.offer_number,
           (ARRAY[-30, -15, 0, 15, 30])[offer.offer_number] AS price_change,
           ((source_products.product_number - 1 + (offer.offer_number - 1) * 16 + 1) % 80) + 1 AS seller_number
    FROM source_products
    CROSS JOIN generate_series(1, 5) AS offer(offer_number)
), inserted AS (
    INSERT INTO product (
        category_id, seller_id, price, discount, name, description,
        available_count, created_at, updated_at
    )
    SELECT offers.category_id,
           seller.user_id,
           ROUND(offers.price::numeric * (1 + offers.price_change / 100.0))::integer,
           offers.discount,
           offers.name,
           offers.description,
           offers.available_count,
           '2026-11-02 12:00:00+00'::timestamptz
               + ((offers.product_number - 1) * 5 + offers.offer_number - 1) * interval '1 minute',
           '2026-11-02 12:00:00+00'::timestamptz
               + ((offers.product_number - 1) * 5 + offers.offer_number - 1) * interval '1 minute'
    FROM offers
    JOIN seller
      ON seller.email = 'seed.market-seller.' || lpad(offers.seller_number::text, 3, '0') || '@example.test'
    RETURNING id, name, seller_id, created_at
)
INSERT INTO product_picture (product_id, picture_url)
SELECT inserted.id, picture.picture_url
FROM inserted
JOIN product AS source
  ON source.name = inserted.name
 AND source.created_at >= '2026-09-02 12:00:00+00'::timestamptz
 AND source.created_at <= '2026-10-28 12:00:00+00'::timestamptz
CROSS JOIN LATERAL (
    SELECT product_picture.picture_url
    FROM product_picture
    WHERE product_picture.product_id = source.id
) AS picture;

INSERT INTO product_keyword (product_id, keyword)
SELECT offer.id, keyword.keyword
FROM product AS offer
JOIN product AS source
  ON source.name = offer.name
 AND source.created_at >= '2026-09-02 12:00:00+00'::timestamptz
 AND source.created_at <= '2026-10-28 12:00:00+00'::timestamptz
 AND source.id <> offer.id
JOIN product_keyword AS keyword ON keyword.product_id = source.id
WHERE offer.created_at >= '2026-11-02 12:00:00+00'::timestamptz
  AND offer.created_at < '2026-11-03 01:00:00+00'::timestamptz
ON CONFLICT DO NOTHING;
