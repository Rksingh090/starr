package coupon

import (
	"time"

	"github.com/google/uuid"
)

type Coupon struct {
	ID            uuid.UUID `db:"id" json:"id"`
	Code          string    `db:"code" json:"code"`
	DiscountType  string    `db:"discount_type" json:"discount_type"` // 'fixed', 'percent'
	DiscountValue float64   `db:"discount_value" json:"discount_value"`
	ExpiryDate    time.Time `db:"expiry_date" json:"expiry_date"`
	UsageLimit    int       `db:"usage_limit" json:"usage_limit"`
	TimesUsed     int       `db:"times_used" json:"times_used"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
}

type CouponUsage struct {
	ID           uuid.UUID `db:"id" json:"id"`
	CouponID     uuid.UUID `db:"coupon_id" json:"coupon_id"`
	UserID       uuid.UUID `db:"user_id" json:"user_id"`
	EnrollmentID uuid.UUID `db:"enrollment_id" json:"enrollment_id"`
	UsedAt       time.Time `db:"used_at" json:"used_at"`
}
