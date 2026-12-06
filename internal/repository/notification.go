package repository

import (
	"context"

	"github.com/echo-app/echo/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Notifications struct {
	db *gorm.DB
}

func NewNotifications(db *gorm.DB) *Notifications {
	return &Notifications{db: db}
}

// Record the interaction and its notification in the same transaction.
func createNotification(tx *gorm.DB, post *domain.Post, actorID uuid.UUID, pseudonym string, kind domain.NotificationType) error {
	if post.AuthorID == actorID {
		return nil
	}

	return tx.Exec(`
		INSERT INTO notifications (id, recipient_id, actor_id, actor_pseudonym, post_id, type)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (post_id, actor_id) WHERE type = 'upvote' DO NOTHING
	`, uuid.New(), post.AuthorID, actorID, pseudonym, post.ID, kind).Error
}

func (n *Notifications) visible(ctx context.Context, recipientID uuid.UUID) *gorm.DB {
	return n.db.WithContext(ctx).Table("notifications").
		Joins("JOIN posts ON posts.id = notifications.post_id AND NOT posts.is_hidden").
		Where("notifications.recipient_id = ?", recipientID)
}

func (n *Notifications) List(ctx context.Context, recipientID uuid.UUID, limit int, before *domain.NotificationCursor) ([]domain.Notification, error) {
	query := n.visible(ctx, recipientID).
		Select(`notifications.id, notifications.type, notifications.actor_pseudonym, notifications.post_id,
			CASE WHEN char_length(posts.content) > 140
				THEN left(posts.content, 139) || '…' ELSE posts.content END AS post_preview,
			notifications.created_at, notifications.is_read AS read`).
		Order("notifications.created_at DESC, notifications.id DESC").
		Limit(limit)
	if before != nil {
		query = query.Where("(notifications.created_at, notifications.id) < (?, ?)", before.CreatedAt, before.ID)
	}

	items := make([]domain.Notification, 0, limit)
	err := query.Scan(&items).Error
	return items, err
}

func (n *Notifications) UnreadCount(ctx context.Context, recipientID uuid.UUID) (int64, error) {
	var count int64
	err := n.visible(ctx, recipientID).Where("NOT notifications.is_read").Count(&count).Error
	return count, err
}

func (n *Notifications) MarkRead(ctx context.Context, recipientID, id uuid.UUID) error {
	result := n.db.WithContext(ctx).Table("notifications").
		Where("recipient_id = ? AND id = ?", recipientID, id).
		UpdateColumn("is_read", true)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (n *Notifications) MarkAllRead(ctx context.Context, recipientID uuid.UUID) error {
	return n.db.WithContext(ctx).Table("notifications").Where("recipient_id = ? AND NOT is_read", recipientID).
		UpdateColumn("is_read", true).Error
}
