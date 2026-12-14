package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/auth/usecase"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

const testJWTSecret = "delivery-test-secret"

type authUsecaseFake struct {
	login    func(usecase.LoginInDTO) (usecase.LoginOutDTO, error)
	logout   func(authDomain.AccessTokenPayload, string, authDomain.RefreshTokenRepo) error
	refresh  func(usecase.RefreshInDTO) (usecase.RefreshOutDTO, error)
	register func(usecase.RegisterInDTO) (usecase.RegisterOutDTO, error)
}

func (f *authUsecaseFake) Login(dto usecase.LoginInDTO) (usecase.LoginOutDTO, error) {
	return f.login(dto)
}
func (f *authUsecaseFake) Logout(token authDomain.AccessTokenPayload, device string, repo authDomain.RefreshTokenRepo) error {
	return f.logout(token, device, repo)
}
func (f *authUsecaseFake) Refresh(dto usecase.RefreshInDTO) (usecase.RefreshOutDTO, error) {
	return f.refresh(dto)
}
func (f *authUsecaseFake) Register(dto usecase.RegisterInDTO) (usecase.RegisterOutDTO, error) {
	return f.register(dto)
}

type userRepoFake struct {
	users  map[int64]authDomain.User
	update func(int64, string) error
}

func (f *userRepoFake) BeginTx() (context.Context, error) { return context.Background(), nil }
func (f *userRepoFake) InsertTx(_ context.Context, email, password string) (authDomain.User, error) {
	if f.users == nil {
		f.users = make(map[int64]authDomain.User)
	}
	user := authDomain.User{UserID: int64(len(f.users) + 1), Email: email, PasswordHash: password}
	f.users[user.UserID] = user
	return user, nil
}
func (f *userRepoFake) RollbackTx(context.Context)     {}
func (f *userRepoFake) CommitTx(context.Context) error { return nil }
func (f *userRepoFake) UpdateEmailByUserIDTx(_ context.Context, email string, id int64) error {
	user, err := f.SelectByUserID(id)
	if err != nil {
		return err
	}
	user.Email = email
	f.users[id] = user
	return nil
}
func (f *userRepoFake) UpdatePasswordByUserID(id int64, password string) error {
	return f.update(id, password)
}
func (f *userRepoFake) SelectByEmail(email string) (authDomain.User, error) {
	for _, user := range f.users {
		if user.Email == email {
			return user, nil
		}
	}
	return authDomain.User{}, authDomain.ErrEmailNotFound
}
func (f *userRepoFake) SelectByUserID(id int64) (authDomain.User, error) {
	user, ok := f.users[id]
	if !ok {
		return authDomain.User{}, authDomain.ErrUserIDNotFound
	}
	return user, nil
}

func newHandler(u *authUsecaseFake) *AuthHandler {
	return NewAuthHandler(
		authDomain.JwtAuthMeta{JwtIssuer: "test", JwtSecret: []byte(testJWTSecret)},
		nil, nil, nil, zap.NewNop(), u,
	)
}

func signedAuthorization(t *testing.T, userID int64) string {
	t.Helper()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, authDomain.AccessTokenPayload{
		User: authDomain.User{UserID: userID, Email: "user@example.com"},
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	raw, err := token.SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatal(err)
	}
	return "Bearer " + raw
}

