package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	orderContract "vibe_market/backend/contracts/order"
	"vibe_market/backend/services/catalog/internal/products/domain"
	sellerDomain "vibe_market/backend/services/catalog/internal/sellers/domain"
)

func isFloatInvalid(n float64) bool {
	return n < 0 || math.IsNaN(n) || math.IsInf(n, 0)
}

func (r *ProductRepoPostgres) SearchByQuery(query string, limit uint) ([]domain.ProductSearchResult, error) {
	rows, err := r.db.Query(`
		WITH search_query AS (
			SELECT websearch_to_tsquery('ru', $1) AS query
		), matched_products AS MATERIALIZED (
			SELECT p.id, p.name, s.name AS seller_name,
				((coalesce(p.name, '') || ' ' || coalesce(p.description, '')) <@> to_bm25query($1, 'product_search_bm25_idx')) + 0 AS search_score
			FROM product p
			JOIN seller s ON s.user_id = p.seller_id
			CROSS JOIN search_query sq
			WHERE (p.fts @@ sq.query OR p.name ILIKE '%' || $1 || '%')
				AND p.available_count > 0
			ORDER BY ((coalesce(p.name, '') || ' ' || coalesce(p.description, '')) <@> to_bm25query($1, 'product_search_bm25_idx')) + 0, p.id DESC
			LIMIT $2
		)
		SELECT
			mp.id,
			mp.name,
			COALESCE(pp.picture_url, '') AS picture_url,
			mp.seller_name
		FROM matched_products mp
		LEFT JOIN LATERAL (
			SELECT pp_inner.picture_url
			FROM product_picture pp_inner
			WHERE pp_inner.product_id = mp.id
			ORDER BY pp_inner.id
			LIMIT 1
		) pp ON true
		ORDER BY mp.search_score, mp.id DESC;
		`, query, limit)
	if err != nil {
		return []domain.ProductSearchResult{}, fmt.Errorf("search products by query: %w", err)
	}
	defer rows.Close()

	products := make([]domain.ProductSearchResult, 0, limit)
	for rows.Next() {
		var product domain.ProductSearchResult
		if err := rows.Scan(&product.ID, &product.Name, &product.PictureURL, &product.SellerName); err != nil {
			return []domain.ProductSearchResult{}, fmt.Errorf("scan product search result: %w", err)
		}
		products = append(products, product)
	}
	if err := rows.Err(); err != nil {
		return []domain.ProductSearchResult{}, fmt.Errorf("read product search results: %w", err)
	}
	return products, nil
}

func productSearchFullTextMatch(queryPosition int, alias string) string {
	query := fmt.Sprintf("$%d", queryPosition)
	return fmt.Sprintf(`(to_tsvector('ru', COALESCE(%s.name, '')) @@ websearch_to_tsquery('ru', %s)
		OR EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %s.id
			AND to_tsvector('ru', pk.keyword) @@ websearch_to_tsquery('ru', %s))
		OR to_tsvector('ru', COALESCE(%s.description, '')) @@ websearch_to_tsquery('ru', %s))`, alias, query, alias, query, alias, query)
}

func productSearchSubstringMatch(queryPosition int, alias string) string {
	query := fmt.Sprintf("$%d", queryPosition)
	return fmt.Sprintf(`(%s.name ILIKE '%%' || %s || '%%'
		OR EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %s.id AND pk.keyword ILIKE '%%' || %s || '%%')
		OR COALESCE(%s.description, '') ILIKE '%%' || %s || '%%')`, alias, query, alias, query, alias, query)
}

