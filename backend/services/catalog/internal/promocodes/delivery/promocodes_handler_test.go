package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"vibe_market/backend/services/catalog/internal/promocodes/domain"
	"vibe_market/backend/services/catalog/internal/promocodes/usecase"
)

type publicRepoStub struct {
	items []domain.Promocode
	err   error
}

func (r publicRepoStub) Public(context.Context) ([]domain.Promocode, error) { return r.items, r.err }

func TestPublicPromocodes(t *testing.T) {
	expires := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		name   string
		repo   publicRepoStub
		status int
		body   string
	}{
		{"active code", publicRepoStub{items: []domain.Promocode{{Code: "VIBE10", Discount: 10, Category: "phones", ExpiresAt: expires}}}, 200, `[{"code":"VIBE10","discount":10,"category":"phones","expiresAt":"2027-01-01T00:00:00Z"}]`},
		{"empty list", publicRepoStub{}, 200, `[]`},
		{"repository failure", publicRepoStub{err: errors.New("ошибка БД")}, 500, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Public(usecase.NewPromocodeUsecase(tt.repo))(rec, httptest.NewRequest("GET", "/api/v1/promocodes", nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			if tt.status == 200 {
				var got, want any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal([]byte(tt.body), &want); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, want) || rec.Header().Get("Content-Type") != "application/json" {
					t.Fatalf("response = %s", rec.Body.String())
				}
			}
		})
	}
}
