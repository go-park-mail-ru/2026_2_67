package buyers

import (
	"net/http"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/buyers/delivery"
	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/buyers/usecase"
	"vibe_market/backend/services/order/internal/common"

	"go.uber.org/zap"
)

func NewServeMux(
	basketRepo domain.BasketRepo,
	notificationRepo domain.NotificationRepo,
	authClient *middleware.Client,
	baseLogger *zap.Logger,
) *http.ServeMux {
	mux := http.NewServeMux()
	basketUsecase := usecase.NewBasketUsecase(basketRepo)
	buyersHandler := delivery.NewBuyersHandler(baseLogger, basketUsecase)

	mux.Handle("/{id}/basket",
		common.RequireHTTPMethodMiddleware(http.MethodGet)(authClient.Middleware(http.HandlerFunc(buyersHandler.Basket))))

	mux.Handle("/{id}/basket/is_valid",
		common.RequireHTTPMethodMiddleware(http.MethodGet)(authClient.Middleware(http.HandlerFunc(buyersHandler.BasketIsValid))))

	mux.Handle("/{id}/basket/products",
		common.RequireHTTPMethodMiddleware(http.MethodPost)(authClient.Middleware(http.HandlerFunc(buyersHandler.PostBasketProduct))))

	mux.Handle("/{buyer_id}/basket/products/{product_id}",
		common.RequireHTTPMethodMiddleware(http.MethodPatch)(authClient.Middleware(http.HandlerFunc(buyersHandler.PatchBasketProduct))))

	mux.Handle("/{id}/basket/preview",
		common.RequireHTTPMethodMiddleware(http.MethodPost)(authClient.Middleware(http.HandlerFunc(buyersHandler.PreviewBasket))))

	mux.Handle("POST /{id}/basket/promo", authClient.Middleware(http.HandlerFunc(buyersHandler.PreviewPromocode)))
	notifications := delivery.NewNotificationsHandler(usecase.NotificationsUsecase{NotificationRepo: notificationRepo}, baseLogger)
	mux.Handle("GET /{id}/notifications", authClient.Middleware(http.HandlerFunc(notifications.Notifications)))
	mux.Handle("GET /{id}/notifications/unread-count", authClient.Middleware(http.HandlerFunc(notifications.UnreadCount)))
	mux.Handle("PATCH /{id}/notifications/{notificationId}", authClient.Middleware(http.HandlerFunc(notifications.PatchNotification)))
	mux.Handle("PATCH /{id}/notifications/read-all", authClient.Middleware(http.HandlerFunc(notifications.PatchReadAll)))

	mux.Handle("DELETE /{id}/notifications/{notificationId}", authClient.Middleware(notifications.SetDeleted(true)))
	mux.Handle("POST /{id}/notifications/{notificationId}/restore", authClient.Middleware(notifications.SetDeleted(false)))
	mux.Handle("DELETE /{id}/notifications", authClient.Middleware(http.HandlerFunc(notifications.Clear)))
	return mux
}
