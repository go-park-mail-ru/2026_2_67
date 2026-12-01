package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	authContract "vibe_market/backend/contracts/auth"
	"vibe_market/backend/pkg/metrics"
	"vibe_market/backend/services/auth/internal/auth"
	authRepoPostgres "vibe_market/backend/services/auth/internal/auth/repository/postgres"
	authRepoRedis "vibe_market/backend/services/auth/internal/auth/repository/redis"
	"vibe_market/backend/services/auth/internal/buyers"
	buyerStorage "vibe_market/backend/services/auth/internal/buyers/repository/minio"
	buyerRepoPostgres "vibe_market/backend/services/auth/internal/buyers/repository/postgres"
	"vibe_market/backend/services/auth/internal/common"
	"vibe_market/backend/services/auth/internal/grpcserver"

	"github.com/joho/godotenv"
	minioClient "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"
	"google.golang.org/grpc"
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
		logger.Fatal("не удалось загрузить .env", zap.Error(err))
	}
	logger.Info(".env загружен")

	postgresClient := common.NewPostgresClient()
	defer postgresClient.Close()
	redisClient := common.NewRedisClient()
	defer redisClient.Close()

	userRepo := authRepoPostgres.NewUserRepo(postgresClient)
	tokenRepo := authRepoRedis.NewRefreshTokenRepo(redisClient)
	buyerRepo := buyerRepoPostgres.NewBuyerRepo(postgresClient)
	storage, err := minioClient.New(fmt.Sprintf("%s:%s", os.Getenv("STORAGE_HOST"), os.Getenv("STORAGE_PORT")), &minioClient.Options{
		Creds: credentials.NewStaticV4(os.Getenv("STORAGE_USER"), os.Getenv("STORAGE_PASSWORD"), ""), Secure: false,
	})
	if err != nil {
		logger.Fatal("Не удалось создать S3-клиент", zap.Error(err))
	}
	avatarRepo := buyerStorage.NewBuyerAvatarRepo(storage, os.Getenv("STORAGE_BUCKET"))
	grpcPort := os.Getenv("AUTH_GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9082"
	}
	grpcListener, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		logger.Fatal("Не удалось открыть Auth gRPC", zap.Error(err))
	}
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(metrics.UnaryServerInterceptor("auth")))
	authContract.RegisterAuthServiceServer(grpcServer, grpcserver.NewAuthServer([]byte(os.Getenv("JWT_SECRET"))))
	authContract.RegisterBuyerProfileServiceServer(grpcServer, grpcserver.NewBuyerProfileServer(buyerRepo))
	authContract.RegisterBuyerServiceServer(grpcServer, grpcserver.NewBuyerServer(buyerRepo))
	authContract.RegisterPickupPointServiceServer(grpcServer, grpcserver.NewPickupPointServer(buyerRepo))
	go func() {
		if serveErr := grpcServer.Serve(grpcListener); serveErr != nil {
			logger.Error("Auth gRPC остановлен", zap.Error(serveErr))
		}
	}()
	defer grpcServer.Stop()

	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.Handle("/api/v1/auth/", http.StripPrefix("/api/v1/auth", auth.NewServeMux(userRepo, tokenRepo, buyerRepo, logger)))
	mux.Handle("/api/v1/buyers/", http.StripPrefix("/api/v1/buyers", buyers.NewServeMux(buyerRepo, userRepo, avatarRepo, logger, []byte(os.Getenv("JWT_SECRET")))))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	port := resolvePort()
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: common.EndpointLogMiddleware(logger)(metrics.HTTPMiddleware("auth")(common.CORSMiddleware(mux))),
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
