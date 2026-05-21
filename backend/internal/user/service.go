package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sttar/backend/internal/auth"
)

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID) (*auth.User, error) {
	var user auth.User
	err := s.db.GetContext(ctx, &user, "SELECT id, name, email, phone, is_active, created_at, updated_at FROM users WHERE id = $1", userID)
	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	} else if err != nil {
		return nil, err
	}

	// Fetch roles
	var roles []string
	query := `SELECT r.name FROM roles r 
              JOIN user_roles ur ON ur.role_id = r.id 
              WHERE ur.user_id = $1`
	err = s.db.SelectContext(ctx, &roles, query, userID)
	if err != nil {
		return nil, err
	}
	user.Roles = roles

	return &user, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, name, email string, phone *string) (*auth.User, error) {
	// Verify email unique if changing
	var count int
	err := s.db.GetContext(ctx, &count, "SELECT count(*) FROM users WHERE email = $1 AND id != $2", email, userID)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, errors.New("email is already taken by another account")
	}

	// Verify phone unique if changing
	if phone != nil && *phone != "" {
		err = s.db.GetContext(ctx, &count, "SELECT count(*) FROM users WHERE phone = $1 AND id != $2", *phone, userID)
		if err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, errors.New("phone number is already taken by another account")
		}
	}

	query := `UPDATE users SET name = $1, email = $2, phone = $3, updated_at = $4 WHERE id = $5`
	_, err = s.db.ExecContext(ctx, query, name, email, phone, time.Now(), userID)
	if err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	return s.GetProfile(ctx, userID)
}
