package training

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

func (s *Service) CreateTraining(ctx context.Context, t *Training) (*Training, error) {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	t.CreatedAt = time.Now()
	t.UpdatedAt = time.Now()
	if t.Status == "" {
		t.Status = "draft"
	}

	query := `INSERT INTO trainings (id, title, description, category, price, status, start_date, end_date, trainer_id, created_at, updated_at)
              VALUES (:id, :title, :description, :category, :price, :status, :start_date, :end_date, :trainer_id, :created_at, :updated_at)`

	_, err := s.db.NamedExecContext(ctx, query, t)
	if err != nil {
		return nil, fmt.Errorf("failed to create training: %w", err)
	}

	return s.GetTraining(ctx, t.ID)
}

func (s *Service) ListTrainings(ctx context.Context, category, keyword, status string) ([]Training, error) {
	var trainings []Training
	var query string
	var args []interface{}

	query = `SELECT t.id, t.title, t.description, t.category, t.price, t.status, t.start_date, t.end_date, t.trainer_id, u.name as trainer_name, t.created_at, t.updated_at 
             FROM trainings t
             LEFT JOIN users u ON u.id = t.trainer_id
             WHERE 1=1`

	argID := 1

	if category != "" {
		query += fmt.Sprintf(" AND t.category = $%d", argID)
		args = append(args, category)
		argID++
	}

	if status != "" {
		query += fmt.Sprintf(" AND t.status = $%d", argID)
		args = append(args, status)
		argID++
	}

	if keyword != "" {
		query += fmt.Sprintf(" AND (t.title ILIKE $%d OR t.description ILIKE $%d)", argID, argID)
		args = append(args, "%"+keyword+"%")
		argID++
	}

	query += " ORDER BY t.start_date ASC"

	err := s.db.SelectContext(ctx, &trainings, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list trainings: %w", err)
	}

	// For each training, get sessions count or just return basic info
	return trainings, nil
}

func (s *Service) GetTraining(ctx context.Context, id uuid.UUID) (*Training, error) {
	var t Training
	query := `SELECT t.id, t.title, t.description, t.category, t.price, t.status, t.start_date, t.end_date, t.trainer_id, u.name as trainer_name, t.created_at, t.updated_at 
             FROM trainings t
             LEFT JOIN users u ON u.id = t.trainer_id
             WHERE t.id = $1`

	err := s.db.GetContext(ctx, &t, query, id)
	if err == sql.ErrNoRows {
		return nil, errors.New("training not found")
	} else if err != nil {
		return nil, fmt.Errorf("failed to get training: %w", err)
	}

	// Load sessions
	var sessions []Session
	err = s.db.SelectContext(ctx, &sessions, "SELECT id, training_id, title, description, start_time, end_time, meet_link, created_at, updated_at FROM training_sessions WHERE training_id = $1 ORDER BY start_time ASC", id)
	if err != nil {
		return nil, fmt.Errorf("failed to load sessions: %w", err)
	}
	t.Sessions = sessions

	return &t, nil
}

func (s *Service) CreateSession(ctx context.Context, session *Session) (*Session, error) {
	if session.ID == uuid.Nil {
		session.ID = uuid.New()
	}
	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()

	query := `INSERT INTO training_sessions (id, training_id, title, description, start_time, end_time, meet_link, created_at, updated_at)
              VALUES (:id, :training_id, :title, :description, :start_time, :end_time, :meet_link, :created_at, :updated_at)`

	_, err := s.db.NamedExecContext(ctx, query, session)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	if s.notificationService != nil {
		go func() {
			ctxBg := context.Background()
			
			// Fetch enrolled users
			var enrollments []struct {
				UserID uuid.UUID `db:"user_id"`
			}
			err := s.db.SelectContext(ctxBg, &enrollments, "SELECT user_id FROM enrollments WHERE training_id = $1 AND status = 'enrolled'", session.TrainingID)
			if err != nil {
				return
			}
			
			var trainingTitle string
			_ = s.db.GetContext(ctxBg, &trainingTitle, "SELECT title FROM trainings WHERE id = $1", session.TrainingID)
			if trainingTitle == "" {
				trainingTitle = "Training Program"
			}
			
			meetLink := "To be updated"
			if session.MeetLink != nil && *session.MeetLink != "" {
				meetLink = *session.MeetLink
			}
			
			for _, enroll := range enrollments {
				_, _ = s.notificationService.SendNotification(ctxBg, enroll.UserID, "New Session Scheduled", fmt.Sprintf("A new session '%s' has been scheduled for '%s'. Start time: %s", session.Title, trainingTitle, session.StartTime.Format("Jan 02, 2006 15:04 MST")), "in-app")
				_, _ = s.notificationService.SendNotification(ctxBg, enroll.UserID, "New Session Scheduled - "+session.Title, fmt.Sprintf("A new session '%s' has been scheduled for training '%s'.\n\nStart Time: %s\nMeet Link: %s\n\nSee you there!", session.Title, trainingTitle, session.StartTime.Format("Jan 02, 2006 15:04 MST"), meetLink), "email")
			}
		}()
	}

	return session, nil
}

