package usecase_test

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"reflect"
	"testing"
	"time"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
	"vibe_market/backend/services/auth/internal/buyers/domain"
	"vibe_market/backend/services/auth/internal/buyers/usecase"
)

type buyerRepo struct {
	selectBuyer func(int64) (domain.Buyer, authDomain.User, error)
	update      func(context.Context, domain.Buyer) error
}

func (r *buyerRepo) InsertTx(context.Context, domain.Buyer) error { panic("unexpected InsertTx") }
func (r *buyerRepo) SelectByUserIDWithUser(_ context.Context, id int64) (domain.Buyer, authDomain.User, error) {
	return r.selectBuyer(id)
}
func (r *buyerRepo) UpdateTx(ctx context.Context, b domain.Buyer) error { return r.update(ctx, b) }

type userRepo struct {
	beginErr, emailErr error
	ctx                context.Context
	email              string
	id                 int64
	commits, rollbacks int
}

func (r *userRepo) BeginTx() (context.Context, error) { return r.ctx, r.beginErr }
func (r *userRepo) RollbackTx(ctx context.Context) {
	if ctx != r.ctx {
		panic("unexpected context")
	}
	r.rollbacks++
}
func (r *userRepo) CommitTx(ctx context.Context) {
	if ctx != r.ctx {
		panic("unexpected context")
	}
	r.commits++
}
func (r *userRepo) UpdateEmailByUserIDTx(ctx context.Context, email string, id int64) error {
	if ctx != r.ctx {
		panic("unexpected context")
	}
	r.email, r.id = email, id
	return r.emailErr
}
func (*userRepo) InsertTx(context.Context, string, string) (authDomain.User, error) {
	panic("unexpected InsertTx")
}
func (*userRepo) UpdatePasswordByUserID(int64, string) error {
	panic("unexpected UpdatePasswordByUserID")
}
func (*userRepo) SelectByEmail(string) (authDomain.User, error) { panic("unexpected SelectByEmail") }
func (*userRepo) SelectByUserID(int64) (authDomain.User, error) { panic("unexpected SelectByUserID") }

type avatarRepo struct {
	put func(context.Context, string, io.Reader, int64, string) error
}

func (r avatarRepo) Bucket() string { return "avatars" }
func (r avatarRepo) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	return r.put(ctx, key, body, size, contentType)
}

func TestBuyer(t *testing.T) {
	surname, phone, avatar := "Doe", "123", "/avatar"
	birth := time.Date(2000, 1, 2, 0, 0, 0, 0, time.UTC)
	repoErr := errors.New("repository failure")
	for _, tt := range []struct {
		name         string
		buyer        domain.Buyer
		err, wantErr error
		want         usecase.BuyerOutDTO
	}{
		{name: "populated", buyer: domain.Buyer{Name: "Jane", Surname: &surname, Telephone: &phone, AvatarURL: &avatar, BirthDate: &birth}, want: usecase.BuyerOutDTO{Name: "Jane", Surname: surname, Telephone: phone, AvatarURL: avatar, BirthDate: birth.String(), Email: "jane@example.com"}},
		{name: "empty optional fields", want: usecase.BuyerOutDTO{Email: "jane@example.com"}},
		{name: "missing user", err: authDomain.ErrUserIDNotFound, wantErr: authDomain.ErrUserIDNotFound},
		{name: "repository error", err: repoErr, wantErr: repoErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &buyerRepo{selectBuyer: func(id int64) (domain.Buyer, authDomain.User, error) {
				if id != 7 {
					t.Errorf("id=%d", id)
				}
				return tt.buyer, authDomain.User{Email: "jane@example.com"}, tt.err
			}}
			got, err := usecase.NewBuyerUsecase(repo, nil, nil).Buyer(context.Background(), 7)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Fatalf("got=%#v err=%v", got, err)
			}
		})
	}
}

