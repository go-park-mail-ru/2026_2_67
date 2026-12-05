package grpcserver

import (
	"context"

	authContract "vibe_market/backend/contracts/auth"
)

type BuyerProfileRepository interface {
	SelectProfiles(context.Context, []int64) ([]authContract.BuyerProfile, error)
}

type BuyerProfileServer struct {
	repository BuyerProfileRepository
}

func NewBuyerProfileServer(repository BuyerProfileRepository) *BuyerProfileServer {
	return &BuyerProfileServer{repository: repository}
}

func (s *BuyerProfileServer) GetBuyerProfiles(ctx context.Context, request *authContract.GetBuyerProfilesRequest) (*authContract.GetBuyerProfilesResponse, error) {
	if request == nil {
		return &authContract.GetBuyerProfilesResponse{Buyers: []authContract.BuyerProfile{}}, nil
	}
	profiles, err := s.repository.SelectProfiles(ctx, request.BuyerIDs)
	if err != nil {
		return nil, err
	}
	return &authContract.GetBuyerProfilesResponse{Buyers: profiles}, nil
}