func productSearchRank(queryPosition int, alias string, fullText bool) string {
	query := fmt.Sprintf("$%d", queryPosition)
	if !fullText {
		return fmt.Sprintf(`CASE
			WHEN %s.name ILIKE '%%' || %s || '%%' THEN 0
			WHEN EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %s.id AND pk.keyword ILIKE '%%' || %s || '%%') THEN 1
			ELSE 2
		END::double precision * 1000000000`, alias, query, alias, query)
	}
	fullTextMode := "FALSE"
	if fullText {
		fullTextMode = "TRUE"
	}
	return fmt.Sprintf(`CASE WHEN %s THEN CASE
		WHEN to_tsvector('ru', COALESCE(%s.name, '')) @@ websearch_to_tsquery('ru', %s) THEN 0
		WHEN EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %s.id
			AND to_tsvector('ru', pk.keyword) @@ websearch_to_tsquery('ru', %s)) THEN 1
		ELSE 2
	END::double precision * 1000000000 + CASE
		WHEN to_tsvector('ru', COALESCE(%s.name, '')) @@ websearch_to_tsquery('ru', %s)
			THEN COALESCE((COALESCE(%s.name, '') <@> to_bm25query(%s, 'product_name_search_bm25_idx')) + 0, 0)
		WHEN EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %s.id
			AND to_tsvector('ru', pk.keyword) @@ websearch_to_tsquery('ru', %s))
			THEN COALESCE((SELECT MIN((pk.keyword <@> to_bm25query(%s, 'product_keyword_search_bm25_idx')) + 0)
				FROM product_keyword pk WHERE pk.product_id = %s.id
				AND to_tsvector('ru', pk.keyword) @@ websearch_to_tsquery('ru', %s)), 0)
		ELSE COALESCE((COALESCE(%s.description, '') <@> to_bm25query(%s, 'product_description_search_bm25_idx')) + 0, 0)
	END ELSE CASE
		WHEN %s.name ILIKE '%%' || %s || '%%' THEN 0
		WHEN EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = %s.id AND pk.keyword ILIKE '%%' || %s || '%%') THEN 1
		ELSE 2
	END::double precision * 1000000000 END`,
		fullTextMode, alias, query, alias, query,
		alias, query, alias, query, alias, query, query, alias, query, alias, query, alias, query,
		alias, query)
}

func addLastViewedProductByCursor(cursor domain.Cursor, sortBy domain.SortByType, args []any, conditions []string) ([]any, []string) {
	switch sortBy {
	case domain.SortByNew:
		args = append(args, cursor.CreatedAt, cursor.ID)
		conditions = append(conditions, fmt.Sprintf("(p.created_at, p.id) < ($%d, $%d)", len(args)-1, len(args)))
	case domain.SortByAscPrice:
		args = append(args, cursor.Price, cursor.ID)
		conditions = append(conditions, fmt.Sprintf("(p.price > $%d OR (p.price = $%d AND p.id < $%d))", len(args)-1, len(args)-1, len(args)))
	case domain.SortByDescPrice:
		args = append(args, cursor.Price, cursor.ID)
		conditions = append(conditions, fmt.Sprintf("(p.price, p.id) < ($%d, $%d)", len(args)-1, len(args)))
	case domain.SortByBuyCount:
		args = append(args, cursor.BuyCount, cursor.ID)
		conditions = append(conditions, fmt.Sprintf("(p.buy_count, p.id) < ($%d, $%d)", len(args)-1, len(args)))
	case domain.SortByDescRating:
		args = append(args, cursor.Rating, cursor.ID)
		conditions = append(conditions, fmt.Sprintf("(reviews.rating, p.id) < ($%d, $%d)", len(args)-1, len(args)))
	case domain.SortByAscRating:
		args = append(args, cursor.Rating, cursor.ID)
		conditions = append(conditions, fmt.Sprintf("(reviews.rating > $%d OR (reviews.rating = $%d AND p.id < $%d))", len(args)-1, len(args)-1, len(args)))
	}
	return args, conditions
}

func sortingBySortBy(sortBy domain.SortByType) string {
	switch sortBy {
	case domain.SortByNew:
		return "p.created_at DESC, p.id DESC"
	case domain.SortByAscPrice:
		return "p.price ASC, p.id DESC"
	case domain.SortByDescPrice:
		return "p.price DESC, p.id DESC"
	case domain.SortByBuyCount:
		return "p.buy_count DESC, p.id DESC"
	case domain.SortByDescRating:
		return "reviews.rating DESC, p.id DESC"
	case domain.SortByAscRating:
		return "reviews.rating ASC, p.id DESC"
	default:
		return ""
	}
}

