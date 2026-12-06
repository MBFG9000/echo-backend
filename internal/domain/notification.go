package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type NotificationType string

const (
	NotificationUpvote NotificationType = "upvote"
	NotificationReply  NotificationType = "reply"
)

type Notification struct {
	ID             uuid.UUID        `json:"id"`
	Type           NotificationType `json:"type"`
	ActorPseudonym string           `json:"actorPseudonym"`
	PostID         uuid.UUID        `json:"postId"`
	PostPreview    string           `json:"postPreview"`
	CreatedAt      time.Time        `json:"createdAt"`
	Read           bool             `json:"read"`
}

type NotificationCursor struct {
	CreatedAt time.Time
	ID        uuid.UUID
}

type NotificationRepository interface {
	List(ctx context.Context, recipientID uuid.UUID, limit int, before *NotificationCursor) ([]Notification, error)
	UnreadCount(ctx context.Context, recipientID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, recipientID, id uuid.UUID) error
	MarkAllRead(ctx context.Context, recipientID uuid.UUID) error
}

type NotificationService interface {
	List(ctx context.Context, recipientID uuid.UUID, limit int, cursor string) ([]Notification, string, error)
	UnreadCount(ctx context.Context, recipientID uuid.UUID) (int64, error)
	MarkRead(ctx context.Context, recipientID, id uuid.UUID) error
	MarkAllRead(ctx context.Context, recipientID uuid.UUID) error
}
