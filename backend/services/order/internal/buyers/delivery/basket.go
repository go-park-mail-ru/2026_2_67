package delivery

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/buyers/usecase"
)

//easyjson:json
type errorPostBasketProductNotFoundResponse struct {
	ErrMessage string `json:"errMessage"`
}

//easyjson:json
type errorPatchBasketProductNotFoundResponse struct {
	ErrMessage string `json:"errMessage"`
}

//easyjson:json
type errorBasketCountResponse struct {
	ErrMessage     string `json:"errMessage"`
	AvailableCount *int   `json:"availableCount,omitempty"`
}

func writeBasketCountError(w http.ResponseWriter, err error, invalidMessage string) {
	response := errorBasketCountResponse{ErrMessage: invalidMessage}
	var limit *domain.ErrCountLimit
	if errors.As(err, &limit) {
		response.AvailableCount = &limit.AvailableCount
		response.ErrMessage = fmt.Sprintf("Доступное количество товара: %d", limit.AvailableCount)
	} else if errors.Is(err, domain.ErrCountExceeded) {
		response.ErrMessage = domain.ErrCountExceeded.Error()
	}
	writeJSON(w, http.StatusUnprocessableEntity, response)
}

//easyjson:json
type errorBasketIsValidProduct struct {
	ProductID         int64 `json:"id"`
	NewAvailableCount uint  `json:"newAvailableCount"`
}

//easyjson:json
type errorBasketIsValidResponse struct {
	Products []errorBasketIsValidProduct `json:"products"`
}

//easyjson:json
type postPreviewBasketValidationResponse struct {
	ErrMessage          string `json:"errMessage"`
	LongitudeErrMessage string `json:"longitudeErrMessage"`
	LatitudeErrMessage  string `json:"latitudeErrMessage"`
	PromocodeErrMessage string `json:"promocodeErrMessage"`
}

//easyjson:json
type postPreviewBasketProductError struct {
	ProductID  int64  `json:"productId"`
	Name       string `json:"name"`
	Seller     string `json:"seller"`
	ErrMessage string `json:"errMessage"`
}

//easyjson:json
type postPreviewBasketStockResponse struct {
	ErrMessage  string                          `json:"errMessage"`
	ProductsErr []postPreviewBasketProductError `json:"productsErr"`
}

//easyjson:json
type postBasketProductRequest struct {
	ProductID *int64 `json:"productId"`
	Count     *int   `json:"count"`
}

//easyjson:json
type patchBasketProductRequest struct {
	Count *int `json:"count"`
}

