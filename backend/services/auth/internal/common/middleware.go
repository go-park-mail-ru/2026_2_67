// Package common общие понятия
package common

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func RequireHTTPMethodMiddleware(method string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != method {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

var allowedOrigins = []string{
	"http://localhost",
	"http://localhost:80",
	"http://127.0.0.1",
	"http://127.0.0.1:80",
	"http://localhost:8081",
	"http://127.0.0.1:8081",
}

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" && slices.Contains(allowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Vary", "Origin")
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, PATCH, OPTIONS")

		reqHeaders := r.Header.Get("Access-Control-Request-Headers")
		if reqHeaders != "" {
			w.Header().Set("Access-Control-Allow-Headers", reqHeaders)
		} else {
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
		}

		w.Header().Set("Access-Control-Expose-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Max-Age", "86400")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

type httpResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (r *httpResponseWriter) WriteHeader(statusCode int) {
	r.statusCode = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (r *httpResponseWriter) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

type contextKey string

const LoggerContextKey contextKey = "logger"

func EndpointLogMiddleware(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			requestID := uuid.NewString()
			w.Header().Set("X-Request-ID", requestID)
			endpointLogger := logger.With(
				zap.String("request_id", requestID), zap.String("service", "auth"),
				zap.String("http_request", r.Method+" "+r.URL.Path),
				zap.String("method", r.Method))

			endpointLogger.Info("http.request")
			httpResponse := &httpResponseWriter{ResponseWriter: w}

			ctx := context.WithValue(r.Context(), LoggerContextKey, endpointLogger)
			r = r.WithContext(ctx)
			next.ServeHTTP(httpResponse, r)

			statusCode := httpResponse.statusCode
			if statusCode == 0 {
				statusCode = 200
			}
			endpointLogger.Info("http.response", zap.Int("status_code", statusCode), zap.Duration("duration", time.Since(started)))
		})
	}
}

func MultimethodEndpointMiddleware(handlers map[string]http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, ok := handlers[r.Method]
		if !ok {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler.ServeHTTP(w, r)
	})
}
