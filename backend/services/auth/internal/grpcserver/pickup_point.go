package grpcserver

import (
	"context"

	authContract "vibe_market/backend/contracts/auth"
)

type PickupPointRepository interface {
	Nearest(context.Context, float64, float64) (*authContract.PickupPoint, error)
	List(context.Context) ([]authContract.PickupPoint, error)
	ListByIDs(context.Context, []int64) ([]authContract.PickupPoint, error)
}

type PickupPointServer struct {
	repository PickupPointRepository
}

func NewPickupPointServer(repository PickupPointRepository) *PickupPointServer {
	return &PickupPointServer{repository: repository}
}

func (s *PickupPointServer) GetNearestPickupPoint(ctx context.Context, request *authContract.GetNearestPickupPointRequest) (*authContract.GetNearestPickupPointResponse, error) {
	if request == nil {
		return &authContract.GetNearestPickupPointResponse{}, nil
	}
	pickupPoint, err := s.repository.Nearest(ctx, request.Latitude, request.Longitude)
	if err != nil {
		return nil, err
	}
	return &authContract.GetNearestPickupPointResponse{PickupPoint: pickupPoint}, nil
}

func (s *PickupPointServer) GetPickupPoints(ctx context.Context, _ *authContract.GetPickupPointsRequest) (*authContract.GetPickupPointsResponse, error) {
	pickupPoints, err := s.repository.List(ctx)
	if err != nil {
		return nil, err
	}
	return &authContract.GetPickupPointsResponse{PickupPoints: pickupPoints}, nil
}

func (s *PickupPointServer) GetPickupPointsByIDs(ctx context.Context, request *authContract.GetPickupPointsByIDsRequest) (*authContract.GetPickupPointsByIDsResponse, error) {
	if request == nil {
		return &authContract.GetPickupPointsByIDsResponse{PickupPoints: []authContract.PickupPoint{}}, nil
	}
	pickupPoints, err := s.repository.ListByIDs(ctx, request.PickupPointIDs)
	if err != nil {
		return nil, err
	}
	return &authContract.GetPickupPointsByIDsResponse{PickupPoints: pickupPoints}, nil
}
