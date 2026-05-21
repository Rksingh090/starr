package certificate

import (
	"time"

	"github.com/google/uuid"
)

type FeedbackForm struct {
	ID         uuid.UUID `db:"id" json:"id"`
	TrainingID uuid.UUID `db:"training_id" json:"training_id"`
	Questions  string    `db:"questions" json:"questions"` // JSON string of questions array
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
}

type FeedbackResponse struct {
	ID             uuid.UUID `db:"id" json:"id"`
	FeedbackFormID uuid.UUID `db:"feedback_form_id" json:"feedback_form_id"`
	UserID         uuid.UUID `db:"user_id" json:"user_id"`
	EnrollmentID   uuid.UUID `db:"enrollment_id" json:"enrollment_id"`
	Answers        string    `db:"answers" json:"answers"` // JSON string of answers map/array
	SubmittedAt    time.Time `db:"submitted_at" json:"submitted_at"`
}

type Assessment struct {
	ID           uuid.UUID `db:"id" json:"id"`
	TrainingID   uuid.UUID `db:"training_id" json:"training_id"`
	Title        string    `db:"title" json:"title"`
	Questions    string    `db:"questions" json:"questions"` // JSON string of questions
	PassingScore int       `db:"passing_score" json:"passing_score"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type AssessmentSubmission struct {
	ID           uuid.UUID `db:"id" json:"id"`
	AssessmentID uuid.UUID `db:"assessment_id" json:"assessment_id"`
	UserID       uuid.UUID `db:"user_id" json:"user_id"`
	EnrollmentID uuid.UUID `db:"enrollment_id" json:"enrollment_id"`
	Answers      string    `db:"answers" json:"answers"` // JSON string of answers
	Score        int       `db:"score" json:"score"`
	Status       string    `db:"status" json:"status"` // 'passed', 'failed'
	SubmittedAt  time.Time `db:"submitted_at" json:"submitted_at"`
}

type Certificate struct {
	ID              uuid.UUID `db:"id" json:"id"`
	CertificateCode string    `db:"certificate_code" json:"certificate_code"`
	EnrollmentID    uuid.UUID `db:"enrollment_id" json:"enrollment_id"`
	UserID          uuid.UUID `db:"user_id" json:"user_id"`
	TrainingID      uuid.UUID `db:"training_id" json:"training_id"`
	FileID          uuid.UUID `db:"file_id" json:"file_id"`
	IssuedAt        time.Time `db:"issued_at" json:"issued_at"`
	TrainingTitle   string    `db:"training_title" json:"training_title,omitempty"`
	RecipientName   string    `db:"recipient_name" json:"recipient_name,omitempty"`
	DownloadURL     string    `json:"download_url,omitempty"`
}
