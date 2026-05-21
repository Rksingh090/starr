package notification

import (
	"time"

	"github.com/google/uuid"
)

type Notification struct {
	ID        uuid.UUID `db:"id" json:"id"`
	UserID    uuid.UUID `db:"user_id" json:"user_id"`
	Title     string    `db:"title" json:"title"`
	Message   string    `db:"message" json:"message"`
	Channel   string    `db:"channel" json:"channel"` // 'email', 'sms', 'in-app'
	Status    string    `db:"status" json:"status"`   // 'pending', 'sent', 'failed', 'read'
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type NotificationLog struct {
	ID             uuid.UUID `db:"id" json:"id"`
	NotificationID uuid.UUID `db:"notification_id" json:"notification_id"`
	SentAt         time.Time `db:"sent_at" json:"sent_at"`
	ResponsePayload string    `db:"response_payload" json:"response_payload"`
}
