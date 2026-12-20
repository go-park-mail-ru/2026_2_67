package domain

import (
	"context"
	"errors"
	"io"
	"time"

	authDomain "vibe_market/backend/services/auth/internal/auth/domain"
)

type Buyer struct {
	UserID      int64
	Name        string
	Surname     *string
	Patronymic  *string
	BirthDate   *time.Time
	Description *string
	AvatarURL   *string
	Telephone   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type BuyerRepo interface {
	InsertTx(ctx context.Context, buyer Buyer) error
	SelectByUserIDWithUser(ctx context.Context, userID int64) (Buyer, authDomain.User, error)
	UpdateTx(ctx context.Context, buyer Buyer) error
}

var (
	ErrAvatarNameInvalid   = errors.New("неправильное имя аватара")
	ErrAvatarFormatInvalid = errors.New("неправильное формат аватара")
)

type BuyerAvatarRepo interface {
	Put(ctx context.Context, objectName string, body io.Reader, size int64, contentType string) error
	Bucket() string
}
