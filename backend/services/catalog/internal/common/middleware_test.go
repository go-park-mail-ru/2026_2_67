package common

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestRequireHTTPMethodMiddleware(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusAccepted) })
	handler := RequireHTTPMethodMiddleware(http.MethodPost)(next)

	wrong := httptest.NewRecorder()
	handler.ServeHTTP(wrong, httptest.NewRequest(http.MethodGet, "/", nil))
	if wrong.Code != http.StatusMethodNotAllowed || called {
		t.Fatalf("wrong method status/called = %d/%v", wrong.Code, called)
	}
	right := httptest.NewRecorder()
	handler.ServeHTTP(right, httptest.NewRequest(http.MethodPost, "/", nil))
	if right.Code != http.StatusAccepted || !called {
		t.Fatalf("right method status/called = %d/%v", right.Code, called)
	}
}

func TestCORSMiddleware(t *testing.T) {
	t.Run("allowed origin and preflight", func(t *testing.T) {
		called := false
		handler := CORSMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
		req := httptest.NewRequest(http.MethodOptions, "/", nil)
		req.Header.Set("Origin", "http://localhost:8081")
		req.Header.Set("Access-Control-Request-Headers", "X-Test")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusNoContent || called || w.Header().Get("Access-Control-Allow-Origin") != req.Header.Get("Origin") || w.Header().Get("Access-Control-Allow-Headers") != "X-Test" {
			t.Fatalf("unexpected CORS response: status=%d headers=%v called=%v", w.Code, w.Header(), called)
		}
	})

	t.Run("disallowed origin reaches handler", func(t *testing.T) {
		handler := CORSMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) }))
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != http.StatusAccepted || w.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("unexpected response: status=%d headers=%v", w.Code, w.Header())
		}
	})

	t.Run("default request headers", func(t *testing.T) {
		handler := CORSMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		if got := w.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, Authorization, X-Requested-With" {
			t.Fatalf("default allowed headers = %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Methods"); got == "" {
			t.Fatal("allowed methods header is empty")
		}
		if got := w.Header().Get("Access-Control-Expose-Headers"); got != "Content-Type, Authorization" {
			t.Fatalf("exposed headers = %q", got)
		}
		if got := w.Header().Get("Access-Control-Max-Age"); got != "86400" {
			t.Fatalf("max age = %q", got)
		}
	})
}

func TestMultimethodEndpointMiddleware(t *testing.T) {
	handler := MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodGet: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) }),
	})
	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/", nil))
	if get.Code != http.StatusAccepted {
		t.Fatalf("GET status = %d", get.Code)
	}
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/", nil))
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST status = %d", post.Code)
	}
}

func TestEndpointLogMiddlewareAddsLoggerToContextAndLogsStatus(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	logger := zap.New(core)
	handler := EndpointLogMiddleware(logger)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := r.Context().Value(LoggerContextKey).(*zap.Logger); !ok {
			t.Error("request logger missing from context")
		}
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodPost, "/items?query=one", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d", w.Code)
	}
	if logs.Len() != 2 {
		t.Fatalf("log entries = %d, want 2", logs.Len())
	}
	if got := logs.All()[1].ContextMap()["status_code"]; got != int64(http.StatusCreated) {
		t.Fatalf("logged status = %#v", got)
	}
}

func TestEndpointLogMiddlewareDefaultsStatusWhenHandlerOnlyWritesBody(t *testing.T) {
	core, logs := observer.New(zap.DebugLevel)
	handler := EndpointLogMiddleware(zap.New(core))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))

	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if got := logs.All()[1].ContextMap()["status_code"]; got != int64(http.StatusOK) {
		t.Fatalf("logged default status = %#v", got)
	}
}
