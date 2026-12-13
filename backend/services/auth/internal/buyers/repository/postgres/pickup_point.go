package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"vibe_market/backend/pkg/database"

	authContract "vibe_market/backend/contracts/auth"
)

func (r *BuyerRepoPostgres) Nearest(ctx context.Context, latitude, longitude float64) (*authContract.PickupPoint, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	const query = `
		SELECT user_id, longitude, latitude, start_time::text, end_time::text
		FROM auth.pickup_point
		ORDER BY earth_distance(ll_to_earth(latitude, longitude), ll_to_earth($1, $2)), user_id
		LIMIT 1`

	var pickupPoint authContract.PickupPoint
	err := r.db.QueryRowContext(dbCtx, query, latitude, longitude).Scan(
		&pickupPoint.PickupPointID, &pickupPoint.Longitude, &pickupPoint.Latitude,
		&pickupPoint.StartTime, &pickupPoint.EndTime,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &pickupPoint, nil
}

func (r *BuyerRepoPostgres) List(ctx context.Context) ([]authContract.PickupPoint, error) {
	return r.listPickupPoints(ctx, "SELECT user_id, longitude, latitude, start_time::text, end_time::text FROM auth.pickup_point ORDER BY user_id", nil)
}

func (r *BuyerRepoPostgres) ListByIDs(ctx context.Context, pickupPointIDs []int64) ([]authContract.PickupPoint, error) {
	if len(pickupPointIDs) == 0 {
		return []authContract.PickupPoint{}, nil
	}

	placeholders := make([]string, len(pickupPointIDs))
	args := make([]any, len(pickupPointIDs))
	for i, pickupPointID := range pickupPointIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = pickupPointID
	}
	query := fmt.Sprintf(`
		SELECT user_id, longitude, latitude, start_time::text, end_time::text
		FROM auth.pickup_point
		WHERE user_id IN (%s)
		ORDER BY user_id`, strings.Join(placeholders, ", "))
	return r.listPickupPoints(ctx, query, args)
}

func (r *BuyerRepoPostgres) listPickupPoints(ctx context.Context, query string, args []any) ([]authContract.PickupPoint, error) {
	dbCtx, cancelDB := database.Timeout(ctx)
	defer cancelDB()
	rows, err := r.db.QueryContext(dbCtx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pickupPoints := make([]authContract.PickupPoint, 0)
	for rows.Next() {
		var pickupPoint authContract.PickupPoint
		if err := rows.Scan(&pickupPoint.PickupPointID, &pickupPoint.Longitude, &pickupPoint.Latitude, &pickupPoint.StartTime, &pickupPoint.EndTime); err != nil {
			return nil, err
		}
		pickupPoints = append(pickupPoints, pickupPoint)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return pickupPoints, nil
}
