package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"

	"vibe_market/backend/app/internal/common"
	"vibe_market/backend/pkg/metrics"

	"github.com/joho/godotenv"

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
	mainMux.Handle("/api/v1/buyers/{id}/profile", authProxy)

	catalogURL := os.Getenv("CATALOG_URL")
	if catalogURL == "" {
		catalogURL = "http://localhost:8083"
	}
	catalogTarget, err := url.Parse(catalogURL)
	if err != nil || (catalogTarget.Scheme != "http" && catalogTarget.Scheme != "https") || catalogTarget.Host == "" {
		logger.Fatal("Неправильный адрес catalog-сервиса", zap.String("url", catalogURL))
	}
	catalogProxy := httputil.NewSingleHostReverseProxy(catalogTarget)
	mainMux.Handle("/api/v1/products/", catalogProxy)
	mainMux.Handle("/api/v1/categories/", catalogProxy)
	mainMux.Handle("/api/v1/sellers/", catalogProxy)

	orderURL := os.Getenv("ORDER_URL")
	if orderURL == "" {
		orderURL = "http://localhost:8084"
	}
	orderTarget, err := url.Parse(orderURL)
	if err != nil || (orderTarget.Scheme != "http" && orderTarget.Scheme != "https") || orderTarget.Host == "" {
		logger.Fatal("Неправильный адрес order-сервиса", zap.String("url", orderURL))
	}
	orderProxy := httputil.NewSingleHostReverseProxy(orderTarget)
	mainMux.Handle("/api/v1/buyers/", orderProxy)
	mainMux.Handle("/api/v1/orders/", orderProxy)
	mainMux.Handle("/api/v1/pickup_points/", orderProxy)

	mainMux.Handle("/metrics", metrics.Handler())

	handler := common.EndpointLogMiddleware(logger)(metrics.HTTPMiddleware("app")(common.CORSMiddleware(mainMux)))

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
