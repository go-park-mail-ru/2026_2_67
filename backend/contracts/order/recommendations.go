package order

import (
	"context"

	"google.golang.org/grpc"
)

const recommendationServiceName = "vibe.market.order.v1.RecommendationService"
const recommendationMethod = "/" + recommendationServiceName + "/GetSignals"

type RecommendationSignalsRequest struct {
	BuyerID   int64 `json:"buyer_id"`
	ProductID int64 `json:"product_id"`
}

type RecommendationSignalsResponse struct {
	HistoryProductIDs []int64        `json:"history_product_ids"`
	Together          []ProductSales `json:"together"`
}

type RecommendationServiceServer interface {
	GetSignals(context.Context, *RecommendationSignalsRequest) (*RecommendationSignalsResponse, error)
}

func RegisterRecommendationServiceServer(server grpc.ServiceRegistrar, implementation RecommendationServiceServer) {
	server.RegisterService(&grpc.ServiceDesc{
		ServiceName: recommendationServiceName,
		HandlerType: (*RecommendationServiceServer)(nil),
		Methods:     []grpc.MethodDesc{{MethodName: "GetSignals", Handler: getSignalsHandler}},
	}, implementation)
}

func getSignalsHandler(server any, ctx context.Context, decode func(any) error, interceptor grpc.UnaryServerInterceptor) (any, error) {
	request := new(RecommendationSignalsRequest)
	if err := decode(request); err != nil {
		return nil, err
	}
	service := server.(RecommendationServiceServer)
	if interceptor == nil {
		return service.GetSignals(ctx, request)
	}
	return interceptor(ctx, request, &grpc.UnaryServerInfo{Server: server, FullMethod: recommendationMethod}, func(ctx context.Context, value any) (any, error) {
		return service.GetSignals(ctx, value.(*RecommendationSignalsRequest))
	})
}

func GetRecommendationSignals(ctx context.Context, connection grpc.ClientConnInterface, request *RecommendationSignalsRequest) (*RecommendationSignalsResponse, error) {
	response := new(RecommendationSignalsResponse)
	err := connection.Invoke(ctx, recommendationMethod, request, response, grpc.ForceCodec(jsonCodec{}))
	return response, err
}