func (s *Service) EnrollUser(ctx context.Context, userID, trainingID uuid.UUID) (*Enrollment, error) {
	// Check if already enrolled
	var existing Enrollment
	err := s.db.GetContext(ctx, &existing, "SELECT id, user_id, training_id, status, payment_status, price_paid, coupon_id, created_at, updated_at FROM enrollments WHERE user_id = $1 AND training_id = $2", userID, trainingID)
	if err == nil {
		// Already enrolled
		return &existing, nil
	}

	// Fetch training price
	var price float64
	err = s.db.GetContext(ctx, &price, "SELECT price FROM trainings WHERE id = $1 AND status = 'active'", trainingID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("active training not found")
		}
		return nil, err
	}

	enrollment := &Enrollment{
		ID:         uuid.New(),
		UserID:     userID,
		TrainingID: trainingID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if price == 0 {
		enrollment.Status = "enrolled"
		enrollment.PaymentStatus = "paid"
		enrollment.PricePaid = 0
	} else {
		enrollment.Status = "pending"
		enrollment.PaymentStatus = "pending"
		enrollment.PricePaid = price
	}

	query := `INSERT INTO enrollments (id, user_id, training_id, status, payment_status, price_paid, created_at, updated_at)
              VALUES (:id, :user_id, :training_id, :status, :payment_status, :price_paid, :created_at, :updated_at)`

	_, err = s.db.NamedExecContext(ctx, query, enrollment)
	if err != nil {
		return nil, fmt.Errorf("failed to create enrollment: %w", err)
	}

	return enrollment, nil
}

func (s *Service) GetMyEnrollments(ctx context.Context, userID uuid.UUID) ([]Enrollment, error) {
	enrollments := []Enrollment{}
	query := `SELECT id, user_id, training_id, status, payment_status, price_paid, coupon_id, created_at, updated_at 
              FROM enrollments 
              WHERE user_id = $1`

	err := s.db.SelectContext(ctx, &enrollments, query, userID)
	if err != nil {
		return nil, err
	}

	for i := range enrollments {
		t, err := s.GetTraining(ctx, enrollments[i].TrainingID)
		if err == nil {
			enrollments[i].Training = t
		}
	}

	return enrollments, nil
}

func (s *Service) GetEnrollment(ctx context.Context, userID, trainingID uuid.UUID) (*Enrollment, error) {
	var enrollment Enrollment
	query := `SELECT id, user_id, training_id, status, payment_status, price_paid, coupon_id, created_at, updated_at 
              FROM enrollments 
              WHERE user_id = $1 AND training_id = $2`

	err := s.db.GetContext(ctx, &enrollment, query, userID, trainingID)
	if err == sql.ErrNoRows {
		return nil, errors.New("enrollment not found")
	} else if err != nil {
		return nil, err
	}

	t, err := s.GetTraining(ctx, enrollment.TrainingID)
	if err == nil {
		enrollment.Training = t
	}

	return &enrollment, nil
}

func (s *Service) MarkAttendance(ctx context.Context, sessionID, enrollmentID uuid.UUID, status string) (*AttendanceLog, error) {
	log := &AttendanceLog{
		ID:           uuid.New(),
		EnrollmentID: enrollmentID,
		SessionID:    sessionID,
		AttendedAt:   time.Now(),
		Status:       status,
	}

	query := `INSERT INTO attendance_logs (id, enrollment_id, session_id, attended_at, status)
              VALUES (:id, :enrollment_id, :session_id, :attended_at, :status)
              ON CONFLICT (enrollment_id, session_id) 
              DO UPDATE SET status = EXCLUDED.status, attended_at = EXCLUDED.attended_at`

	_, err := s.db.NamedExecContext(ctx, query, log)
	if err != nil {
		return nil, fmt.Errorf("failed to mark attendance: %w", err)
	}

	return log, nil
}
