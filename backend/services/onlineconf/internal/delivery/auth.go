package delivery

import (
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"strings"
)

//easyjson:json
type accessTokenPayload struct {
	UserID int64 `json:"UserID"`
	jwt.RegisteredClaims
}

func parseAccessTokenPayload(r *http.Request, secretKey []byte) (*accessTokenPayload, error) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return nil, errors.New("неправильный формат заголовка Authorization")
	}

	payload := &accessTokenPayload{}
	token, err := jwt.ParseWithClaims(parts[1], payload, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неверный метод подписи: %v", token.Header["alg"])
		}
		return secretKey, nil
	})
	if err != nil || !token.Valid {
		if err != nil {
			return nil, err
		}
		return nil, errors.New("accessToken невалиден")
	}
	return payload, nil
}
