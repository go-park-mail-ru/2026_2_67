package common

import "fmt"

// ProductSearchCondition selects the same products for catalog search and filters.
func ProductSearchCondition(queryPosition int, alias string) string {
	query := fmt.Sprintf("$%d", queryPosition)
	return fmt.Sprintf(`(%[1]s.search_fts @@ websearch_to_tsquery('ru', %[2]s)
		OR (NOT EXISTS (SELECT 1 FROM product full_text_product
			WHERE full_text_product.available_count > 0
				AND full_text_product.search_fts @@ websearch_to_tsquery('ru', %[2]s))
			AND (%[1]s.name ILIKE '%%' || %[2]s || '%%'
				OR COALESCE(%[1]s.description, '') ILIKE '%%' || %[2]s || '%%'
				OR EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %[1]s.id
					AND pk.keyword ILIKE '%%' || %[2]s || '%%'))))`, alias, query)
}

func ProductSearchRank(queryPosition int, alias string, fullText bool) string {
	query := fmt.Sprintf("$%d", queryPosition)
	if !fullText {
		return fmt.Sprintf(`-(
			CASE WHEN EXISTS (SELECT 1 FROM product_keyword pk
				WHERE pk.product_id = %s.id AND pk.keyword ILIKE '%%' || %s || '%%') THEN 1000000.0 ELSE 0.0 END
			+ CASE WHEN %s.name ILIKE '%%' || %s || '%%' THEN 1000.0 ELSE 0.0 END
			+ CASE WHEN COALESCE(%s.description, '') ILIKE '%%' || %s || '%%' THEN 1.0 ELSE 0.0 END
		)`, alias, query, alias, query, alias, query)
	}
	return fmt.Sprintf(`-(
		CASE WHEN EXISTS (SELECT 1 FROM product_keyword exact_pk
			WHERE exact_pk.product_id = %s.id AND lower(btrim(exact_pk.keyword)) = lower(btrim(%s)))
			THEN 2000000000.0 ELSE 0.0 END
		+ CASE WHEN (SELECT to_tsvector('ru', COALESCE(string_agg(pk.keyword, ' '), ''))
			FROM product_keyword pk WHERE pk.product_id = %s.id)
			@@ websearch_to_tsquery('ru', %s) THEN 1000000000.0 ELSE 0.0 END
		+ COALESCE((SELECT ts_rank_cd(to_tsvector('ru', COALESCE(string_agg(pk.keyword, ' '), '')),
			websearch_to_tsquery('ru', %s))
			FROM product_keyword pk WHERE pk.product_id = %s.id), 0) * 100000
		+ CASE WHEN lower(btrim(%s.name)) = lower(btrim(%s)) THEN 100000.0 ELSE 0.0 END
		+ ts_rank_cd(to_tsvector('ru', COALESCE(%s.name, '')), websearch_to_tsquery('ru', %s)) * 1000
		+ ts_rank_cd(to_tsvector('ru', COALESCE(%s.description, '')), websearch_to_tsquery('ru', %s))
	)`, alias, query, alias, query, query, alias, alias, query, alias, query, alias, query)
}
