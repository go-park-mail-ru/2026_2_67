package grpcserver

import (
	"context"

	authContract "vibe_market/backend/contracts/auth"
)

type BuyerRepository interface {
	Exists(context.Context, int64) (bool, error)
}

type BuyerServer struct {
	repository BuyerRepository
}

func NewBuyerServer(repository BuyerRepository) *BuyerServer {
	return &BuyerServer{repository: repository}
}

func (s *BuyerServer) CheckBuyerExists(ctx context.Context, request *authContract.CheckBuyerExistsRequest) (*authContract.CheckBuyerExistsResponse, error) {
	if request == nil {
		return &authContract.CheckBuyerExistsResponse{}, nil
	}
	exists, err := s.repository.Exists(ctx, request.BuyerID)
	if err != nil {
		return nil, err
	}
	return &authContract.CheckBuyerExistsResponse{Exists: exists}, nil
}
