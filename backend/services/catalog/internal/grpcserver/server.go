package grpcserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"vibe_market/backend/pkg/database"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	catalogContract "vibe_market/backend/contracts/catalog"
)

type Server struct{ db *sql.DB }

func NewServer(db *sql.DB) *Server { return &Server{db: db} }

func (s *Server) GetProducts(ctx context.Context, req *catalogContract.GetProductsRequest) (*catalogContract.GetProductsResponse, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	result := &catalogContract.GetProductsResponse{Products: make([]catalogContract.Product, 0)}
	if len(req.ProductIDs) == 0 {
		return result, nil
	}
	rows, err := s.db.QueryContext(dbCtx, `
  SELECT p.id, p.name, COALESCE(p.description, ''), p.category_id, c.category,
         p.seller_id, s.name, s.avatar_url, p.available_count, p.price, p.discount,
	         COALESCE(json_agg(pp.picture_url ORDER BY pp.created_at, pp.id) FILTER (WHERE pp.id IS NOT NULL), '[]'::json)
  FROM product p JOIN category c ON c.id = p.category_id JOIN seller s ON s.user_id = p.seller_id
  LEFT JOIN product_picture pp ON pp.product_id = p.id
  WHERE p.id = ANY($1) GROUP BY p.id, c.category, s.name, s.avatar_url`, req.ProductIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, "не удалось получить товары")
	}
	defer rows.Close()
	products := make(map[int64]catalogContract.Product, len(req.ProductIDs))
	for rows.Next() {
		var p catalogContract.Product
		var avatar sql.NullString
		var pictures []byte
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.CategoryID, &p.CategoryName, &p.SellerID, &p.SellerName, &avatar, &p.AvailableCount, &p.Price, &p.Discount, &pictures); err != nil {
			return nil, status.Error(codes.Internal, "не удалось прочитать товары")
		}
		if err := json.Unmarshal(pictures, &p.PictureURLs); err != nil {
			return nil, status.Error(codes.Internal, "не удалось прочитать изображения товаров")
		}
		if avatar.Valid {
			p.SellerAvatarURL = &avatar.String
		}
		products[p.ID] = p
	}
	if err := rows.Err(); err != nil {
		return nil, status.Error(codes.Internal, "не удалось прочитать товары")
	}
	for _, id := range req.ProductIDs {
		if p, ok := products[id]; ok {
			result.Products = append(result.Products, p)
		}
	}
	return result, nil
}

type scanner interface{ Scan(...any) error }

func scanPromocode(row scanner) (catalogContract.Promocode, error) {
	var p catalogContract.Promocode
	var categoryID sql.NullInt64
	var start, end time.Time
	err := row.Scan(&p.ID, &p.Code, &categoryID, &p.Discount, &start, &end)
	if err != nil {
		return p, err
	}
	if categoryID.Valid {
		p.AvailableCategoryID = &categoryID.Int64
	}
	p.StartDatetime = start.Format(time.RFC3339Nano)
	p.EndDatetime = end.Format(time.RFC3339Nano)
	return p, nil
}

func (s *Server) GetPromocode(ctx context.Context, req *catalogContract.GetPromocodeRequest) (*catalogContract.GetPromocodeResponse, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return nil, status.Error(codes.InvalidArgument, "код промокода не указан")
	}
	p, err := scanPromocode(s.db.QueryRowContext(dbCtx, `SELECT id, code, available_category_id, discount, start_datetime, end_datetime FROM promocode WHERE UPPER(code) = UPPER($1) AND NOW() BETWEEN start_datetime AND end_datetime`, code))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "промокод не найден или истёк")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "не удалось получить промокод")
	}
	return &catalogContract.GetPromocodeResponse{Promocode: &p}, nil
}

func (s *Server) GetPromocodes(ctx context.Context, req *catalogContract.GetPromocodesRequest) (*catalogContract.GetPromocodesResponse, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	result := &catalogContract.GetPromocodesResponse{Promocodes: make([]catalogContract.Promocode, 0)}
	if len(req.PromocodeIDs) == 0 {
		return result, nil
	}
	rows, err := s.db.QueryContext(dbCtx, `SELECT id, code, available_category_id, discount, start_datetime, end_datetime FROM promocode WHERE id = ANY($1)`, req.PromocodeIDs)
	if err != nil {
		return nil, status.Error(codes.Internal, "не удалось получить промокоды")
	}
	defer rows.Close()
	promos := make(map[int64]catalogContract.Promocode, len(req.PromocodeIDs))
	for rows.Next() {
		p, err := scanPromocode(rows)
		if err != nil {
			return nil, status.Error(codes.Internal, "не удалось прочитать промокоды")
		}
		promos[p.ID] = p
	}
	if err := rows.Err(); err != nil {
		return nil, status.Error(codes.Internal, "не удалось прочитать промокоды")
	}
	for _, id := range req.PromocodeIDs {
		if p, ok := promos[id]; ok {
			result.Promocodes = append(result.Promocodes, p)
		}
	}
	return result, nil
}
