package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/auth/usecase"
	buyerDomain "vibe_market/backend/services/auth/internal/buyers/domain"

	"golang.org/x/crypto/bcrypt"
)

type userRepoStub struct {
	begin              func() (context.Context, error)
	insert             func(context.Context, string, string) (authDomain.User, error)
	selectEmail        func(string) (authDomain.User, error)
	selectID           func(int64) (authDomain.User, error)
	updatePassword     func(int64, string) error
	commits, rollbacks int
}

func (r *userRepoStub) BeginTx() (context.Context, error) { return r.begin() }
func (r *userRepoStub) InsertTx(c context.Context, e, p string) (authDomain.User, error) {
	return r.insert(c, e, p)
}
func (r *userRepoStub) RollbackTx(context.Context)                                 { r.rollbacks++ }
func (r *userRepoStub) CommitTx(context.Context)                                   { r.commits++ }
func (r *userRepoStub) UpdateEmailByUserIDTx(context.Context, string, int64) error { return nil }
func (r *userRepoStub) UpdatePasswordByUserID(id int64, p string) error {
	return r.updatePassword(id, p)
}
func (r *userRepoStub) SelectByEmail(e string) (authDomain.User, error)  { return r.selectEmail(e) }
func (r *userRepoStub) SelectByUserID(id int64) (authDomain.User, error) { return r.selectID(id) }

type tokenRepoStub struct {
	insert      func(authDomain.RefreshToken) error
	selectToken func(string, string) (authDomain.RefreshToken, error)
	revoke      func(int64, string) error
	inserted    int
}

func (r *tokenRepoStub) Insert(t authDomain.RefreshToken) error { r.inserted++; return r.insert(t) }
func (r *tokenRepoStub) Revoke(id int64, d string) error        { return r.revoke(id, d) }
func (r *tokenRepoStub) SelectByHashAndDeviceName(h, d string) (authDomain.RefreshToken, error) {
	return r.selectToken(h, d)
}

type buyerRepoStub struct {
	insert func(context.Context, buyerDomain.Buyer) error
}

func (r buyerRepoStub) InsertTx(c context.Context, b buyerDomain.Buyer) error { return r.insert(c, b) }
func (buyerRepoStub) SelectByUserIDWithUser(context.Context, int64) (buyerDomain.Buyer, authDomain.User, error) {
	return buyerDomain.Buyer{}, authDomain.User{}, nil
}
func (buyerRepoStub) UpdateTx(context.Context, buyerDomain.Buyer) error { return nil }

func TestRegister(t *testing.T) {
	userRepo := &userRepoStub{begin: func() (context.Context, error) { return context.Background(), nil }, insert: func(context.Context, string, string) (authDomain.User, error) {
		return authDomain.User{UserID: 7, Email: "user@example.com"}, nil
	}}
	tokenRepo := &tokenRepoStub{insert: func(authDomain.RefreshToken) error { return nil }}
	buyerRepo := buyerRepoStub{insert: func(context.Context, buyerDomain.Buyer) error { return nil }}
	u := usecase.NewAuthUsecase(authDomain.JwtAuthMeta{JwtIssuer: "test", JwtSecret: []byte("secret")}, userRepo, tokenRepo, buyerRepo)

	tests := []struct {
		name, email, password string
		wantErr               error
		wantEmail             string
	}{
		{"success", " user@example.com ", "Strong1!", nil, ""},
		{"invalid email", "bad", "Strong1!", usecase.ErrDataInvalid, "email имеет неверный формат"},
		{"invalid password", "user@example.com", "weak", usecase.ErrDataInvalid, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := u.Register(usecase.RegisterInDTO{Email: tt.email, Password: tt.password})
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && (got.UserID != 7 || got.AccessToken == "" || got.RefreshToken == "") {
				t.Fatalf("unexpected result: %#v", got)
			}
			if tt.wantEmail != "" && got.EmailErrMsg != tt.wantEmail {
				t.Errorf("email error = %q, want %q", got.EmailErrMsg, tt.wantEmail)
			}
		})
	}
}

