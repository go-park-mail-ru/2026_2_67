package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"vibe_market/backend/services/auth-service/internal/auth"
	authRepoPostgres "vibe_market/backend/services/auth-service/internal/auth/repository/postgres"
	authRepoRedis "vibe_market/backend/services/auth-service/internal/auth/repository/redis"
	buyerRepoPostgres "vibe_market/backend/services/auth-service/internal/buyers/repository/postgres"
	"vibe_market/backend/services/auth-service/internal/common"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

const (
	defaultAuthPort = uint64(8082)
	shutdownTimeout = 5 * time.Second
)

func resolvePort() uint64 {
	port, err := strconv.ParseUint(strings.TrimSpace(os.Getenv("AUTH_PORT")), 10, 16)
	if err != nil || port == 0 {
		return defaultAuthPort
	}
	return port
}

func main() {
	logger, err := common.NewLogger()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	if err := godotenv.Load(); err != nil {
		logger.Info(".env не загружен, используются переменные окружения", zap.Error(err))
	}

	postgresClient := common.NewPostgresClient()
	defer postgresClient.Close()
	redisClient := common.NewRedisClient()
	defer redisClient.Close()

	userRepo := authRepoPostgres.NewUserRepo(postgresClient)
	tokenRepo := authRepoRedis.NewRefreshTokenRepo(redisClient)
	buyerRepo := buyerRepoPostgres.NewBuyerRepo()

	mux := http.NewServeMux()
	mux.Handle("/api/v1/auth/", http.StripPrefix("/api/v1/auth", auth.NewServeMux(userRepo, tokenRepo, buyerRepo, logger)))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	port := resolvePort()
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: common.EndpointLogMiddleware(logger)(common.CORSMiddleware(mux)),
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("Auth сервер запущен", zap.Uint64("port", port))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("Ошибка Auth сервера", zap.Error(err))
	}
}
