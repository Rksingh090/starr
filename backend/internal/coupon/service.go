package coupon

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/sttar/backend/internal/notification"
)

type Service struct {
	db                  *sqlx.DB
	notificationService *notification.Service
}

func NewService(db *sqlx.DB, ns *notification.Service) *Service {
	return &Service{
		db:                  db,
		notificationService: ns,
	}
}

// CreateCoupon creates a new coupon in the system (Admin only)
func (s *Service) CreateCoupon(ctx context.Context, c *Coupon) (*Coupon, error) {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	c.CreatedAt = time.Now()

	query := `INSERT INTO coupons (id, code, discount_type, discount_value, expiry_date, usage_limit, times_used, created_at)
              VALUES (:id, :code, :discount_type, :discount_value, :expiry_date, :usage_limit, :times_used, :created_at)`

	_, err := s.db.NamedExecContext(ctx, query, c)
	if err != nil {
		return nil, fmt.Errorf("failed to create coupon: %w", err)
	}

	return s.GetCoupon(ctx, c.ID)
}

// GetCoupon retrieves a coupon by its UUID
func (s *Service) GetCoupon(ctx context.Context, id uuid.UUID) (*Coupon, error) {
	var c Coupon
	query := `SELECT id, code, discount_type, discount_value, expiry_date, usage_limit, times_used, created_at FROM coupons WHERE id = $1`
	err := s.db.GetContext(ctx, &c, query, id)
	if err == sql.ErrNoRows {
		return nil, errors.New("coupon not found")
	} else if err != nil {
		return nil, err
	}
	return &c, nil
}

// GetCouponByCode retrieves a coupon by its string code (case-insensitive)
func (s *Service) GetCouponByCode(ctx context.Context, code string) (*Coupon, error) {
	var c Coupon
	query := `SELECT id, code, discount_type, discount_value, expiry_date, usage_limit, times_used, created_at FROM coupons WHERE LOWER(code) = LOWER($1)`
	err := s.db.GetContext(ctx, &c, query, code)
	if err == sql.ErrNoRows {
		return nil, errors.New("coupon not found")
	} else if err != nil {
		return nil, err
	}
	return &c, nil
}

// ListCoupons lists all coupons (Admin only)
func (s *Service) ListCoupons(ctx context.Context) ([]Coupon, error) {
	var coupons []Coupon
	query := `SELECT id, code, discount_type, discount_value, expiry_date, usage_limit, times_used, created_at FROM coupons ORDER BY created_at DESC`
	err := s.db.SelectContext(ctx, &coupons, query)
	if err != nil {
		return nil, err
	}
	return coupons, nil
}

// UpdateCoupon updates an existing coupon
func (s *Service) UpdateCoupon(ctx context.Context, c *Coupon) (*Coupon, error) {
	query := `UPDATE coupons SET discount_type = :discount_type, discount_value = :discount_value, expiry_date = :expiry_date, usage_limit = :usage_limit WHERE id = :id`
	_, err := s.db.NamedExecContext(ctx, query, c)
	if err != nil {
		return nil, fmt.Errorf("failed to update coupon: %w", err)
	}
	return s.GetCoupon(ctx, c.ID)
}

