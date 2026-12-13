package stock

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"strings"
	"vibe_market/backend/pkg/database"

	stockContract "vibe_market/backend/contracts/stock"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	reserved  = "reserved"
	committed = "committed"
	cancelled = "cancelled"
)

type Server struct{ db *sql.DB }

// NewServer creates the stock gRPC implementation. The caller owns db.
func NewServer(db *sql.DB) *Server { return &Server{db: db} }

type normalizedItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func normalizeItems(items []*stockContract.ReserveItem) ([]normalizedItem, error) {
	quantities := make(map[int64]int64, len(items))
	for _, item := range items {
		if item == nil || item.ProductID <= 0 || item.Quantity <= 0 {
			return nil, status.Error(codes.InvalidArgument, "идентификатор товара и количество должны быть положительными")
		}
		if item.Quantity > math.MaxInt32-quantities[item.ProductID] {
			return nil, status.Error(codes.InvalidArgument, "количество товара слишком велико")
		}
		quantities[item.ProductID] += item.Quantity
	}
	if len(quantities) == 0 {
		return nil, status.Error(codes.InvalidArgument, "резервирование должно содержать хотя бы один товар")
	}
	result := make([]normalizedItem, 0, len(quantities))
	for productID, quantity := range quantities {
		result = append(result, normalizedItem{ProductID: productID, Quantity: quantity})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ProductID < result[j].ProductID })
	return result, nil
}

