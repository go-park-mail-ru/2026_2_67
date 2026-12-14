package postgres

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"vibe_market/backend/contracts/auth"
	"vibe_market/backend/contracts/catalog"
	"vibe_market/backend/services/order/internal/buyers/domain"
)

type pickupClient struct {
	auth.PickupPointServiceClient
	point *auth.PickupPoint
	err   error
}

func (c pickupClient) GetNearestPickupPoint(_ context.Context, request *auth.GetNearestPickupPointRequest, _ ...grpc.CallOption) (*auth.GetNearestPickupPointResponse, error) {
	if request.Latitude != 55.7 || request.Longitude != 37.6 {
		return nil, errors.New("unexpected coordinates")
	}
	if c.err != nil {
		return nil, c.err
	}
	return &auth.GetNearestPickupPointResponse{PickupPoint: c.point}, nil
}

type promocodeClient struct {
	catalog.CatalogServiceClient
	promocode *catalog.Promocode
	err       error
}

func (c promocodeClient) GetPromocode(_ context.Context, request *catalog.GetPromocodeRequest, _ ...grpc.CallOption) (*catalog.GetPromocodeResponse, error) {
	if request.Code != "SAVE" {
		return nil, errors.New("unexpected code")
	}
	if c.err != nil {
		return nil, c.err
	}
	return &catalog.GetPromocodeResponse{Promocode: c.promocode}, nil
}

func TestBasketPickupPoint(t *testing.T) {
	point := &auth.PickupPoint{PickupPointID: 7, Longitude: 37.6, Latitude: 55.7, StartTime: "09:00", EndTime: "18:00"}
	for _, tc := range []struct {
		name    string
		point   *auth.PickupPoint
		err     error
		wantErr error
	}{
		{name: "success", point: point},
		{name: "empty response", wantErr: domain.ErrNoPickupPoints},
		{name: "client error", err: errors.New("auth unavailable")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewBasketRepo(nil, nil, pickupClient{point: tc.point, err: tc.err}, nil)
			got, err := repo.GetNearestPickupPoint(55.7, 37.6)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v", err)
				}
				return
			}
			if tc.err != nil {
				if err == nil || !errors.Is(err, tc.err) {
					t.Fatalf("error = %v", err)
				}
				return
			}
			want := domain.PickupPoint{UserID: 7, Longitude: 37.6, Latitude: 55.7, StartTime: "09:00", EndTime: "18:00"}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("pickup = %#v, %v", got, err)
			}
		})
	}
}

func TestBasketPromocode(t *testing.T) {
	category := int64(4)
	start := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	end := start.Add(time.Hour)
	valid := &catalog.Promocode{ID: 9, Code: "SAVE", AvailableCategoryID: &category, Discount: 15, StartDatetime: start.Format(time.RFC3339Nano), EndDatetime: end.Format(time.RFC3339Nano)}
	for _, tc := range []struct {
		name, code string
		promocode  *catalog.Promocode
		err        error
		wantErr    error
	}{
		{name: "success", code: "SAVE", promocode: valid},
		{name: "blank", code: "  ", wantErr: domain.ErrPromocodeNotFoundOrExpired},
		{name: "not found", code: "SAVE", err: status.Error(codes.NotFound, "missing"), wantErr: domain.ErrPromocodeNotFoundOrExpired},
		{name: "nil response", code: "SAVE", wantErr: domain.ErrPromocodeNotFoundOrExpired},
		{name: "bad start", code: "SAVE", promocode: &catalog.Promocode{StartDatetime: "bad", EndDatetime: end.Format(time.RFC3339Nano)}},
		{name: "bad end", code: "SAVE", promocode: &catalog.Promocode{StartDatetime: start.Format(time.RFC3339Nano), EndDatetime: "bad"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewBasketRepo(nil, nil, nil, promocodeClient{promocode: tc.promocode, err: tc.err})
			got, err := repo.GetPromocode(tc.code)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("error = %v", err)
				}
				return
			}
			if tc.name == "success" {
				want := &domain.Promocode{ID: 9, Code: "SAVE", AvailableCategoryID: &category, Discount: 15, StartDatetime: start, EndDatetime: end}
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("promocode = %#v, %v", got, err)
				}
				return
			}
			if err == nil {
				t.Fatal("expected parsing error")
			}
		})
	}
}
