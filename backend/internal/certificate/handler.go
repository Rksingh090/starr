package certificate

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

// Helper to safely extract user ID and primary role from Gin context
func getUserIDAndRole(c *gin.Context) (uuid.UUID, string, bool) {
	val, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, "", false
	}
	var userID uuid.UUID
	switch v := val.(type) {
	case uuid.UUID:
		userID = v
	case string:
		uid, err := uuid.Parse(v)
		if err != nil {
			return uuid.Nil, "", false
		}
		userID = uid
	}

	role := "participant"
	if rolesVal, exists := c.Get("roles"); exists {
		if roles, ok := rolesVal.([]string); ok && len(roles) > 0 {
			role = roles[0]
		}
	}
	return userID, role, true
}

// CreateFeedbackForm godoc
// POST /api/v1/feedback
func (h *Handler) CreateFeedbackForm(c *gin.Context) {
	var req struct {
		TrainingID string `json:"training_id" binding:"required"`
		Questions  string `json:"questions" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	trainingID, err := uuid.Parse(req.TrainingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id UUID"})
		return
	}

	form := &FeedbackForm{
		TrainingID: trainingID,
		Questions:  req.Questions,
	}

	result, err := h.service.CreateFeedbackForm(c.Request.Context(), form)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// GetFeedbackForm godoc
// GET /api/v1/trainings/:id/feedback
func (h *Handler) GetFeedbackForm(c *gin.Context) {
	trainingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	result, err := h.service.GetFeedbackFormByTraining(c.Request.Context(), trainingID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// SubmitFeedbackResponse godoc
// POST /api/v1/feedback/submit
func (h *Handler) SubmitFeedbackResponse(c *gin.Context) {
	userID, _, ok := getUserIDAndRole(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	var req struct {
		FeedbackFormID string `json:"feedback_form_id" binding:"required"`
		EnrollmentID   string `json:"enrollment_id" binding:"required"`
		Answers        string `json:"answers" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	formID, err := uuid.Parse(req.FeedbackFormID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid feedback_form_id"})
		return
	}

	enrollmentID, err := uuid.Parse(req.EnrollmentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment_id"})
		return
	}

	res := &FeedbackResponse{
		FeedbackFormID: formID,
		UserID:         userID,
		EnrollmentID:   enrollmentID,
		Answers:        req.Answers,
	}

	result, err := h.service.SubmitFeedbackResponse(c.Request.Context(), res)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// CreateAssessment godoc
// POST /api/v1/assessments
func (h *Handler) CreateAssessment(c *gin.Context) {
	var req struct {
		TrainingID   string `json:"training_id" binding:"required"`
		Title        string `json:"title" binding:"required"`
		Questions    string `json:"questions" binding:"required"`
		PassingScore int    `json:"passing_score" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	trainingID, err := uuid.Parse(req.TrainingID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	a := &Assessment{
		TrainingID:   trainingID,
		Title:        req.Title,
		Questions:    req.Questions,
		PassingScore: req.PassingScore,
	}

	result, err := h.service.CreateAssessment(c.Request.Context(), a)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// GetAssessment godoc
// GET /api/v1/trainings/:id/assessment
func (h *Handler) GetAssessment(c *gin.Context) {
	trainingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	result, err := h.service.GetAssessmentByTraining(c.Request.Context(), trainingID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Security: If the logged in user is a 'participant', strip the 'correct_index' from questions
	role, _ := c.Get("role")
	if role == "participant" {
		var questions []map[string]interface{}
		if err := json.Unmarshal([]byte(result.Questions), &questions); err == nil {
			for i := range questions {
				delete(questions[i], "correct_index")
			}
			strippedQuestions, err := json.Marshal(questions)
			if err == nil {
				result.Questions = string(strippedQuestions)
			}
		}
	}

	c.JSON(http.StatusOK, result)
}

// SubmitAssessment godoc
// POST /api/v1/assessments/submit
func (h *Handler) SubmitAssessment(c *gin.Context) {
	userID, _, ok := getUserIDAndRole(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	var req struct {
		EnrollmentID string `json:"enrollment_id" binding:"required"`
		Answers      string `json:"answers" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	enrollmentID, err := uuid.Parse(req.EnrollmentID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment_id"})
		return
	}

	submission, err := h.service.SubmitAssessment(c.Request.Context(), userID, enrollmentID, req.Answers)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, submission)
}

// GetMyCertificates godoc
// GET /api/v1/certificates
func (h *Handler) GetMyCertificates(c *gin.Context) {
	userID, _, ok := getUserIDAndRole(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	certs, err := h.service.GetUserCertificates(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, certs)
}

// GetCertificateByID godoc
// GET /api/v1/certificates/:id
func (h *Handler) GetCertificateByID(c *gin.Context) {
	certID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid certificate_id"})
		return
	}

	userID, role, ok := getUserIDAndRole(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	cert, err := h.service.GetCertificateByID(c.Request.Context(), certID, userID, role)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Security: If not admin/trainer, ensure participant owns this certificate
	if role == "participant" && cert.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: you do not own this certificate"})
		return
	}

	c.JSON(http.StatusOK, cert)
}

// VerifyCertificate godoc
// GET /api/v1/certificates/verify/:code
func (h *Handler) VerifyCertificate(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Certificate code is required"})
		return
	}

	cert, err := h.service.VerifyCertificateCode(c.Request.Context(), code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Certificate verification failed: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"verified":         true,
		"certificate_code": cert.CertificateCode,
		"recipient_name":   cert.RecipientName,
		"training_title":   cert.TrainingTitle,
		"issued_at":        cert.IssuedAt,
		"download_url":     cert.DownloadURL,
	})
}

// ManualTriggerCertificateCheck godoc
// POST /api/v1/enrollments/:id/check-certificate
func (h *Handler) ManualTriggerCertificateCheck(c *gin.Context) {
	enrollmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment_id"})
		return
	}

	cert, err := h.service.CheckAndGenerateCertificate(c.Request.Context(), enrollmentID)
	if err != nil {
		c.JSON(http.StatusPreconditionFailed, gin.H{
			"eligible": false,
			"message":  err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"eligible":    true,
		"certificate": cert,
	})
}
