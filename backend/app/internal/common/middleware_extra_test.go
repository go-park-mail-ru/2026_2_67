package common

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestCORSAllowedOriginsAndHeaders(t *testing.T) {
	for _, origin := range allowedOrigins {
		t.Run(origin, func(t *testing.T) {
			called := false
			handler := CORSMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true }))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Origin", origin)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if !called || w.Header().Get("Access-Control-Allow-Origin") != origin || w.Header().Get("Access-Control-Allow-Credentials") != "true" || w.Header().Get("Vary") != "Origin" {
				t.Fatalf("called=%v headers=%v", called, w.Header())
			}
			for key, want := range map[string]string{
				"Access-Control-Allow-Methods":  "GET, POST, PUT, DELETE, PATCH, OPTIONS",
				"Access-Control-Allow-Headers":  "Content-Type, Authorization, X-Requested-With",
				"Access-Control-Expose-Headers": "Content-Type, Authorization",
				"Access-Control-Max-Age":        "86400",
			} {
				if got := w.Header().Get(key); got != want {
					t.Errorf("%s = %q, want %q", key, got, want)
				}
			}
		})
	}
}

func TestEndpointLogMiddleware(t *testing.T) {
	for _, tt := range []struct {
		name   string
		status int
	}{{"implicit", 0}, {"explicit", http.StatusCreated}} {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zap.DebugLevel)
			w := httptest.NewRecorder()
			handler := EndpointLogMiddleware(zap.New(core))(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				logger, ok := r.Context().Value(LoggerContextKey).(*zap.Logger)
				if !ok || logger == nil {
					t.Error("missing context logger")
				}
				if unwrapped := rw.(*httpResponseWriter).Unwrap(); unwrapped != w {
					t.Error("Unwrap returned wrong response writer")
				}
				if tt.status != 0 {
					rw.WriteHeader(tt.status)
				} else {
					_, _ = rw.Write([]byte("ok"))
				}
			}))
			req := httptest.NewRequest(http.MethodGet, "/items?q=1", nil)
			req.RemoteAddr = "127.0.0.1:1234"
			handler.ServeHTTP(w, req)
			want := tt.status
			if want == 0 {
				want = http.StatusOK
			}
			if w.Code != want || logs.Len() != 2 {
				t.Fatalf("status=%d logs=%d", w.Code, logs.Len())
			}
			entries := logs.All()
			if entries[0].ContextMap()["http_request"] != "GET /items?q=1" || entries[0].ContextMap()["remote_addr"] != req.RemoteAddr || entries[1].ContextMap()["status_code"] != int64(want) {
				t.Fatalf("unexpected logs: %#v", entries)
			}
		})
	}
}

func TestMultimethodEndpointDispatch(t *testing.T) {
	called := 0
	handler := MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodPost: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called++; w.WriteHeader(http.StatusAccepted) }),
	})
	for _, tt := range []struct {
		method string
		status int
		calls  int
	}{{http.MethodPost, http.StatusAccepted, 1}, {http.MethodGet, http.StatusMethodNotAllowed, 1}} {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(tt.method, "/", nil))
		if w.Code != tt.status || called != tt.calls {
			t.Errorf("%s: status=%d calls=%d", tt.method, w.Code, called)
		}
	}
}
