package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"
	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/buyers/usecase"
)

type basketUsecaseFake struct {
	basketOut         usecase.BasketOutDTO
	validOut          usecase.IsValidOutDTO
	err               error
	addArgs           [3]int64
	addCalled         bool
	previewDTO        usecase.PreviewBasketInDTO
	previewValidation usecase.PreviewBasketValidationErrors
	stock             []domain.ProductStockError
}

func (f *basketUsecaseFake) Basket(int64) (usecase.BasketOutDTO, error)   { return f.basketOut, f.err }
func (f *basketUsecaseFake) IsValid(int64) (usecase.IsValidOutDTO, error) { return f.validOut, f.err }
func (f *basketUsecaseFake) AddProduct(buyerID, productID int64, count int) error {
	f.addCalled = true
	f.addArgs = [3]int64{buyerID, productID, int64(count)}
	return f.err
}
func (f *basketUsecaseFake) UpdateProductCount(int64, int64, int) error { return f.err }
func (f *basketUsecaseFake) PreviewBasket(_ int64, dto usecase.PreviewBasketInDTO) (usecase.PreviewBasketOutDTO, usecase.PreviewBasketValidationErrors, []domain.ProductStockError, error) {
	f.previewDTO = dto
	return usecase.PreviewBasketOutDTO{}, f.previewValidation, f.stock, f.err
}

func TestPostBasketProductErrors(t *testing.T) {
	tests := []struct {
		name, body string
		err        error
		status     int
		called     bool
	}{
		{"missing count", `{"productId":9}`, nil, http.StatusBadRequest, false},
		{"malformed JSON", `{`, nil, http.StatusBadRequest, false},
		{"buyer not found", `{"productId":9,"count":1}`, domain.ErrBuyerNotFound, http.StatusNotFound, true},
		{"product not found", `{"productId":9,"count":1}`, domain.ErrProductNotFound, http.StatusNotFound, true},
		{"count exceeded", `{"productId":9,"count":1}`, domain.ErrCountExceeded, http.StatusUnprocessableEntity, true},
		{"internal error", `{"productId":9,"count":1}`, errors.New("failure"), http.StatusInternalServerError, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &basketUsecaseFake{err: tt.err}
			recorder := httptest.NewRecorder()
			NewBuyersHandler(zap.NewNop(), fake).PostBasketProduct(recorder, buyerRequest(http.MethodPost, "/42/basket/products", strings.NewReader(tt.body), 42))
			if recorder.Code != tt.status || fake.addCalled != tt.called {
				t.Fatalf("status=%d called=%v body=%s", recorder.Code, fake.addCalled, recorder.Body.String())
			}
		})
	}
}

func TestPreviewBasketValidationAndStockResponses(t *testing.T) {
	tests := []struct {
		name                 string
		fake                 basketUsecaseFake
		wantField, wantValue string
	}{
		{"validation", basketUsecaseFake{previewValidation: usecase.PreviewBasketValidationErrors{LongitudeErrMessage: "invalid longitude"}}, "longitudeErrMessage", "invalid longitude"},
		{"empty basket", basketUsecaseFake{err: domain.ErrBasketEmpty}, "productsErr", "empty"},
		{"stock", basketUsecaseFake{stock: []domain.ProductStockError{{ProductID: 9, Name: "Book", Seller: "Shop", ErrMessage: "unavailable"}}}, "productsErr", "stock"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			NewBuyersHandler(zap.NewNop(), &tt.fake).PreviewBasket(recorder, buyerRequest(http.MethodPost, "/42/basket/preview", strings.NewReader(`{"longitude":37.5,"latitude":55.5,"promocode":"SALE"}`), 42))
			if recorder.Code != http.StatusUnprocessableEntity || tt.fake.previewDTO != (usecase.PreviewBasketInDTO{Longitude: 37.5, Latitude: 55.5, Promocode: "SALE"}) {
				t.Fatalf("status=%d dto=%+v", recorder.Code, tt.fake.previewDTO)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if tt.wantValue == "empty" && string(got[tt.wantField]) != "[]" {
				t.Fatalf("response=%s", recorder.Body.String())
			}
			if tt.wantValue == "stock" && !strings.Contains(string(got[tt.wantField]), `"productId":9`) {
				t.Fatalf("response=%s", recorder.Body.String())
			}
			if tt.wantValue == "invalid longitude" && string(got[tt.wantField]) != `"invalid longitude"` {
				t.Fatalf("response=%s", recorder.Body.String())
			}
		})
	}
}

func buyerRequest(method, path string, body io.Reader, userID int64) *http.Request {
	request := httptest.NewRequest(method, path, body)
	request.SetPathValue("id", "42")
	request = request.WithContext(context.WithValue(request.Context(), middleware.AccessTokenPayloadKey, &authDomain.AccessTokenPayload{User: authDomain.User{UserID: userID}}))
	return request
}

func TestBasketRejectsMismatchedAuthenticatedBuyer(t *testing.T) {
	fake := &basketUsecaseFake{}
	handler := NewBuyersHandler(zap.NewNop(), fake)
	recorder := httptest.NewRecorder()
	handler.Basket(recorder, buyerRequest(http.MethodGet, "/42/basket", nil, 99))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d, want 403", recorder.Code)
	}
}

func TestPostBasketProductPassesValidatedRequestToUsecase(t *testing.T) {
	fake := &basketUsecaseFake{}
	handler := NewBuyersHandler(zap.NewNop(), fake)
	body := strings.NewReader(`{"productId":9,"count":3}`)
	recorder := httptest.NewRecorder()
	handler.PostBasketProduct(recorder, buyerRequest(http.MethodPost, "/42/basket/products", body, 42))
	if recorder.Code != http.StatusOK || !fake.addCalled || fake.addArgs != [3]int64{42, 9, 3} {
		t.Fatalf("status=%d called=%v args=%v", recorder.Code, fake.addCalled, fake.addArgs)
	}
}

func TestBasketIsValidSerializesProductCorrections(t *testing.T) {
	fake := &basketUsecaseFake{validOut: usecase.IsValidOutDTO{Products: []int64{9}, NewAvailableCounts: []uint{2}}}
	handler := NewBuyersHandler(zap.NewNop(), fake)
	recorder := httptest.NewRecorder()
	handler.BasketIsValid(recorder, buyerRequest(http.MethodGet, "/42/basket/is_valid", nil, 42))
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status=%d", recorder.Code)
	}
	var got errorBasketIsValidResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Products) != 1 || got.Products[0].ProductID != 9 || got.Products[0].NewAvailableCount != 2 {
		t.Fatalf("response=%+v", got)
	}
}
