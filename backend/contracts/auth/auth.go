package auth

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

type jsonCodec struct{}

func (jsonCodec) Name() string                           { return "json" }
func (jsonCodec) Marshal(value any) ([]byte, error)      { return json.Marshal(value) }
func (jsonCodec) Unmarshal(data []byte, value any) error { return json.Unmarshal(data, value) }

func init() { encoding.RegisterCodec(jsonCodec{}) }

type VerifyAccessTokenRequest struct {
	AccessToken string `json:"access_token"`
}
type VerifyAccessTokenResponse struct {
	Authorized bool  `json:"authorized"`
	UserID     int64 `json:"user_id"`
}

type AuthServiceServer interface {
	VerifyAccessToken(context.Context, *VerifyAccessTokenRequest) (*VerifyAccessTokenResponse, error)
}

func RegisterAuthServiceServer(server grpc.ServiceRegistrar, implementation AuthServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.auth.v1.AuthService",
		HandlerType: (*AuthServiceServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "VerifyAccessToken", Handler: verifyAccessTokenHandler}},
	}, implementation)
}

func verifyAccessTokenHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(VerifyAccessTokenRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return server.(AuthServiceServer).VerifyAccessToken(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.auth.v1.AuthService/VerifyAccessToken"}, func(ctx context.Context, request any) (any, error) {
		return server.(AuthServiceServer).VerifyAccessToken(ctx, request.(*VerifyAccessTokenRequest))
	})
}

type AuthServiceClient interface {
	VerifyAccessToken(context.Context, *VerifyAccessTokenRequest, ...grpc.CallOption) (*VerifyAccessTokenResponse, error)
}

type authServiceClient struct{ connection grpc.ClientConnInterface }

func NewAuthServiceClient(connection grpc.ClientConnInterface) AuthServiceClient {
	return &authServiceClient{connection: connection}
}

func (c *authServiceClient) VerifyAccessToken(ctx context.Context, request *VerifyAccessTokenRequest, options ...grpc.CallOption) (*VerifyAccessTokenResponse, error) {
	response := new(VerifyAccessTokenResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.auth.v1.AuthService/VerifyAccessToken", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
