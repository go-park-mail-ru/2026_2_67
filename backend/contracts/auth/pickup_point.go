package auth

import (
	"context"

	"google.golang.org/grpc"
)

type PickupPoint struct {
	PickupPointID int64   `json:"pickup_point_id"`
	Longitude     float64 `json:"longitude"`
	Latitude      float64 `json:"latitude"`
	StartTime     string  `json:"start_time"`
	EndTime       string  `json:"end_time"`
}

type GetNearestPickupPointRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type GetNearestPickupPointResponse struct {
	PickupPoint *PickupPoint `json:"pickup_point"`
}

type GetPickupPointsRequest struct{}

type GetPickupPointsResponse struct {
	PickupPoints []PickupPoint `json:"pickup_points"`
}

type GetPickupPointsByIDsRequest struct {
	PickupPointIDs []int64 `json:"pickup_point_ids"`
}

type GetPickupPointsByIDsResponse struct {
	PickupPoints []PickupPoint `json:"pickup_points"`
}

type PickupPointServiceServer interface {
	GetNearestPickupPoint(context.Context, *GetNearestPickupPointRequest) (*GetNearestPickupPointResponse, error)
	GetPickupPoints(context.Context, *GetPickupPointsRequest) (*GetPickupPointsResponse, error)
	GetPickupPointsByIDs(context.Context, *GetPickupPointsByIDsRequest) (*GetPickupPointsByIDsResponse, error)
}

func RegisterPickupPointServiceServer(server grpc.ServiceRegistrar, implementation PickupPointServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.auth.v1.PickupPointService",
		HandlerType: (*PickupPointServiceServer)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "GetNearestPickupPoint", Handler: getNearestPickupPointHandler},
			{MethodName: "GetPickupPoints", Handler: getPickupPointsHandler},
			{MethodName: "GetPickupPointsByIDs", Handler: getPickupPointsByIDsHandler},
		},
	}, implementation)
}

func getNearestPickupPointHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(GetNearestPickupPointRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	call := func(ctx context.Context, request any) (any, error) {
		return server.(PickupPointServiceServer).GetNearestPickupPoint(ctx, request.(*GetNearestPickupPointRequest))
	}
	if interceptor == nil {
		return call(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.auth.v1.PickupPointService/GetNearestPickupPoint"}, call)
}

func getPickupPointsHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(GetPickupPointsRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	call := func(ctx context.Context, request any) (any, error) {
		return server.(PickupPointServiceServer).GetPickupPoints(ctx, request.(*GetPickupPointsRequest))
	}
	if interceptor == nil {
		return call(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.auth.v1.PickupPointService/GetPickupPoints"}, call)
}

func getPickupPointsByIDsHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(GetPickupPointsByIDsRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	call := func(ctx context.Context, request any) (any, error) {
		return server.(PickupPointServiceServer).GetPickupPointsByIDs(ctx, request.(*GetPickupPointsByIDsRequest))
	}
	if interceptor == nil {
		return call(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.auth.v1.PickupPointService/GetPickupPointsByIDs"}, call)
}

type PickupPointServiceClient interface {
	GetNearestPickupPoint(context.Context, *GetNearestPickupPointRequest, ...grpc.CallOption) (*GetNearestPickupPointResponse, error)
	GetPickupPoints(context.Context, *GetPickupPointsRequest, ...grpc.CallOption) (*GetPickupPointsResponse, error)
	GetPickupPointsByIDs(context.Context, *GetPickupPointsByIDsRequest, ...grpc.CallOption) (*GetPickupPointsByIDsResponse, error)
}

type pickupPointServiceClient struct{ connection grpc.ClientConnInterface }

func NewPickupPointServiceClient(connection grpc.ClientConnInterface) PickupPointServiceClient {
	return &pickupPointServiceClient{connection: connection}
}

func (c *pickupPointServiceClient) GetNearestPickupPoint(ctx context.Context, request *GetNearestPickupPointRequest, options ...grpc.CallOption) (*GetNearestPickupPointResponse, error) {
	response := new(GetNearestPickupPointResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.auth.v1.PickupPointService/GetNearestPickupPoint", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}

func (c *pickupPointServiceClient) GetPickupPoints(ctx context.Context, request *GetPickupPointsRequest, options ...grpc.CallOption) (*GetPickupPointsResponse, error) {
	response := new(GetPickupPointsResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.auth.v1.PickupPointService/GetPickupPoints", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}

func (c *pickupPointServiceClient) GetPickupPointsByIDs(ctx context.Context, request *GetPickupPointsByIDsRequest, options ...grpc.CallOption) (*GetPickupPointsByIDsResponse, error) {
	response := new(GetPickupPointsByIDsResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.auth.v1.PickupPointService/GetPickupPointsByIDs", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