func validateSearchParams(params domain.ProductsSearchParams) error {
	switch params.SortBy {
	case domain.SortByNew, domain.SortByAscPrice, domain.SortByDescPrice,
		domain.SortByBuyCount, domain.SortByDescRating, domain.SortByAscRating:
	default:
		return domain.ErrSortByInvalid
	}
	if isFloatInvalid(params.PriceMin) || params.PriceMax != nil &&
		(isFloatInvalid(*params.PriceMax) || params.PriceMin > *params.PriceMax) {
		return domain.ErrPriceRangeInvalid
	}
	if isFloatInvalid(params.RatingMin) || params.RatingMin > 5 || params.RatingMax != nil &&
		(isFloatInvalid(*params.RatingMax) || *params.RatingMax > 5 || params.RatingMin > *params.RatingMax) {
		return domain.ErrRatingRangeInvalid
	}
	if params.Cursor != nil && params.SortBy == domain.SortByNew && params.Cursor.CreatedAt.IsZero() {
		return domain.ErrCursorInvalid
	}
	return nil
}

func addSearchCondition(args *[]any, conditions *[]string, condition string, value any) {
	*args = append(*args, value)
	*conditions = append(*conditions, fmt.Sprintf(condition, len(*args)))
}

func buildSearchFilters(params domain.ProductsSearchParams) (args []any, conditions []string, queryArgPosition int) {
	conditions = make([]string, 0, 8)
	args = make([]any, 0, 10)

	if len(params.Category) > 0 {
		placeholders := make([]string, 0, len(params.Category))
		for _, category := range params.Category {
			args = append(args, strings.ToLower(category))
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		}
		conditions = append(conditions, "LOWER(c.category) IN ("+strings.Join(placeholders, ", ")+")")
	}
	if len(params.Seller) != 0 {
		placeholders := make([]string, 0, len(params.Seller))
		for _, seller := range params.Seller {
			args = append(args, strings.ToLower(seller))
			placeholders = append(placeholders, fmt.Sprintf("$%d", len(args)))
		}
		conditions = append(conditions, "LOWER(s.name) IN ("+strings.Join(placeholders, ", ")+")")
	}
	if params.Query != "" {
		args = append(args, params.Query, "%"+params.Query+"%")
		queryArgPosition = len(args) - 1
		fullTextCondition := productSearchFullTextMatch(queryArgPosition, "p")
		substringCondition := productSearchSubstringMatch(len(args), "p")
		conditions = append(conditions, fmt.Sprintf(`(%s OR (
			NOT EXISTS (SELECT 1 FROM product full_text_product
				WHERE full_text_product.available_count > 0 AND %s)
			AND %s))`, fullTextCondition,
			strings.Replace(fullTextCondition, "p.", "full_text_product.", -1), substringCondition))
	}
	addSearchCondition(&args, &conditions, "p.discounted_price >= $%d", params.PriceMin)
	if params.PriceMax != nil {
		addSearchCondition(&args, &conditions, "p.discounted_price <= $%d", *params.PriceMax)
	}
	addSearchCondition(&args, &conditions, "p.available_count > $%d", 0)
	if params.RatingMin > 0 {
		addSearchCondition(&args, &conditions, "reviews.rating >= $%d", params.RatingMin)
	}
	if params.RatingMax != nil {
		addSearchCondition(&args, &conditions, "reviews.rating <= $%d", *params.RatingMax)
	}
	return args, conditions, queryArgPosition
}

func buildPriceQuery(conditions []string, withRating bool) string {
	ratingJoin := ""
	if withRating {
		ratingJoin = `
			LEFT JOIN LATERAL (
				SELECT COALESCE(AVG(pr.rating), 0)::double precision AS rating
				FROM product_review pr WHERE pr.product_id = p.id
			) reviews ON TRUE`
	}
	return `SELECT COALESCE(MIN(p.discounted_price), 0),
		COALESCE(MAX(p.discounted_price), 0)
		FROM product p
		JOIN category c ON c.id = p.category_id
		JOIN seller s ON s.user_id = p.seller_id` + ratingJoin + `
		WHERE ` + strings.Join(conditions, " AND ")
}

