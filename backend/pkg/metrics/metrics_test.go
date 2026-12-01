package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNormalizePath(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"/", "/"},
		{"/api/v1/products/", "/api/v1/products"},
		{"/api/v1/products/42", "/api/v1/products/{id}"},
		{"/api/v1/products/42/reviews/7", "/api/v1/products/{id}/reviews/{id}"},
		{"/api/v1/auth/login", "/api/v1/auth/login"},
	}
	for _, tt := range tests {
		if got := normalizePath(tt.in); got != tt.want {
			t.Errorf("normalizePath(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestHTTPMiddlewareAndHandler(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", Handler())
	mux.HandleFunc("/api/v1/products/123", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	})

	h := HTTPMiddleware("test-svc")(mux)

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/products/123", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("got status %d, want 404", w.Code)
	}

	mw := httptest.NewRecorder()
	h.ServeHTTP(mw, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if mw.Code != http.StatusOK {
		t.Fatalf("metrics status = %d, want 200", mw.Code)
	}
	body := mw.Body.String()
	if !strings.Contains(body, `http_requests_total{method="GET",path="/api/v1/products/{id}",service="test-svc",status="404"}`) {
		t.Fatalf("expected metric line not found in:\n%s", body)
	}
	if !strings.Contains(body, `http_request_duration_seconds_count{method="GET",path="/api/v1/products/{id}",service="test-svc"}`) {
		t.Fatalf("expected histogram metric not found in:\n%s", body)
	}
}

func TestUnaryServerInterceptor(t *testing.T) {
	interceptor := UnaryServerInterceptor("test-grpc")
	info := &grpc.UnaryServerInfo{FullMethod: "/vibe.market.auth.v1.AuthService/VerifyAccessToken"}

	_, err := interceptor(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	_, err = interceptor(context.Background(), nil, info, func(ctx context.Context, req any) (any, error) {
		return nil, status.Error(codes.Unauthenticated, "bad token")
	})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("got code %v, want Unauthenticated", status.Code(err))
	}
}
