package orders

import (
	"net/http"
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
	handler := common.MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodGet:  listOrders,
		http.MethodPost: createOrder,
	})
	mux.Handle("/", handler)

	return mux
}
