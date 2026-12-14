package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc"
	authContract "vibe_market/backend/contracts/auth"
)

type authClientFake struct {
	response *authContract.VerifyAccessTokenResponse
	err      error
	gotToken string
}

func (f *authClientFake) VerifyAccessToken(_ context.Context, req *authContract.VerifyAccessTokenRequest, _ ...grpc.CallOption) (*authContract.VerifyAccessTokenResponse, error) {
	f.gotToken = req.AccessToken
	return f.response, f.err
}

func TestMiddlewareAuthenticationOutcomes(t *testing.T) {
	tests := []struct {
		name       string
		optional   bool
		header     string
		response   *authContract.VerifyAccessTokenResponse
		err        error
		wantStatus int
		wantCalled bool
	}{
		{name: "required missing token", wantStatus: http.StatusUnauthorized},
		{name: "optional missing token", optional: true, wantStatus: http.StatusNoContent, wantCalled: true},
		{name: "service error", header: "Bearer token", err: errors.New("unavailable"), wantStatus: http.StatusServiceUnavailable},
		{name: "required unauthorized", header: "Bearer token", response: &authContract.VerifyAccessTokenResponse{}, wantStatus: http.StatusUnauthorized},
		{name: "optional unauthorized", optional: true, header: "Bearer token", response: &authContract.VerifyAccessTokenResponse{}, wantStatus: http.StatusNoContent, wantCalled: true},
		{name: "authorized", header: "bearer token", response: &authContract.VerifyAccessTokenResponse{Authorized: true, UserID: 77}, wantStatus: http.StatusNoContent, wantCalled: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &authClientFake{response: tt.response, err: tt.err}
			client := NewClient(fake)
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				if tt.response != nil && tt.response.Authorized {
					payload, ok := r.Context().Value(AccessTokenPayloadKey).(*AccessTokenPayload)
					if !ok || payload.UserID != 77 {
						t.Errorf("payload = %#v", payload)
					}
				}
				w.WriteHeader(http.StatusNoContent)
			})
			handler := client.Middleware(next)
			if tt.optional {
				handler = client.OptionalMiddleware(next)
			}
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tt.header)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != tt.wantStatus || called != tt.wantCalled {
				t.Fatalf("status/called = %d/%v, want %d/%v", w.Code, called, tt.wantStatus, tt.wantCalled)
			}
			if tt.header != "" && fake.gotToken != "token" {
				t.Fatalf("token = %q", fake.gotToken)
			}
		})
	}
}