func operationHash(items []normalizedItem) string {
	data, _ := json.Marshal(items)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type productSnapshot struct {
	ProductID            int64    `json:"product_id"`
	CategoryID           int64    `json:"category_id"`
	SellerID             int64    `json:"seller_id"`
	Price                int64    `json:"price"`
	Discount             int64    `json:"discount"`
	Name                 string   `json:"name"`
	Description          string   `json:"description,omitempty"`
	AvailableCountBefore int64    `json:"available_count_before"`
	Category             string   `json:"category"`
	SellerName           string   `json:"seller_name"`
	PictureURLs          []string `json:"picture_urls"`
	Quantity             int64    `json:"quantity"`
}

func (p productSnapshot) contract() *stockContract.ProductSnapshot {
	return &stockContract.ProductSnapshot{ProductID: p.ProductID, CategoryID: p.CategoryID, SellerID: p.SellerID, Price: p.Price, Discount: p.Discount, Name: p.Name, Description: p.Description, AvailableCountBefore: p.AvailableCountBefore, Category: p.Category, SellerName: p.SellerName, PictureURLs: p.PictureURLs, Quantity: p.Quantity}
}

func readSnapshot(row *sql.Row, quantity int64) (productSnapshot, error) {
	var p productSnapshot
	var description sql.NullString
	var pictures []byte
	err := row.Scan(&p.ProductID, &p.CategoryID, &p.SellerID, &p.Price, &p.Discount, &p.Name, &description, &p.AvailableCountBefore, &p.Category, &p.SellerName, &pictures)
	if err != nil {
		return p, err
	}
	p.Description = description.String
	if err := json.Unmarshal(pictures, &p.PictureURLs); err != nil {
		return p, err
	}
	p.Quantity = quantity
	return p, nil
}

func (s *Server) Reserve(ctx context.Context, request *stockContract.ReserveRequest) (*stockContract.ReserveResponse, error) {
	ctx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	if request == nil || strings.TrimSpace(request.OperationID) == "" {
		return nil, status.Error(codes.InvalidArgument, "operation_id обязателен")
	}
	items, err := normalizeItems(request.Items)
	if err != nil {
		return nil, err
	}
	hash := operationHash(items)
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	insertResult, err := tx.ExecContext(ctx, `INSERT INTO stock_reservation(operation_id, request_hash, status) VALUES ($1, $2, $3) ON CONFLICT (operation_id) DO NOTHING`, request.OperationID, hash, reserved)
	if err != nil {
		return nil, err
	}
	inserted, err := insertResult.RowsAffected()
	if err != nil {
		return nil, err
	}
	var storedHash sql.NullString
	var operationStatus string
	err = tx.QueryRowContext(ctx, `SELECT request_hash, status FROM stock_reservation WHERE operation_id = $1 FOR UPDATE`, request.OperationID).Scan(&storedHash, &operationStatus)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "операция резервирования не найдена")
	}
	if err != nil {
		return nil, err
	}
	// A cancelled tombstone is authoritative even when Reserve arrives later.
	if operationStatus == cancelled && !storedHash.Valid {
		storedSnapshots, loadErr := loadSnapshots(ctx, tx, request.OperationID)
		if loadErr != nil {
			return nil, loadErr
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return &stockContract.ReserveResponse{Status: cancelled, Items: storedSnapshots}, nil
	}
	if !storedHash.Valid || storedHash.String != hash {
		return nil, status.Error(codes.AlreadyExists, "operation_id уже используется для другого запроса")
	}
	if inserted == 0 {
		storedSnapshots, loadErr := loadSnapshots(ctx, tx, request.OperationID)
		if loadErr != nil {
			return nil, loadErr
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return &stockContract.ReserveResponse{Status: operationStatus, Items: storedSnapshots}, nil
	}

	snapshots := make([]productSnapshot, 0, len(items))
	for _, item := range items {
		row := tx.QueryRowContext(ctx, `SELECT p.id, p.category_id, p.seller_id, p.price, p.discount, p.name, p.description, p.available_count, c.category, s.name, COALESCE((SELECT json_agg(pp.picture_url ORDER BY pp.id) FROM product_picture pp WHERE pp.product_id = p.id), '[]'::json) FROM product p JOIN category c ON c.id = p.category_id JOIN seller s ON s.user_id = p.seller_id WHERE p.id = $1 FOR UPDATE OF p`, item.ProductID)
		p, scanErr := readSnapshot(row, item.Quantity)
		if errors.Is(scanErr, sql.ErrNoRows) {
			return nil, status.Errorf(codes.NotFound, "товар %d не найден", item.ProductID)
		}
		if scanErr != nil {
			return nil, scanErr
		}
		if p.AvailableCountBefore < item.Quantity {
			return nil, status.Errorf(codes.FailedPrecondition, "недостаточно товара %d", item.ProductID)
		}
		if _, err = tx.ExecContext(ctx, `UPDATE product SET available_count = available_count - $1, updated_at = NOW() WHERE id = $2`, item.Quantity, item.ProductID); err != nil {
			return nil, err
		}
		snapshots = append(snapshots, p)
	}
	for _, snapshot := range snapshots {
		data, marshalErr := json.Marshal(snapshot)
		if marshalErr != nil {
			return nil, marshalErr
		}
		if _, err = tx.ExecContext(ctx, `INSERT INTO stock_reservation_item(operation_id, product_id, quantity, snapshot) VALUES ($1, $2, $3, $4)`, request.OperationID, snapshot.ProductID, snapshot.Quantity, data); err != nil {
			return nil, err
		}
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	result := make([]*stockContract.ProductSnapshot, 0, len(snapshots))
	for _, snapshot := range snapshots {
		result = append(result, snapshot.contract())
	}
	return &stockContract.ReserveResponse{Status: reserved, Items: result}, nil
}

func loadSnapshots(ctx context.Context, tx *sql.Tx, operationID string) ([]*stockContract.ProductSnapshot, error) {
	rows, err := tx.QueryContext(ctx, `SELECT snapshot FROM stock_reservation_item WHERE operation_id = $1 ORDER BY product_id`, operationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []*stockContract.ProductSnapshot
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var snapshot productSnapshot
		if err := json.Unmarshal(data, &snapshot); err != nil {
			return nil, err
		}
		result = append(result, snapshot.contract())
	}
	return result, rows.Err()
}

func (s *Server) transition(ctx context.Context, operationID, target string) (*stockContract.OperationResponse, error) {
	ctx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	if strings.TrimSpace(operationID) == "" {
		return nil, status.Error(codes.InvalidArgument, "operation_id обязателен")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if target == cancelled {
		// The tombstone serializes with Reserve: either Reserve commits first and
		// is refunded below, or it sees this row and cannot debit stock.
		if _, err = tx.ExecContext(ctx, `INSERT INTO stock_reservation(operation_id, request_hash, status) VALUES ($1, NULL, $2) ON CONFLICT (operation_id) DO NOTHING`, operationID, cancelled); err != nil {
			return nil, err
		}
	}
	var current string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM stock_reservation WHERE operation_id = $1 FOR UPDATE`, operationID).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "операция резервирования не найдена")
	} else if err != nil {
		return nil, err
	}
	if current != reserved && current != target {
		return nil, status.Errorf(codes.FailedPrecondition, "нельзя изменить состояние операции %s на %s", current, target)
	}
	if target == cancelled && current == reserved {
		rows, queryErr := tx.QueryContext(ctx, `SELECT product_id, quantity FROM stock_reservation_item WHERE operation_id = $1 ORDER BY product_id`, operationID)
		if queryErr != nil {
			return nil, queryErr
		}
		var items []normalizedItem
		for rows.Next() {
			var item normalizedItem
			if scanErr := rows.Scan(&item.ProductID, &item.Quantity); scanErr != nil {
				rows.Close()
				return nil, scanErr
			}
			items = append(items, item)
		}
		if err = rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
		for _, item := range items {
			result, updateErr := tx.ExecContext(ctx, `UPDATE product SET available_count = available_count + $1, updated_at = NOW() WHERE id = $2`, item.Quantity, item.ProductID)
			if updateErr != nil {
				return nil, updateErr
			}
			count, countErr := result.RowsAffected()
			if countErr != nil {
				return nil, countErr
			}
			if count != 1 {
				return nil, status.Errorf(codes.FailedPrecondition, "товар %d больше не существует", item.ProductID)
			}
		}
	}
	if (target == committed && current == reserved) || (target == cancelled && current == reserved) {
		_, err = tx.ExecContext(ctx, `UPDATE stock_reservation SET status = $1, updated_at = NOW() WHERE operation_id = $2`, target, operationID)
		if err != nil {
			return nil, err
		}
	}
	snapshots, err := loadSnapshots(ctx, tx, operationID)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &stockContract.OperationResponse{Status: func() string {
		if current == reserved {
			return target
		}
		return current
	}(), Items: snapshots}, nil
}

func (s *Server) Commit(ctx context.Context, request *stockContract.OperationRequest) (*stockContract.OperationResponse, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "operation_id обязателен")
	}
	return s.transition(ctx, request.OperationID, committed)
}
func (s *Server) Cancel(ctx context.Context, request *stockContract.OperationRequest) (*stockContract.OperationResponse, error) {
	if request == nil {
		return nil, status.Error(codes.InvalidArgument, "operation_id обязателен")
	}
	return s.transition(ctx, request.OperationID, cancelled)
}
func (s *Server) Status(ctx context.Context, request *stockContract.OperationRequest) (*stockContract.OperationResponse, error) {
	ctx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	if request == nil || strings.TrimSpace(request.OperationID) == "" {
		return nil, status.Error(codes.InvalidArgument, "operation_id обязателен")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var current string
	if err = tx.QueryRowContext(ctx, `SELECT status FROM stock_reservation WHERE operation_id = $1`, request.OperationID).Scan(&current); errors.Is(err, sql.ErrNoRows) {
		return nil, status.Error(codes.NotFound, "операция резервирования не найдена")
	} else if err != nil {
		return nil, err
	}
	snapshots, err := loadSnapshots(ctx, tx, request.OperationID)
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return &stockContract.OperationResponse{Status: current, Items: snapshots}, nil
}

var _ stockContract.StockServiceServer = (*Server)(nil)
