package delivery

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/auth/middleware"
	"vibe_market/backend/services/auth/internal/buyers/repository/postgres"
	"vibe_market/backend/services/auth/internal/buyers/usecase"
	"vibe_market/backend/services/auth/internal/common"
)

func TestProfileRequestAndDBLogs(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Error(err)
				return
			}
			defer db.Close()
			mock.ExpectQuery("SELECT u.id").WithArgs(int64(7)).WillReturnError(errors.New("synthetic database failure"))
			h := NewBuyersHandler(logger, nil, usecase.NewBuyerUsecase(postgres.NewBuyerRepo(db), nil, nil))
			handler := common.EndpointLogMiddleware(logger)(http.HandlerFunc(h.Buyer))
			req := httptest.NewRequest(http.MethodGet, "/7/profile", nil)
			req.SetPathValue("id", "7")
			req = req.WithContext(context.WithValue(req.Context(), middleware.AccessTokenPayloadKey, &authDomain.AccessTokenPayload{UserID: 7}))
			handler.ServeHTTP(httptest.NewRecorder(), req)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	requests := map[string]map[string]bool{}
	for _, entry := range logs.All() {
		if entry.Message != "http.request" && entry.Message != "http.response" && entry.Message != "db" {
			continue
		}
		fields := entry.ContextMap()
		id, _ := fields["request_id"].(string)
		if id == "" {
			t.Fatal("missing request id")
		}
		if requests[id] == nil {
			requests[id] = map[string]bool{}
		}
		requests[id][entry.Message] = true
		if entry.Message == "db" && fields["result"] != "error" {
			t.Fatal("missing database error result")
		}
	}
	if len(requests) != 2 {
		t.Fatalf("request IDs=%d", len(requests))
	}
	for _, chain := range requests {
		if len(chain) != 3 {
			t.Fatalf("incomplete chain: %v", chain)
		}
	}
}
