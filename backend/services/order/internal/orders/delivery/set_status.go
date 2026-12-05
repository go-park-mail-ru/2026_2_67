package delivery

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	authMiddleware "vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/orders/domain"
)

func (h *OrdersHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[1] != "status" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	orderID, orderErr := strconv.ParseInt(parts[0], 10, 64)
	statusID, statusErr := strconv.ParseInt(parts[2], 10, 64)
	if orderErr != nil || statusErr != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	payload, _ := r.Context().Value(authMiddleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if payload == nil {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	err := h.usecase.SetStatus(r.Context(), payload.UserID, orderID, statusID)
	switch {
	case err == nil:
		w.WriteHeader(http.StatusOK)
	case errors.Is(err, domain.ErrOrderIDInvalid), errors.Is(err, domain.ErrOrderStatusIDInvalid):
		w.WriteHeader(http.StatusBadRequest)
	case errors.Is(err, domain.ErrOrderNotFound), errors.Is(err, domain.ErrOrderStatusNotFound):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, domain.ErrOrderForbidden):
		w.WriteHeader(http.StatusForbidden)
	default:
		h.logger(r.Context()).Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
	}
}
