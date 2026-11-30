package orders

import (
	"net/http"
	"strings"
	"vibe_market/backend/internal/auth/middleware"
	"vibe_market/backend/internal/common"
	"vibe_market/backend/internal/orders/delivery"
	"vibe_market/backend/internal/orders/domain"
	"vibe_market/backend/internal/orders/usecase"

	"go.uber.org/zap"
)

func NewServeMux(orderRepo domain.OrderRepo, jwtSecret []byte, onlineConf delivery.OnlineConfClient, logger *zap.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	orderUsecase := usecase.NewOrderUsecase(orderRepo)
	ordersHandler := delivery.NewOrdersHandler(orderRepo, orderUsecase, onlineConf, logger)
	listOrders := middleware.DefaultAuthMiddleware(jwtSecret)(http.HandlerFunc(ordersHandler.Orders))
	createOrder := middleware.DefaultAuthMiddleware(jwtSecret)(http.HandlerFunc(ordersHandler.CreateOrder))
	setStatus := middleware.DefaultAuthMiddleware(jwtSecret)(http.HandlerFunc(ordersHandler.SetStatus))
	handler := common.MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodGet: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			listOrders.ServeHTTP(w, r)
		}),
		http.MethodPost: createOrder,
		http.MethodPatch: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(strings.Trim(r.URL.Path, "/"), "/status/") {
				setStatus.ServeHTTP(w, r)
				return
			}
			w.WriteHeader(http.StatusMethodNotAllowed)
		}),
	})
	mux.Handle("/", handler)

	return mux
}
