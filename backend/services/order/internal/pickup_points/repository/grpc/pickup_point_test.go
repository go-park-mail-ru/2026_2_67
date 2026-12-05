package grpc

import (
	"context"
	"errors"
	"testing"

	"google.golang.org/grpc"
	"vibe_market/backend/contracts/auth"
)

type pickupClientFake struct {
	response *auth.GetPickupPointsResponse
	err      error
	called   bool
}

func (c *pickupClientFake) GetNearestPickupPoint(context.Context, *auth.GetNearestPickupPointRequest, ...grpc.CallOption) (*auth.GetNearestPickupPointResponse, error) {
	panic("unexpected GetNearestPickupPoint")
}
func (c *pickupClientFake) GetPickupPoints(context.Context, *auth.GetPickupPointsRequest, ...grpc.CallOption) (*auth.GetPickupPointsResponse, error) {
	c.called = true
	return c.response, c.err
}
func (c *pickupClientFake) GetPickupPointsByIDs(context.Context, *auth.GetPickupPointsByIDsRequest, ...grpc.CallOption) (*auth.GetPickupPointsByIDsResponse, error) {
	panic("unexpected GetPickupPointsByIDs")
}

func TestPickupPointRepoListMapsContract(t *testing.T) {
	client := &pickupClientFake{response: &auth.GetPickupPointsResponse{PickupPoints: []auth.PickupPoint{
		{PickupPointID: 4, Longitude: 37.6, Latitude: 55.7},
		{PickupPointID: 9, Longitude: 38.1, Latitude: 55.1},
	}}}
	got, err := NewPickupPointRepo(client).List(context.Background())
	if err != nil || !client.called || len(got) != 2 || got[0].ID != 4 || got[0].Longitude != 37.6 || got[1].Latitude != 55.1 {
		t.Fatalf("List() = %#v, %v", got, err)
	}
}

func TestPickupPointRepoListPropagatesClientError(t *testing.T) {
	wantErr := errors.New("grpc unavailable")
	got, err := NewPickupPointRepo(&pickupClientFake{err: wantErr}).List(context.Background())
	if !errors.Is(err, wantErr) || got != nil {
		t.Fatalf("List() = %#v, %v; want client error", got, err)
	}
}
