package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"vibe_market/backend/pkg/database"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/catalog"
	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/common"
)

type BasketRepoPostgres struct {
	db                *sql.DB
	buyerClient       auth.BuyerServiceClient
	pickupPointClient auth.PickupPointServiceClient
	catalogClient     catalog.CatalogServiceClient
}

func NewBasketRepo(db *sql.DB, buyerClient auth.BuyerServiceClient, pickupPointClient auth.PickupPointServiceClient, catalogClient catalog.CatalogServiceClient) *BasketRepoPostgres {
	return &BasketRepoPostgres{db: db, buyerClient: buyerClient, pickupPointClient: pickupPointClient, catalogClient: catalogClient}
}

func (r *BasketRepoPostgres) ensureBuyerExists(buyerID int64) error {
	response, err := r.buyerClient.CheckBuyerExists(context.Background(), &auth.CheckBuyerExistsRequest{BuyerID: buyerID})
	if err != nil {
		return fmt.Errorf("проверка покупателя: %w", err)
	}
	if response == nil || !response.Exists {
		return domain.ErrBuyerNotFound
	}
	return nil
}

func (r *BasketRepoPostgres) ensureBasketExists(buyerID int64) error {
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	_, err := r.db.ExecContext(dbCtx, "INSERT INTO basket (buyer_id) VALUES ($1) ON CONFLICT (buyer_id) DO NOTHING;", buyerID)
	if err != nil {
		return fmt.Errorf("создание корзины: %w", err)
	}
	return nil
}

func (r *BasketRepoPostgres) GetBasket(buyerID int64) (domain.BasketSummary, error) {
	if err := r.ensureBuyerExists(buyerID); err != nil {
		return domain.BasketSummary{}, err
	}
	if err := r.ensureBasketExists(buyerID); err != nil {
		return domain.BasketSummary{}, err
	}
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	rows, err := r.db.QueryContext(dbCtx, `SELECT bp.product_id, bp.count FROM basket b
		JOIN basket_product bp ON bp.basket_id = b.id
		WHERE b.buyer_id = $1 ORDER BY bp.created_at, bp.product_id`, buyerID)
	if err != nil {
		return domain.BasketSummary{}, fmt.Errorf("получение корзины: %w", err)
	}
	defer rows.Close()
	var items []domain.BasketItem
	var ids []int64
	for rows.Next() {
		var item domain.BasketItem
		if err := rows.Scan(&item.ProductID, &item.Count); err != nil {
			return domain.BasketSummary{}, fmt.Errorf("чтение товара корзины: %w", err)
		}
		items = append(items, item)
		ids = append(ids, item.ProductID)
	}
	if err := rows.Err(); err != nil {
		return domain.BasketSummary{}, fmt.Errorf("чтение корзины: %w", err)
	}
	if err := rows.Close(); err != nil {
		return domain.BasketSummary{}, fmt.Errorf("закрытие строк корзины: %w", err)
	}
	summary := domain.BasketSummary{Items: make([]domain.BasketItem, 0)}
	if len(ids) == 0 {
		return summary, nil
	}
	response, err := r.catalogClient.GetProducts(context.Background(), &catalog.GetProductsRequest{ProductIDs: ids})
	if err != nil {
		return domain.BasketSummary{}, fmt.Errorf("получение товаров корзины: %w", err)
	}
	if response == nil {
		return domain.BasketSummary{}, errors.New("каталог вернул пустой ответ товаров корзины")
	}
	products := make(map[int64]catalog.Product, len(response.Products))
	for _, product := range response.Products {
		products[product.ID] = product
	}
	for _, item := range items {
		product, ok := products[item.ProductID]
		if !ok {
			// The former INNER JOIN product removed deleted products from the basket.
			continue
		}
		item.CategoryName, item.CategoryID = product.CategoryName, product.CategoryID
		item.Name, item.SellerName = product.Name, product.SellerName
		if len(product.PictureURLs) > 0 {
			item.PictureURL = product.PictureURLs[0]
		}
		item.Price, item.Discount = int(product.Price), int(product.Discount)
		item.AvailableCount = int(product.AvailableCount)
		item.PriceResult = common.CalcPriceWithDiscount(item.Price, uint(item.Discount))
		summary.BasketSum += item.Price * item.Count
		summary.BasketSumResult += item.PriceResult * item.Count
		summary.Items = append(summary.Items, item)
	}
	return summary, nil
}

