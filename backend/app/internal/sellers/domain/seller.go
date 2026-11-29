package domain

import "time"

type Seller struct {
	UserID      int64
	Name        string
	Description *string
	AvatarURL   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
