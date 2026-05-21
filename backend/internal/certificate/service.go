package certificate

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sttar/backend/internal/storage"

	"github.com/sttar/backend/internal/notification"
)

type Question struct {
	ID           string   `json:"id"`
	Text         string   `json:"text"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
}

type Service struct {
	db                  *sqlx.DB
	storageClient       *storage.Client
	notificationService *notification.Service
}

func NewService(db *sqlx.DB, sc *storage.Client, ns *notification.Service) *Service {
	return &Service{
		db:                  db,
		storageClient:       sc,
		notificationService: ns,
	}
}

// CreateFeedbackForm inserts or updates a feedback form for a training.
func (s *Service) CreateFeedbackForm(ctx context.Context, f *FeedbackForm) (*FeedbackForm, error) {
	if f.ID == uuid.Nil {
		f.ID = uuid.New()
	}
	query := `INSERT INTO feedback_forms (id, training_id, questions, created_at)
              VALUES ($1, $2, $3, NOW())
              ON CONFLICT (training_id) DO UPDATE SET questions = EXCLUDED.questions`
	_, err := s.db.ExecContext(ctx, query, f.ID, f.TrainingID, f.Questions)
	if err != nil {
		return nil, fmt.Errorf("failed to create feedback form: %w", err)
	}
	return s.GetFeedbackFormByTraining(ctx, f.TrainingID)
}

// GetFeedbackFormByTraining fetches feedback questions for a given training.
func (s *Service) GetFeedbackFormByTraining(ctx context.Context, trainingID uuid.UUID) (*FeedbackForm, error) {
	var f FeedbackForm
	err := s.db.GetContext(ctx, &f, "SELECT id, training_id, questions, created_at FROM feedback_forms WHERE training_id = $1", trainingID)
	if err == sql.ErrNoRows {
		return nil, errors.New("feedback form not found for this training")
	} else if err != nil {
		return nil, err
	}
	return &f, nil
}

// SubmitFeedbackResponse registers a participant's feedback answers.
func (s *Service) SubmitFeedbackResponse(ctx context.Context, res *FeedbackResponse) (*FeedbackResponse, error) {
	if res.ID == uuid.Nil {
		res.ID = uuid.New()
	}
	res.SubmittedAt = time.Now()

	// Verify enrollment exists and is owned by the user
	var enrolled bool
	err := s.db.GetContext(ctx, &enrolled, "SELECT EXISTS(SELECT 1 FROM enrollments WHERE id = $1 AND user_id = $2)", res.EnrollmentID, res.UserID)
	if err != nil || !enrolled {
		return nil, errors.New("invalid enrollment or unauthorized access")
	}

	query := `INSERT INTO feedback_responses (id, feedback_form_id, user_id, enrollment_id, answers, submitted_at)
              VALUES ($1, $2, $3, $4, $5, $6)
              ON CONFLICT (enrollment_id) DO UPDATE SET answers = EXCLUDED.answers, submitted_at = EXCLUDED.submitted_at`
	_, err = s.db.ExecContext(ctx, query, res.ID, res.FeedbackFormID, res.UserID, res.EnrollmentID, res.Answers, res.SubmittedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to submit feedback response: %w", err)
	}

	// Trigger certificate evaluation in a lightweight goroutine
	go func() {
		_, _ = s.CheckAndGenerateCertificate(context.Background(), res.EnrollmentID)
	}()

	return res, nil
}

// CreateAssessment creates or updates a training's graduation quiz.
func (s *Service) CreateAssessment(ctx context.Context, a *Assessment) (*Assessment, error) {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	a.CreatedAt = time.Now()
	query := `INSERT INTO assessments (id, training_id, title, questions, passing_score, created_at)
              VALUES ($1, $2, $3, $4, $5, $6)
              ON CONFLICT (training_id) DO UPDATE SET title = EXCLUDED.title, questions = EXCLUDED.questions, passing_score = EXCLUDED.passing_score`
	_, err := s.db.ExecContext(ctx, query, a.ID, a.TrainingID, a.Title, a.Questions, a.PassingScore, a.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create assessment: %w", err)
	}
	return s.GetAssessmentByTraining(ctx, a.TrainingID)
}

// GetAssessmentByTraining retrieves assessment details (including questions list).
func (s *Service) GetAssessmentByTraining(ctx context.Context, trainingID uuid.UUID) (*Assessment, error) {
	var a Assessment
	err := s.db.GetContext(ctx, &a, "SELECT id, training_id, title, questions, passing_score, created_at FROM assessments WHERE training_id = $1", trainingID)
	if err == sql.ErrNoRows {
		return nil, errors.New("assessment not found for this training")
	} else if err != nil {
		return nil, err
	}
	return &a, nil
}

// SubmitAssessment parses responses, grades user answers, scores as percentage, and flags pass status.
func (s *Service) SubmitAssessment(ctx context.Context, userID, enrollmentID uuid.UUID, answersJSON string) (*AssessmentSubmission, error) {
	var trainingID uuid.UUID
	err := s.db.GetContext(ctx, &trainingID, "SELECT training_id FROM enrollments WHERE id = $1 AND user_id = $2", enrollmentID, userID)
	if err != nil {
		return nil, errors.New("enrollment not found or unauthorized")
	}

	assessment, err := s.GetAssessmentByTraining(ctx, trainingID)
	if err != nil {
		return nil, err
	}

	var questionsList []Question
	if err := json.Unmarshal([]byte(assessment.Questions), &questionsList); err != nil {
		return nil, fmt.Errorf("invalid assessment questions: %w", err)
	}

	var userAnswers map[string]int
	if err := json.Unmarshal([]byte(answersJSON), &userAnswers); err != nil {
		// Fallback: parse array representation if map fails
		var userAnswersArr []struct {
			QuestionID    string `json:"question_id"`
			SelectedIndex int    `json:"selected_index"`
		}
		if err2 := json.Unmarshal([]byte(answersJSON), &userAnswersArr); err2 == nil {
			userAnswers = make(map[string]int)
			for _, ua := range userAnswersArr {
				userAnswers[ua.QuestionID] = ua.SelectedIndex
			}
		} else {
			return nil, fmt.Errorf("invalid answers schema: %w", err)
		}
	}

	correctCount := 0
	totalQuestions := len(questionsList)
	for _, q := range questionsList {
		if selected, ok := userAnswers[q.ID]; ok && selected == q.CorrectIndex {
			correctCount++
		}
	}

	score := 0
	if totalQuestions > 0 {
		score = int((float64(correctCount) / float64(totalQuestions)) * 100)
	}

	status := "failed"
	if score >= assessment.PassingScore {
		status = "passed"
	}

	submission := &AssessmentSubmission{
		ID:           uuid.New(),
		AssessmentID: assessment.ID,
		UserID:       userID,
		EnrollmentID: enrollmentID,
		Answers:      answersJSON,
		Score:        score,
		Status:       status,
		SubmittedAt:  time.Now(),
	}

	query := `INSERT INTO assessment_submissions (id, assessment_id, user_id, enrollment_id, answers, score, status, submitted_at)
              VALUES (:id, :assessment_id, :user_id, :enrollment_id, :answers, :score, :status, :submitted_at)`
	_, err = s.db.NamedExecContext(ctx, query, submission)
	if err != nil {
		return nil, fmt.Errorf("failed to save assessment submission: %w", err)
	}

	// Trigger certificate evaluation if the quiz is passed successfully
	if status == "passed" {
		go func() {
			_, _ = s.CheckAndGenerateCertificate(context.Background(), enrollmentID)
		}()
	}

	return submission, nil
}

// CheckAndGenerateCertificate validates criteria: Paid + Attendance >= 80% + Feedback filled + Quiz passed.
// On success, generates PDF, uploads to storage, writes cert entry, and returns.
func (s *Service) CheckAndGenerateCertificate(ctx context.Context, enrollmentID uuid.UUID) (*Certificate, error) {
	// 1. Check if already generated
	var existing Certificate
	err := s.db.GetContext(ctx, &existing, `SELECT id, certificate_code, enrollment_id, user_id, training_id, file_id, issued_at 
        FROM certificates WHERE enrollment_id = $1`, enrollmentID)
	if err == nil {
		return &existing, nil
	}

	// 2. Fetch enrollment
	type EnrollmentCheck struct {
		ID            uuid.UUID `db:"id"`
		UserID        uuid.UUID `db:"user_id"`
		TrainingID    uuid.UUID `db:"training_id"`
		Status        string    `db:"status"`
		PaymentStatus string    `db:"payment_status"`
	}
	var e EnrollmentCheck
	err = s.db.GetContext(ctx, &e, "SELECT id, user_id, training_id, status, payment_status FROM enrollments WHERE id = $1", enrollmentID)
	if err != nil {
		return nil, fmt.Errorf("enrollment not found: %w", err)
	}

	// 3. Evaluate criteria
	if e.Status != "enrolled" || e.PaymentStatus != "paid" {
		return nil, fmt.Errorf("criteria unmet: enrollment status=%s, payment=%s", e.Status, e.PaymentStatus)
	}

	// Attendance threshold check
	var totalSessions int
	err = s.db.GetContext(ctx, &totalSessions, "SELECT COUNT(*) FROM training_sessions WHERE training_id = $1", e.TrainingID)
	if err != nil {
		return nil, err
	}

	var attendedSessions int
	err = s.db.GetContext(ctx, &attendedSessions, "SELECT COUNT(*) FROM attendance_logs WHERE enrollment_id = $1 AND status = 'present'", enrollmentID)
	if err != nil {
		return nil, err
	}

	attendancePercentage := 100.0
	if totalSessions > 0 {
		attendancePercentage = (float64(attendedSessions) / float64(totalSessions)) * 100.0
	}

	if attendancePercentage < 80.0 {
		return nil, fmt.Errorf("criteria unmet: attendance %.2f%% below 80%%", attendancePercentage)
	}

	// Feedback form submission check
	var feedbackFilled bool
	err = s.db.GetContext(ctx, &feedbackFilled, "SELECT EXISTS(SELECT 1 FROM feedback_responses WHERE enrollment_id = $1)", enrollmentID)
	if err != nil || !feedbackFilled {
		return nil, fmt.Errorf("criteria unmet: feedback form not submitted")
	}

	// Assessment graduation check
	var assessmentPassed bool
	err = s.db.GetContext(ctx, &assessmentPassed, "SELECT EXISTS(SELECT 1 FROM assessment_submissions WHERE enrollment_id = $1 AND status = 'passed')", enrollmentID)
	if err != nil || !assessmentPassed {
		return nil, fmt.Errorf("criteria unmet: assessment quiz not completed or failed")
	}

	// 4. Generate Certificate Code: STTAR-{YEAR}-{RANDOM_8}
	year := time.Now().Format("2006")
	randomPart, err := generateRandomHex(4)
	if err != nil {
		return nil, err
	}
	certCode := fmt.Sprintf("STTAR-%s-%s", year, randomPart)

	// 5. Gather PDF metadata
	var recipientName string
	err = s.db.GetContext(ctx, &recipientName, "SELECT name FROM users WHERE id = $1", e.UserID)
	if err != nil {
		return nil, err
	}

	type TrainingDetails struct {
		Title     string    `db:"title"`
		StartDate time.Time `db:"start_date"`
		EndDate   time.Time `db:"end_date"`
	}
	var td TrainingDetails
	err = s.db.GetContext(ctx, &td, "SELECT title, start_date, end_date FROM trainings WHERE id = $1", e.TrainingID)
	if err != nil {
		return nil, err
	}

	// 6. Generate Landscape A4 PDF Buffer
	pdfBuf, err := GenerateCertificatePDF(recipientName, td.Title, certCode, td.StartDate, td.EndDate)
	if err != nil {
		return nil, fmt.Errorf("failed to draw vector PDF certificate: %w", err)
	}

	// 7. Upload to local File Storage Server using Nil (System admin) token
	filename := fmt.Sprintf("%s.pdf", certCode)
	fileID, err := s.storageClient.UploadFile(ctx, pdfBuf, filename, "application/pdf", uuid.Nil)
	if err != nil {
		return nil, fmt.Errorf("failed to upload certificate PDF buffer: %w", err)
	}

	// 8. Register Certificate record
	cert := &Certificate{
		ID:              uuid.New(),
		CertificateCode: certCode,
		EnrollmentID:    enrollmentID,
		UserID:          e.UserID,
		TrainingID:      e.TrainingID,
		FileID:          fileID,
		IssuedAt:        time.Now(),
	}

	query := `INSERT INTO certificates (id, certificate_code, enrollment_id, user_id, training_id, file_id, issued_at)
              VALUES (:id, :certificate_code, :enrollment_id, :user_id, :training_id, :file_id, :issued_at)`
	_, err = s.db.NamedExecContext(ctx, query, cert)
	if err != nil {
		return nil, fmt.Errorf("failed to save certificate record: %w", err)
	}

	cert.TrainingTitle = td.Title
	cert.RecipientName = recipientName

	// Sign immediate download URL for this participant
	url, err := s.storageClient.GetDownloadURL(fileID, e.UserID, "participant")
	if err == nil {
		cert.DownloadURL = url
	}

	if s.notificationService != nil {
		go func() {
			ctxBg := context.Background()
			_, _ = s.notificationService.SendNotification(ctxBg, e.UserID, "Certificate Issued!", fmt.Sprintf("Congratulations! Your certificate for '%s' has been successfully issued. You can view or download it from your dashboard.", td.Title), "in-app")
			_, _ = s.notificationService.SendNotification(ctxBg, e.UserID, "Certificate Issued! - " + td.Title, fmt.Sprintf("Congratulations! You have completed the training '%s' and your certificate (Code: %s) is now ready. Visit your dashboard to download it.", td.Title, certCode), "email")
		}()
	}

	return cert, nil
}

// GetUserCertificates returns all certificates issued to the user.
func (s *Service) GetUserCertificates(ctx context.Context, userID uuid.UUID) ([]Certificate, error) {
	var certs []Certificate
	query := `SELECT c.id, c.certificate_code, c.enrollment_id, c.user_id, c.training_id, c.file_id, c.issued_at,
                     t.title as training_title, u.name as recipient_name
              FROM certificates c
              JOIN trainings t ON t.id = c.training_id
              JOIN users u ON u.id = c.user_id
              WHERE c.user_id = $1
              ORDER BY c.issued_at DESC`
	err := s.db.SelectContext(ctx, &certs, query, userID)
	if err != nil {
		return nil, err
	}

	for i := range certs {
		url, err := s.storageClient.GetDownloadURL(certs[i].FileID, userID, "participant")
		if err == nil {
			certs[i].DownloadURL = url
		}
	}

	return certs, nil
}

// GetCertificateByID returns a single certificate with a signed download URL.
func (s *Service) GetCertificateByID(ctx context.Context, id uuid.UUID, userID uuid.UUID, role string) (*Certificate, error) {
	var cert Certificate
	query := `SELECT c.id, c.certificate_code, c.enrollment_id, c.user_id, c.training_id, c.file_id, c.issued_at,
                     t.title as training_title, u.name as recipient_name
              FROM certificates c
              JOIN trainings t ON t.id = c.training_id
              JOIN users u ON u.id = c.user_id
              WHERE c.id = $1`
	err := s.db.GetContext(ctx, &cert, query, id)
	if err == sql.ErrNoRows {
		return nil, errors.New("certificate not found")
	} else if err != nil {
		return nil, err
	}

	url, err := s.storageClient.GetDownloadURL(cert.FileID, userID, role)
	if err == nil {
		cert.DownloadURL = url
	}

	return &cert, nil
}

// VerifyCertificateCode allows public verification of certificates.
func (s *Service) VerifyCertificateCode(ctx context.Context, code string) (*Certificate, error) {
	var cert Certificate
	query := `SELECT c.id, c.certificate_code, c.enrollment_id, c.user_id, c.training_id, c.file_id, c.issued_at,
                     t.title as training_title, u.name as recipient_name
              FROM certificates c
              JOIN trainings t ON t.id = c.training_id
              JOIN users u ON u.id = c.user_id
              WHERE c.certificate_code = $1`
	err := s.db.GetContext(ctx, &cert, query, code)
	if err == sql.ErrNoRows {
		return nil, errors.New("invalid certificate code")
	} else if err != nil {
		return nil, err
	}

	// Generate download URL using system admin signature for public download
	url, err := s.storageClient.GetDownloadURL(cert.FileID, uuid.Nil, "admin")
	if err == nil {
		cert.DownloadURL = url
	}

	return &cert, nil
}

func generateRandomHex(n int) (string, error) {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
