package stock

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

type ReserveItem struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}
type ReserveRequest struct {
	OperationID string         `json:"operation_id"`
	Items       []*ReserveItem `json:"items"`
}
type OperationRequest struct {
	OperationID string `json:"operation_id"`
}
type ProductSnapshot struct {
	ProductID            int64    `json:"product_id"`
	CategoryID           int64    `json:"category_id"`
	SellerID             int64    `json:"seller_id"`
	Price                int64    `json:"price"`
	Discount             int64    `json:"discount"`
	Name                 string   `json:"name"`
	Description          string   `json:"description,omitempty"`
	AvailableCountBefore int64    `json:"available_count_before"`
	Category             string   `json:"category"`
	SellerName           string   `json:"seller_name"`
	PictureURLs          []string `json:"picture_urls"`
	Quantity             int64    `json:"quantity"`
}
type ReserveResponse struct {
	Status string             `json:"status"`
	Items  []*ProductSnapshot `json:"items"`
}
type OperationResponse struct {
	Status string             `json:"status"`
	Items  []*ProductSnapshot `json:"items"`
}

type StockServiceServer interface {
	Reserve(context.Context, *ReserveRequest) (*ReserveResponse, error)
	Commit(context.Context, *OperationRequest) (*OperationResponse, error)
	Cancel(context.Context, *OperationRequest) (*OperationResponse, error)
	Status(context.Context, *OperationRequest) (*OperationResponse, error)
}

func RegisterStockServiceServer(server grpc.ServiceRegistrar, implementation StockServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.stock.v1.StockService", HandlerType: (*StockServiceServer)(nil),
		Methods: []grpc.MethodDesc{
			{MethodName: "Reserve", Handler: reserveHandler}, {MethodName: "Commit", Handler: commitHandler},
			{MethodName: "Cancel", Handler: cancelHandler}, {MethodName: "Status", Handler: statusHandler},
		},
	}, implementation)
}

func unaryHandler(input any, method string, call func(context.Context, any) (any, error), server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	if err := decoder(input); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return call(ctx, input)
	}
	return interceptor(ctx, input, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.stock.v1.StockService/" + method}, func(ctx context.Context, request any) (any, error) { return call(ctx, request) })
}
func reserveHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	return unaryHandler(new(ReserveRequest), "Reserve", func(ctx context.Context, request any) (any, error) {
		return server.(StockServiceServer).Reserve(ctx, request.(*ReserveRequest))
	}, server, ctx, decoder, interceptor)
}
func commitHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	return unaryHandler(new(OperationRequest), "Commit", func(ctx context.Context, request any) (any, error) {
		return server.(StockServiceServer).Commit(ctx, request.(*OperationRequest))
	}, server, ctx, decoder, interceptor)
}
func cancelHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	return unaryHandler(new(OperationRequest), "Cancel", func(ctx context.Context, request any) (any, error) {
		return server.(StockServiceServer).Cancel(ctx, request.(*OperationRequest))
	}, server, ctx, decoder, interceptor)
}
func statusHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	return unaryHandler(new(OperationRequest), "Status", func(ctx context.Context, request any) (any, error) {
		return server.(StockServiceServer).Status(ctx, request.(*OperationRequest))
	}, server, ctx, decoder, interceptor)
}

type StockServiceClient interface {
	Reserve(context.Context, *ReserveRequest, ...grpc.CallOption) (*ReserveResponse, error)
	Commit(context.Context, *OperationRequest, ...grpc.CallOption) (*OperationResponse, error)
	Cancel(context.Context, *OperationRequest, ...grpc.CallOption) (*OperationResponse, error)
	Status(context.Context, *OperationRequest, ...grpc.CallOption) (*OperationResponse, error)
}
type stockServiceClient struct{ connection grpc.ClientConnInterface }

func NewStockServiceClient(connection grpc.ClientConnInterface) StockServiceClient {
	return &stockServiceClient{connection: connection}
}
func (c *stockServiceClient) Reserve(ctx context.Context, request *ReserveRequest, options ...grpc.CallOption) (*ReserveResponse, error) {
	response := new(ReserveResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.stock.v1.StockService/Reserve", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
func (c *stockServiceClient) Commit(ctx context.Context, request *OperationRequest, options ...grpc.CallOption) (*OperationResponse, error) {
	response := new(OperationResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.stock.v1.StockService/Commit", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
func (c *stockServiceClient) Cancel(ctx context.Context, request *OperationRequest, options ...grpc.CallOption) (*OperationResponse, error) {
	response := new(OperationResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.stock.v1.StockService/Cancel", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
func (c *stockServiceClient) Status(ctx context.Context, request *OperationRequest, options ...grpc.CallOption) (*OperationResponse, error) {
	response := new(OperationResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.stock.v1.StockService/Status", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
