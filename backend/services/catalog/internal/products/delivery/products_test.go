package delivery

import (
	"math"
	"strings"
	"testing"
	"time"

	"vibe_market/backend/services/catalog/internal/products/domain"
)

func TestCursorRoundTrip(t *testing.T) {
	want := domain.Cursor{CreatedAt: time.Date(2026, 2, 3, 7, 5, 6, 123, time.FixedZone("offset", 3*60*60)), BuyCount: 4, Price: 1250, ID: 42, Rating: 4.75}
	token, err := encodeCursor(want)
	if err != nil || strings.ContainsAny(token, "+/=") {
		t.Fatalf("encodeCursor = %q, %v", token, err)
	}
	got, err := decodeCursor(token)
	if err != nil || !got.CreatedAt.Equal(want.CreatedAt) || got.ID != want.ID || got.BuyCount != want.BuyCount || got.Price != want.Price || got.Rating != want.Rating {
		t.Fatalf("round trip = %+v, %v", got, err)
	}
}

func TestEncodeCursorRejectsNonFiniteRating(t *testing.T) {
	for _, rating := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if token, err := encodeCursor(domain.Cursor{CreatedAt: time.Now(), Rating: rating}); err == nil || token != "" {
			t.Fatalf("encodeCursor(%v) = %q, %v", rating, token, err)
		}
	}
}