func TestLoginSuccessAndInputValidation(t *testing.T) {
	var got usecase.LoginInDTO
	h := newHandler(&authUsecaseFake{login: func(dto usecase.LoginInDTO) (usecase.LoginOutDTO, error) {
		got = dto
		return usecase.LoginOutDTO{UserID: 12, AccessToken: "access", RefreshToken: "refresh"}, nil
	}})

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"secret"}`))
	req.Header.Set("User-Agent", "Mozilla/5.0")
	response := httptest.NewRecorder()
	h.Login(response, req)

	if response.Code != http.StatusOK || response.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("status/content type = %d/%q", response.Code, response.Header().Get("Content-Type"))
	}
	var body loginResponse
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.UserID != 12 || body.AccessToken != "access" || got.Email != "user@example.com" || got.Password != "secret" {
		t.Fatalf("response/request = %#v/%#v", body, got)
	}
	cookie := response.Result().Cookies()[0]
	if cookie.Name != refreshTokenCookieName || cookie.Value != "refresh" || !cookie.HttpOnly || cookie.Path != refreshTokenCookiePath {
		t.Fatalf("refresh cookie = %#v", cookie)
	}

	for _, input := range []string{"not-json", `{"email":"missing-password"}`} {
		response = httptest.NewRecorder()
		h.Login(response, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(input)))
		if response.Code != http.StatusBadRequest {
			t.Errorf("input %q status = %d, want %d", input, response.Code, http.StatusBadRequest)
		}
	}
}

func TestLoginErrorMapping(t *testing.T) {
	for _, test := range []struct {
		name string
		err  error
		want int
	}{
		{"email", authDomain.ErrEmailNotFound, http.StatusUnauthorized},
		{"password", usecase.ErrPasswordInvalid, http.StatusUnauthorized},
		{"refresh", usecase.ErrRefreshTokenNotCreated, http.StatusInternalServerError},
		{"access", usecase.ErrAccessTokenNotCreated, http.StatusInternalServerError},
		{"other", errors.New("database failure"), http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHandler(&authUsecaseFake{login: func(usecase.LoginInDTO) (usecase.LoginOutDTO, error) {
				return usecase.LoginOutDTO{}, test.err
			}})
			response := httptest.NewRecorder()
			h.Login(response, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"a","password":"b"}`)))
			if response.Code != test.want {
				t.Errorf("status = %d, want %d", response.Code, test.want)
			}
		})
	}
}

func TestRegisterAndRefresh(t *testing.T) {
	var registered usecase.RegisterInDTO
	h := newHandler(&authUsecaseFake{
		register: func(dto usecase.RegisterInDTO) (usecase.RegisterOutDTO, error) {
			registered = dto
			return usecase.RegisterOutDTO{UserID: 4, AccessToken: "access", RefreshToken: "refresh"}, nil
		},
		refresh: func(dto usecase.RefreshInDTO) (usecase.RefreshOutDTO, error) {
			if dto.RefreshToken != "raw-refresh" || dto.DeviceName == "" {
				t.Errorf("refresh DTO = %#v", dto)
			}
			return usecase.RefreshOutDTO{AccessToken: "new-access", RefreshToken: "new-refresh"}, nil
		},
	})

	registerRequest := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"new@example.com","password":"Strong1!"}`))
	registerRequest.Header.Set("User-Agent", "Mozilla/5.0")
	response := httptest.NewRecorder()
	h.Register(response, registerRequest)
	if response.Code != http.StatusOK || registered.Email != "new@example.com" || len(response.Result().Cookies()) != 1 {
		t.Fatalf("register status/DTO/cookies = %d/%#v/%d", response.Code, registered, len(response.Result().Cookies()))
	}

	refreshRequest := httptest.NewRequest(http.MethodPost, "/refresh", nil)
	refreshRequest.AddCookie(&http.Cookie{Name: refreshTokenCookieName, Value: "raw-refresh"})
	refreshRequest.Header.Set("User-Agent", "Mozilla/5.0")
	response = httptest.NewRecorder()
	h.Refresh(response, refreshRequest)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"accessToken":"new-access"`) {
		t.Fatalf("refresh response = %d %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	h.Refresh(response, httptest.NewRequest(http.MethodPost, "/refresh", nil))
	if response.Code != http.StatusBadRequest {
		t.Errorf("missing refresh cookie status = %d", response.Code)
	}
}

func TestRegisterRejectsAuthenticatedRequest(t *testing.T) {
	h := newHandler(&authUsecaseFake{register: func(usecase.RegisterInDTO) (usecase.RegisterOutDTO, error) {
		t.Fatal("register usecase must not be called")
		return usecase.RegisterOutDTO{}, nil
	}})
	request := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{}`))
	request.Header.Set("Authorization", signedAuthorization(t, 9))
	response := httptest.NewRecorder()
	h.Register(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", response.Code)
	}
}

func TestRegisterErrors(t *testing.T) {
	for _, test := range []struct {
		name    string
		err     error
		status  int
		message string
	}{
		{"invalid data", usecase.ErrDataInvalid, http.StatusUnauthorized, `"passwordErrMessage":"bad password"`},
		{"email exists", authDomain.ErrEmailAlreadyExists, http.StatusConflict, `"emailErrMessage":"bad email"`},
		{"access token", usecase.ErrAccessTokenNotCreated, http.StatusInternalServerError, ""},
		{"refresh token", usecase.ErrRefreshTokenNotCreated, http.StatusInternalServerError, ""},
		{"other", errors.New("failure"), http.StatusInternalServerError, ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHandler(&authUsecaseFake{register: func(usecase.RegisterInDTO) (usecase.RegisterOutDTO, error) {
				return usecase.RegisterOutDTO{EmailErrMsg: "bad email", PasswordErrMsg: "bad password"}, test.err
			}})
			response := httptest.NewRecorder()
			h.Register(response, httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"a","password":"b"}`)))
			if response.Code != test.status || !strings.Contains(response.Body.String(), test.message) {
				t.Errorf("response = %d %q", response.Code, response.Body.String())
			}
		})
	}
	for _, body := range []string{"bad json", `{"email":"a"}`} {
		response := httptest.NewRecorder()
		newHandler(&authUsecaseFake{}).Register(response, httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(body)))
		if response.Code != http.StatusBadRequest {
			t.Errorf("body %q status = %d", body, response.Code)
		}
	}
}