func (r *ProductRepoPostgres) searchPriceRange(params domain.ProductsSearchParams, args []any, conditions []string) (int, int, error) {
	priceQuery := buildPriceQuery(conditions, params.RatingMin > 0 || params.RatingMax != nil)
	var priceResultMin, priceResultMax int
	if err := r.db.QueryRow(priceQuery, args...).Scan(&priceResultMin, &priceResultMax); err != nil {
		return 0, 0, fmt.Errorf("search product price range: %w", err)
	}
	return priceResultMin, priceResultMax, nil
}

func (r *ProductRepoPostgres) hasFullTextProduct(query string) (bool, error) {
	var found bool
	if err := r.db.QueryRow(`SELECT EXISTS (
		SELECT 1 FROM product p
		WHERE p.available_count > 0 AND (to_tsvector('ru', COALESCE(p.name, '')) @@ websearch_to_tsquery('ru', $1)
			OR EXISTS (SELECT 1 FROM product_keyword pk WHERE pk.product_id = p.id
				AND to_tsvector('ru', pk.keyword) @@ websearch_to_tsquery('ru', $1))
			OR to_tsvector('ru', COALESCE(p.description, '')) @@ websearch_to_tsquery('ru', $1))
	)`, query).Scan(&found); err != nil {
		return false, fmt.Errorf("check full text product search: %w", err)
	}
	return found, nil
}

