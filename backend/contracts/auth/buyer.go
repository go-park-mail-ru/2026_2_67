package auth

import (
	"context"

	"google.golang.org/grpc"
)

type CheckBuyerExistsRequest struct {
	BuyerID int64 `json:"buyer_id"`
}

type CheckBuyerExistsResponse struct {
	Exists bool `json:"exists"`
}

type BuyerServiceServer interface {
	CheckBuyerExists(context.Context, *CheckBuyerExistsRequest) (*CheckBuyerExistsResponse, error)
}

func RegisterBuyerServiceServer(server grpc.ServiceRegistrar, implementation BuyerServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.auth.v1.BuyerService",
		HandlerType: (*BuyerServiceServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "CheckBuyerExists", Handler: checkBuyerExistsHandler}},
	}, implementation)
}

func checkBuyerExistsHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(CheckBuyerExistsRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	call := func(ctx context.Context, request any) (any, error) {
		return server.(BuyerServiceServer).CheckBuyerExists(ctx, request.(*CheckBuyerExistsRequest))
	}
	if interceptor == nil {
		return call(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.auth.v1.BuyerService/CheckBuyerExists"}, call)
}

type BuyerServiceClient interface {
	CheckBuyerExists(context.Context, *CheckBuyerExistsRequest, ...grpc.CallOption) (*CheckBuyerExistsResponse, error)
}

type buyerServiceClient struct{ connection grpc.ClientConnInterface }

func NewBuyerServiceClient(connection grpc.ClientConnInterface) BuyerServiceClient {
	return &buyerServiceClient{connection: connection}
}

func (c *buyerServiceClient) CheckBuyerExists(ctx context.Context, request *CheckBuyerExistsRequest, options ...grpc.CallOption) (*CheckBuyerExistsResponse, error) {
	response := new(CheckBuyerExistsResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.auth.v1.BuyerService/CheckBuyerExists", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
