package delivery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"
	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/orders/domain"
)

type createOrderRepoFake struct {
	orderID int64
	limits  domain.OrderLimits
	buyerID int64
	pointID int64
	promo   string
}

func (f *createOrderRepoFake) SetStatus(context.Context, int64, int64, int64) error {
	panic("неожиданный вызов SetStatus")
}

func (f *createOrderRepoFake) Orders(context.Context, int64, domain.OrdersParams) (domain.OrderPage, error) {
	return domain.OrderPage{}, nil
}
func (f *createOrderRepoFake) CreateOrderTx(context.Context, int64, int64, string) (int64, []domain.ProductBasketError, error) {
	return 0, nil, nil
}
func (f *createOrderRepoFake) CreateOrderWithLimitsTx(_ context.Context, buyerID, pointID int64, promo string, limits domain.OrderLimits) (int64, []domain.ProductBasketError, error) {
	f.buyerID, f.pointID, f.promo, f.limits = buyerID, pointID, promo, limits
	return f.orderID, nil, nil
}
func (f *createOrderRepoFake) SelectByProductIDAndBuyerID(int64, int64) ([]domain.Order, error) {
	return nil, nil
}

type onlineConfFake struct {
	enabled bool
	config  []byte
}

func (f onlineConfFake) GetConfigJSON(string, string) (json.RawMessage, bool) {
	return f.config, f.config != nil
}
func (f onlineConfFake) IsFlagEnabled(string, string, int64) bool { return f.enabled }

func createRequest(body string, userID int64) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	return r.WithContext(context.WithValue(r.Context(), middleware.AccessTokenPayloadKey, &authDomain.AccessTokenPayload{User: authDomain.User{UserID: userID}}))
}

func TestCreateOrderPassesTrimmedInputAndConfiguredLimit(t *testing.T) {
	repo := &createOrderRepoFake{orderID: 73}
	handler := NewOrdersHandler(repo, nil, onlineConfFake{enabled: true, config: json.RawMessage("125.50")}, zap.NewNop())
	recorder := httptest.NewRecorder()
	handler.CreateOrder(recorder, createRequest(`{"pickupPointId":5,"promocode":"  SALE  "}`, 42))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "{\"orderId\":73}\n" {
		t.Fatalf("status=%d body=%q", recorder.Code, recorder.Body.String())
	}
	if repo.buyerID != 42 || repo.pointID != 5 || repo.promo != "SALE" || repo.limits.MinAmount != 125.5 {
		t.Fatalf("repo args=%+v", repo)
	}
}

func TestCreateOrderRejectsUnauthorizedAndDisabledCheckout(t *testing.T) {
	handler := NewOrdersHandler(&createOrderRepoFake{}, nil, onlineConfFake{enabled: false}, zap.NewNop())
	unauthorized := httptest.NewRecorder()
	handler.CreateOrder(unauthorized, httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"pickupPointId":5}`)))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d", unauthorized.Code)
	}
	disabled := httptest.NewRecorder()
	handler.CreateOrder(disabled, createRequest(`{"pickupPointId":5}`, 42))
	if disabled.Code != http.StatusForbidden {
		t.Fatalf("disabled status=%d", disabled.Code)
	}
}

func TestCreateOrderReportsInvalidBody(t *testing.T) {
	handler := NewOrdersHandler(&createOrderRepoFake{}, nil, nil, zap.NewNop())
	recorder := httptest.NewRecorder()
	handler.CreateOrder(recorder, createRequest(`{}`, 42))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status=%d", recorder.Code)
	}
}
