package common

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"vibe_market/backend/pkg/database"
)

// NewRedisClient создает и проверяет подключение к Redis из переменных окружения.
func NewRedisClient() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", os.Getenv("REDIS_HOST"), os.Getenv("REDIS_PORT")),
		Password: "",
		DB:       0,
	})

	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		panic(err)
	}
	return rdb
}

// NewPostgresClient создает и проверяет пул подключений к PostgreSQL из переменных окружения.
func NewPostgresClient() *sql.DB {
	dbSchema := os.Getenv("DB_SCHEMA")
	if dbSchema == "" {
		dbSchema = "order"
	}
	return database.Open(dbSchema)
}

// NewLogger создает zap.Logger в режиме production или development в зависимости от LOGGER.
func NewLogger() (*zap.Logger, error) {
	if strings.ToLower(os.Getenv("LOGGER")) == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}
