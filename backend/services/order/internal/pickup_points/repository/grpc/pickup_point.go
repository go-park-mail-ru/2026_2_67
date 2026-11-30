package grpc

import (
	"context"

	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/services/order/internal/pickup_points/domain"
)

type PickupPointRepo struct {
	client auth.PickupPointServiceClient
}

func NewPickupPointRepo(client auth.PickupPointServiceClient) *PickupPointRepo {
	return &PickupPointRepo{client: client}
}

func (r *PickupPointRepo) List(ctx context.Context) ([]domain.PickupPoint, error) {
	response, err := r.client.GetPickupPoints(ctx, &auth.GetPickupPointsRequest{})
	if err != nil {
		return nil, err
	}
	points := make([]domain.PickupPoint, 0, len(response.PickupPoints))
	for _, point := range response.PickupPoints {
		points = append(points, domain.PickupPoint{ID: point.PickupPointID, Longitude: point.Longitude, Latitude: point.Latitude})
	}
	return points, nil
}
