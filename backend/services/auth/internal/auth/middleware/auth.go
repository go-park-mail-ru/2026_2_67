package middleware

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"vibe_market/backend/services/auth/internal/auth/domain"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

// AccessTokenPayloadKey используется для безопасного хранения данных в r.Context()
const AccessTokenPayloadKey contextKey = "UserAccessToken"

func ParseAccessTokenPayload(r *http.Request, secretKey []byte) (*domain.AccessTokenPayload, error) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return nil, errors.New("HTTP-заголовок 'Authorization' отсутствует")
	}

	headerParts := strings.Split(authHeader, " ")
	if len(headerParts) != 2 || strings.ToLower(headerParts[0]) != "bearer" {
		return nil, errors.New("неправильный формат 'Authorization'")
	}

	return ParseAccessToken(headerParts[1], secretKey)
}

func ParseAccessToken(tokenString string, secretKey []byte) (*domain.AccessTokenPayload, error) {
	accessTokenPayload := &domain.AccessTokenPayload{}

	token, err := jwt.ParseWithClaims(tokenString, accessTokenPayload, func(token *jwt.Token) (any, error) {
		// Проверяем алгоритм подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неверный метод подписи: %v", token.Header["alg"])
		}
		return secretKey, nil
	})

	if err != nil {
		return nil, err
	}
	if !token.Valid {
		return nil, errors.New("accessToken невалиден")
	}

	return accessTokenPayload, nil
}

func DefaultAuthMiddleware(secretKey []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			accessTokenPayload, err := ParseAccessTokenPayload(r, secretKey)
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), AccessTokenPayloadKey, accessTokenPayload)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
