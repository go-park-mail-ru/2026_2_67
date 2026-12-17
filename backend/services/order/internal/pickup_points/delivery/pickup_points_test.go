package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	pickupDomain "vibe_market/backend/services/order/internal/pickup_points/domain"
	"vibe_market/backend/services/order/internal/pickup_points/usecase"
)

type pickupPointsUsecaseFake struct {
	out usecase.PickupPointsOutDTO
	err error
}

func (f pickupPointsUsecaseFake) PickupPoints(context.Context) (usecase.PickupPointsOutDTO, error) {
	return f.out, f.err
}

func TestPickupPointsWritesMappedJSON(t *testing.T) {
	handler := NewPickupPointsHandler(nil, pickupPointsUsecaseFake{out: usecase.PickupPointsOutDTO{PickupPoints: []pickupDomain.PickupPoint{{ID: 7, Longitude: 37.6, Latitude: 55.7}}}}, zap.NewNop())
	recorder := httptest.NewRecorder()
	handler.PickupPoints(recorder, httptest.NewRequest("GET", "/pickup-points", nil))

	if recorder.Code != 200 || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("status=%d content-type=%q", recorder.Code, recorder.Header().Get("Content-Type"))
	}
	var got pickupPointsResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if len(got.PickupPoints) != 1 || got.PickupPoints[0].ID != 7 || got.PickupPoints[0].Longitude != 37.6 {
		t.Fatalf("unexpected response: %+v", got)
	}
}

func TestPickupPointsReturnsInternalServerError(t *testing.T) {
	handler := NewPickupPointsHandler(nil, pickupPointsUsecaseFake{err: errors.New("backend unavailable")}, zap.NewNop())
	recorder := httptest.NewRecorder()
	handler.PickupPoints(recorder, httptest.NewRequest("GET", "/pickup-points", nil))
	if recorder.Code != 500 {
		t.Fatalf("status=%d, want 500", recorder.Code)
	}
}
