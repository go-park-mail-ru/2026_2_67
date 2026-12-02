package common

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequireHTTPMethodMiddleware(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusAccepted) })
	handler := RequireHTTPMethodMiddleware(http.MethodPost)(next)

	t.Run("rejects other method", func(t *testing.T) {
		called = false
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
		if recorder.Code != http.StatusMethodNotAllowed || called {
			t.Fatalf("status=%d called=%v", recorder.Code, called)
		}
	})
	t.Run("passes expected method", func(t *testing.T) {
		called = false
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", nil))
		if recorder.Code != http.StatusAccepted || !called {
			t.Fatalf("status=%d called=%v", recorder.Code, called)
		}
	})
}

func TestCORSMiddlewarePreflightAndOriginFiltering(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusAccepted) })
	handler := CORSMiddleware(next)

	preflight := httptest.NewRequest(http.MethodOptions, "/", nil)
	preflight.Header.Set("Origin", "http://localhost:8081")
	preflight.Header.Set("Access-Control-Request-Headers", "X-Test")
	preflightRecorder := httptest.NewRecorder()
	handler.ServeHTTP(preflightRecorder, preflight)
	if preflightRecorder.Code != http.StatusNoContent || preflightRecorder.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8081" || preflightRecorder.Header().Get("Access-Control-Allow-Headers") != "X-Test" {
		t.Fatalf("unexpected preflight response: status=%d headers=%v", preflightRecorder.Code, preflightRecorder.Header())
	}

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Origin", "https://evil.example")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusAccepted || recorder.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("unexpected disallowed-origin response: status=%d headers=%v", recorder.Code, recorder.Header())
	}
}

func TestMultimethodEndpointMiddleware(t *testing.T) {
	called := ""
	handler := MultimethodEndpointMiddleware(map[string]http.Handler{
		http.MethodGet: http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = http.MethodGet }),
	})
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if called != http.MethodGet {
		t.Fatalf("called handler=%q", called)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodDelete, "/", nil))
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unsupported method status=%d", recorder.Code)
	}
}
