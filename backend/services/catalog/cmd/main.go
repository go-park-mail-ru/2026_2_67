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
	"vibe_market/backend/services/catalog/internal/promocodes"

	authContract "vibe_market/backend/contracts/auth"
	catalogContract "vibe_market/backend/contracts/catalog"
	stockContract "vibe_market/backend/contracts/stock"
	"vibe_market/backend/pkg/metrics"
	authmiddleware "vibe_market/backend/services/catalog/internal/authmiddleware"
	"vibe_market/backend/services/catalog/internal/categories"
	categoryRepoPostgres "vibe_market/backend/services/catalog/internal/categories/repository/postgres"
	"vibe_market/backend/services/catalog/internal/common"
	"vibe_market/backend/services/catalog/internal/grpcserver"
	"vibe_market/backend/services/catalog/internal/onlineconf_client"
	"vibe_market/backend/services/catalog/internal/ordersclient"
	"vibe_market/backend/services/catalog/internal/products"
	productRepoPostgres "vibe_market/backend/services/catalog/internal/products/repository/postgres"
	"vibe_market/backend/services/catalog/internal/sellers"
	sellerRepoPostgres "vibe_market/backend/services/catalog/internal/sellers/repository/postgres"
	"vibe_market/backend/services/catalog/internal/stock"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const defaultCatalogPort = 8083

func resolvePort() uint64 {
	port, err := strconv.ParseUint(os.Getenv("CATALOG_PORT"), 10, 16)
	if err != nil || port == 0 {
		return defaultCatalogPort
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
	grpcPort := os.Getenv("CATALOG_GRPC_PORT")
	if grpcPort == "" {
		grpcPort = "9083"
	}
	grpcListener, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		logger.Fatal("Не удалось открыть Catalog gRPC", zap.Error(err))
	}
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(metrics.UnaryServerInterceptor("catalog")))
	catalogContract.RegisterCatalogServiceServer(grpcServer, grpcserver.NewServer(db))
	stockContract.RegisterStockServiceServer(grpcServer, stock.NewServer(db))
	go func() {
		if serveErr := grpcServer.Serve(grpcListener); serveErr != nil {
			logger.Error("Catalog gRPC остановлен", zap.Error(serveErr))
		}
	}()
	defer grpcServer.Stop()
	onlineConf := onlineconf_client.NewClient(os.Getenv("ONLINECONF_URL"), logger)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	onlineConf.Start(ctx)

	productRepo := productRepoPostgres.NewProductRepo(db)
	reviewRepo := productRepoPostgres.NewProductReviewRepo(db)
	orderGRPCURL := os.Getenv("ORDER_GRPC_URL")
	if orderGRPCURL == "" {
		orderGRPCURL = "localhost:9084"
	}
	orderRepo, err := ordersclient.NewGRPCRepo(orderGRPCURL)
	if err != nil {
		logger.Fatal("Не удалось подключиться к Order gRPC", zap.Error(err))
	}
	defer orderRepo.Close()
	productRepo.SetSalesClient(orderRepo)
	categoryRepo := categoryRepoPostgres.NewCategoryRepo(db)
	sellerRepo := sellerRepoPostgres.NewSellerRepo(db)
	authGRPCURL := os.Getenv("AUTH_GRPC_URL")
	if authGRPCURL == "" {
		authGRPCURL = "localhost:9082"
	}
	authConn, err := grpc.NewClient(authGRPCURL, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Fatal("Не удалось подключиться к Auth gRPC", zap.Error(err))
	}
	defer authConn.Close()
	reviewRepo.SetBuyerClient(authContract.NewBuyerProfileServiceClient(authConn))
	authClient := authmiddleware.NewClient(authContract.NewAuthServiceClient(authConn))

	mux := http.NewServeMux()
	mux.Handle("/metrics", metrics.Handler())
	mux.Handle("GET /api/v1/promocodes", promocodes.Public(db))
	mux.Handle("/api/v1/products/", http.StripPrefix("/api/v1/products", products.NewServeMux(productRepo, reviewRepo, orderRepo, onlineConf, logger, authClient)))
	mux.Handle("/api/v1/categories/", http.StripPrefix("/api/v1/categories", categories.NewServeMux(categoryRepo, logger)))
	mux.Handle("/api/v1/sellers/", http.StripPrefix("/api/v1/sellers", sellers.NewServeMux(sellerRepo, logger)))

	srv := &http.Server{Addr: fmt.Sprintf(":%d", resolvePort()), Handler: common.EndpointLogMiddleware(logger)(metrics.HTTPMiddleware("catalog")(common.CORSMiddleware(mux)))}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()
	logger.Info("Catalog сервер запущен", zap.Uint64("port", resolvePort()))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal("Ошибка Catalog сервера", zap.Error(err))
	}
}
