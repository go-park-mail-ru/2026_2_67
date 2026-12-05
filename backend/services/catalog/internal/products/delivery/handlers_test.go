package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	middleware "vibe_market/backend/services/catalog/internal/authmiddleware"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/products/domain"
	"vibe_market/backend/services/catalog/internal/products/usecase"
	sellerDomain "vibe_market/backend/services/catalog/internal/sellers/domain"
)

type productUsecaseFake struct {
	productOut  usecase.ProductOutDTO
	productErr  error
	searchOut   usecase.SearchOutDTO
	searchErr   error
	productsOut usecase.ProductsOutDTO
	productsErr error
	gotID       int64
	gotBuyerID  *int64
	gotQuery    string
	gotLimit    uint
}

func (f *productUsecaseFake) Product(id int64, buyerID *int64) (usecase.ProductOutDTO, error) {
	f.gotID, f.gotBuyerID = id, buyerID
	return f.productOut, f.productErr
}
func (f *productUsecaseFake) Products(dto domain.ProductsSearchParams) (usecase.ProductsOutDTO, error) {
	return f.productsOut, f.productsErr
}
func (f *productUsecaseFake) Search(query string, limit uint) (usecase.SearchOutDTO, error) {
	f.gotQuery, f.gotLimit = query, limit
	return f.searchOut, f.searchErr
}

func runHandler(handler http.Handler, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	common.EndpointLogMiddleware(zap.NewNop())(handler).ServeHTTP(w, req)
	return w
}

func TestProductHandler(t *testing.T) {
	description := "Description"
	avatar := "avatar"
	fake := &productUsecaseFake{productOut: usecase.ProductOutDTO{ProductByID: domain.ProductByID{Product: domain.Product{ID: 8, Price: 1250, Discount: 20, Name: "Product", Description: &description}, SellerAvatarURL: &avatar, PictureURLS: []string{"one"}, CanReview: true}, PriceResult: 1000}}
	h := NewProductsHandler(nil, fake, nil, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/products/8", nil)
	ctx := context.WithValue(req.Context(), middleware.AccessTokenPayloadKey, &middleware.AccessTokenPayload{UserID: 42})
	req = req.WithContext(ctx)
	req.SetPathValue("id", "8")
	w := runHandler(http.HandlerFunc(h.Product), req)
	if w.Code != http.StatusOK || fake.gotID != 8 || fake.gotBuyerID == nil || *fake.gotBuyerID != 42 {
		t.Fatalf("status/call = %d/%d/%v", w.Code, fake.gotID, fake.gotBuyerID)
	}
	var response getProductResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if response.Price != 12.5 || response.PriceResult != 10 || !response.CanReview || response.Description != description || response.SellerAvatarURL != avatar {
		t.Fatalf("response = %+v", response)
	}

	for _, path := range []string{"abc", "9"} {
		caseFake := &productUsecaseFake{}
		if path == "9" {
			caseFake.productErr = domain.ErrProductIDNotFound
		}
		caseHandler := NewProductsHandler(nil, caseFake, nil, zap.NewNop())
		caseReq := httptest.NewRequest(http.MethodGet, "/products/"+path, nil)
		caseReq.SetPathValue("id", path)
		caseW := runHandler(http.HandlerFunc(caseHandler.Product), caseReq)
		if caseW.Code != http.StatusNotFound {
			t.Fatalf("path %s status = %d", path, caseW.Code)
		}
	}

	fake.productErr = errors.New("database failure")
	req = httptest.NewRequest(http.MethodGet, "/products/8", nil)
	req.SetPathValue("id", "8")
	if w = runHandler(http.HandlerFunc(h.Product), req); w.Code != http.StatusInternalServerError {
		t.Fatalf("internal error status = %d", w.Code)
	}
}

func TestProductsAndSearchHandlers(t *testing.T) {
	avatar := "avatar"
	fake := &productUsecaseFake{productsOut: usecase.ProductsOutDTO{Products: []domain.Product{{ID: 1, Price: 1000, Discount: 10, Name: "Product", AvailableCount: 2}}, Sellers: []sellerDomain.Seller{{UserID: 3, Name: "Seller", AvatarURL: &avatar}}, PictureURLs: [][]string{nil}, PricesResult: []int{900}, Ratings: []float64{4.5}, ReviewCounts: []uint{2}, PriceResultMin: 900, PriceResultMax: 1000}, searchOut: usecase.SearchOutDTO{Products: []domain.ProductSearchResult{{ID: 2, Name: "Found", PictureURL: "pic", SellerName: "Seller"}}}}
	h := NewProductsHandler(nil, fake, nil, zap.NewNop())
	req := httptest.NewRequest(http.MethodGet, "/products?limit=3&query=phone&priceMin=bad", nil)
	w := runHandler(http.HandlerFunc(h.Products), req)
	if w.Code != http.StatusOK {
		t.Fatalf("products status = %d", w.Code)
	}
	var products productsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &products); err != nil {
		t.Fatal(err)
	}
	if len(products.Products) != 1 || products.Products[0].PriceResult != 9 || products.Products[0].PictureURLs == nil || products.Products[0].SellerAvatarURL != avatar || products.PriceResultMin != 9 {
		t.Fatalf("products response = %+v", products)
	}

	req = httptest.NewRequest(http.MethodGet, "/products/search?query=phone&limit=4", nil)
	w = runHandler(http.HandlerFunc(h.Search), req)
	if w.Code != http.StatusOK || fake.gotQuery != "phone" || fake.gotLimit != 4 {
		t.Fatalf("search status/call = %d/%q/%d", w.Code, fake.gotQuery, fake.gotLimit)
	}
	var search searchResponse
	if err := json.Unmarshal(w.Body.Bytes(), &search); err != nil {
		t.Fatal(err)
	}
	if len(search.Products) != 1 || search.Products[0].Name != "Found" {
		t.Fatalf("search response = %+v", search)
	}

	fake.searchErr = errors.New("search failure")
	req = httptest.NewRequest(http.MethodGet, "/products/search", nil)
	if w = runHandler(http.HandlerFunc(h.Search), req); w.Code != http.StatusInternalServerError {
		t.Fatalf("search error status = %d", w.Code)
	}
}
