package delivery

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/auth/middleware"
	"vibe_market/backend/services/auth/internal/buyers/domain"
	"vibe_market/backend/services/auth/internal/buyers/usecase"
)

type profileRepo struct {
	domain.BuyerRepo
	calls int
}

func (r *profileRepo) SelectByUserIDWithUser(_ context.Context, id int64) (domain.Buyer, authDomain.User, error) {
	r.calls++
	return domain.Buyer{Name: "Test"}, authDomain.User{Email: "test@example.invalid"}, nil
}

func TestPrivateProfileContract(t *testing.T) {
	for _, tc := range []struct {
		name   string
		owner  bool
		status int
	}{
		{"owner", true, http.StatusOK}, {"anonymous", false, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &profileRepo{}
			h := NewBuyersHandler(zap.NewNop(), nil, usecase.NewBuyerUsecase(repo, nil, nil))
			req := httptest.NewRequest(http.MethodGet, "/7/profile", nil)
			req.SetPathValue("id", "7")
			if tc.owner {
				req = req.WithContext(context.WithValue(req.Context(), middleware.AccessTokenPayloadKey, &authDomain.AccessTokenPayload{UserID: 7}))
			}
			res := httptest.NewRecorder()
			h.Buyer(res, req)
			if res.Code != tc.status {
				t.Fatalf("status=%d", res.Code)
			}
			if !tc.owner {
				if repo.calls != 0 || res.Body.Len() != 0 {
					t.Fatal("anonymous read reached repository")
				}
				return
			}
			var profile buyerResponse
			if err := json.Unmarshal(res.Body.Bytes(), &profile); err != nil || profile.Name != "Test" {
				t.Fatalf("profile=%+v err=%v", profile, err)
			}
			if res.Header().Get("Cache-Control") != "private, no-store" {
				t.Fatal("missing private cache policy")
			}
		})
	}
}
