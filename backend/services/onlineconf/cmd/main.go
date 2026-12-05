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
	"vibe_market/backend/pkg/metrics"
	onlineconf "vibe_market/backend/services/onlineconf/internal"
	"vibe_market/backend/services/onlineconf/internal/common"
	onlineconfRepoPostgres "vibe_market/backend/services/onlineconf/internal/repository/postgres"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

const (
	defaultOnlineConfPort = uint64(8081)
	shutdownTimeout       = 5 * time.Second
)

func resolvePort() uint64 {
	rawPort := strings.TrimSpace(os.Getenv("ONLINECONF_PORT"))
	if rawPort == "" {
		return defaultOnlineConfPort
	}
	port, err := strconv.ParseUint(rawPort, 10, 32)
	if err != nil || port == 0 {
		return defaultOnlineConfPort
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
		logger.Fatal("не удалось загрузить .env", zap.Error(err))
	}
	logger.Info(".env загружен")

	postgresClient := common.NewPostgresClient()
	defer postgresClient.Close()
	logger.Info("Postgres активен")

	adminRepo := onlineconfRepoPostgres.NewAdminRepo(postgresClient)
	configRepo := onlineconfRepoPostgres.NewConfigRepo(postgresClient)
	flagRepo := onlineconfRepoPostgres.NewFeatureFlagRepo(postgresClient)
	historyRepo := onlineconfRepoPostgres.NewHistoryRepo(postgresClient)

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	innerMux := onlineconf.NewServeMux(ctx, adminRepo, configRepo, flagRepo, historyRepo, logger, jwtSecret)
	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.Handle("/", innerMux)
	handler := common.EndpointLogMiddleware(logger)(metrics.HTTPMiddleware("onlineconf")(common.CORSMiddleware(mux)))

	port := resolvePort()
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: handler,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	logger.Info("OnlineConf сервер запущен", zap.Uint64("port", port))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("Ошибка OnlineConf сервера", zap.Error(err))
	}
}
