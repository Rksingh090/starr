package training

import (
	"time"

	"github.com/google/uuid"
)

type Training struct {
	ID          uuid.UUID  `db:"id" json:"id"`
	Title       string     `db:"title" json:"title"`
	Description string     `db:"description" json:"description"`
	Category    string     `db:"category" json:"category"`
	Price       float64    `db:"price" json:"price"`
	Status      string     `db:"status" json:"status"` // 'draft', 'active', 'completed'
	StartDate   time.Time  `db:"start_date" json:"start_date"`
	EndDate     time.Time  `db:"end_date" json:"end_date"`
	TrainerID   *uuid.UUID `db:"trainer_id" json:"trainer_id,omitempty"`
	TrainerName *string    `db:"trainer_name" json:"trainer_name,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
	Sessions    []Session  `json:"sessions,omitempty"`
}

type Session struct {
	ID          uuid.UUID `db:"id" json:"id"`
	TrainingID  uuid.UUID `db:"training_id" json:"training_id"`
	Title       string    `db:"title" json:"title"`
	Description string    `db:"description" json:"description"`
	StartTime   time.Time `db:"start_time" json:"start_time"`
	EndTime     time.Time `db:"end_time" json:"end_time"`
	MeetLink    *string   `db:"meet_link" json:"meet_link,omitempty"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type Enrollment struct {
	ID            uuid.UUID  `db:"id" json:"id"`
	UserID        uuid.UUID  `db:"user_id" json:"user_id"`
	TrainingID    uuid.UUID  `db:"training_id" json:"training_id"`
	Status        string     `db:"status" json:"status"`                 // 'pending', 'enrolled', 'completed'
	PaymentStatus string     `db:"payment_status" json:"payment_status"` // 'pending', 'paid', 'refunded'
	PricePaid     float64    `db:"price_paid" json:"price_paid"`
	CouponID      *uuid.UUID `db:"coupon_id" json:"coupon_id,omitempty"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time  `db:"updated_at" json:"updated_at"`
	Training      *Training  `json:"training,omitempty"`
}

type AttendanceLog struct {
	ID           uuid.UUID `db:"id" json:"id"`
	EnrollmentID uuid.UUID `db:"enrollment_id" json:"enrollment_id"`
	SessionID    uuid.UUID `db:"session_id" json:"session_id"`
	AttendedAt   time.Time `db:"attended_at" json:"attended_at"`
	Status       string    `db:"status" json:"status"` // 'present', 'absent'
}
