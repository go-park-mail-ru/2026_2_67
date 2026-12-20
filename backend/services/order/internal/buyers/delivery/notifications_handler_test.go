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

	"go.uber.org/zap"
	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/buyers/usecase"
)

type notificationsRepoStub struct {
	readBuyer   int64
	readID      int64
	readError   error
	unreadCount int
}

func (r *notificationsRepoStub) List(_ context.Context, buyer, before int64, limit int, unread bool) ([]domain.Notification, error) {
	if buyer != 8 || before != 16 || limit != 2 || !unread {
		return nil, errors.New("неожиданные параметры пагинации")
	}
	return []domain.Notification{
		{ID: 15, OrderID: 41, StatusID: 1, Status: "Обрабатывается", CreatedAt: time.Unix(100, 0).UTC()},
		{ID: 14, OrderID: 41, StatusID: 2, Status: "В пути"},
	}, nil
}

func (r *notificationsRepoStub) UnreadCount(context.Context, int64) (int, error) {
	return r.unreadCount, nil
}

func (r *notificationsRepoStub) Read(_ context.Context, buyer, id int64) error {
	r.readBuyer, r.readID = buyer, id
	return r.readError
}

func (r *notificationsRepoStub) ReadAll(_ context.Context, buyer int64) error {
	r.readBuyer = buyer
	return r.readError
}

func notificationRequest(method, path string, buyer string, body string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.SetPathValue("id", buyer)
	return req.WithContext(context.WithValue(req.Context(), middleware.AccessTokenPayloadKey,
		&authDomain.AccessTokenPayload{User: authDomain.User{UserID: 8}}))
}

func TestNotificationsPageAndUnreadCount(t *testing.T) {
	handler := NewNotificationsHandler(usecase.NotificationsUsecase{NotificationRepo: &notificationsRepoStub{unreadCount: 2}}, zap.NewNop())
	for _, test := range []struct {
		query string
		buyer string
		code  int
	}{
		{"?cursor=16&limit=1&unreadOnly=true", "8", 200},
		{"?limit=0", "8", 400},
		{"?cursor=oops", "8", 400},
		{"?unreadOnly=yes", "8", 400},
		{"", "-1", 400},
		{"", "9", 403},
		{"", "8", 500},
	} {
		rec := httptest.NewRecorder()
		handler.Notifications(rec, notificationRequest("GET", "/notifications"+test.query, test.buyer, ""))
		if rec.Code != test.code {
			t.Fatalf("%+v: %d %s", test, rec.Code, rec.Body.String())
		}
		if rec.Code == http.StatusOK {
			var page notificationsResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if page.UnreadCount != 2 || page.NextCursor != "15" || len(page.Notifications) != 1 || page.Notifications[0].Title != "Заказ оформлен" {
				t.Fatalf("неожиданное уведомление: %+v", page)
			}
		}
	}
	rec := httptest.NewRecorder()
	handler.UnreadCount(rec, notificationRequest("GET", "/notifications/unread-count", "8", ""))
	if rec.Code != 200 || strings.TrimSpace(rec.Body.String()) != `{"unreadCount":2}` {
		t.Fatal(rec.Code, rec.Body.String())
	}
}

func TestReadingNotificationsChecksOwnershipAndBody(t *testing.T) {
	repo := &notificationsRepoStub{}
	handler := NewNotificationsHandler(usecase.NotificationsUsecase{NotificationRepo: repo}, zap.NewNop())
	for _, test := range []struct {
		id, body, buyer string
		err             error
		code            int
	}{
		{"15", `{"isRead":true}`, "9", nil, 403},
		{"0", `{"isRead":true}`, "8", nil, 400},
		{"15", `{"isRead":false}`, "8", nil, 400},
		{"15", `{"isRead":true} {}`, "8", nil, 400},
		{"15", `{"isRead":true}`, "8", domain.ErrNotificationNotFound, 404},
		{"15", `{"isRead":true}`, "8", nil, 204},
		{"15", `{"isRead":true}`, "8", errors.New("ошибка БД"), 500},
	} {
		repo.readError = test.err
		req := notificationRequest("PATCH", "/notifications/"+test.id, test.buyer, test.body)
		req.SetPathValue("notificationId", test.id)
		rec := httptest.NewRecorder()
		handler.PatchNotification(rec, req)
		if rec.Code != test.code {
			t.Fatalf("%+v: %d %s", test, rec.Code, rec.Body.String())
		}
		if test.code == 204 && (repo.readBuyer != 8 || repo.readID != 15) {
			t.Fatalf("обновлена чужая запись: %+v", repo)
		}
	}
	repo.readError = nil
	rec := httptest.NewRecorder()
	handler.PatchReadAll(rec, notificationRequest("PATCH", "/notifications/read-all", "8", ""))
	if rec.Code != 204 || repo.readBuyer != 8 {
		t.Fatal(rec.Code, repo.readBuyer)
	}
}

func (*notificationsRepoStub) SetDeleted(context.Context, int64, int64, bool) error { return nil }
func (*notificationsRepoStub) Clear(context.Context, int64, bool) error             { return nil }