func TestRefreshErrors(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
	}{
		{authDomain.ErrRefreshTokenNotFound, http.StatusForbidden},
		{authDomain.ErrRefreshTokenExpired, http.StatusForbidden},
		{authDomain.ErrRefreshTokenRevoked, http.StatusForbidden},
		{authDomain.ErrUserIDNotFound, http.StatusForbidden},
		{usecase.ErrAccessTokenNotCreated, http.StatusInternalServerError},
		{usecase.ErrRefreshTokenNotCreated, http.StatusInternalServerError},
		{errors.New("failure"), http.StatusInternalServerError},
	} {
		t.Run(test.err.Error(), func(t *testing.T) {
			h := newHandler(&authUsecaseFake{refresh: func(usecase.RefreshInDTO) (usecase.RefreshOutDTO, error) {
				return usecase.RefreshOutDTO{}, test.err
			}})
			request := httptest.NewRequest(http.MethodPost, "/refresh", nil)
			request.AddCookie(&http.Cookie{Name: refreshTokenCookieName, Value: "raw"})
			response := httptest.NewRecorder()
			h.Refresh(response, request)
			if response.Code != test.status || len(response.Result().Cookies()) != 0 {
				t.Errorf("status/cookies = %d/%v", response.Code, response.Result().Cookies())
			}
		})
	}
}

func TestLogoutErrors(t *testing.T) {
	for _, test := range []struct {
		name   string
		err    error
		status int
	}{
		{"revoke failure", usecase.ErrRefreshTokenNotRemoved, http.StatusForbidden},
		{"other failure", errors.New("failure"), http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHandler(&authUsecaseFake{logout: func(authDomain.AccessTokenPayload, string, authDomain.RefreshTokenRepo) error { return test.err }})
			request := httptest.NewRequest(http.MethodPost, "/logout", nil)
			request.Header.Set("Authorization", signedAuthorization(t, 3))
			response := httptest.NewRecorder()
			h.Logout(response, request)
			if response.Code != test.status || len(response.Result().Cookies()) != 0 {
				t.Errorf("status/cookies = %d/%v", response.Code, response.Result().Cookies())
			}
		})
	}
	response := httptest.NewRecorder()
	newHandler(&authUsecaseFake{}).Logout(response, httptest.NewRequest(http.MethodPost, "/logout", nil))
	if response.Code != http.StatusForbidden {
		t.Errorf("missing token status = %d", response.Code)
	}
}

