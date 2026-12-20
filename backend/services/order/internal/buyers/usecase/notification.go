package usecase

import (
	"context"
	"fmt"
	"vibe_market/backend/services/order/internal/buyers/domain"
)

type NotificationOutDTO struct {
	domain.Notification
	Title   string
	Message string
}

type NotificationsUsecase struct{ domain.NotificationRepo }

func (u NotificationsUsecase) Notifications(ctx context.Context, buyerID, before int64, limit int, unreadOnly bool) ([]NotificationOutDTO, int64, int, error) {
	items, err := u.List(ctx, buyerID, before, limit+1, unreadOnly)
	if err != nil {
		return nil, 0, 0, err
	}
	var next int64
	if len(items) > limit {
		items = items[:limit]
		next = items[limit-1].ID
	}
	count, err := u.UnreadCount(ctx, buyerID)
	if err != nil {
		return nil, 0, 0, err
	}
	out := make([]NotificationOutDTO, 0, len(items))
	for _, n := range items {
		title := "Статус заказа изменился"
		message := fmt.Sprintf("Заказ №%d: %s", n.OrderID, n.Status)
		if n.StatusID == 1 {
			title = "Заказ оформлен"
			message = fmt.Sprintf("Заказ №%d принят в обработку", n.OrderID)
		}
		out = append(out, NotificationOutDTO{Notification: n, Title: title, Message: message})
	}
	return out, next, count, nil
}