// DeleteCoupon deletes a coupon by ID
func (s *Service) DeleteCoupon(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM coupons WHERE id = $1`
	_, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete coupon: %w", err)
	}
	return nil
}

// ValidateCoupon checks coupon validity and returns the coupon and final calculated price
func (s *Service) ValidateCoupon(ctx context.Context, code string, userID uuid.UUID, originalPrice float64) (*Coupon, float64, error) {
	c, err := s.GetCouponByCode(ctx, code)
	if err != nil {
		return nil, originalPrice, err
	}

	// 1. Check expiration
	if time.Now().After(c.ExpiryDate) {
		return nil, originalPrice, errors.New("coupon has expired")
	}

	// 2. Check total usage limit
	if c.UsageLimit > 0 && c.TimesUsed >= c.UsageLimit {
		return nil, originalPrice, errors.New("coupon usage limit has been reached")
	}

	// 3. Check if this user has already used this coupon
	var usageCount int
	err = s.db.GetContext(ctx, &usageCount, "SELECT count(*) FROM coupon_usages WHERE coupon_id = $1 AND user_id = $2", c.ID, userID)
	if err != nil {
		return nil, originalPrice, fmt.Errorf("failed to verify coupon usage: %w", err)
	}
	if usageCount > 0 {
		return nil, originalPrice, errors.New("you have already used this coupon code")
	}

	// 4. Calculate discounted price
	finalPrice := originalPrice
	if c.DiscountType == "fixed" {
		finalPrice = originalPrice - c.DiscountValue
	} else if c.DiscountType == "percent" {
		finalPrice = originalPrice * (1.0 - c.DiscountValue/100.0)
	} else {
		return nil, originalPrice, fmt.Errorf("invalid coupon discount type: %s", c.DiscountType)
	}

	if finalPrice < 0 {
		finalPrice = 0
	}

	return c, finalPrice, nil
}

// ApplyCouponToEnrollment applies a coupon to an active/pending enrollment
func (s *Service) ApplyCouponToEnrollment(ctx context.Context, enrollmentID uuid.UUID, code string, userID uuid.UUID) (float64, error) {
	// 1. Fetch enrollment
	var enroll struct {
		ID            uuid.UUID  `db:"id"`
		UserID        uuid.UUID  `db:"user_id"`
		TrainingID    uuid.UUID  `db:"training_id"`
		PaymentStatus string     `db:"payment_status"`
		PricePaid     float64    `db:"price_paid"`
		CouponID      *uuid.UUID `db:"coupon_id"`
	}

	err := s.db.GetContext(ctx, &enroll, "SELECT id, user_id, training_id, payment_status, price_paid, coupon_id FROM enrollments WHERE id = $1", enrollmentID)
	if err == sql.ErrNoRows {
		return 0, errors.New("enrollment not found")
	} else if err != nil {
		return 0, err
	}

	// Verify ownership
	if enroll.UserID != userID {
		return 0, errors.New("unauthorized: this enrollment does not belong to you")
	}

	// Verify payment status
	if enroll.PaymentStatus == "paid" {
		return 0, errors.New("cannot apply coupon: enrollment is already paid")
	}

	// 2. Fetch original price of training
	var originalPrice float64
	err = s.db.GetContext(ctx, &originalPrice, "SELECT price FROM trainings WHERE id = $1", enroll.TrainingID)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch training details: %w", err)
	}

	// 3. Validate coupon code
	coupon, finalPrice, err := s.ValidateCoupon(ctx, code, userID, originalPrice)
	if err != nil {
		return 0, err
	}

	// 4. Update the enrollment in a transaction
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Update enrollment price and coupon_id
	_, err = tx.ExecContext(ctx, "UPDATE enrollments SET coupon_id = $1, price_paid = $2, updated_at = $3 WHERE id = $4", coupon.ID, finalPrice, time.Now(), enrollmentID)
	if err != nil {
		return 0, fmt.Errorf("failed to update enrollment: %w", err)
	}

	// 5. If final price is 0 (fully discounted), auto-complete enrollment
	if finalPrice == 0 {
		_, err = tx.ExecContext(ctx, "UPDATE enrollments SET status = 'enrolled', payment_status = 'paid', updated_at = $1 WHERE id = $2", time.Now(), enrollmentID)
		if err != nil {
			return 0, fmt.Errorf("failed to capture free enrollment: %w", err)
		}

		// Save coupon usage details immediately since no checkout payment is needed
		usageID := uuid.New()
		_, err = tx.ExecContext(ctx, "INSERT INTO coupon_usages (id, coupon_id, user_id, enrollment_id, used_at) VALUES ($1, $2, $3, $4, $5)",
			usageID, coupon.ID, userID, enrollmentID, time.Now())
		if err != nil {
			return 0, fmt.Errorf("failed to log coupon usage: %w", err)
		}

		_, err = tx.ExecContext(ctx, "UPDATE coupons SET times_used = times_used + 1 WHERE id = $1", coupon.ID)
		if err != nil {
			return 0, fmt.Errorf("failed to increment coupon usage count: %w", err)
		}
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	if finalPrice == 0 && s.notificationService != nil {
		go func() {
			ctxBg := context.Background()
			
			var title string
			_ = s.db.GetContext(ctxBg, &title, "SELECT title FROM trainings WHERE id = $1", enroll.TrainingID)
			if title == "" {
				title = "Training Program"
			}
			
			_, _ = s.notificationService.SendNotification(ctxBg, userID, "Enrollment Confirmed!", fmt.Sprintf("Your enrollment in '%s' has been confirmed successfully using promo code '%s'.", title, code), "in-app")
			_, _ = s.notificationService.SendNotification(ctxBg, userID, "Enrollment Confirmed - " + title, fmt.Sprintf("Your enrollment in '%s' was confirmed successfully using coupon code '%s'. Welcome onboard! Log in to view your schedule.", title, code), "email")
		}()
	}

	return finalPrice, nil
}

// RecordCouponUsage registers a coupon usage when a transaction is confirmed
func (s *Service) RecordCouponUsage(ctx context.Context, tx *sqlx.Tx, couponID, userID, enrollmentID uuid.UUID) error {
	usageID := uuid.New()
	_, err := tx.ExecContext(ctx, "INSERT INTO coupon_usages (id, coupon_id, user_id, enrollment_id, used_at) VALUES ($1, $2, $3, $4, $5)",
		usageID, couponID, userID, enrollmentID, time.Now())
	if err != nil {
		return fmt.Errorf("failed to record coupon usage: %w", err)
	}

	_, err = tx.ExecContext(ctx, "UPDATE coupons SET times_used = times_used + 1 WHERE id = $1", couponID)
	if err != nil {
		return fmt.Errorf("failed to update coupon times_used: %w", err)
	}

	return nil
}