func TestLoginAndRefresh(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Strong1!"), bcrypt.MinCost)
	userRepo := &userRepoStub{selectEmail: func(email string) (authDomain.User, error) {
		if email != "user@example.com" {
			t.Errorf("email = %q", email)
		}
		return authDomain.User{UserID: 9, Email: email, PasswordHash: string(hash)}, nil
	}, selectID: func(int64) (authDomain.User, error) {
		return authDomain.User{UserID: 9, Email: "user@example.com"}, nil
	}}
	tokenRepo := &tokenRepoStub{insert: func(authDomain.RefreshToken) error { return nil }, selectToken: func(string, string) (authDomain.RefreshToken, error) {
		return authDomain.RefreshToken{UserID: 9, DeviceName: "phone"}, nil
	}, revoke: func(int64, string) error { return nil }}
	u := usecase.NewAuthUsecase(authDomain.JwtAuthMeta{JwtIssuer: "test", JwtSecret: []byte("secret")}, userRepo, tokenRepo, buyerRepoStub{insert: func(context.Context, buyerDomain.Buyer) error { return nil }})
	login, err := u.Login(usecase.LoginInDTO{Email: " user@example.com ", Password: "Strong1!", DeviceName: "phone"})
	if err != nil || login.UserID != 9 || login.AccessToken == "" || login.RefreshToken == "" {
		t.Fatalf("login = %#v, error = %v", login, err)
	}
	if _, err = u.Login(usecase.LoginInDTO{Email: "user@example.com", Password: "wrong"}); !errors.Is(err, usecase.ErrPasswordInvalid) {
		t.Errorf("wrong password error = %v", err)
	}
	refreshed, err := u.Refresh(usecase.RefreshInDTO{RefreshToken: "raw", DeviceName: "phone"})
	if err != nil || refreshed.AccessToken == "" || refreshed.RefreshToken == "" {
		t.Fatalf("refresh = %#v, error = %v", refreshed, err)
	}
}

func TestResetPassword(t *testing.T) {
	var saved string
	repo := &userRepoStub{updatePassword: func(id int64, password string) error {
		if id != 3 {
			t.Errorf("id = %d", id)
		}
		saved = password
		return nil
	}}
	if _, err := usecase.ResetPassword(usecase.ResetPasswordInDTO{UserID: 3, Password: "Strong1!"}, repo); err != nil {
		t.Fatal(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(saved), []byte("Strong1!")) != nil {
		t.Error("password was not hashed correctly")
	}
	for _, password := range []string{"weak", "NoNumber!"} {
		if _, err := usecase.ResetPassword(usecase.ResetPasswordInDTO{Password: password}, repo); !errors.Is(err, usecase.ErrInvalidPassword) {
			t.Errorf("password %q error = %v", password, err)
		}
	}
}

func TestLoginAlreadyAuthenticated(t *testing.T) {
	u := usecase.NewAuthUsecase(authDomain.JwtAuthMeta{JwtIssuer: "test", JwtSecret: []byte(strings.Repeat("x", 8))}, nil, nil, nil)
	got, err := u.Login(usecase.LoginInDTO{AccessToken: &authDomain.AccessTokenPayload{User: authDomain.User{UserID: 4}}})
	if !errors.Is(err, usecase.ErrAlreadyLogined) || got.AccessToken == "" {
		t.Fatalf("result = %#v, error = %v", got, err)
	}
}

func TestRefreshErrors(t *testing.T) {
	repoErr := errors.New("repository failure")
	for _, tt := range []struct {
		name                                           string
		selectErr, userErr, revokeErr, insertErr, want error
	}{
		{name: "not found", selectErr: authDomain.ErrRefreshTokenNotFound, want: authDomain.ErrRefreshTokenNotFound},
		{name: "expired", selectErr: authDomain.ErrRefreshTokenExpired, want: authDomain.ErrRefreshTokenExpired},
		{name: "revoked", selectErr: authDomain.ErrRefreshTokenRevoked, want: authDomain.ErrRefreshTokenRevoked},
		{name: "lookup failure", selectErr: repoErr, want: repoErr},
		{name: "missing user", userErr: repoErr, want: authDomain.ErrUserIDNotFound},
		{name: "revoke failure", revokeErr: repoErr, want: repoErr},
		{name: "insert failure", insertErr: repoErr, want: usecase.ErrRefreshTokenNotCreated},
	} {
		t.Run(tt.name, func(t *testing.T) {
			users := &userRepoStub{selectID: func(id int64) (authDomain.User, error) {
				return authDomain.User{UserID: id, Email: "user@example.com"}, tt.userErr
			}}
			tokens := &tokenRepoStub{
				selectToken: func(hash, device string) (authDomain.RefreshToken, error) {
					if hash == "raw" || hash == "" || device != "phone" {
						t.Errorf("hash = %q, device = %q", hash, device)
					}
					return authDomain.RefreshToken{UserID: 9, DeviceName: device}, tt.selectErr
				},
				revoke: func(int64, string) error { return tt.revokeErr },
				insert: func(authDomain.RefreshToken) error { return tt.insertErr },
			}
			u := usecase.NewAuthUsecase(authDomain.JwtAuthMeta{JwtSecret: []byte("secret")}, users, tokens, nil)
			_, err := u.Refresh(usecase.RefreshInDTO{RefreshToken: "raw", DeviceName: "phone"})
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
		})
	}
}
