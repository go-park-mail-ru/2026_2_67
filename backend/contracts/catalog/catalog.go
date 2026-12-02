package catalog

import (
	"context"
	"encoding/json"

	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

// Like the other contracts, this service uses JSON over gRPC rather than protobuf wire encoding.
type jsonCodec struct{}

func (jsonCodec) Name() string                       { return "json" }
func (jsonCodec) Marshal(v any) ([]byte, error)      { return json.Marshal(v) }
func (jsonCodec) Unmarshal(data []byte, v any) error { return json.Unmarshal(data, v) }
func init()                                          { encoding.RegisterCodec(jsonCodec{}) }

type Product struct {
	ID              int64    `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	CategoryID      int64    `json:"category_id"`
	CategoryName    string   `json:"category_name"`
	SellerID        int64    `json:"seller_id"`
	SellerName      string   `json:"seller_name"`
	SellerAvatarURL *string  `json:"seller_avatar_url"`
	PictureURLs     []string `json:"picture_urls"`
	AvailableCount  int32    `json:"available_count"`
	Price           int32    `json:"price"`
	Discount        int32    `json:"discount"`
}
type Promocode struct {
	ID                  int64  `json:"id"`
	Code                string `json:"code"`
	AvailableCategoryID *int64 `json:"available_category_id"`
	Discount            int32  `json:"discount"`
	StartDatetime       string `json:"start_datetime"`
	EndDatetime         string `json:"end_datetime"`
}
type GetProductsRequest struct {
	ProductIDs []int64 `json:"product_ids"`
}
type GetProductsResponse struct {
	Products []Product `json:"products"`
}
type GetPromocodeRequest struct {
	Code string `json:"code"`
}
type GetPromocodeResponse struct {
	Promocode *Promocode `json:"promocode"`
}
type GetPromocodesRequest struct {
	PromocodeIDs []int64 `json:"promocode_ids"`
}
type GetPromocodesResponse struct {
	Promocodes []Promocode `json:"promocodes"`
}

type CatalogServiceServer interface {
	GetProducts(context.Context, *GetProductsRequest) (*GetProductsResponse, error)
	GetPromocode(context.Context, *GetPromocodeRequest) (*GetPromocodeResponse, error)
	GetPromocodes(context.Context, *GetPromocodesRequest) (*GetPromocodesResponse, error)
}

func RegisterCatalogServiceServer(s grpc.ServiceRegistrar, impl CatalogServiceServer) {
	s.RegisterService(&grpc.ServiceDesc{ServiceName: "vibe.market.catalog.v1.CatalogService", HandlerType: (*CatalogServiceServer)(nil), Methods: []grpc.MethodDesc{
		{MethodName: "GetProducts", Handler: unaryHandler("GetProducts", func(s CatalogServiceServer, ctx context.Context, v any) (any, error) {
			return s.GetProducts(ctx, v.(*GetProductsRequest))
		}, func() any { return new(GetProductsRequest) })},
		{MethodName: "GetPromocode", Handler: unaryHandler("GetPromocode", func(s CatalogServiceServer, ctx context.Context, v any) (any, error) {
			return s.GetPromocode(ctx, v.(*GetPromocodeRequest))
		}, func() any { return new(GetPromocodeRequest) })},
		{MethodName: "GetPromocodes", Handler: unaryHandler("GetPromocodes", func(s CatalogServiceServer, ctx context.Context, v any) (any, error) {
			return s.GetPromocodes(ctx, v.(*GetPromocodesRequest))
		}, func() any { return new(GetPromocodesRequest) })},
	}}, impl)
}

func unaryHandler(method string, call func(CatalogServiceServer, context.Context, any) (any, error), request func() any) func(any, context.Context, func(any) error, grpc.UnaryServerInterceptor) (any, error) {
	return func(server any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
		v := request()
		if err := decode(v); err != nil {
			return nil, err
		}
		if interceptor == nil {
			return call(server.(CatalogServiceServer), ctx, v)
		}
		return interceptor(ctx, v, &grpc.UnaryServerInfo{Server: server, FullMethod: "/vibe.market.catalog.v1.CatalogService/" + method}, func(ctx context.Context, v any) (any, error) { return call(server.(CatalogServiceServer), ctx, v) })
	}
}

type CatalogServiceClient interface {
	GetProducts(context.Context, *GetProductsRequest, ...grpc.CallOption) (*GetProductsResponse, error)
	GetPromocode(context.Context, *GetPromocodeRequest, ...grpc.CallOption) (*GetPromocodeResponse, error)
	GetPromocodes(context.Context, *GetPromocodesRequest, ...grpc.CallOption) (*GetPromocodesResponse, error)
}
type catalogServiceClient struct{ connection grpc.ClientConnInterface }

func NewCatalogServiceClient(c grpc.ClientConnInterface) CatalogServiceClient {
	return &catalogServiceClient{connection: c}
}
func (c *catalogServiceClient) GetProducts(ctx context.Context, req *GetProductsRequest, opts ...grpc.CallOption) (*GetProductsResponse, error) {
	res := new(GetProductsResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.catalog.v1.CatalogService/GetProducts", req, res, append(opts, grpc.ForceCodec(jsonCodec{}))...)
	return res, err
}
func (c *catalogServiceClient) GetPromocode(ctx context.Context, req *GetPromocodeRequest, opts ...grpc.CallOption) (*GetPromocodeResponse, error) {
	res := new(GetPromocodeResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.catalog.v1.CatalogService/GetPromocode", req, res, append(opts, grpc.ForceCodec(jsonCodec{}))...)
	return res, err
}
func (c *catalogServiceClient) GetPromocodes(ctx context.Context, req *GetPromocodesRequest, opts ...grpc.CallOption) (*GetPromocodesResponse, error) {
	res := new(GetPromocodesResponse)
	err := c.connection.Invoke(ctx, "/vibe.market.catalog.v1.CatalogService/GetPromocodes", req, res, append(opts, grpc.ForceCodec(jsonCodec{}))...)
	return res, err
}
