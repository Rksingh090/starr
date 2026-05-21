package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/sttar/backend/internal/notification"
)

type Payment struct {
	ID           uuid.UUID `db:"id" json:"id"`
	EnrollmentID uuid.UUID `db:"enrollment_id" json:"enrollment_id"`
	OrderID      string    `db:"order_id" json:"order_id"`
	PaymentID    *string   `db:"payment_id" json:"payment_id,omitempty"`
	Signature    *string   `db:"signature" json:"signature,omitempty"`
	Amount       float64   `db:"amount" json:"amount"`
	Status       string    `db:"status" json:"status"` // 'pending', 'captured', 'failed'
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type Service struct {
	db                  *sqlx.DB
	keyID               string
	keySecret           string
	notificationService *notification.Service
}

func NewService(db *sqlx.DB, keyID, keySecret string, ns *notification.Service) *Service {
	return &Service{
		db:                  db,
		keyID:               keyID,
		keySecret:           keySecret,
		notificationService: ns,
	}
}

type RazorpayOrderResponse struct {
	ID       string `json:"id"`
	Entity   string `json:"entity"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Receipt  string `json:"receipt"`
	Status   string `json:"status"`
}

func (s *Service) CreateOrder(ctx context.Context, enrollmentID uuid.UUID, userID uuid.UUID) (*Payment, string, error) {
	// 1. Fetch enrollment
	var enroll struct {
		ID            uuid.UUID `db:"id"`
		UserID        uuid.UUID `db:"user_id"`
		Status        string    `db:"status"`
		PaymentStatus string    `db:"payment_status"`
		PricePaid     float64   `db:"price_paid"`
	}

	err := s.db.GetContext(ctx, &enroll, "SELECT id, user_id, status, payment_status, price_paid FROM enrollments WHERE id = $1", enrollmentID)
	if err == sql.ErrNoRows {
		return nil, "", errors.New("enrollment not found")
	} else if err != nil {
		return nil, "", err
	}

	// Verify owner
	if enroll.UserID != userID {
		return nil, "", errors.New("unauthorized access to enrollment")
	}

	if enroll.PaymentStatus == "paid" {
		return nil, "", errors.New("enrollment is already paid")
	}

	// 2. Call Razorpay API to generate order
	amountInPaise := int64(enroll.PricePaid * 100)
	var rzpOrderID string

	if s.keyID == "" || s.keySecret == "" {
		// Mock order generation for local development
		rzpOrderID = fmt.Sprintf("order_mock_%s", uuid.New().String()[:12])
		slog.Info("MOCK PAYMENT: Generated mock order ID", "order_id", rzpOrderID, "amount", enroll.PricePaid)
	} else {
		// Real Razorpay call
		url := "https://api.razorpay.com/v1/orders"
		bodyMap := map[string]interface{}{
			"amount":   amountInPaise,
			"currency": "INR",
			"receipt":  enrollmentID.String(),
		}
		bodyBytes, _ := json.Marshal(bodyMap)

		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(bodyBytes))
		if err != nil {
			return nil, "", err
		}
		req.Header.Set("Content-Type", "application/json")
		req.SetBasicAuth(s.keyID, s.keySecret)

		client := &http.Client{Timeout: 10 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, "", fmt.Errorf("razorpay request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
			respBytes, _ := io.ReadAll(resp.Body)
			slog.Error("Razorpay order creation failed", "status", resp.Status, "body", string(respBytes))
			return nil, "", fmt.Errorf("razorpay returned status %s", resp.Status)
		}

		var rzpResp RazorpayOrderResponse
		if err := json.NewDecoder(resp.Body).Decode(&rzpResp); err != nil {
			return nil, "", err
		}
		rzpOrderID = rzpResp.ID
	}

	// 3. Save inside our payments table
	p := &Payment{
		ID:           uuid.New(),
		EnrollmentID: enrollmentID,
		OrderID:      rzpOrderID,
		Amount:       enroll.PricePaid,
		Status:       "pending",
		CreatedAt:    time.Now(),
	}

	query := `INSERT INTO payments (id, enrollment_id, order_id, amount, status, created_at)
              VALUES (:id, :enrollment_id, :order_id, :amount, :status, :created_at)
              ON CONFLICT (order_id) DO UPDATE SET status = 'pending'`

	_, err = s.db.NamedExecContext(ctx, query, p)
	if err != nil {
		return nil, "", fmt.Errorf("failed to save payment record: %w", err)
	}

	return p, s.keyID, nil
}

func (s *Service) VerifySignature(ctx context.Context, orderID, paymentID, signature string, userID uuid.UUID) error {
	// 1. Load payment details
	var p Payment
	err := s.db.GetContext(ctx, &p, "SELECT id, enrollment_id, order_id, amount, status FROM payments WHERE order_id = $1", orderID)
	if err == sql.ErrNoRows {
		return errors.New("payment record not found")
	} else if err != nil {
		return err
	}

	// Load enrollment to verify user ownership
	var enrollmentOwner uuid.UUID
	err = s.db.GetContext(ctx, &enrollmentOwner, "SELECT user_id FROM enrollments WHERE id = $1", p.EnrollmentID)
	if err != nil {
		return err
	}
	if enrollmentOwner != userID {
		return errors.New("unauthorized access to verify payment")
	}

	if p.Status == "captured" {
		return nil // Already verified
	}

	// 2. Perform signature check
	if s.keyID != "" && s.keySecret != "" {
		// Real SHA-256 HMAC check
		data := orderID + "|" + paymentID
		h := hmac.New(sha256.New, []byte(s.keySecret))
		h.Write([]byte(data))
		expectedSignature := hex.EncodeToString(h.Sum(nil))

		if expectedSignature != signature {
			// Fail payment
			_, _ = s.db.ExecContext(ctx, "UPDATE payments SET status = 'failed' WHERE order_id = $1", orderID)
			return errors.New("invalid signature check failed")
		}
	} else {
		// Mock success validation
		slog.Info("MOCK PAYMENT: Bypassing signature check on local environment", "order_id", orderID)
	}

	// 3. Update status inside a transaction
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Update payment record
	_, err = tx.ExecContext(ctx, "UPDATE payments SET status = 'captured', payment_id = $1, signature = $2 WHERE order_id = $3", paymentID, signature, orderID)
	if err != nil {
		return err
	}

	// Update enrollment record
	_, err = tx.ExecContext(ctx, "UPDATE enrollments SET status = 'enrolled', payment_status = 'paid', updated_at = $1 WHERE id = $2", time.Now(), p.EnrollmentID)
	if err != nil {
		return err
	}

	// Fetch coupon_id and user_id from enrollment
	var enroll struct {
		UserID   uuid.UUID  `db:"user_id"`
		CouponID *uuid.UUID `db:"coupon_id"`
	}
	err = tx.GetContext(ctx, &enroll, "SELECT user_id, coupon_id FROM enrollments WHERE id = $1", p.EnrollmentID)
	if err != nil {
		return err
	}

	if enroll.CouponID != nil {
		usageID := uuid.New()
		_, err = tx.ExecContext(ctx, "INSERT INTO coupon_usages (id, coupon_id, user_id, enrollment_id, used_at) VALUES ($1, $2, $3, $4, $5)",
			usageID, *enroll.CouponID, enroll.UserID, p.EnrollmentID, time.Now())
		if err != nil {
			return fmt.Errorf("failed to record coupon usage in payment: %w", err)
		}

		_, err = tx.ExecContext(ctx, "UPDATE coupons SET times_used = times_used + 1 WHERE id = $1", *enroll.CouponID)
		if err != nil {
			return fmt.Errorf("failed to increment coupon usage count in payment: %w", err)
		}
	}

	// Commit Transaction
	if err := tx.Commit(); err != nil {
		return err
	}

	if s.notificationService != nil {
		go func() {
			ctxBg := context.Background()
			
			// Get course/training title for notification
			var title string
			_ = s.db.GetContext(ctxBg, &title, "SELECT t.title FROM trainings t JOIN enrollments e ON e.training_id = t.id WHERE e.id = $1", p.EnrollmentID)
			if title == "" {
				title = "Training Program"
			}
			
			_, _ = s.notificationService.SendNotification(ctxBg, enroll.UserID, "Payment Success!", fmt.Sprintf("Your payment of INR %.2f for '%s' has been successfully verified. You are now enrolled!", p.Amount, title), "in-app")
			_, _ = s.notificationService.SendNotification(ctxBg, enroll.UserID, "Enrollment Confirmed - " + title, fmt.Sprintf("Your payment of INR %.2f for '%s' was captured. Welcome onboard! Log in to view your schedule.", p.Amount, title), "email")
			_, _ = s.notificationService.SendNotification(ctxBg, enroll.UserID, "Enrollment Confirmed", fmt.Sprintf("Your payment of INR %.2f for '%s' was captured. You are enrolled! - STTAR", p.Amount, title), "sms")
		}()
	}

	slog.Info("Payment successfully captured and verified", "order_id", orderID, "enrollment_id", p.EnrollmentID)
	return nil
}
