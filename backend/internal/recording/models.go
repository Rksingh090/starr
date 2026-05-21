package recording

import (
	"time"

	"github.com/google/uuid"
)

type Recording struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	TrainingID uuid.UUID  `db:"training_id" json:"training_id"`
	SessionID  *uuid.UUID `db:"session_id" json:"session_id,omitempty"`
	Title      string     `db:"title" json:"title"`
	FileID     uuid.UUID  `db:"file_id" json:"file_id"`
	Duration   int        `db:"duration" json:"duration"` // in seconds
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`
}

type RecordingAccess struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	RecordingID uuid.UUID  `db:"recording_id" json:"recording_id"`
	UserID      uuid.UUID  `db:"user_id" json:"user_id"`
	GrantedAt   time.Time  `db:"granted_at" json:"granted_at"`
	ExpiresAt   *time.Time `db:"expires_at" json:"expires_at,omitempty"`
}

type PlaybackLog struct {
	ID              uuid.UUID `db:"id" json:"id"`
	UserID          uuid.UUID `db:"user_id" json:"user_id"`
	RecordingID     uuid.UUID `db:"recording_id" json:"recording_id"`
	ProgressSeconds int       `db:"progress_seconds" json:"progress_seconds"`
	DurationSeconds int       `db:"duration_seconds" json:"duration_seconds"`
	UpdatedAt       time.Time `db:"updated_at" json:"updated_at"`
}

type Resource struct {
	ID          uuid.UUID `db:"id" json:"id"`
	TrainingID  uuid.UUID `db:"training_id" json:"training_id"`
	Title       string    `db:"title" json:"title"`
	FileID      uuid.UUID `db:"file_id" json:"file_id"`
	AccessLevel string    `db:"access_level" json:"access_level"` // 'public', 'enrolled', 'admin'
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}
