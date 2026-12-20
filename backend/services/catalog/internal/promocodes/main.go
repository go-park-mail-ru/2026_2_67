package promocodes

import (
	"database/sql"
	"net/http"
	"vibe_market/backend/services/catalog/internal/promocodes/delivery"
	"vibe_market/backend/services/catalog/internal/promocodes/repository/postgres"
	"vibe_market/backend/services/catalog/internal/promocodes/usecase"
)

func Public(db *sql.DB) http.HandlerFunc {
	return delivery.Public(usecase.NewPromocodeUsecase(postgres.NewPromocodeRepo(db)))
}
