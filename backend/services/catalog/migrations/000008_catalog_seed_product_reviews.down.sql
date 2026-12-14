DELETE FROM product_review AS r
WHERE r.product_id BETWEEN 1 AND 42
  AND EXISTS (
      SELECT 1 FROM generate_series(1, CASE WHEN r.product_id = 3 THEN 60 ELSE 6 END) AS n
      WHERE r.buyer_id = ((r.product_id * 7 + n - 1) % 100) + 1
  );
