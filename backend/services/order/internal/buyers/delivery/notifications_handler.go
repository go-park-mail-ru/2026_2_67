package delivery

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"
	authDomain "vibe_market/backend/services/order/internal/auth/domain"
	"vibe_market/backend/services/order/internal/auth/middleware"
	"vibe_market/backend/services/order/internal/buyers/domain"
	"vibe_market/backend/services/order/internal/buyers/usecase"

	"go.uber.org/zap"
)

type NotificationsHandler struct {
	usecase usecase.NotificationsUsecase
	logger  *zap.Logger
}

func NewNotificationsHandler(u usecase.NotificationsUsecase, logger *zap.Logger) *NotificationsHandler {
	return &NotificationsHandler{usecase: u, logger: logger}
}

//easyjson:json
type notificationResponse struct {
	ID        int64     `json:"id"`
	OrderID   int64     `json:"orderId"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	StatusID  int64     `json:"statusId"`
	IsRead    bool      `json:"isRead"`
	CreatedAt time.Time `json:"createdAt"`
}

//easyjson:json
type notificationsResponse struct {
	Notifications []notificationResponse `json:"notifications"`
	UnreadCount   int                    `json:"unreadCount"`
	NextCursor    string                 `json:"nextCursor"`
}

//easyjson:json
type unreadCountResponse struct {
	UnreadCount int `json:"unreadCount"`
}

//easyjson:json
type patchNotificationRequest struct {
	IsRead *bool `json:"isRead"`
}

func notificationBuyer(w http.ResponseWriter, r *http.Request) (int64, bool) {
	payload, ok := r.Context().Value(middleware.AccessTokenPayloadKey).(*authDomain.AccessTokenPayload)
	if !ok {
		w.WriteHeader(http.StatusUnauthorized)
		return 0, false
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		http.Error(w, "Некорректный ID покупателя", http.StatusBadRequest)
		return 0, false
	}
	if payload.User.UserID != id {
		w.WriteHeader(http.StatusForbidden)
		return 0, false
	}
	return id, true
}

func (h *NotificationsHandler) failure(w http.ResponseWriter, err error) {
	h.logger.Error("Ошибка обработки уведомлений", zap.Error(err))
	http.Error(w, "Не удалось обработать уведомления", http.StatusInternalServerError)
}

func (h *NotificationsHandler) Notifications(w http.ResponseWriter, r *http.Request) {
	buyerID, ok := notificationBuyer(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	limit, before, unreadOnly := 20, int64(0), false
	var err error
	if query.Has("limit") {
		limit, err = strconv.Atoi(query.Get("limit"))
		if err != nil || limit < 1 || limit > 100 {
			http.Error(w, "Некорректный limit", http.StatusBadRequest)
			return
		}
	}
	if query.Has("cursor") {
		before, err = strconv.ParseInt(query.Get("cursor"), 10, 64)
		if err != nil || before <= 0 {
			http.Error(w, "Некорректный cursor", http.StatusBadRequest)
			return
		}
	}
	if query.Has("unreadOnly") {
		switch query.Get("unreadOnly") {
		case "true":
			unreadOnly = true
		case "false":
		default:
			http.Error(w, "Некорректный unreadOnly", http.StatusBadRequest)
			return
		}
	}
	items, next, count, err := h.usecase.Notifications(r.Context(), buyerID, before, limit, unreadOnly)
	if err != nil {
		h.failure(w, err)
		return
	}
	response := notificationsResponse{Notifications: make([]notificationResponse, 0, len(items)), UnreadCount: count}
	if next > 0 {
		response.NextCursor = strconv.FormatInt(next, 10)
	}
	for _, n := range items {
		response.Notifications = append(response.Notifications, notificationResponse{
			ID: n.ID, OrderID: n.OrderID, StatusID: n.StatusID, Title: n.Title, Message: n.Message, IsRead: n.IsRead, CreatedAt: n.CreatedAt,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func (h *NotificationsHandler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	buyerID, ok := notificationBuyer(w, r)
	if !ok {
		return
	}
	count, err := h.usecase.UnreadCount(r.Context(), buyerID)
	if err != nil {
		h.failure(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(unreadCountResponse{UnreadCount: count})
}

func (h *NotificationsHandler) PatchNotification(w http.ResponseWriter, r *http.Request) {
	buyerID, ok := notificationBuyer(w, r)
	if !ok {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("notificationId"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID уведомления", http.StatusBadRequest)
		return
	}
	var request patchNotificationRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	if err := decoder.Decode(&request); err != nil || request.IsRead == nil || !*request.IsRead || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Укажите isRead=true", http.StatusBadRequest)
		return
	}
	err = h.usecase.Read(r.Context(), buyerID, id)
	if errors.Is(err, domain.ErrNotificationNotFound) {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if err != nil {
		h.failure(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationsHandler) PatchReadAll(w http.ResponseWriter, r *http.Request) {
	buyerID, ok := notificationBuyer(w, r)
	if !ok {
		return
	}
	if err := h.usecase.ReadAll(r.Context(), buyerID); err != nil {
		h.failure(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *NotificationsHandler) SetDeleted(deleted bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		buyerID, ok := notificationBuyer(w, r)
		if !ok {
			return
		}
		id, err := strconv.ParseInt(r.PathValue("notificationId"), 10, 64)
		if err != nil || id < 1 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		err = h.usecase.SetDeleted(r.Context(), buyerID, id, deleted)
		if errors.Is(err, domain.ErrNotificationNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err != nil {
			h.failure(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *NotificationsHandler) Clear(w http.ResponseWriter, r *http.Request) {
	buyerID, ok := notificationBuyer(w, r)
	if !ok {
		return
	}
	scope := r.URL.Query().Get("scope")
	if scope != "read" && scope != "all" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if err := h.usecase.Clear(r.Context(), buyerID, scope == "read"); err != nil {
		h.failure(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
