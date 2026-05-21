package recording

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/sttar/backend/internal/storage"
)

type Service struct {
	db      *sqlx.DB
	storage *storage.Client
}

func NewService(db *sqlx.DB, storageClient *storage.Client) *Service {
	return &Service{
		db:      db,
		storage: storageClient,
	}
}

// Check if user is authorized for a training program's content
func (s *Service) checkAccess(ctx context.Context, trainingID, userID uuid.UUID, userRole string) (bool, error) {
	if userRole == "admin" || userRole == "trainer" {
		return true, nil
	}

	var status string
	query := "SELECT status FROM enrollments WHERE user_id = $1 AND training_id = $2"
	err := s.db.GetContext(ctx, &status, query, userID, trainingID)
	if err == sql.ErrNoRows {
		return false, nil
	} else if err != nil {
		return false, err
	}

	return status == "enrolled" || status == "completed", nil
}

// Recording Operations

func (s *Service) CreateRecording(ctx context.Context, rec *Recording) (*Recording, error) {
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	rec.CreatedAt = time.Now()

	query := `INSERT INTO recordings (id, training_id, session_id, title, file_id, duration, created_at)
              VALUES (:id, :training_id, :session_id, :title, :file_id, :duration, :created_at)`

	_, err := s.db.NamedExecContext(ctx, query, rec)
	if err != nil {
		return nil, fmt.Errorf("failed to insert recording: %w", err)
	}

	return rec, nil
}

func (s *Service) ListRecordings(ctx context.Context, trainingID, userID uuid.UUID, userRole string) ([]Recording, error) {
	hasAccess, err := s.checkAccess(ctx, trainingID, userID, userRole)
	if err != nil {
		return nil, fmt.Errorf("failed to check access: %w", err)
	}
	if !hasAccess {
		return nil, errors.New("access denied: not enrolled in this training")
	}

	var recordings []Recording
	query := `SELECT id, training_id, session_id, title, file_id, duration, created_at 
              FROM recordings 
              WHERE training_id = $1 
              ORDER BY created_at ASC`

	err = s.db.SelectContext(ctx, &recordings, query, trainingID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recordings: %w", err)
	}

	return recordings, nil
}

func (s *Service) GetRecordingByID(ctx context.Context, recordingID uuid.UUID) (*Recording, error) {
	var rec Recording
	query := `SELECT id, training_id, session_id, title, file_id, duration, created_at 
              FROM recordings 
              WHERE id = $1`

	err := s.db.GetContext(ctx, &rec, query, recordingID)
	if err == sql.ErrNoRows {
		return nil, errors.New("recording not found")
	} else if err != nil {
		return nil, fmt.Errorf("failed to get recording: %w", err)
	}

	return &rec, nil
}

func (s *Service) GetStreamURL(ctx context.Context, recordingID, userID uuid.UUID, userRole string) (string, error) {
	rec, err := s.GetRecordingByID(ctx, recordingID)
	if err != nil {
		return "", err
	}

	hasAccess, err := s.checkAccess(ctx, rec.TrainingID, userID, userRole)
	if err != nil {
		return "", fmt.Errorf("failed to check access: %w", err)
	}
	if !hasAccess {
		return "", errors.New("access denied: not authorized to stream this content")
	}

	// Generate a secure streaming token from the storage server
	streamURL, err := s.storage.GetStreamURL(rec.FileID, userID, userRole)
	if err != nil {
		return "", fmt.Errorf("failed to generate stream URL: %w", err)
	}

	return streamURL, nil
}

// Log Playback progress
func (s *Service) LogPlayback(ctx context.Context, userID, recordingID uuid.UUID, progress, duration int) (*PlaybackLog, error) {
	var existing PlaybackLog
	queryGet := `SELECT id, user_id, recording_id, progress_seconds, duration_seconds, updated_at 
                 FROM playback_logs 
                 WHERE user_id = $1 AND recording_id = $2`

	err := s.db.GetContext(ctx, &existing, queryGet, userID, recordingID)
	if err == sql.ErrNoRows {
		// Insert
		newLog := PlaybackLog{
			ID:              uuid.New(),
			UserID:          userID,
			RecordingID:     recordingID,
			ProgressSeconds: progress,
			DurationSeconds: duration,
			UpdatedAt:       time.Now(),
		}
		queryInsert := `INSERT INTO playback_logs (id, user_id, recording_id, progress_seconds, duration_seconds, updated_at) 
                        VALUES (:id, :user_id, :recording_id, :progress_seconds, :duration_seconds, :updated_at)`
		_, err = s.db.NamedExecContext(ctx, queryInsert, &newLog)
		if err != nil {
			return nil, fmt.Errorf("failed to insert playback log: %w", err)
		}
		return &newLog, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to fetch playback log: %w", err)
	}

	// Update if progress is greater (don't overwrite with lesser progress)
	if progress > existing.ProgressSeconds {
		existing.ProgressSeconds = progress
	}
	existing.DurationSeconds = duration
	existing.UpdatedAt = time.Now()

	queryUpdate := `UPDATE playback_logs 
                    SET progress_seconds = :progress_seconds, duration_seconds = :duration_seconds, updated_at = :updated_at 
                    WHERE id = :id`
	_, err = s.db.NamedExecContext(ctx, queryUpdate, &existing)
	if err != nil {
		return nil, fmt.Errorf("failed to update playback log: %w", err)
	}

	return &existing, nil
}

