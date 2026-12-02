package order

import (
	"context"

	"google.golang.org/grpc"
)

type GetProductSalesRequest struct{}
type ProductSales struct {
	ProductID int64 `json:"product_id"`
	Count     int64 `json:"count"`
}
type GetProductSalesResponse struct {
	Sales []ProductSales `json:"sales"`
}

type ProductSalesServiceServer interface {
	GetProductSales(context.Context, *GetProductSalesRequest) (*GetProductSalesResponse, error)
}

func RegisterProductSalesServiceServer(server grpc.ServiceRegistrar, implementation ProductSalesServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: "vibe.market.order.v1.ProductSalesService",
		HandlerType: (*ProductSalesServiceServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "GetProductSales", Handler: getProductSalesHandler}},
	}, implementation)
}

func getProductSalesHandler(server any, ctx context.Context, decoder func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(GetProductSalesRequest)
	if err := decoder(request); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return server.(ProductSalesServiceServer).GetProductSales(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.order.v1.ProductSalesService/GetProductSales"}, func(ctx context.Context, request any) (any, error) {
		return server.(ProductSalesServiceServer).GetProductSales(ctx, request.(*GetProductSalesRequest))
	})
}

type ProductSalesServiceClient interface {
	GetProductSales(context.Context, *GetProductSalesRequest, ...grpc.CallOption) (*GetProductSalesResponse, error)
}
type productSalesServiceClient struct{ connection grpc.ClientConnInterface }

func NewProductSalesServiceClient(connection grpc.ClientConnInterface) ProductSalesServiceClient {
	return &productSalesServiceClient{connection: connection}
}
func (c *productSalesServiceClient) GetProductSales(ctx context.Context, request *GetProductSalesRequest, options ...grpc.CallOption) (*GetProductSalesResponse, error) {
	response := new(GetProductSalesResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.order.v1.ProductSalesService/GetProductSales", request, response, append(options, grpc.ForceCodec(jsonCodec{}))...)
	return response, err
}
