package auth

import (
	"net/http"
	"os"
	"vibe_market/backend/services/auth-service/internal/auth/delivery"
	"vibe_market/backend/services/auth-service/internal/auth/domain"
	"vibe_market/backend/services/auth-service/internal/auth/usecase"
	buyerDomain "vibe_market/backend/services/auth-service/internal/buyers/domain"
	"vibe_market/backend/services/auth-service/internal/common"

	"go.uber.org/zap"
)

func NewServeMux(userRepo domain.UserRepo, tokenRepo domain.RefreshTokenRepo, buyerRepo buyerDomain.BuyerRepo, baseLogger *zap.Logger) *http.ServeMux {
	jwtMeta := domain.JwtAuthMeta{JwtIssuer: os.Getenv("JWT_ISSUER"), JwtSecret: []byte(os.Getenv("JWT_SECRET"))}

	authUsecase := usecase.NewAuthUsecase(jwtMeta, userRepo, tokenRepo, buyerRepo)
	authHandler := delivery.NewAuthHandler(jwtMeta, userRepo, tokenRepo, buyerRepo, baseLogger, authUsecase)

	mux := http.NewServeMux()

	loginHandler := common.RequireHTTPMethodMiddleware(http.MethodPost)(
		http.HandlerFunc(authHandler.Login),
	)
	mux.Handle("/login", loginHandler)

	registerHandler := common.RequireHTTPMethodMiddleware(http.MethodPost)(
		http.HandlerFunc(authHandler.Register),
	)
	mux.Handle("/register", registerHandler)

	refreshHandler := common.RequireHTTPMethodMiddleware(http.MethodPost)(
		http.HandlerFunc(authHandler.Refresh),
	)
	mux.Handle("/refresh", refreshHandler)

	logoutHandler := common.RequireHTTPMethodMiddleware(http.MethodPost)(
		http.HandlerFunc(authHandler.Logout),
	)
	mux.Handle("/logout", logoutHandler)

	resetPasswordHandler := common.RequireHTTPMethodMiddleware(http.MethodPost)(
		http.HandlerFunc(authHandler.ResetPassword),
	)
	mux.Handle("/password", resetPasswordHandler)
	mux.Handle("/reset-password", resetPasswordHandler)

	return mux
}
