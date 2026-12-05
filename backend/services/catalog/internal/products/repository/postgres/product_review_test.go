package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc"
	authContract "vibe_market/backend/contracts/auth"
	"vibe_market/backend/services/catalog/internal/products/domain"
)

func TestProductReviewInsert(t *testing.T) {
	tests := []struct {
		name  string
		dbErr error
		want  error
	}{
		{name: "success"},
		{name: "duplicate", dbErr: &pgconn.PgError{Code: "23505"}, want: domain.ErrProductReviewAlreadyExists},
		{name: "invalid rating", dbErr: &pgconn.PgError{Code: "23514"}, want: domain.ErrProductReviewRatingInvalid},
		{name: "database error", dbErr: sqlmock.ErrCancelled, want: sqlmock.ErrCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			query := mock.ExpectExec(`INSERT INTO product_review`).WithArgs(int64(34), int64(12), "Good", 5)
			if tt.dbErr != nil {
				query.WillReturnError(tt.dbErr)
			} else {
				query.WillReturnResult(sqlmock.NewResult(0, 1))
			}
			text := "Good"
			err = NewProductReviewRepo(db).Insert(domain.ProductReview{BuyerID: 34, ProductID: 12, Review: &text, Rating: 5})
			if !errors.Is(err, tt.want) {
				t.Fatalf("got error %v, want %v", err, tt.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

type productReviewBuyerClient struct {
	response *authContract.GetBuyerProfilesResponse
	err      error
	call     func(context.Context, *authContract.GetBuyerProfilesRequest) (*authContract.GetBuyerProfilesResponse, error)
}

func (c productReviewBuyerClient) GetBuyerProfiles(ctx context.Context, req *authContract.GetBuyerProfilesRequest, _ ...grpc.CallOption) (*authContract.GetBuyerProfilesResponse, error) {
	if c.call != nil {
		return c.call(ctx, req)
	}
	return c.response, c.err
}

func TestReviewSortOrderBy(t *testing.T) {
	tests := []struct {
		sortBy domain.ProductReviewSortBy
		want   string
	}{
		{domain.ReviewSortByAscDate, "pr.created_at ASC, pr.buyer_id ASC"},
		{domain.ReviewSortByDescRating, "pr.rating DESC, pr.created_at DESC, pr.buyer_id DESC"},
		{domain.ReviewSortByAscRating, "pr.rating ASC, pr.created_at DESC, pr.buyer_id DESC"},
		{domain.ReviewSortByDescDate, "pr.created_at DESC, pr.buyer_id DESC"},
		{"unknown", "pr.created_at DESC, pr.buyer_id DESC"},
	}
	for _, tt := range tests {
		t.Run(string(tt.sortBy), func(t *testing.T) {
			if got := reviewSortOrderBy(tt.sortBy); got != tt.want {
				t.Fatalf("reviewSortOrderBy() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReviewCursorCondition(t *testing.T) {
	createdAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	cursor := &domain.ProductReviewCursor{CreatedAt: createdAt, BuyerID: 34, Rating: 5}
	tests := []struct {
		name   string
		sortBy domain.ProductReviewSortBy
		args   []any
		want   string
	}{
		{"nil cursor", domain.ReviewSortByDescDate, []any{int64(12)}, ""},
		{"ascending date", domain.ReviewSortByAscDate, []any{int64(12), createdAt, int64(34)}, "AND (pr.created_at, pr.buyer_id) > ($2, $3)"},
		{"descending rating", domain.ReviewSortByDescRating, []any{int64(12), 5, createdAt, int64(34)}, "AND (pr.rating, pr.created_at, pr.buyer_id) < ($2, $3, $4)"},
		{"ascending rating", domain.ReviewSortByAscRating, []any{int64(12), 5, createdAt, int64(34)}, "AND (pr.rating > $2 OR (pr.rating = $2 AND (pr.created_at, pr.buyer_id) < ($3, $4)))"},
		{"descending date", domain.ReviewSortByDescDate, []any{int64(12), createdAt, int64(34)}, "AND (pr.created_at, pr.buyer_id) < ($2, $3)"},
		{"unknown sort", "unknown", []any{int64(12), createdAt, int64(34)}, "AND (pr.created_at, pr.buyer_id) < ($2, $3)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotArgs []any
			var got string
			got, gotArgs = reviewCursorCondition(tt.sortBy, func() *domain.ProductReviewCursor {
				if tt.name == "nil cursor" {
					return nil
				}
				return cursor
			}(), []any{int64(12)})
			if got != tt.want || len(gotArgs) != len(tt.args) {
				t.Fatalf("reviewCursorCondition() = %q, %#v; want %q, %#v", got, gotArgs, tt.want, tt.args)
			}
			for i := range tt.args {
				if gotArgs[i] != tt.args[i] {
					t.Fatalf("argument %d = %#v, want %#v", i, gotArgs[i], tt.args[i])
				}
			}
		})
	}
}

func TestProductReviewSelectByProductID(t *testing.T) {
	createdAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	surname := "Buyer Surname"
	patronymic := "Buyer Patronymic"
	avatarURL := "avatar.jpg"
	review := "Useful product"
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows := sqlmock.NewRows([]string{"buyer_id", "review", "rating", "created_at"}).
		AddRow(int64(34), review, 5, createdAt).
		AddRow(int64(35), nil, 4, createdAt.Add(time.Minute))
	mock.ExpectQuery(`SELECT pr\.buyer_id, pr\.review, pr\.rating, pr\.created_at`).
		WithArgs(int64(12), 2).
		WillReturnRows(rows)
	client := productReviewBuyerClient{response: &authContract.GetBuyerProfilesResponse{Buyers: []authContract.BuyerProfile{{
		BuyerID: 34, Name: "Buyer", Surname: &surname, Patronymic: &patronymic, AvatarURL: &avatarURL,
	}, {BuyerID: 35, Name: "Other"}}}}
	repo := NewProductReviewRepo(db)
	repo.SetBuyerClient(client)
	got, err := repo.SelectByProductID(context.Background(), domain.ProductReviewsParams{ProductID: 12, Limit: 1, SortBy: domain.ReviewSortByDescDate})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Reviews) != 1 || got.Reviews[0].BuyerID != 34 || got.Reviews[0].Review == nil || *got.Reviews[0].Review != review || got.Reviews[0].BuyerName != "Buyer" || got.Reviews[0].BuyerSurname == nil || got.NextCursor == nil || got.NextCursor.BuyerID != 34 {
		t.Fatalf("unexpected page: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProductReviewSelectSkipsMissingProfilesAndRefills(t *testing.T) {
	createdAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	columns := []string{"buyer_id", "review", "rating", "created_at"}
	mock.ExpectQuery(`ORDER BY pr\.created_at DESC, pr\.buyer_id DESC`).WithArgs(int64(12), 2).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(34, "first", 5, createdAt).AddRow(35, nil, 4, createdAt.Add(-time.Hour))).RowsWillBeClosed()
	mock.ExpectQuery(`AND \(pr\.created_at, pr\.buyer_id\) < \(\$3, \$4\)`).WithArgs(int64(12), 1, createdAt.Add(-time.Hour), int64(35)).
		WillReturnRows(sqlmock.NewRows(columns).AddRow(36, "third", 3, createdAt.Add(-2*time.Hour))).RowsWillBeClosed()
	calls := 0
	repo := NewProductReviewRepo(db)
	repo.SetBuyerClient(productReviewBuyerClient{call: func(ctx context.Context, req *authContract.GetBuyerProfilesRequest) (*authContract.GetBuyerProfilesResponse, error) {
		calls++
		if _, ok := ctx.Deadline(); !ok {
			t.Error("buyer request has no deadline")
		}
		if calls == 1 {
			if len(req.BuyerIDs) != 2 || req.BuyerIDs[0] != 34 || req.BuyerIDs[1] != 35 {
				t.Fatalf("first buyer IDs = %v", req.BuyerIDs)
			}
			return &authContract.GetBuyerProfilesResponse{Buyers: []authContract.BuyerProfile{{BuyerID: 34, Name: "First"}}}, nil
		}
		if len(req.BuyerIDs) != 1 || req.BuyerIDs[0] != 36 {
			t.Fatalf("second buyer IDs = %v", req.BuyerIDs)
		}
		return &authContract.GetBuyerProfilesResponse{Buyers: []authContract.BuyerProfile{{BuyerID: 36, Name: "Third"}}}, nil
	}})
	page, err := repo.SelectByProductID(context.Background(), domain.ProductReviewsParams{ProductID: 12, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(page.Reviews) != 1 || page.Reviews[0].BuyerID != 34 || page.NextCursor == nil || *page.NextCursor != (domain.ProductReviewCursor{BuyerID: 34, Rating: 5, CreatedAt: createdAt}) {
		t.Fatalf("calls = %d, page = %+v", calls, page)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestProductReviewSelectEmptyAndRowError(t *testing.T) {
	for _, rowError := range []bool{false, true} {
		t.Run(map[bool]string{false: "empty", true: "row error"}[rowError], func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			rows := sqlmock.NewRows([]string{"buyer_id", "review", "rating", "created_at"})
			if rowError {
				rows.AddRow(34, "review", 5, time.Now()).RowError(0, sqlmock.ErrCancelled)
			}
			mock.ExpectQuery(`SELECT pr\.buyer_id`).WithArgs(int64(12), 2).WillReturnRows(rows).RowsWillBeClosed()
			repo := NewProductReviewRepo(db)
			repo.SetBuyerClient(productReviewBuyerClient{})
			page, err := repo.SelectByProductID(context.Background(), domain.ProductReviewsParams{ProductID: 12, Limit: 1})
			if rowError && !errors.Is(err, sqlmock.ErrCancelled) {
				t.Fatalf("error = %v", err)
			}
			if !rowError && (err != nil || len(page.Reviews) != 0 || page.NextCursor != nil) {
				t.Fatalf("page/error = %+v/%v", page, err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestProductReviewSelectByProductIDErrors(t *testing.T) {
	tests := []struct {
		name       string
		params     domain.ProductReviewsParams
		queryError error
		rows       *sqlmock.Rows
		client     productReviewBuyerClient
		want       error
	}{
		{name: "invalid limit", params: domain.ProductReviewsParams{Limit: 0}, want: domain.ErrProductReviewLimitInvalid},
		{name: "query error", params: domain.ProductReviewsParams{ProductID: 12, Limit: 1}, queryError: sqlmock.ErrCancelled, want: sqlmock.ErrCancelled},
		{name: "scan error", params: domain.ProductReviewsParams{ProductID: 12, Limit: 1}, rows: sqlmock.NewRows([]string{"buyer_id", "review", "rating", "created_at"}).AddRow("bad", "review", 5, time.Now()), want: sqlmock.ErrCancelled},
		{name: "buyer service error", params: domain.ProductReviewsParams{ProductID: 12, Limit: 1}, rows: sqlmock.NewRows([]string{"buyer_id", "review", "rating", "created_at"}).AddRow(int64(34), "review", 5, time.Now()), client: productReviewBuyerClient{err: sqlmock.ErrCancelled}, want: sqlmock.ErrCancelled},
		{name: "nil buyer response", params: domain.ProductReviewsParams{ProductID: 12, Limit: 1}, rows: sqlmock.NewRows([]string{"buyer_id", "review", "rating", "created_at"}).AddRow(int64(34), "review", 5, time.Now()), client: productReviewBuyerClient{}, want: errors.New("Auth вернул пустой ответ профилей покупателей")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if tt.queryError != nil {
				mock.ExpectQuery(`SELECT pr\.buyer_id`).WithArgs(int64(12), 2).WillReturnError(tt.queryError)
			} else if tt.rows != nil {
				mock.ExpectQuery(`SELECT pr\.buyer_id`).WithArgs(int64(12), 2).WillReturnRows(tt.rows)
			}
			repo := NewProductReviewRepo(db)
			repo.SetBuyerClient(tt.client)
			_, got := repo.SelectByProductID(context.Background(), tt.params)
			if tt.name == "nil buyer response" {
				if got == nil || got.Error() != tt.want.Error() {
					t.Fatalf("error = %v, want %v", got, tt.want)
				}
			} else if tt.name == "scan error" {
				if got == nil {
					t.Fatal("expected scan error")
				}
			} else if !errors.Is(got, tt.want) {
				t.Fatalf("error = %v, want %v", got, tt.want)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestProductReviewSelectByProductIDAndBuyerID(t *testing.T) {
	createdAt := time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	review := "Updated review"
	columns := []string{"buyer_id", "product_id", "review", "rating", "created_at", "updated_at"}
	tests := []struct {
		name       string
		rows       *sqlmock.Rows
		queryError error
		wantError  error
	}{
		{name: "success", rows: sqlmock.NewRows(columns).AddRow(34, 12, review, 5, createdAt, updatedAt)},
		{name: "not found", rows: sqlmock.NewRows(columns), wantError: domain.ErrProductReviewNotFound},
		{name: "database error", queryError: sqlmock.ErrCancelled, wantError: sqlmock.ErrCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			query := mock.ExpectQuery(`SELECT buyer_id, product_id, review, rating, created_at, updated_at`).WithArgs(int64(12), int64(34))
			if tt.queryError != nil {
				query.WillReturnError(tt.queryError)
			} else {
				query.WillReturnRows(tt.rows)
			}
			got, gotErr := NewProductReviewRepo(db).SelectByProductIDAndBuyerID(context.Background(), 12, 34)
			if !errors.Is(gotErr, tt.wantError) {
				t.Fatalf("error = %v, want %v", gotErr, tt.wantError)
			}
			if tt.name == "success" && (got.BuyerID != 34 || got.ProductID != 12 || got.Review == nil || *got.Review != review || got.UpdatedAt != updatedAt) {
				t.Fatalf("unexpected review: %+v", got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestProductReviewUpdate(t *testing.T) {
	createdAt := time.Date(2026, 2, 3, 0, 0, 0, 0, time.UTC)
	updatedAt := createdAt.Add(time.Hour)
	review := "Changed review"
	columns := []string{"buyer_id", "product_id", "review", "rating", "created_at", "updated_at"}
	tests := []struct {
		name       string
		queryError error
		rows       *sqlmock.Rows
		wantError  error
	}{
		{name: "success", rows: sqlmock.NewRows(columns).AddRow(34, 12, review, 4, createdAt, updatedAt)},
		{name: "not found", rows: sqlmock.NewRows(columns), wantError: domain.ErrProductReviewNotFound},
		{name: "invalid rating", queryError: &pgconn.PgError{Code: "23514"}, wantError: domain.ErrProductReviewRatingInvalid},
		{name: "database error", queryError: sqlmock.ErrCancelled, wantError: sqlmock.ErrCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			query := mock.ExpectQuery(`UPDATE product_review`).WithArgs(int64(12), int64(34), &review, 4)
			if tt.queryError != nil {
				query.WillReturnError(tt.queryError)
			} else {
				query.WillReturnRows(tt.rows)
			}
			got, gotErr := NewProductReviewRepo(db).Update(context.Background(), domain.ProductReview{BuyerID: 34, ProductID: 12, Review: &review, Rating: 4})
			if !errors.Is(gotErr, tt.wantError) {
				t.Fatalf("error = %v, want %v", gotErr, tt.wantError)
			}
			if tt.name == "success" && (got.BuyerID != 34 || got.ProductID != 12 || got.Review == nil || *got.Review != review || got.UpdatedAt != updatedAt) {
				t.Fatalf("unexpected review: %+v", got)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
