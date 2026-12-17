package grpcserver

import (
	"context"
	"errors"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"vibe_market/backend/contracts/auth"
	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
)

type buyerRepoFake struct {
	exists bool
	err    error
	id     int64
}

var errBuyerRepository = errors.New("database down")

func (r *buyerRepoFake) Exists(_ context.Context, id int64) (bool, error) {
	r.id = id
	return r.exists, r.err
}

type profileRepoFake struct {
	profiles []auth.BuyerProfile
	err      error
	ids      []int64
}

func (r *profileRepoFake) SelectProfiles(_ context.Context, ids []int64) ([]auth.BuyerProfile, error) {
	r.ids = append([]int64(nil), ids...)
	return r.profiles, r.err
}

type pickupRepoFake struct {
	nearest *auth.PickupPoint
	points  []auth.PickupPoint
	err     error
	lat     float64
	lon     float64
	ids     []int64
}

func (r *pickupRepoFake) Nearest(_ context.Context, lat, lon float64) (*auth.PickupPoint, error) {
	r.lat, r.lon = lat, lon
	return r.nearest, r.err
}
func (r *pickupRepoFake) List(context.Context) ([]auth.PickupPoint, error) { return r.points, r.err }
func (r *pickupRepoFake) ListByIDs(_ context.Context, ids []int64) ([]auth.PickupPoint, error) {
	r.ids = append([]int64(nil), ids...)
	return r.points, r.err
}

func TestAuthServerVerifyAccessToken(t *testing.T) {
	secret := []byte("test-secret")
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, authDomain.AccessTokenPayload{User: authDomain.User{UserID: 42}}).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	server := NewAuthServer(secret)
	got, err := server.VerifyAccessToken(context.Background(), &auth.VerifyAccessTokenRequest{AccessToken: token})
	if err != nil || !got.Authorized || got.UserID != 42 {
		t.Fatalf("valid token = %#v, %v", got, err)
	}
	got, err = server.VerifyAccessToken(context.Background(), &auth.VerifyAccessTokenRequest{AccessToken: "invalid"})
	if err != nil || got.Authorized {
		t.Fatalf("invalid token = %#v, %v", got, err)
	}
}

func TestBuyerAndProfilesServers(t *testing.T) {
	buyerRepo := &buyerRepoFake{exists: true}
	got, err := NewBuyerServer(buyerRepo).CheckBuyerExists(context.Background(), &auth.CheckBuyerExistsRequest{BuyerID: 7})
	if err != nil || !got.Exists || buyerRepo.id != 7 {
		t.Fatalf("CheckBuyerExists() = %#v, %v", got, err)
	}
	if got, err := NewBuyerServer(&buyerRepoFake{err: errBuyerRepository}).CheckBuyerExists(context.Background(), &auth.CheckBuyerExistsRequest{BuyerID: 7}); !errors.Is(err, errBuyerRepository) || got != nil {
		t.Fatalf("repository error = %#v, %v", got, err)
	}

	profiles := []auth.BuyerProfile{{BuyerID: 7, Name: "Alice"}}
	profileRepo := &profileRepoFake{profiles: profiles}
	gotProfiles, err := NewBuyerProfileServer(profileRepo).GetBuyerProfiles(context.Background(), &auth.GetBuyerProfilesRequest{BuyerIDs: []int64{7, 8}})
	if err != nil || len(gotProfiles.Buyers) != 1 || profileRepo.ids[1] != 8 {
		t.Fatalf("GetBuyerProfiles() = %#v, %v", gotProfiles, err)
	}
	gotProfiles, err = NewBuyerProfileServer(profileRepo).GetBuyerProfiles(context.Background(), nil)
	if err != nil || gotProfiles.Buyers == nil || len(gotProfiles.Buyers) != 0 {
		t.Fatalf("nil GetBuyerProfiles() = %#v, %v", gotProfiles, err)
	}
}

func TestPickupPointServerDelegatesAndHandlesNilRequests(t *testing.T) {
	repo := &pickupRepoFake{nearest: &auth.PickupPoint{PickupPointID: 3}, points: []auth.PickupPoint{{PickupPointID: 1}}}
	server := NewPickupPointServer(repo)
	nearest, err := server.GetNearestPickupPoint(context.Background(), &auth.GetNearestPickupPointRequest{Latitude: 1.5, Longitude: 2.5})
	if err != nil || nearest.PickupPoint.PickupPointID != 3 || repo.lat != 1.5 || repo.lon != 2.5 {
		t.Fatalf("GetNearestPickupPoint() = %#v, %v", nearest, err)
	}
	points, err := server.GetPickupPoints(context.Background(), &auth.GetPickupPointsRequest{})
	if err != nil || len(points.PickupPoints) != 1 {
		t.Fatalf("GetPickupPoints() = %#v, %v", points, err)
	}
	byIDs, err := server.GetPickupPointsByIDs(context.Background(), &auth.GetPickupPointsByIDsRequest{PickupPointIDs: []int64{1, 3}})
	if err != nil || len(byIDs.PickupPoints) != 1 || len(repo.ids) != 2 {
		t.Fatalf("GetPickupPointsByIDs() = %#v, %v", byIDs, err)
	}
	byIDs, err = server.GetPickupPointsByIDs(context.Background(), nil)
	if err != nil || byIDs.PickupPoints == nil {
		t.Fatalf("nil GetPickupPointsByIDs() = %#v, %v", byIDs, err)
	}
}