//easyjson:json
type postPreviewBasketRequest struct {
	Longitude *float64 `json:"longitude"`
	Latitude  *float64 `json:"latitude"`
	Promocode *string  `json:"promocode"`
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

func (h *BuyersHandler) Basket(w http.ResponseWriter, r *http.Request) {
	logger := h.logger(r.Context())

	buyerID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	authPayload, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if authPayload == nil || authPayload.UserID != buyerID {
		logger.Warn("идентификатор пользователя не совпадает")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	out, err := h.basketUsecase.Basket(buyerID)
	if errors.Is(err, domain.ErrBuyerNotFound) {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, out)
}

func (h *BuyersHandler) BasketIsValid(w http.ResponseWriter, r *http.Request) {
	logger := h.logger(r.Context())

	buyerID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	authPayload, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if authPayload == nil || authPayload.UserID != buyerID {
		logger.Warn("идентификатор пользователя не совпадает")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	out, err := h.basketUsecase.IsValid(buyerID)
	if errors.Is(err, domain.ErrBuyerNotFound) {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		logger.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	products := make([]errorBasketIsValidProduct, 0, len(out.Products))
	for i := range out.Products {
		products = append(products, errorBasketIsValidProduct{out.Products[i], out.NewAvailableCounts[i]})
	}
	if len(out.Products) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, errorBasketIsValidResponse{
			Products: products,
		})
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BuyersHandler) PostBasketProduct(w http.ResponseWriter, r *http.Request) {
	logger := h.logger(r.Context())

	buyerID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	authPayload, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if authPayload == nil || authPayload.UserID != buyerID {
		logger.Warn("идентификатор пользователя не совпадает")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	var req postBasketProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ProductID == nil || req.Count == nil {
		logger.Warn("некорректное тело запроса на добавление товара")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = h.basketUsecase.AddProduct(buyerID, *req.ProductID, *req.Count)
	if errors.Is(err, domain.ErrBuyerNotFound) {
		logger.Warn(err.Error())
		writeJSON(w, http.StatusNotFound, errorPostBasketProductNotFoundResponse{
			ErrMessage: fmt.Sprintf("не найден пользователь с id = %d", buyerID),
		})
		return
	}
	if errors.Is(err, domain.ErrProductNotFound) {
		logger.Warn(err.Error())
		writeJSON(w, http.StatusNotFound, errorPostBasketProductNotFoundResponse{
			ErrMessage: fmt.Sprintf("не найден товар с id = %d", *req.ProductID),
		})
		return
	}
	if errors.Is(err, domain.ErrCountInvalid) || errors.Is(err, domain.ErrCountExceeded) {
		logger.Warn(err.Error())
		writeBasketCountError(w, err, "Укажите количество товара больше нуля")
		return
	}
	if err != nil {
		logger.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BuyersHandler) PatchBasketProduct(w http.ResponseWriter, r *http.Request) {
	logger := h.logger(r.Context())

	buyerID, err := strconv.ParseInt(r.PathValue("buyer_id"), 10, 64)
	if err != nil {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	productID, err := strconv.ParseInt(r.PathValue("product_id"), 10, 64)
	if err != nil {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	authPayload, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if authPayload == nil || authPayload.UserID != buyerID {
		logger.Warn("идентификатор пользователя не совпадает")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	var req patchBasketProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Count == nil {
		logger.Warn("некорректное тело запроса на изменение товара")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	err = h.basketUsecase.UpdateProductCount(buyerID, productID, *req.Count)
	if errors.Is(err, domain.ErrBuyerNotFound) {
		logger.Warn(err.Error())
		writeJSON(w, http.StatusNotFound, errorPatchBasketProductNotFoundResponse{
			ErrMessage: fmt.Sprintf("не найден пользователь с id = %d", buyerID),
		})
		return
	}
	if errors.Is(err, domain.ErrProductNotFoundInBasket) || errors.Is(err, domain.ErrProductNotFound) {
		logger.Warn(err.Error())
		writeJSON(w, http.StatusNotFound, errorPatchBasketProductNotFoundResponse{
			ErrMessage: fmt.Sprintf("не найден товар с id = %d", productID),
		})
		return
	}
	if errors.Is(err, domain.ErrCountInvalid) || errors.Is(err, domain.ErrCountExceeded) {
		logger.Warn(err.Error())
		writeBasketCountError(w, err, "Укажите количество товара от нуля")
		return
	}
	if err != nil {
		logger.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *BuyersHandler) PreviewBasket(w http.ResponseWriter, r *http.Request) {
	h.previewBasket(w, r, false)
}
func (h *BuyersHandler) PreviewPromocode(w http.ResponseWriter, r *http.Request) {
	h.previewBasket(w, r, true)
}
func (h *BuyersHandler) previewBasket(w http.ResponseWriter, r *http.Request, skipPickup bool) {
	logger := h.logger(r.Context())

	buyerID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	authPayload, _ := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if authPayload == nil || authPayload.UserID != buyerID {
		logger.Warn("идентификатор пользователя не совпадает")
		w.WriteHeader(http.StatusForbidden)
		return
	}

	var req postPreviewBasketRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || (!skipPickup && (req.Longitude == nil || req.Latitude == nil)) || (skipPickup && req.Promocode == nil) {
		logger.Warn("некорректное тело запроса на предварительный просмотр корзины")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	promocode := ""
	if req.Promocode != nil {
		promocode = *req.Promocode
	}

	dto := usecase.PreviewBasketInDTO{Promocode: promocode, SkipPickup: skipPickup}
	if !skipPickup {
		dto.Longitude, dto.Latitude = *req.Longitude, *req.Latitude
	}
	out, valErrs, stockErrors, err := h.basketUsecase.PreviewBasket(buyerID, dto)

	if valErrs.HasErrors() {
		logger.Warn("ошибки валидации предварительного просмотра корзины")
		writeJSON(w, http.StatusUnprocessableEntity, postPreviewBasketValidationResponse{
			ErrMessage:          "тело запроса содержит неверные данные",
			LongitudeErrMessage: valErrs.LongitudeErrMessage,
			LatitudeErrMessage:  valErrs.LatitudeErrMessage,
			PromocodeErrMessage: valErrs.PromocodeErrMessage,
		})
		return
	}

	if len(stockErrors) > 0 {
		logger.Warn("ошибки доступного остатка товаров")
		stockItems := make([]postPreviewBasketProductError, 0, len(stockErrors))
		for _, se := range stockErrors {
			stockItems = append(stockItems, postPreviewBasketProductError{
				ProductID:  se.ProductID,
				Name:       se.Name,
				Seller:     se.Seller,
				ErrMessage: se.ErrMessage,
			})
		}
		writeJSON(w, http.StatusUnprocessableEntity, postPreviewBasketStockResponse{
			ErrMessage:  "при создании заказа произошла ошибка",
			ProductsErr: stockItems,
		})
		return
	}

	if errors.Is(err, domain.ErrBasketEmpty) {
		logger.Warn(err.Error())
		writeJSON(w, http.StatusUnprocessableEntity, postPreviewBasketStockResponse{
			ErrMessage:  "при создании заказа произошла ошибка",
			ProductsErr: []postPreviewBasketProductError{},
		})
		return
	}

	if errors.Is(err, domain.ErrBuyerNotFound) {
		logger.Warn(err.Error())
		w.WriteHeader(http.StatusNotFound)
		return
	}

	if err != nil {
		logger.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, out)
}
