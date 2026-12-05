package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	authContract "vibe_market/backend/contracts/auth"
)

type contextKey string
type AccessTokenPayload struct{ UserID int64 }

const AccessTokenPayloadKey contextKey = "UserAccessToken"

type Client struct {
	grpcClient authContract.AuthServiceClient
}

func NewClient(grpcClient authContract.AuthServiceClient) *Client {
	return &Client{grpcClient: grpcClient}
}

func (c *Client) Middleware(next http.Handler) http.Handler {
	return c.authenticate(next, false)
}

func (c *Client) OptionalMiddleware(next http.Handler) http.Handler {
	return c.authenticate(next, true)
}

func (c *Client) authenticate(next http.Handler, optional bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
			if optional {
				next.ServeHTTP(w, r)
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		result, err := c.grpcClient.VerifyAccessToken(ctx, &authContract.VerifyAccessTokenRequest{AccessToken: parts[1]})
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if !result.Authorized {
			if optional {
				next.ServeHTTP(w, r)
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		requestCtx := context.WithValue(r.Context(), AccessTokenPayloadKey, &AccessTokenPayload{UserID: result.UserID})
		next.ServeHTTP(w, r.WithContext(requestCtx))
	})
}
