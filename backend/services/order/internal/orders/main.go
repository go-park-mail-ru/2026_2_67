package orders

import (
	"net/http"
	"strings"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/common"
	"vibe_market/backend/services/order/internal/orders/delivery"
	"vibe_market/backend/services/order/internal/orders/domain"
	"vibe_market/backend/services/order/internal/orders/usecase"

	"go.uber.org/zap"
)

func NewServeMux(orderRepo domain.OrderRepo, authClient *middleware.Client, onlineConf delivery.OnlineConfClient, logger *zap.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	orderUsecase := usecase.NewOrderUsecase(orderRepo)
	ordersHandler := delivery.NewOrdersHandler(orderRepo, orderUsecase, onlineConf, logger)
	listOrders := authClient.Middleware(http.HandlerFunc(ordersHandler.Orders))
	createOrder := authClient.Middleware(http.HandlerFunc(ordersHandler.CreateOrder))
	setStatus := authClient.Middleware(http.HandlerFunc(ordersHandler.SetStatus))
	handler := common.MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodGet:  listOrders,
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
