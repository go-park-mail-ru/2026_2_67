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

	authContract "vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/order"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/buyers"
	buyerRepo "vibe_market/backend/services/order/internal/buyers/repository/postgres"
	"vibe_market/backend/services/order/internal/common"
	"vibe_market/backend/services/order/internal/grpcserver"
	"vibe_market/backend/services/order/internal/onlineconf_client"
	"vibe_market/backend/services/order/internal/orders"
	orderRepo "vibe_market/backend/services/order/internal/orders/repository/postgres"
	"vibe_market/backend/services/order/internal/pickup_points"
	pickupRepo "vibe_market/backend/services/order/internal/pickup_points/repository/postgres"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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
		logger.Fatal("не удалось загрузить .env", zap.Error(err))
	}
	logger.Info(".env загружен")

	db := common.NewPostgresClient()
	defer db.Close()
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

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	onlineConf := onlineconf_client.NewClient(os.Getenv("ONLINECONF_URL"), logger)
	onlineConf.Start(ctx)
	authGRPCURL := os.Getenv("AUTH_GRPC_URL")
	if authGRPCURL == "" {
		authGRPCURL = "localhost:9082"
	}
	authConn, err := grpc.NewClient(authGRPCURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("Не удалось подключиться к Auth gRPC", zap.Error(err))
	}
	defer authConn.Close()
	authClient := middleware.NewClient(authContract.NewAuthServiceClient(authConn))

	mux := http.NewServeMux()
	mux.Handle("/api/v1/buyers/", http.StripPrefix("/api/v1/buyers", buyers.NewServeMux(basketRepository, authClient, logger)))
	mux.Handle("/api/v1/orders/", http.StripPrefix("/api/v1/orders", orders.NewServeMux(ordersRepository, authClient, onlineConf, logger)))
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
