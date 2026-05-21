package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"github.com/sttar/backend/internal/notification"
)

type User struct {
	ID           uuid.UUID `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Phone        *string   `db:"phone" json:"phone"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
	Roles        []string  `db:"-" json:"roles"`
}

type Service struct {
	db                   *sqlx.DB
	jwtSecret            string
	jwtRefreshSecret     string
	jwtExpiryMinutes     int
	jwtRefreshExpiryDays int
	smsProvider          string
	notificationService  *notification.Service
}

func NewService(db *sqlx.DB, secret, refreshSecret string, expiryMin, refreshDays int, smsProvider string, ns *notification.Service) *Service {
	return &Service{
		db:                   db,
		jwtSecret:            secret,
		jwtRefreshSecret:     refreshSecret,
		jwtExpiryMinutes:     expiryMin,
		jwtRefreshExpiryDays: refreshDays,
		smsProvider:          smsProvider,
		notificationService:  ns,
	}
}

func (s *Service) Register(ctx context.Context, name, email, password, phone string) (*User, error) {
	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check if user already exists
	var count int
	err = tx.GetContext(ctx, &count, "SELECT count(*) FROM users WHERE email = $1", email)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("user with this email already exists")
	}

	// Insert user
	user := &User{
		ID:           uuid.New(),
		Name:         name,
		Email:        email,
		PasswordHash: string(hashed),
		IsActive:     true,
	}
	if phone != "" {
		user.Phone = &phone
	}

	query := `INSERT INTO users (id, name, email, password_hash, phone, is_active) 
              VALUES (:id, :name, :email, :password_hash, :phone, :is_active)`
	_, err = tx.NamedExecContext(ctx, query, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Fetch participant role ID
	var roleID uuid.UUID
	err = tx.GetContext(ctx, &roleID, "SELECT id FROM roles WHERE name = 'participant'")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch role: %w", err)
	}

	// Assign role
	_, err = tx.ExecContext(ctx, "INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)", user.ID, roleID)
	if err != nil {
		return nil, fmt.Errorf("failed to assign role: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	user.Roles = []string{"participant"}

	if s.notificationService != nil {
		go func() {
			ctxBg := context.Background()
			_, _ = s.notificationService.SendNotification(ctxBg, user.ID, "Welcome to STTAR!", "We are thrilled to have you here at STTAR Unified Platform. Start exploring our training programs now!", "in-app")
			_, _ = s.notificationService.SendNotification(ctxBg, user.ID, "Welcome to STTAR!", "We are thrilled to have you here at STTAR Unified Platform. Start exploring our training programs now!", "email")
		}()
	}

	return user, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*TokenPair, *User, error) {
	var user User
	err := s.db.GetContext(ctx, &user, "SELECT id, name, email, password_hash, phone, is_active, created_at, updated_at FROM users WHERE email = $1", email)
	if err == sql.ErrNoRows {
		return nil, nil, errors.New("invalid email or password")
	} else if err != nil {
		return nil, nil, err
	}

	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, errors.New("invalid email or password")
	}

	// Load user roles
	roles, err := s.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	user.Roles = roles

	// Generate tokens
	tokens, err := GenerateTokenPair(user.ID, user.Email, roles, s.jwtSecret, s.jwtRefreshSecret, s.jwtExpiryMinutes, s.jwtRefreshExpiryDays)
	if err != nil {
		return nil, nil, err
	}

	return tokens, &user, nil
}

func (s *Service) GetUserRoles(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var roles []string
	query := `SELECT r.name FROM roles r 
              JOIN user_roles ur ON ur.role_id = r.id 
              WHERE ur.user_id = $1`
	err := s.db.SelectContext(ctx, &roles, query, userID)
	return roles, err
}

