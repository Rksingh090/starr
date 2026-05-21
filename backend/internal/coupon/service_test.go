package coupon

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"github.com/sttar/backend/config"
	"github.com/sttar/backend/pkg/db"
)

func TestCouponService(t *testing.T) {
	cfg := config.Load()
	
	// Connect to test/local DB
	database, err := db.Init(cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	if err != nil {
		t.Skipf("Skipping integration test as DB connection failed: %v", err)
		return
	}
	defer database.Close()

	ctx := context.Background()
	service := NewService(database, nil)

	// 1. Setup mock data
	userID := uuid.New()
	trainerID := uuid.New()
	trainingID := uuid.New()
	enrollmentID := uuid.New()

	// Seed minimal dependencies (user, trainer, training, enrollment)
	seedTestData(t, database, userID, trainerID, trainingID, enrollmentID)
	defer cleanTestData(database, userID, trainerID, trainingID, enrollmentID)

	// 2. Test Create Coupon
	couponCode := "TESTDISCOUNT" + uuid.New().String()[:6]
	coupon := &Coupon{
		ID:            uuid.New(),
		Code:          couponCode,
		DiscountType:  "percent",
		DiscountValue: 20.0, // 20% off
		ExpiryDate:    time.Now().Add(24 * time.Hour),
		UsageLimit:    5,
		TimesUsed:     0,
	}

	createdCoupon, err := service.CreateCoupon(ctx, coupon)
	if err != nil {
		t.Fatalf("Failed to create coupon: %v", err)
	}

	if createdCoupon.Code != coupon.Code {
		t.Errorf("Expected code %s, got %s", coupon.Code, createdCoupon.Code)
	}

	// 3. Test Validate Coupon (20% off 1000 = 800)
	originalPrice := 1000.0
	validCoupon, finalPrice, err := service.ValidateCoupon(ctx, couponCode, userID, originalPrice)
	if err != nil {
		t.Fatalf("Failed to validate coupon: %v", err)
	}

	if validCoupon.ID != createdCoupon.ID {
		t.Errorf("Expected validated coupon ID to match created ID")
	}

	if finalPrice != 800.0 {
		t.Errorf("Expected final price to be 800.0, got %f", finalPrice)
	}

	// 4. Test Apply Coupon to Enrollment (updates price_paid to 800)
	updatedPrice, err := service.ApplyCouponToEnrollment(ctx, enrollmentID, couponCode, userID)
	if err != nil {
		t.Fatalf("Failed to apply coupon to enrollment: %v", err)
	}

	if updatedPrice != 800.0 {
		t.Errorf("Expected updated enrollment price to be 800.0, got %f", updatedPrice)
	}

	// Verify enrollment has coupon_id in database
	var dbEnrollment struct {
		CouponID *uuid.UUID `db:"coupon_id"`
		PricePaid float64   `db:"price_paid"`
	}
	err = database.Get(&dbEnrollment, "SELECT coupon_id, price_paid FROM enrollments WHERE id = $1", enrollmentID)
	if err != nil {
		t.Fatalf("Failed to retrieve enrollment from DB: %v", err)
	}

	if dbEnrollment.CouponID == nil || *dbEnrollment.CouponID != createdCoupon.ID {
		t.Errorf("Expected enrollment coupon_id to match created coupon ID")
	}

	if dbEnrollment.PricePaid != 800.0 {
		t.Errorf("Expected enrollment price_paid in DB to be 800.0, got %f", dbEnrollment.PricePaid)
	}

	// 5. Test Record Coupon Usage inside a manual transaction (capturing payment)
	tx, err := database.BeginTxx(ctx, nil)
	if err != nil {
		t.Fatalf("Failed to begin transaction: %v", err)
	}

	err = service.RecordCouponUsage(ctx, tx, createdCoupon.ID, userID, enrollmentID)
	if err != nil {
		tx.Rollback()
		t.Fatalf("Failed to record coupon usage: %v", err)
	}

	err = tx.Commit()
	if err != nil {
		t.Fatalf("Failed to commit coupon usage: %v", err)
	}

	// Verify coupon usage was stored
	var usageCount int
	err = database.Get(&usageCount, "SELECT count(*) FROM coupon_usages WHERE coupon_id = $1 AND user_id = $2", createdCoupon.ID, userID)
	if err != nil {
		t.Fatalf("Failed to query coupon usages: %v", err)
	}

	if usageCount != 1 {
		t.Errorf("Expected usage count to be 1, got %d", usageCount)
	}

	// Verify times_used was incremented
	var dbCoupon Coupon
	err = database.Get(&dbCoupon, "SELECT times_used FROM coupons WHERE id = $1", createdCoupon.ID)
	if err != nil {
		t.Fatalf("Failed to query updated coupon: %v", err)
	}

	if dbCoupon.TimesUsed != 1 {
		t.Errorf("Expected times_used to be 1, got %d", dbCoupon.TimesUsed)
	}

	// Cleanup coupon & usage at the end
	_, _ = database.Exec("DELETE FROM coupon_usages WHERE coupon_id = $1", createdCoupon.ID)
	_, _ = database.Exec("DELETE FROM coupons WHERE id = $1", createdCoupon.ID)
}

func seedTestData(t *testing.T, database *sqlx.DB, userID, trainerID, trainingID, enrollmentID uuid.UUID) {
	// Seed trainer
	_, err := database.Exec("INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4)",
		trainerID, "Test Trainer", "test_trainer@sttar.in", "hash")
	if err != nil {
		t.Fatalf("Seeding trainer failed: %v", err)
	}

	// Seed training
	_, err = database.Exec("INSERT INTO trainings (id, title, description, category, price, status, start_date, end_date, trainer_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)",
		trainingID, "Test Course", "Description", "Category", 1000.0, "active", time.Now(), time.Now().Add(10*time.Hour), trainerID)
	if err != nil {
		t.Fatalf("Seeding training failed: %v", err)
	}

	// Seed user
	_, err = database.Exec("INSERT INTO users (id, name, email, password_hash) VALUES ($1, $2, $3, $4)",
		userID, "Test User", "test_user@sttar.in", "hash")
	if err != nil {
		t.Fatalf("Seeding user failed: %v", err)
	}

	// Seed enrollment
	_, err = database.Exec("INSERT INTO enrollments (id, user_id, training_id, status, payment_status, price_paid) VALUES ($1, $2, $3, $4, $5, $6)",
		enrollmentID, userID, trainingID, "pending", "pending", 1000.0)
	if err != nil {
		t.Fatalf("Seeding enrollment failed: %v", err)
	}
}

func cleanTestData(database *sqlx.DB, userID, trainerID, trainingID, enrollmentID uuid.UUID) {
	_, _ = database.Exec("DELETE FROM enrollments WHERE id = $1", enrollmentID)
	_, _ = database.Exec("DELETE FROM trainings WHERE id = $1", trainingID)
	_, _ = database.Exec("DELETE FROM users WHERE id IN ($1, $2)", userID, trainerID)
}
