package auth

import (
	"context"

	"google.golang.org/grpc"
)

type GetBuyerProfilesRequest struct {
	BuyerIDs []int64 `json:"buyer_ids"`
}

type BuyerProfile struct {
	BuyerID    int64   `json:"buyer_id"`
	Name       string  `json:"name"`
	Surname    *string `json:"surname"`
	Patronymic *string `json:"patronymic"`
	AvatarURL  *string `json:"avatar_url"`
}

type GetBuyerProfilesResponse struct {
	Buyers []BuyerProfile `json:"buyers"`
}

type BuyerProfileServiceServer interface {
	GetBuyerProfiles(context.Context, *GetBuyerProfilesRequest) (*GetBuyerProfilesResponse, error)
}

func RegisterBuyerProfileServiceServer(server grpc.ServiceRegistrar, implementation BuyerProfileServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.auth.v1.BuyerProfileService",
		HandlerType: (*BuyerProfileServiceServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "GetBuyerProfiles", Handler: getBuyerProfilesHandler}},
	}, implementation)
}

func getBuyerProfilesHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(GetBuyerProfilesRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return server.(BuyerProfileServiceServer).GetBuyerProfiles(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.auth.v1.BuyerProfileService/GetBuyerProfiles"}, func(ctx context.Context, request any) (any, error) {
		return server.(BuyerProfileServiceServer).GetBuyerProfiles(ctx, request.(*GetBuyerProfilesRequest))
	})
}

type BuyerProfileServiceClient interface {
	GetBuyerProfiles(context.Context, *GetBuyerProfilesRequest, ...grpc.CallOption) (*GetBuyerProfilesResponse, error)
}

type buyerProfileServiceClient struct{ connection grpc.ClientConnInterface }

func NewBuyerProfileServiceClient(connection grpc.ClientConnInterface) BuyerProfileServiceClient {
	return &buyerProfileServiceClient{connection: connection}
}

func (c *buyerProfileServiceClient) GetBuyerProfiles(ctx context.Context, request *GetBuyerProfilesRequest, options ...grpc.CallOption) (*GetBuyerProfilesResponse, error) {
	response := new(GetBuyerProfilesResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.auth.v1.BuyerProfileService/GetBuyerProfiles", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
