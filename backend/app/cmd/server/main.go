package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"

	authRepoPostgres "vibe_market/backend/app/internal/auth/repository/postgres"
	"vibe_market/backend/app/internal/buyers"
	buyerRepoStorage "vibe_market/backend/app/internal/buyers/repository/minio"
	buyerRepoPostgres "vibe_market/backend/app/internal/buyers/repository/postgres"
	"vibe_market/backend/app/internal/categories"
	categoryRepoPostgres "vibe_market/backend/app/internal/categories/repository/postgres"
	"vibe_market/backend/app/internal/common"
	"vibe_market/backend/app/internal/onlineconf_client"
	"vibe_market/backend/app/internal/orders"
	orderRepoPostgres "vibe_market/backend/app/internal/orders/repository/postgres"
	"vibe_market/backend/app/internal/pickup_points"
	pickupPointRepoPostgres "vibe_market/backend/app/internal/pickup_points/repository/postgres"
	"vibe_market/backend/app/internal/products"
	productRepoPostgres "vibe_market/backend/app/internal/products/repository/postgres"
	"vibe_market/backend/app/internal/sellers"
	sellerRepoPostgres "vibe_market/backend/app/internal/sellers/repository/postgres"

	"github.com/joho/godotenv"
	minioClient "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"go.uber.org/zap"
)

func main() {
	logger, err := common.NewLogger()
	if err != nil {
		panic(err)
	}
	defer logger.Sync()

	err = godotenv.Load()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	logger.Info(".env загружен")
	logger.Info("logger создан")

	postgresClient := common.NewPostgresClient()
	logger.Info("Postgres активен")

	userRepo := authRepoPostgres.NewUserRepo(postgresClient)
	buyerRepo := buyerRepoPostgres.NewBuyerRepo(postgresClient)
	basketRepo := buyerRepoPostgres.NewBasketRepo(postgresClient)
	orderRepo := orderRepoPostgres.NewOrderRepo(postgresClient)
	pickupPointRepo := pickupPointRepoPostgres.NewPickupPointRepo(postgresClient)
	productRepo := productRepoPostgres.NewProductRepo(postgresClient)
	productReviewRepo := productRepoPostgres.NewProductReviewRepo(postgresClient)
	sellerRepo := sellerRepoPostgres.NewSellerRepo(postgresClient)
	categoryRepo := categoryRepoPostgres.NewCategoryRepo(postgresClient)
	minio, err := minioClient.New(fmt.Sprintf("%s:%s", os.Getenv("STORAGE_HOST"), os.Getenv("STORAGE_PORT")), &minioClient.Options{
		Creds:  credentials.NewStaticV4(os.Getenv("STORAGE_USER"), os.Getenv("STORAGE_PASSWORD"), ""),
		Secure: false,
	})
	if err != nil {
		logger.Fatal("Не удалось создать S3-клиент", zap.Error(err))
	}
	avatarStorage := buyerRepoStorage.NewBuyerAvatarRepo(minio, os.Getenv("STORAGE_BUCKET"))

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))

	ocClient := onlineconf_client.NewClient(os.Getenv("ONLINECONF_URL"), logger)
	ocClient.Start(context.Background())

	mainMux := http.NewServeMux()

	authURL := os.Getenv("AUTH_URL")
	if authURL == "" {
		authURL = "http://localhost:8082"
	}
	authTarget, err := url.Parse(authURL)
	if err != nil || (authTarget.Scheme != "http" && authTarget.Scheme != "https") || authTarget.Host == "" {
		logger.Fatal("Неправильный адрес auth-сервиса", zap.String("url", authURL))
	}
	authProxy := httputil.NewSingleHostReverseProxy(authTarget)
	authProxy.ModifyResponse = func(response *http.Response) error {
		for key := range response.Header {
			if strings.HasPrefix(http.CanonicalHeaderKey(key), "Access-Control-") {
				response.Header.Del(key)
			}
		}
		response.Header.Del("Vary")
		return nil
	}
	mainMux.Handle("/api/v1/auth/", authProxy)

	productsMux := products.NewServeMux(productRepo, productReviewRepo, orderRepo, ocClient, logger, jwtSecret)
	mainMux.Handle("/api/v1/products/", http.StripPrefix("/api/v1/products", productsMux))

	categoriesMux := categories.NewServeMux(categoryRepo, logger)
	mainMux.Handle("/api/v1/categories/", http.StripPrefix("/api/v1/categories", categoriesMux))

	buyersMux := buyers.NewServeMux(buyerRepo, basketRepo, userRepo, jwtSecret, logger, avatarStorage)
	mainMux.Handle("/api/v1/buyers/", http.StripPrefix("/api/v1/buyers", buyersMux))

	ordersMux := orders.NewServeMux(orderRepo, jwtSecret, ocClient, logger)
	mainMux.Handle("/api/v1/orders/", http.StripPrefix("/api/v1/orders", ordersMux))

	pickupPointsMux := pickup_points.NewServeMux(pickupPointRepo, logger)
	mainMux.Handle("/api/v1/pickup_points/", http.StripPrefix("/api/v1/pickup_points", pickupPointsMux))

	sellersMux := sellers.NewServeMux(sellerRepo, logger)
	mainMux.Handle("/api/v1/sellers/", http.StripPrefix("/api/v1/sellers", sellersMux))

	handler := common.EndpointLogMiddleware(logger)(common.CORSMiddleware(mainMux))

	port, err := strconv.ParseUint(os.Getenv("APP_PORT"), 10, 32)
	if err != nil {
		logger.Error("Неправильный порт", zap.String("port", os.Getenv("APP_PORT")))
		os.Exit(1)
	}

	logger.Info("Сервер запущен", zap.Uint64("port", port))
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), handler); err != nil {
		logger.Fatal("Ошибка сервера", zap.Error(err))
	}
}
