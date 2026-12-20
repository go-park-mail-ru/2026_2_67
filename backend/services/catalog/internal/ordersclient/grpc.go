package ordersclient

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	orderContract "vibe_market/backend/contracts/order"
)

type GRPCRepo struct {
	client      orderContract.OrderServiceClient
	salesClient orderContract.ProductSalesServiceClient
	connection  *grpc.ClientConn
}

func NewGRPCRepo(address string) (*GRPCRepo, error) {
	connection, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &GRPCRepo{client: orderContract.NewOrderServiceClient(connection), salesClient: orderContract.NewProductSalesServiceClient(connection), connection: connection}, nil
}
func (r *GRPCRepo) GetProductSales(ctx context.Context, request *orderContract.GetProductSalesRequest, options ...grpc.CallOption) (*orderContract.GetProductSalesResponse, error) {
	return r.salesClient.GetProductSales(ctx, request, options...)
}
func (r *GRPCRepo) Close() error { return r.connection.Close() }
func (r *GRPCRepo) SelectByProductIDAndBuyerID(productID, buyerID int64) ([]Order, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	response, err := r.client.CanBuyerReviewProduct(ctx, &orderContract.CanBuyerReviewProductRequest{ProductID: productID, BuyerID: buyerID})
	if err != nil {
		return nil, err
	}
	if !response.Allowed {
		return nil, ErrOrdersNotFound
	}
	return []Order{{OrderStatusID: 4}}, nil
}

func (r *GRPCRepo) GetRecommendationSignals(ctx context.Context, request *orderContract.RecommendationSignalsRequest) (*orderContract.RecommendationSignalsResponse, error) {
	return orderContract.GetRecommendationSignals(ctx, r.connection, request)
}