func (r *BasketRepoPostgres) AddProduct(buyerID int64, productID int64, count int) error {
	if count <= 0 {
		return domain.ErrCountInvalid
	}
	if err := r.ensureBuyerExists(buyerID); err != nil {
		return err
	}
	response, err := r.catalogClient.GetProducts(context.Background(), &catalog.GetProductsRequest{ProductIDs: []int64{productID}})
	if err != nil {
		return fmt.Errorf("проверка товара: %w", err)
	}
	if response == nil || len(response.Products) == 0 {
		return domain.ErrProductNotFound
	}
	if err := r.ensureBasketExists(buyerID); err != nil {
		return err
	}
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	var currentCount int
	err = r.db.QueryRowContext(dbCtx, `SELECT bp.count FROM basket b JOIN basket_product bp ON bp.basket_id = b.id
		WHERE b.buyer_id = $1 AND bp.product_id = $2`, buyerID, productID).Scan(&currentCount)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("проверка количества в корзине: %w", err)
	}
	if currentCount+count > int(response.Products[0].AvailableCount) {
		return domain.ErrCountExceeded
	}
	_, err = r.db.ExecContext(dbCtx, `INSERT INTO basket_product (basket_id, product_id, count)
		SELECT b.id, $2, $3 FROM basket b WHERE b.buyer_id = $1
		ON CONFLICT (basket_id, product_id)
		DO UPDATE SET count = basket_product.count + EXCLUDED.count, updated_at = NOW()`, buyerID, productID, count)
	if err != nil {
		return fmt.Errorf("добавление товара в корзину: %w", err)
	}
	return nil
}

func (r *BasketRepoPostgres) UpdateProductCount(buyerID int64, productID int64, count int) error {
	if count < 0 {
		return domain.ErrCountInvalid
	}
	if err := r.ensureBuyerExists(buyerID); err != nil {
		return err
	}
	dbCtx, cancelDB := database.Timeout(context.Background())
	defer cancelDB()
	var exists int
	err := r.db.QueryRowContext(dbCtx, `SELECT 1 FROM basket b JOIN basket_product bp ON bp.basket_id = b.id
		WHERE b.buyer_id = $1 AND bp.product_id = $2`, buyerID, productID).Scan(&exists)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrProductNotFoundInBasket
	}
	if err != nil {
		return fmt.Errorf("проверка товара в корзине: %w", err)
	}
	response, err := r.catalogClient.GetProducts(context.Background(), &catalog.GetProductsRequest{ProductIDs: []int64{productID}})
	if err != nil {
		return fmt.Errorf("проверка товара: %w", err)
	}
	if response == nil || len(response.Products) == 0 {
		return domain.ErrProductNotFoundInBasket
	}
	if count > int(response.Products[0].AvailableCount) {
		return domain.ErrCountExceeded
	}
	writeCtx, cancelWrite := database.Timeout(context.Background())
	defer cancelWrite()
	if count == 0 {
		_, err = r.db.ExecContext(writeCtx, `DELETE FROM basket_product WHERE basket_id = (SELECT id FROM basket WHERE buyer_id = $1)
			AND product_id = $2`, buyerID, productID)
		if err != nil {
			return fmt.Errorf("удаление товара из корзины: %w", err)
		}
		return nil
	}
	_, err = r.db.ExecContext(writeCtx, `UPDATE basket_product SET count = $3, updated_at = NOW()
		WHERE basket_id = (SELECT id FROM basket WHERE buyer_id = $1) AND product_id = $2`, buyerID, productID, count)
	if err != nil {
		return fmt.Errorf("обновление товара в корзине: %w", err)
	}
	return nil
}

func (r *BasketRepoPostgres) GetNearestPickupPoint(lat, lng float64) (domain.PickupPoint, error) {
	response, err := r.pickupPointClient.GetNearestPickupPoint(context.Background(), &auth.GetNearestPickupPointRequest{Latitude: lat, Longitude: lng})
	if err != nil {
		return domain.PickupPoint{}, fmt.Errorf("получение ближайшего пункта выдачи: %w", err)
	}
	if response == nil || response.PickupPoint == nil {
		return domain.PickupPoint{}, domain.ErrNoPickupPoints
	}
	p := response.PickupPoint
	return domain.PickupPoint{UserID: p.PickupPointID, Longitude: p.Longitude, Latitude: p.Latitude, StartTime: p.StartTime, EndTime: p.EndTime}, nil
}

func (r *BasketRepoPostgres) GetPromocode(code string) (*domain.Promocode, error) {
	if strings.TrimSpace(code) == "" {
		return nil, domain.ErrPromocodeNotFoundOrExpired
	}
	response, err := r.catalogClient.GetPromocode(context.Background(), &catalog.GetPromocodeRequest{Code: code})
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, domain.ErrPromocodeNotFoundOrExpired
		}
		return nil, fmt.Errorf("получение промокода: %w", err)
	}
	if response == nil || response.Promocode == nil {
		return nil, domain.ErrPromocodeNotFoundOrExpired
	}
	p := response.Promocode
	start, err := time.Parse(time.RFC3339Nano, p.StartDatetime)
	if err != nil {
		return nil, fmt.Errorf("дата начала промокода: %w", err)
	}
	end, err := time.Parse(time.RFC3339Nano, p.EndDatetime)
	if err != nil {
		return nil, fmt.Errorf("дата окончания промокода: %w", err)
	}
	return &domain.Promocode{ID: p.ID, Code: p.Code, AvailableCategoryID: p.AvailableCategoryID, Discount: int(p.Discount), StartDatetime: start, EndDatetime: end}, nil
}
