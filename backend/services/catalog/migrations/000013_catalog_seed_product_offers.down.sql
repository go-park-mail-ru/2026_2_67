SET search_path TO catalog;

DELETE FROM product
WHERE created_at >= '2026-11-02 12:00:00+00'::timestamptz
  AND created_at < '2026-11-03 01:00:00+00'::timestamptz
  AND seller_id IN (
      SELECT user_id
      FROM seller
      WHERE email LIKE 'seed.market-seller.%@example.test'
  );