func (s *Service) GetPlaybackLog(ctx context.Context, userID, recordingID uuid.UUID) (*PlaybackLog, error) {
	var log PlaybackLog
	query := `SELECT id, user_id, recording_id, progress_seconds, duration_seconds, updated_at 
              FROM playback_logs 
              WHERE user_id = $1 AND recording_id = $2`

	err := s.db.GetContext(ctx, &log, query, userID, recordingID)
	if err == sql.ErrNoRows {
		return nil, nil // No progress logged yet
	} else if err != nil {
		return nil, fmt.Errorf("failed to get playback progress: %w", err)
	}

	return &log, nil
}

// Resource Operations

func (s *Service) CreateResource(ctx context.Context, res *Resource) (*Resource, error) {
	if res.ID == uuid.Nil {
		res.ID = uuid.New()
	}
	res.CreatedAt = time.Now()
	if res.AccessLevel == "" {
		res.AccessLevel = "enrolled"
	}

	query := `INSERT INTO resources (id, training_id, title, file_id, access_level, created_at)
              VALUES (:id, :training_id, :title, :file_id, :access_level, :created_at)`

	_, err := s.db.NamedExecContext(ctx, query, res)
	if err != nil {
		return nil, fmt.Errorf("failed to insert resource: %w", err)
	}

	return res, nil
}

func (s *Service) ListResources(ctx context.Context, trainingID, userID uuid.UUID, userRole string) ([]Resource, error) {
	// If participant, check if enrolled (except for public resources)
	isEnrolled, err := s.checkAccess(ctx, trainingID, userID, userRole)
	if err != nil {
		return nil, fmt.Errorf("failed to check access: %w", err)
	}

	var resources []Resource
	var query string
	var args []interface{}

	if userRole == "admin" || userRole == "trainer" || isEnrolled {
		// Can see all resources
		query = `SELECT id, training_id, title, file_id, access_level, created_at 
                 FROM resources 
                 WHERE training_id = $1 
                 ORDER BY created_at DESC`
		args = []interface{}{trainingID}
	} else {
		// Can only see public resources
		query = `SELECT id, training_id, title, file_id, access_level, created_at 
                 FROM resources 
                 WHERE training_id = $1 AND access_level = 'public' 
                 ORDER BY created_at DESC`
		args = []interface{}{trainingID}
	}

	err = s.db.SelectContext(ctx, &resources, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list resources: %w", err)
	}

	return resources, nil
}

func (s *Service) GetResourceByID(ctx context.Context, resourceID uuid.UUID) (*Resource, error) {
	var res Resource
	query := `SELECT id, training_id, title, file_id, access_level, created_at 
              FROM resources 
              WHERE id = $1`

	err := s.db.GetContext(ctx, &res, query, resourceID)
	if err == sql.ErrNoRows {
		return nil, errors.New("resource not found")
	} else if err != nil {
		return nil, fmt.Errorf("failed to get resource: %w", err)
	}

	return &res, nil
}

func (s *Service) GetResourceDownloadURL(ctx context.Context, resourceID, userID uuid.UUID, userRole string) (string, error) {
	res, err := s.GetResourceByID(ctx, resourceID)
	if err != nil {
		return "", err
	}

	if res.AccessLevel != "public" {
		hasAccess, err := s.checkAccess(ctx, res.TrainingID, userID, userRole)
		if err != nil {
			return "", fmt.Errorf("failed to check access: %w", err)
		}
		if !hasAccess {
			return "", errors.New("access denied: not authorized to download this resource")
		}
	}

	// Generate a secure download link from storage server
	downloadURL, err := s.storage.GetDownloadURL(res.FileID, userID, userRole)
	if err != nil {
		return "", fmt.Errorf("failed to generate resource download url: %w", err)
	}

	return downloadURL, nil
}