func (s *Service) SendOTP(ctx context.Context, phone string) (string, error) {
	var user User
	err := s.db.GetContext(ctx, &user, "SELECT id, name, email, phone FROM users WHERE phone = $1", phone)
	if err == sql.ErrNoRows {
		// Auto-register user with phone if they do not exist
		tx, err := s.db.BeginTxx(ctx, nil)
		if err != nil {
			return "", err
		}
		defer tx.Rollback()

		userID := uuid.New()
		placeholderEmail := fmt.Sprintf("%s@sttar.in", phone)
		dummyPassword, _ := bcrypt.GenerateFromPassword([]byte(uuid.New().String()), bcrypt.DefaultCost)

		_, err = tx.ExecContext(ctx,
			`INSERT INTO users (id, name, email, password_hash, phone, is_active) 
             VALUES ($1, $2, $3, $4, $5, TRUE)`,
			userID, "Participant", placeholderEmail, string(dummyPassword), phone,
		)
		if err != nil {
			return "", fmt.Errorf("failed to register mobile user: %w", err)
		}

		var roleID uuid.UUID
		err = tx.GetContext(ctx, &roleID, "SELECT id FROM roles WHERE name = 'participant'")
		if err != nil {
			return "", err
		}

		_, err = tx.ExecContext(ctx, "INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2)", userID, roleID)
		if err != nil {
			return "", err
		}

		if err := tx.Commit(); err != nil {
			return "", err
		}

		user.ID = userID
		user.Email = placeholderEmail
	} else if err != nil {
		return "", err
	}

	// Generate 6-digit OTP
	rand.Seed(time.Now().UnixNano())
	otp := fmt.Sprintf("%06d", rand.Intn(1000000))
	expiry := time.Now().Add(5 * time.Minute)

	// Save to DB
	_, err = s.db.ExecContext(ctx, "UPDATE users SET otp_code = $1, otp_expires_at = $2 WHERE id = $3", otp, expiry, user.ID)
	if err != nil {
		return "", err
	}

	// Dispatch via SMS provider
	if s.smsProvider == "mock" {
		slog.Info("MOCK OTP DISPATCH", "phone", phone, "otp", otp)
		return otp, nil // Return OTP for easier testing in mock mode
	}

	if s.notificationService != nil {
		go func() {
			ctxBg := context.Background()
			_, _ = s.notificationService.SendNotification(ctxBg, user.ID, "Your OTP Verification Code", fmt.Sprintf("Your STTAR OTP is: %s. It is valid for 5 minutes.", otp), "sms")
		}()
	}

	slog.Info("OTP SMS notification dispatched via Twilio", "phone", phone)
	return "", nil
}

func (s *Service) VerifyOTP(ctx context.Context, phone, code string) (*TokenPair, *User, error) {
	var user User
	var otpCode sql.NullString
	var otpExpiresAt sql.NullTime

	err := s.db.QueryRowContext(ctx,
		"SELECT id, name, email, password_hash, phone, is_active, otp_code, otp_expires_at, created_at, updated_at FROM users WHERE phone = $1",
		phone,
	).Scan(
		&user.ID, &user.Name, &user.Email, &user.PasswordHash, &user.Phone, &user.IsActive, &otpCode, &otpExpiresAt, &user.CreatedAt, &user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil, errors.New("user not found")
	} else if err != nil {
		return nil, nil, err
	}

	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	if !otpCode.Valid || otpCode.String != code {
		return nil, nil, errors.New("invalid verification code")
	}

	if !otpExpiresAt.Valid || otpExpiresAt.Time.Before(time.Now()) {
		return nil, nil, errors.New("verification code has expired")
	}

	// Clear OTP
	_, err = s.db.ExecContext(ctx, "UPDATE users SET otp_code = NULL, otp_expires_at = NULL WHERE id = $1", user.ID)
	if err != nil {
		slog.Error("Failed to clear OTP", "error", err)
	}

	// Load user roles
	roles, err := s.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}
	user.Roles = roles

	// Generate tokens
	tokens, err := GenerateTokenPair(user.ID, user.Email, roles, s.jwtSecret, s.jwtRefreshSecret, s.jwtExpiryMinutes, s.jwtRefreshExpiryDays)
	if err != nil {
		return nil, nil, err
	}

	return tokens, &user, nil
}

func (s *Service) Refresh(ctx context.Context, refreshTokenStr string) (*TokenPair, error) {
	claims, err := ParseRefreshToken(refreshTokenStr, s.jwtRefreshSecret)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	var user User
	err = s.db.GetContext(ctx, &user, "SELECT id, email, is_active FROM users WHERE id = $1", claims.UserID)
	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	} else if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	roles, err := s.GetUserRoles(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return GenerateTokenPair(user.ID, user.Email, roles, s.jwtSecret, s.jwtRefreshSecret, s.jwtExpiryMinutes, s.jwtRefreshExpiryDays)
}
