package delivery

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/zap"
	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/orders/domain"
	pickupDomain "vibe_market/backend/services/order/internal/pickup_points/domain"
	sellerDomain "vibe_market/backend/services/order/internal/sellers/domain"
)

type ordersUsecaseFake struct {
	page   domain.OrderPage
	err    error
	buyer  int64
	params domain.OrdersParams
}

func (f *ordersUsecaseFake) SetStatus(context.Context, int64, int64, int64) error {
	panic("неожиданный вызов SetStatus")
}

func (f *ordersUsecaseFake) Orders(_ context.Context, buyerID int64, params domain.OrdersParams) (domain.OrderPage, error) {
	f.buyer, f.params = buyerID, params
	return f.page, f.err
}

func orderRequest(query string, userID int64) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/orders?"+query, nil)
	return r.WithContext(context.WithValue(r.Context(), middleware.AccessTokenPayloadKey, &authDomain.AccessTokenPayload{User: authDomain.User{UserID: userID}}))
}

func TestOrdersMapsResponseAndDecodesCursor(t *testing.T) {
	created := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("test", 3600))
	avatar := "https://avatar"
	promo := "SALE"
	fake := &ordersUsecaseFake{page: domain.OrderPage{Orders: []domain.OrderView{{
		ID: 8, Status: "created", CreatedAt: created, UpdatedAt: created.Add(time.Hour),
		PickupPoint: pickupDomain.PickupPoint{ID: 3, Longitude: 37.6, Latitude: 55.7, StartTime: created, EndTime: created.Add(8 * time.Hour)},
		Promocode:   &promo, Products: []domain.OrderProductView{{OrderProduct: domain.OrderProduct{ProductID: 9, Count: 2, Price: 1250}, Name: "Book", Seller: sellerDomain.Seller{Name: "Seller", AvatarURL: &avatar}, PictureURLS: []string{"a"}, TotalPrice: 2500}}, TotalCount: 2, TotalPrice: 2500,
	}}}}
	next := domain.Cursor{CreatedAt: created, ID: 7}
	fake.page.NextCursor = &next
	handler := NewOrdersHandler(nil, fake, nil, zap.NewNop())
	recorder := httptest.NewRecorder()
	handler.Orders(recorder, orderRequest("status=created&sortBy=asc-date&limit=2&cursor="+encodeCursor(next), 42))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}
	if fake.buyer != 42 || fake.params.Status != "created" || fake.params.SortBy != domain.OrderSortByAscDate || fake.params.Limit != 2 || fake.params.Cursor == nil || fake.params.Cursor.ID != 7 {
		t.Fatalf("captured params=%+v buyer=%d", fake.params, fake.buyer)
	}
	var got ordersResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Orders[0].Products[0].UnitPrice != 12.5 || got.Orders[0].Products[0].SellerAvatarURL != avatar || got.Orders[0].PickupPoint.StartTime != "03:04:05" || got.NextCursor == "" {
		t.Fatalf("response=%+v", got)
	}
}

func TestOrdersInvalidQueryReturnsEmptySuccessWithoutCallingUsecase(t *testing.T) {
	fake := &ordersUsecaseFake{}
	handler := NewOrdersHandler(nil, fake, nil, zap.NewNop())
	recorder := httptest.NewRecorder()
	handler.Orders(recorder, orderRequest("limit=0", 42))
	if recorder.Code != http.StatusOK || fake.buyer != 0 {
		t.Fatalf("status=%d buyer=%d body=%s", recorder.Code, fake.buyer, recorder.Body.String())
	}
}

func TestOrderCursorValidation(t *testing.T) {
	if _, err := decodeCursor("not-base64"); err == nil {
		t.Fatal("invalid cursor accepted")
	}
	raw, _ := json.Marshal(orderCursorJSON{ID: 0, CreatedAt: time.Now()})
	if _, err := decodeCursor(base64.RawURLEncoding.EncodeToString(raw)); err == nil {
		t.Fatal("zero-id cursor accepted")
	}
}
