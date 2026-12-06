CREATE TABLE notifications (
    id UUID PRIMARY KEY,
    recipient_id UUID NOT NULL,
    actor_id UUID NOT NULL,
    actor_pseudonym TEXT NOT NULL,
    post_id UUID NOT NULL REFERENCES posts (id) ON DELETE CASCADE,
    type TEXT NOT NULL CHECK (type IN ('upvote', 'reply')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    is_read BOOLEAN NOT NULL DEFAULT false,
    CHECK (recipient_id <> actor_id)
);

CREATE INDEX idx_notifications_recipient_created ON notifications (recipient_id, created_at DESC, id DESC);
CREATE INDEX idx_notifications_recipient_unread ON notifications (recipient_id) WHERE NOT is_read;
CREATE INDEX idx_notifications_post_id ON notifications (post_id);
CREATE UNIQUE INDEX idx_notifications_unique_upvote ON notifications (post_id, actor_id) WHERE type = 'upvote';