func TestResetPasswordErrors(t *testing.T) {
	for _, test := range []struct {
		name, authorization, body string
		repoErr                   error
		status                    int
	}{
		{"invalid token", "Bearer bad", `{}`, nil, http.StatusForbidden},
		{"invalid JSON", "valid", `bad`, nil, http.StatusBadRequest},
		{"empty password", "valid", `{"newPassword":""}`, nil, http.StatusBadRequest},
		{"weak password", "valid", `{"password":"weak"}`, nil, http.StatusUnprocessableEntity},
		{"missing user", "valid", `{"password":"Strong1!"}`, authDomain.ErrUserIDNotFound, http.StatusNotFound},
		{"repository failure", "valid", `{"password":"Strong1!"}`, errors.New("failure"), http.StatusInternalServerError},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := newHandler(&authUsecaseFake{})
			h.userRepo = &userRepoFake{update: func(int64, string) error { return test.repoErr }}
			request := httptest.NewRequest(http.MethodPost, "/password", strings.NewReader(test.body))
			authorization := test.authorization
			if authorization == "valid" {
				authorization = signedAuthorization(t, 5)
			}
			request.Header.Set("Authorization", authorization)
			response := httptest.NewRecorder()
			h.ResetPassword(response, request)
			if response.Code != test.status {
				t.Errorf("status = %d, want %d", response.Code, test.status)
			}
			if test.status == http.StatusUnprocessableEntity && !strings.Contains(response.Body.String(), `"passwordErrMessage":`) {
				t.Errorf("body = %q", response.Body.String())
			}
		})
	}
}

func TestLogoutAndResetPassword(t *testing.T) {
	var loggedOut authDomain.AccessTokenPayload
	var resetID int64
	userRepo := &userRepoFake{update: func(id int64, password string) error {
		resetID = id
		if bcrypt.CompareHashAndPassword([]byte(password), []byte("Strong1!")) != nil {
			t.Error("password was not hashed correctly")
		}
		return nil
	}}
	h := newHandler(&authUsecaseFake{logout: func(token authDomain.AccessTokenPayload, device string, _ authDomain.RefreshTokenRepo) error {
		loggedOut = token
		if device == "" {
			t.Error("device name is empty")
		}
		return nil
	}})
	h.userRepo = userRepo

	request := httptest.NewRequest(http.MethodPost, "/logout", nil)
	request.Header.Set("Authorization", signedAuthorization(t, 8))
	request.Header.Set("User-Agent", "Mozilla/5.0")
	response := httptest.NewRecorder()
	h.Logout(response, request)
	if response.Code != http.StatusOK || loggedOut.UserID != 8 || len(response.Result().Cookies()) != 1 {
		t.Fatalf("logout status/token/cookie = %d/%d/%d", response.Code, loggedOut.UserID, len(response.Result().Cookies()))
	}
	if response.Result().Cookies()[0].Value != "revoked" {
		t.Errorf("revocation cookie = %#v", response.Result().Cookies()[0])
	}

	resetRequest := httptest.NewRequest(http.MethodPost, "/password", strings.NewReader(`{"newPassword":"Strong1!"}`))
	resetRequest.Header.Set("Authorization", signedAuthorization(t, 15))
	response = httptest.NewRecorder()
	h.ResetPassword(response, resetRequest)
	if response.Code != http.StatusOK || resetID != 15 {
		t.Fatalf("reset status/id = %d/%d", response.Code, resetID)
	}

	response = httptest.NewRecorder()
	h.ResetPassword(response, httptest.NewRequest(http.MethodPost, "/password", strings.NewReader(`{}`)))
	if response.Code != http.StatusBadRequest {
		t.Errorf("missing auth status = %d", response.Code)
	}
}

func TestDeviceNameOf(t *testing.T) {
	if got := deviceNameOf(httptest.NewRequest(http.MethodGet, "/", nil)); got != defaultDeviceName {
		t.Errorf("empty user agent = %q", got)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(userAgentKey, "Googlebot/2.1 (+http://www.google.com/bot.html)")
	if got := deviceNameOf(request); got != defaultDeviceName {
		t.Errorf("bot device name = %q", got)
	}
}
