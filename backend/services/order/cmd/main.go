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
	"syscall"
	"time"

	"vibe_market/backend/contracts/order"
	"vibe_market/backend/services/order/internal/auth/repository/postgres"
	"vibe_market/backend/services/order/internal/buyers"
	buyerStorage "vibe_market/backend/services/order/internal/buyers/repository/minio"
	buyerRepo "vibe_market/backend/services/order/internal/buyers/repository/postgres"
	"vibe_market/backend/services/order/internal/common"
	"vibe_market/backend/services/order/internal/grpcserver"
	"vibe_market/backend/services/order/internal/onlineconf_client"
	"vibe_market/backend/services/order/internal/orders"
	orderRepo "vibe_market/backend/services/order/internal/orders/repository/postgres"
	"vibe_market/backend/services/order/internal/pickup_points"
	pickupRepo "vibe_market/backend/services/order/internal/pickup_points/repository/postgres"

	"github.com/joho/godotenv"
	minioClient "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

const defaultOrderPort = 8084

func resolvePort() uint64 {
	port, err := strconv.ParseUint(os.Getenv("ORDER_PORT"), 10, 16)
	if err != nil || port == 0 {
		return defaultOrderPort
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

	db := common.NewPostgresClient()
	defer db.Close()
	userRepo := postgres.NewUserRepo(db)
	buyerRepository := buyerRepo.NewBuyerRepo(db)
	basketRepository := buyerRepo.NewBasketRepo(db)
	ordersRepository := orderRepo.NewOrderRepo(db)
	grpcPort := os.Getenv("ORDER_GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9084"
	}
	grpcListener, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		logger.Fatal("Не удалось открыть Order gRPC", zap.Error(err))
	}
	grpcServer := grpc.NewServer()
	order.RegisterOrderServiceServer(grpcServer, grpcserver.NewServer(ordersRepository))
	go func() {
		if serveErr := grpcServer.Serve(grpcListener); serveErr != nil {
			logger.Error("Order gRPC остановлен", zap.Error(serveErr))
		}
	}()
	defer grpcServer.Stop()
	pickupRepository := pickupRepo.NewPickupPointRepo(db)

	storage, err := minioClient.New(fmt.Sprintf("%s:%s", os.Getenv("STORAGE_HOST"), os.Getenv("STORAGE_PORT")), &minioClient.Options{
		Creds: credentials.NewStaticV4(os.Getenv("STORAGE_USER"), os.Getenv("STORAGE_PASSWORD"), ""), Secure: false,
	})
	if err != nil {
		logger.Fatal("Не удалось создать S3-клиент", zap.Error(err))
	}
	avatarRepo := buyerStorage.NewBuyerAvatarRepo(storage, os.Getenv("STORAGE_BUCKET"))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	onlineConf := onlineconf_client.NewClient(os.Getenv("ONLINECONF_URL"), logger)
	onlineConf.Start(ctx)
	secret := []byte(os.Getenv("JWT_SECRET"))

	mux := http.NewServeMux()
	mux.Handle("/api/v1/buyers/", http.StripPrefix("/api/v1/buyers", buyers.NewServeMux(buyerRepository, basketRepository, userRepo, secret, logger, avatarRepo)))
	mux.Handle("/api/v1/orders/", http.StripPrefix("/api/v1/orders", orders.NewServeMux(ordersRepository, secret, onlineConf, logger)))
	mux.Handle("/api/v1/pickup_points/", http.StripPrefix("/api/v1/pickup_points", pickup_points.NewServeMux(pickupRepository, logger)))

	srv := &http.Server{Addr: fmt.Sprintf(":%d", resolvePort()), Handler: common.EndpointLogMiddleware(logger)(common.CORSMiddleware(mux))}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	logger.Info("Order сервер запущен", zap.Uint64("port", resolvePort()))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("Ошибка Order сервера", zap.Error(err))
	}
}
