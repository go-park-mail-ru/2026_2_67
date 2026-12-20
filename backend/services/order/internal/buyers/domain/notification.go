package domain

import (
	"context"
	"errors"
	"time"
)

var ErrNotificationNotFound = errors.New("уведомление не найдено")

type Notification struct {
	ID        int64
	OrderID   int64
	StatusID  int64
	Status    string
	IsRead    bool
	CreatedAt time.Time
}

type NotificationRepo interface {
	List(context.Context, int64, int64, int, bool) ([]Notification, error)
	UnreadCount(context.Context, int64) (int, error)
	Read(context.Context, int64, int64) error
	ReadAll(context.Context, int64) error
	SetDeleted(context.Context, int64, int64, bool) error
	Clear(context.Context, int64, bool) error
}