func (r *ProductRepoPostgres) searchSales(args []any) (string, string, []any, error) {
	if r.salesClient == nil {
		return "", "", nil, errors.New("клиент Order для статистики продаж не настроен")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	sales, err := r.salesClient.GetProductSales(ctx, &orderContract.GetProductSalesRequest{})
	if err != nil {
		return "", "", nil, err
	}
	if sales == nil {
		return "", "", nil, errors.New("order вернул пустой ответ статистики продаж")
	}
	if sales.Sales == nil {
		sales.Sales = []orderContract.ProductSales{}
	}
	salesJSON, err := json.Marshal(sales.Sales)
	if err != nil {
		return "", "", nil, err
	}
	args = append(args, string(salesJSON))
	return "p.buy_count,", fmt.Sprintf(`(SELECT p.*, COALESCE(sales.buy_count, 0) AS buy_count
		FROM product p LEFT JOIN (
			SELECT product_id, SUM(count) AS buy_count
			FROM json_to_recordset($%d::json) AS s(product_id bigint, count bigint)
			GROUP BY product_id
		) sales ON sales.product_id = p.id) p`, len(args)), args, nil
}

func (r *ProductRepoPostgres) Search(params domain.ProductsSearchParams) (domain.ProductsPage, error) {
	if err := validateSearchParams(params); err != nil {
		return domain.ProductsPage{}, err
	}

	hasCursor := params.Cursor != nil
	args, conditions, queryArgPosition := buildSearchFilters(params)
	var err error
	fullText := false
	if params.Query != "" {
		fullText, err = r.hasFullTextProduct(params.Query)
		if err != nil {
			return domain.ProductsPage{}, err
		}
	}
	priceResultMin, priceResultMax, err := r.searchPriceRange(params, args, conditions)
	if err != nil {
		return domain.ProductsPage{}, err
	}

	if hasCursor {
		conditionCount := len(conditions)
		args, conditions = addLastViewedProductByCursor(*params.Cursor, params.SortBy, args, conditions)
		if params.Query != "" {
			args = append(args, params.Cursor.ID)
			score := productSearchRank(queryArgPosition, "p", fullText)
			cursorScore := fmt.Sprintf("(SELECT %s FROM product cursor_product WHERE cursor_product.id = $%d)", productSearchRank(queryArgPosition, "cursor_product", fullText), len(args))
			conditions[conditionCount] = fmt.Sprintf("(%s > %s OR (%s = %s AND %s))", score, cursorScore, score, cursorScore, conditions[conditionCount])
		}
	}

	buyCountColumn := ""
	productSource := "product p"
	if params.SortBy == domain.SortByBuyCount {
		buyCountColumn, productSource, args, err = r.searchSales(args)
		if err != nil {
			return domain.ProductsPage{}, err
		}
	}
	query := `SELECT p.id, p.category_id, p.seller_id, p.price, p.discount, p.name,
		p.description, p.available_count, ` + buyCountColumn + ` p.created_at, p.updated_at,
		COALESCE((SELECT json_agg(pp.picture_url ORDER BY pp.created_at, pp.id)
			FROM product_picture pp WHERE pp.product_id = p.id), '[]'::json),
		reviews.rating, reviews.review_count, s.user_id, s.name, s.avatar_url
		FROM ` + productSource + `
		JOIN category c ON c.id = p.category_id
		JOIN seller s ON s.user_id = p.seller_id
		LEFT JOIN LATERAL (
			SELECT COALESCE(AVG(pr.rating), 0)::double precision AS rating, COUNT(*) AS review_count
			FROM product_review pr WHERE pr.product_id = p.id
		) reviews ON TRUE
		WHERE ` + strings.Join(conditions, " AND ")
	args = append(args, params.Limit+1)

	if len(params.Query) != 0 {
		query += " ORDER BY " + productSearchRank(queryArgPosition, "p", fullText) + ", " + sortingBySortBy(params.SortBy)
	} else {
		query += " ORDER BY " + sortingBySortBy(params.SortBy)
	}
	query += fmt.Sprintf(" LIMIT $%d", len(args))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return domain.ProductsPage{}, fmt.Errorf("search products: %w", err)
	}
	defer rows.Close()

	page := domain.ProductsPage{
		Products:       make([]domain.Product, 0, params.Limit),
		Sellers:        make([]sellerDomain.Seller, 0, params.Limit),
		PictureURLs:    make([][]string, 0, params.Limit),
		Ratings:        make([]float64, 0, params.Limit),
		ReviewCounts:   make([]uint, 0, params.Limit),
		PriceResultMin: priceResultMin,
		PriceResultMax: priceResultMax,
	}
	for rows.Next() {
		var (
			product      domain.Product
			seller       sellerDomain.Seller
			picturesJSON []byte
			rating       float64
			reviewCount  uint
			buyCount     uint
		)
		scanArgs := []any{
			&product.ID, &product.CategoryID, &product.SellerID, &product.Price,
			&product.Discount, &product.Name, &product.Description, &product.AvailableCount,
		}
		if params.SortBy == domain.SortByBuyCount {
			scanArgs = append(scanArgs, &buyCount)
		}
		scanArgs = append(scanArgs,
			&product.CreatedAt, &product.UpdatedAt, &picturesJSON, &rating, &reviewCount,
			&seller.UserID, &seller.Name, &seller.AvatarURL,
		)
		if err := rows.Scan(scanArgs...); err != nil {
			return domain.ProductsPage{}, fmt.Errorf("scan product: %w", err)
		}
		if len(page.Products) < int(params.Limit) {
			var pictureURLs []string
			if err := json.Unmarshal(picturesJSON, &pictureURLs); err != nil {
				return domain.ProductsPage{}, fmt.Errorf("decode product pictures: %w", err)
			}
			page.Products = append(page.Products, product)
			page.Sellers = append(page.Sellers, seller)
			page.PictureURLs = append(page.PictureURLs, pictureURLs)
			page.Ratings = append(page.Ratings, rating)
			page.ReviewCounts = append(page.ReviewCounts, reviewCount)
			page.BuyCounts = append(page.BuyCounts, buyCount)
		} else {
			lastProduct := page.Products[len(page.Products)-1]
			page.NextCursor = &domain.Cursor{ID: lastProduct.ID, SortBy: params.SortBy, Query: params.Query}
			switch params.SortBy {
			case domain.SortByNew:
				page.NextCursor.CreatedAt = lastProduct.CreatedAt
			case domain.SortByBuyCount:
				page.NextCursor.BuyCount = page.BuyCounts[len(page.BuyCounts)-1]
			case domain.SortByAscPrice, domain.SortByDescPrice:
				page.NextCursor.Price = lastProduct.Price
			case domain.SortByDescRating, domain.SortByAscRating:
				page.NextCursor.Rating = page.Ratings[len(page.Ratings)-1]
			}
		}
	}
	if err := rows.Err(); err != nil {
		return domain.ProductsPage{}, fmt.Errorf("read products: %w", err)
	}
	return page, nil
}
