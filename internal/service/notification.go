package service

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"github.com/echo-app/echo/internal/domain"
	"github.com/google/uuid"
)

type Notifications struct {
	repository domain.NotificationRepository
}

func NewNotifications(repository domain.NotificationRepository) *Notifications {
	return &Notifications{repository: repository}
}

func (n *Notifications) List(ctx context.Context, recipientID uuid.UUID, limit int, cursor string) ([]domain.Notification, string, error) {
	if limit < 1 || limit > 100 {
		return nil, "", domain.ErrInvalidInput
	}

	before, err := parseNotificationCursor(cursor)
	if err != nil {
		return nil, "", err
	}

	items, err := n.repository.List(ctx, recipientID, limit+1, before)
	if err != nil {
		return nil, "", err
	}
	if len(items) <= limit {
		return items, "", nil
	}

	last := items[limit-1]
	nextCursor := base64.RawURLEncoding.EncodeToString([]byte(last.CreatedAt.UTC().Format(time.RFC3339Nano) + "/" + last.ID.String()))
	return items[:limit], nextCursor, nil
}

func parseNotificationCursor(cursor string) (*domain.NotificationCursor, error) {
	if cursor == "" {
		return nil, nil
	}
	if len(cursor) > 100 {
		return nil, domain.ErrInvalidInput
	}

	decoded, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	timestamp, id, found := strings.Cut(string(decoded), "/")
	if !found {
		return nil, domain.ErrInvalidInput
	}
	createdAt, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	notificationID, err := uuid.Parse(id)
	if err != nil || notificationID == uuid.Nil {
		return nil, domain.ErrInvalidInput
	}
	return &domain.NotificationCursor{CreatedAt: createdAt, ID: notificationID}, nil
}

func (n *Notifications) UnreadCount(ctx context.Context, recipientID uuid.UUID) (int64, error) {
	return n.repository.UnreadCount(ctx, recipientID)
}

func (n *Notifications) MarkRead(ctx context.Context, recipientID, id uuid.UUID) error {
	if id == uuid.Nil {
		return domain.ErrInvalidInput
	}
	return n.repository.MarkRead(ctx, recipientID, id)
}

func (n *Notifications) MarkAllRead(ctx context.Context, recipientID uuid.UUID) error {
	return n.repository.MarkAllRead(ctx, recipientID)
}
