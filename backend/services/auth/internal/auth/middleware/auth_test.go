package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"

	"github.com/golang-jwt/jwt/v5"
)

func TestParseAccessTokenAndMiddleware(t *testing.T) {
	secret := []byte("secret")
	sign := func(method jwt.SigningMethod, key any, expiry time.Time) string {
		t.Helper()
		token := jwt.NewWithClaims(method, authDomain.AccessTokenPayload{
			User:             authDomain.User{UserID: 42, Email: "user@example.com"},
			RegisteredClaims: jwt.RegisteredClaims{ExpiresAt: jwt.NewNumericDate(expiry)},
		})
		raw, err := token.SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	valid := sign(jwt.SigningMethodHS256, secret, time.Now().Add(time.Hour))
	expired := sign(jwt.SigningMethodHS256, secret, time.Now().Add(-time.Hour))
	wrongKey := sign(jwt.SigningMethodHS256, []byte("wrong"), time.Now().Add(time.Hour))
	unsigned := sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, time.Now().Add(time.Hour))

	for _, test := range []struct {
		name, header string
		valid        bool
	}{
		{"valid", "Bearer " + valid, true},
		{"case insensitive scheme", "bearer " + valid, true},
		{"missing", "", false},
		{"wrong scheme", "Basic " + valid, false},
		{"extra space", "Bearer  " + valid, false},
		{"malformed", "Bearer invalid", false},
		{"expired", "Bearer " + expired, false},
		{"wrong key", "Bearer " + wrongKey, false},
		{"unsigned", "Bearer " + unsigned, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			request.Header.Set("Authorization", test.header)
			payload, err := ParseAccessTokenPayload(request, secret)
			if (err == nil) != test.valid {
				t.Fatalf("payload/error = %#v/%v", payload, err)
			}
			called := false
			handler := DefaultAuthMiddleware(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				got, ok := r.Context().Value(AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
				if !ok || got.UserID != 42 || got.Email != "user@example.com" {
					t.Errorf("context payload = %#v", got)
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			want := http.StatusUnauthorized
			if test.valid {
				want = http.StatusNoContent
			}
			if response.Code != want || called != test.valid {
				t.Errorf("status/called = %d/%v, want %d/%v", response.Code, called, want, test.valid)
			}
		})
	}
}
