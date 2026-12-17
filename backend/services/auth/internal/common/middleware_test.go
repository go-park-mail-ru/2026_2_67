package common

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestMethodMiddlewares(t *testing.T) {
	called := 0
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		w.WriteHeader(http.StatusAccepted)
	})
	for _, handler := range []http.Handler{
		RequireHTTPMethodMiddleware(http.MethodPost)(next),
		MultimethodEndpointMiddleware(map[string]http.Handler{http.MethodPost: next}),
	} {
		for _, test := range []struct {
			method string
			status int
		}{{http.MethodPost, http.StatusAccepted}, {http.MethodGet, http.StatusMethodNotAllowed}} {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, "/", nil))
			if response.Code != test.status {
				t.Errorf("%s status = %d, want %d", test.method, response.Code, test.status)
			}
		}
	}
	if called != 2 {
		t.Errorf("downstream calls = %d, want 2", called)
	}
}

func TestCORS(t *testing.T) {
	for _, test := range []struct {
		name, method, origin, requestHeaders, allowOrigin, allowHeaders string
		status                                                          int
		called                                                          bool
	}{
		{"preflight allowed", http.MethodOptions, "http://localhost:8081", "Authorization, X-Custom", "http://localhost:8081", "Authorization, X-Custom", http.StatusNoContent, false},
		{"request allowed", http.MethodGet, "http://localhost", "", "http://localhost", "Content-Type, Authorization, X-Requested-With", http.StatusAccepted, true},
		{"untrusted origin", http.MethodGet, "https://evil.example", "", "", "Content-Type, Authorization, X-Requested-With", http.StatusAccepted, true},
		{"no origin", http.MethodGet, "", "", "", "Content-Type, Authorization, X-Requested-With", http.StatusAccepted, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			called := false
			handler := CORSMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(http.StatusAccepted)
			}))
			request := httptest.NewRequest(test.method, "/", nil)
			request.Header.Set("Origin", test.origin)
			request.Header.Set("Access-Control-Request-Headers", test.requestHeaders)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != test.status || called != test.called || response.Header().Get("Access-Control-Allow-Origin") != test.allowOrigin || response.Header().Get("Access-Control-Allow-Headers") != test.allowHeaders {
				t.Fatalf("response = %d, called = %v, headers = %v", response.Code, called, response.Header())
			}
			if test.allowOrigin != "" && (response.Header().Get("Access-Control-Allow-Credentials") != "true" || response.Header().Get("Vary") != "Origin") {
				t.Errorf("allowed origin headers = %v", response.Header())
			}
		})
	}
}

func TestEndpointLogMiddleware(t *testing.T) {
	for _, status := range []int{0, http.StatusCreated} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			core, logs := observer.New(zap.DebugLevel)
			handler := EndpointLogMiddleware(zap.New(core))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, ok := r.Context().Value(LoggerContextKey).(*zap.Logger); !ok {
					t.Error("logger missing from context")
				}
				if status != 0 {
					w.WriteHeader(status)
				} else {
					_, _ = w.Write([]byte("ok"))
				}
			}))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/path?x=1", nil))
			entries := logs.All()
			if len(entries) != 2 {
				t.Fatalf("log entries = %d", len(entries))
			}
			want := status
			if want == 0 {
				want = http.StatusOK
			}
			fields := entries[1].ContextMap()
			if fields["status_code"] != int64(want) || fields["http_request"] != "GET /path?x=1" {
				t.Errorf("response log fields = %v", fields)
			}
		})
	}
}
