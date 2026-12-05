package grpcserver

import (
	"context"

	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/services/auth/internal/auth/middleware"
)

type AuthServer struct{ secret []byte }

func NewAuthServer(secret []byte) *AuthServer { return &AuthServer{secret: secret} }

func (s *AuthServer) VerifyAccessToken(ctx context.Context, request *auth.VerifyAccessTokenRequest) (*auth.VerifyAccessTokenResponse, error) {
	payload, err := middleware.ParseAccessToken(request.AccessToken, s.secret)
	if err != nil {
		return &auth.VerifyAccessTokenResponse{}, nil
	}
	return &auth.VerifyAccessTokenResponse{Authorized: true, UserID: payload.UserID}, nil
}
