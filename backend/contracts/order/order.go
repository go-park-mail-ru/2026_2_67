package order

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

// JSON codec keeps the contract usable until generated protobuf code is checked into the repository.
// The wire transport remains gRPC; the .proto file is the canonical public contract.
type jsonCodec struct{}

func (jsonCodec) Name() string                           { return "json" }
func (jsonCodec) Marshal(value any) ([]byte, error)      { return json.Marshal(value) }
func (jsonCodec) Unmarshal(data []byte, value any) error { return json.Unmarshal(data, value) }

func init() { encoding.RegisterCodec(jsonCodec{}) }

type CanBuyerReviewProductRequest struct {
	ProductID int64 `json:"product_id"`
	BuyerID   int64 `json:"buyer_id"`
}
type CanBuyerReviewProductResponse struct {
	Allowed bool `json:"allowed"`
}

type OrderServiceServer interface {
	CanBuyerReviewProduct(context.Context, *CanBuyerReviewProductRequest) (*CanBuyerReviewProductResponse, error)
}

func RegisterOrderServiceServer(server grpc.ServiceRegistrar, implementation OrderServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.order.v1.OrderService",
		HandlerType: (*OrderServiceServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "CanBuyerReviewProduct", Handler: canBuyerReviewProductHandler}},
	}, implementation)
}

func canBuyerReviewProductHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(CanBuyerReviewProductRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return server.(OrderServiceServer).CanBuyerReviewProduct(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.order.v1.OrderService/CanBuyerReviewProduct"}, func(ctx context.Context, request any) (any, error) {
		return server.(OrderServiceServer).CanBuyerReviewProduct(ctx, request.(*CanBuyerReviewProductRequest))
	})
}

type OrderServiceClient interface {
	CanBuyerReviewProduct(context.Context, *CanBuyerReviewProductRequest, ...grpc.CallOption) (*CanBuyerReviewProductResponse, error)
}
type orderServiceClient struct{ connection grpc.ClientConnInterface }

func NewOrderServiceClient(connection grpc.ClientConnInterface) OrderServiceClient {
	return &orderServiceClient{connection: connection}
}
func (c *orderServiceClient) CanBuyerReviewProduct(ctx context.Context, request *CanBuyerReviewProductRequest, options ...grpc.CallOption) (*CanBuyerReviewProductResponse, error) {
	response := new(CanBuyerReviewProductResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.order.v1.OrderService/CanBuyerReviewProduct", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
