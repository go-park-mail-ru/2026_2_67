package redis

import (
	"errors"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	redisClient "github.com/redis/go-redis/v9"

	"vibe_market/backend/services/auth/internal/auth/domain"
)

func newTokenRepoTest(t *testing.T) (*RefreshTokenRepoRedis, *miniredis.Miniredis) {
	t.Helper()

	server := miniredis.RunT(t)
	client := redisClient.NewClient(&redisClient.Options{Addr: server.Addr()})
	t.Cleanup(func() {
		_ = client.Close()
	})

	return NewRefreshTokenRepo(client), server
}

func refreshToken(hash, device string, expiresAt time.Time) domain.RefreshToken {
	return domain.RefreshToken{
		UserID:     42,
		TokenHash:  hash,
		DeviceName: device,
		CreatedAt:  time.Now().UTC(),
		ExpiresAt:  expiresAt,
	}
}

func sameRefreshToken(left, right domain.RefreshToken) bool {
	return left.UserID == right.UserID &&
		left.TokenHash == right.TokenHash &&
		left.DeviceName == right.DeviceName &&
		left.IsRevoked == right.IsRevoked &&
		left.CreatedAt.Equal(right.CreatedAt) &&
		left.ExpiresAt.Equal(right.ExpiresAt)
}

func TestRefreshTokenRepoInsertAndSelect(t *testing.T) {
	repo, server := newTokenRepoTest(t)
	token := refreshToken("hash-1", "phone", time.Now().Add(time.Hour))

	if err := repo.Insert(token); err != nil {
		t.Fatalf("Insert() error = %v", err)
	}

	got, err := repo.SelectByHashAndDeviceName(token.TokenHash, token.DeviceName)
	if err != nil {
		t.Fatalf("SelectByHashAndDeviceName() error = %v", err)
	}
	if !sameRefreshToken(got, token) {
		t.Fatalf("SelectByHashAndDeviceName() = %#v, want %#v", got, token)
	}

	if !server.Exists(tokenKey(token.TokenHash, token.DeviceName)) {
		t.Fatal("Insert() did not persist the token")
	}
	if server.TTL(tokenKey(token.TokenHash, token.DeviceName)) <= 0 {
		t.Fatal("Insert() did not set a positive token TTL")
	}
}

func TestRefreshTokenRepoSelectErrors(t *testing.T) {
	repo, _ := newTokenRepoTest(t)

	for _, test := range []struct {
		name       string
		hash       string
		deviceName string
		want       error
	}{
		{name: "empty hash", deviceName: "phone", want: domain.ErrRefreshTokenNotFound},
		{name: "empty device", hash: "hash", want: domain.ErrRefreshTokenNotFound},
		{name: "missing", hash: "missing", deviceName: "phone", want: domain.ErrRefreshTokenNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := repo.SelectByHashAndDeviceName(test.hash, test.deviceName)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}

	revoked := refreshToken("revoked", "phone", time.Now().Add(time.Hour))
	revoked.IsRevoked = true
	if err := repo.Insert(revoked); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SelectByHashAndDeviceName(revoked.TokenHash, revoked.DeviceName); !errors.Is(err, domain.ErrRefreshTokenRevoked) {
		t.Fatalf("revoked token error = %v, want %v", err, domain.ErrRefreshTokenRevoked)
	}

	expired := refreshToken("expired", "phone", time.Now().Add(-time.Hour))
	if err := repo.Insert(expired); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SelectByHashAndDeviceName(expired.TokenHash, expired.DeviceName); !errors.Is(err, domain.ErrRefreshTokenExpired) {
		t.Fatalf("expired token error = %v, want %v", err, domain.ErrRefreshTokenExpired)
	}
}

func TestRefreshTokenRepoRevokeOnlyRequestedDevice(t *testing.T) {
	repo, _ := newTokenRepoTest(t)
	phoneToken := refreshToken("phone-token", "phone", time.Now().Add(time.Hour))
	secondPhoneToken := refreshToken("phone-token-2", "phone", time.Now().Add(time.Hour))
	laptopToken := refreshToken("laptop-token", "laptop", time.Now().Add(time.Hour))

	for _, token := range []domain.RefreshToken{phoneToken, secondPhoneToken, laptopToken} {
		if err := repo.Insert(token); err != nil {
			t.Fatal(err)
		}
	}

	if err := repo.Revoke(phoneToken.UserID, phoneToken.DeviceName); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}
	for _, token := range []domain.RefreshToken{phoneToken, secondPhoneToken} {
		if _, err := repo.SelectByHashAndDeviceName(token.TokenHash, token.DeviceName); !errors.Is(err, domain.ErrRefreshTokenRevoked) {
			t.Fatalf("revoked token %q error = %v, want %v", token.TokenHash, err, domain.ErrRefreshTokenRevoked)
		}
	}
	if got, err := repo.SelectByHashAndDeviceName(laptopToken.TokenHash, laptopToken.DeviceName); err != nil || !sameRefreshToken(got, laptopToken) {
		t.Fatalf("token on another device = %#v, %v; want %#v, nil", got, err, laptopToken)
	}

	if err := repo.Revoke(phoneToken.UserID, phoneToken.DeviceName); !errors.Is(err, domain.ErrRefreshTokenNotFound) {
		t.Fatalf("second Revoke() error = %v, want %v", err, domain.ErrRefreshTokenNotFound)
	}
	if err := repo.Revoke(phoneToken.UserID, "tablet"); !errors.Is(err, domain.ErrRefreshTokenNotFound) {
		t.Fatalf("Revoke() for missing device error = %v, want %v", err, domain.ErrRefreshTokenNotFound)
	}
}