func TestPatchBuyer(t *testing.T) {
	repoErr := errors.New("repository failure")
	for _, tt := range []struct {
		name, email, date, fail    string
		avatar                     *string
		wantErr                    error
		wantCommits, wantRollbacks int
	}{
		{name: "preserve avatar", email: " user@example.com ", date: "2001-02-03", wantCommits: 1, wantRollbacks: 1},
		{name: "empty email", email: "  ", wantErr: authDomain.ErrInvalidEmail},
		{name: "invalid email", email: "bad", wantErr: authDomain.ErrInvalidEmail},
		{name: "invalid date", email: "user@example.com", date: "bad", fail: "date"},
		{name: "lookup failure", email: "user@example.com", fail: "lookup", wantErr: repoErr},
		{name: "begin failure", email: "user@example.com", fail: "begin", wantErr: repoErr},
		{name: "email update failure", email: "user@example.com", fail: "email", wantErr: repoErr, wantRollbacks: 1},
		{name: "buyer update failure", email: "user@example.com", fail: "buyer", wantErr: repoErr, wantRollbacks: 1},
		{name: "new avatar", email: "user@example.com", avatar: stringPtr("new.png"), wantCommits: 1, wantRollbacks: 1},
		{name: "absolute avatar", email: "user@example.com", avatar: stringPtr("/new.png"), wantCommits: 1, wantRollbacks: 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			oldAvatar := "/old.png"
			current := domain.Buyer{AvatarURL: &oldAvatar}
			var updated domain.Buyer
			selects := 0
			users := &userRepo{ctx: context.Background()}
			if tt.fail == "begin" {
				users.beginErr = repoErr
			}
			if tt.fail == "email" {
				users.emailErr = repoErr
			}
			repo := &buyerRepo{selectBuyer: func(id int64) (domain.Buyer, authDomain.User, error) {
				selects++
				if id != 7 {
					t.Errorf("id=%d", id)
				}
				if tt.fail == "lookup" {
					return domain.Buyer{}, authDomain.User{}, repoErr
				}
				if selects > 1 {
					return updated, authDomain.User{Email: users.email}, nil
				}
				return current, authDomain.User{}, nil
			}, update: func(ctx context.Context, b domain.Buyer) error {
				if ctx != users.ctx {
					t.Error("incorrect transaction context")
				}
				updated = b
				if tt.fail == "buyer" {
					return repoErr
				}
				return nil
			}}
			out, err := usecase.NewBuyerUsecase(repo, nil, users).PatchBuyer(usecase.PatchBuyerInDTO{UserID: 7, Email: tt.email, BirthDate: tt.date, Name: " Jane ", Surname: " Doe ", Patronymic: " P ", Telephone: " 123 ", Description: " bio ", AvatarURL: tt.avatar})
			if tt.fail == "date" {
				if err == nil {
					t.Fatal("expected date error")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err=%v want=%v", err, tt.wantErr)
			}
			if users.commits != tt.wantCommits || users.rollbacks != tt.wantRollbacks {
				t.Fatalf("commits=%d rollbacks=%d", users.commits, users.rollbacks)
			}
			if tt.wantErr != nil {
				return
			}
			wantAvatar := oldAvatar
			if tt.avatar != nil {
				wantAvatar = "/new.png"
			}
			if users.email != "user@example.com" || users.id != 7 || updated.UserID != 7 || updated.Name != "Jane" || *updated.Surname != "Doe" || *updated.Patronymic != " P " || *updated.Telephone != "123" || *updated.Description != "bio" || *updated.AvatarURL != wantAvatar || out.AvatarURL != wantAvatar || selects != 2 {
				t.Fatalf("updated=%#v out=%#v selects=%d", updated, out, selects)
			}
			if tt.date != "" && (updated.BirthDate == nil || updated.BirthDate.Format("2006-01-02") != tt.date) {
				t.Fatalf("birth date=%v", updated.BirthDate)
			}
		})
	}
}

func stringPtr(s string) *string { return &s }

func TestPatchBuyerAvatar(t *testing.T) {
	var imageBytes bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.White)
	if err := png.Encode(&imageBytes, img); err != nil {
		t.Fatal(err)
	}
	data := imageBytes.Bytes()
	repoErr := errors.New("upload failure")
	ctx := context.WithValue(context.Background(), struct{}{}, "request")
	for _, tt := range []struct {
		name, filename     string
		data               []byte
		noFile             bool
		uploadErr, wantErr error
		wantPut            bool
	}{
		{name: "no file", noFile: true},
		{name: "invalid name", filename: `bad\name.png`, data: data, wantErr: domain.ErrAvatarNameInvalid},
		{name: "unknown extension", filename: "avatar.txt", data: data, wantErr: domain.ErrAvatarNameInvalid},
		{name: "invalid bytes", filename: "avatar.png", data: []byte("bad"), wantErr: domain.ErrAvatarFormatInvalid},
		{name: "wrong format", filename: "avatar.jpg", data: data, wantErr: domain.ErrAvatarFormatInvalid},
		{name: "truncated image", filename: "avatar.png", data: data[:len(data)-12], wantErr: domain.ErrAvatarFormatInvalid},
		{name: "upload", filename: "dir/avatar.PNG", data: data, wantPut: true},
		{name: "upload error", filename: "avatar.png", data: data, wantPut: true, uploadErr: repoErr, wantErr: repoErr},
	} {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			repo := avatarRepo{put: func(gotCtx context.Context, key string, body io.Reader, size int64, contentType string) error {
				calls++
				got, err := io.ReadAll(body)
				if err != nil || gotCtx != ctx || key != "user/avatar.png" || size != int64(len(tt.data)) || contentType != "image/png" || !reflect.DeepEqual(got, tt.data) {
					t.Errorf("upload key=%q size=%d type=%q err=%v", key, size, contentType, err)
				}
				return tt.uploadErr
			}}
			dto := usecase.PatchBuyerAvatarInDTO{Ctx: ctx, SrcFileName: tt.filename, AvatarURL: "/avatars/user/avatar.png", Size: int64(len(tt.data))}
			if !tt.noFile {
				dto.File = bytes.NewReader(tt.data)
			}
			err := usecase.NewBuyerUsecase(nil, repo, nil).PatchBuyerAvatar(dto)
			if !errors.Is(err, tt.wantErr) || (calls == 1) != tt.wantPut {
				t.Fatalf("err=%v calls=%d", err, calls)
			}
		})
	}
}
