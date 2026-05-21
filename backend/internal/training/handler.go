package training

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

type CreateTrainingRequest struct {
	Title       string     `json:"title" binding:"required,min=3,max=200"`
	Description string     `json:"description" binding:"required"`
	Category    string     `json:"category" binding:"required"`
	Price       float64    `json:"price" binding:"min=0"`
	Status      string     `json:"status" binding:"omitempty,oneof=draft active completed"`
	StartDate   time.Time  `json:"start_date" binding:"required"`
	EndDate     time.Time  `json:"end_date" binding:"required"`
	TrainerID   *uuid.UUID `json:"trainer_id" binding:"omitempty"`
}

func (h *Handler) CreateTraining(c *gin.Context) {
	var req CreateTrainingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	// Validate date range
	if req.EndDate.Before(req.StartDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_date must be after start_date", "code": "INVALID_DATE_RANGE"})
		return
	}

	t := &Training{
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Price:       req.Price,
		Status:      req.Status,
		StartDate:   req.StartDate,
		EndDate:     req.EndDate,
		TrainerID:   req.TrainerID,
	}

	res, err := h.service.CreateTraining(c.Request.Context(), t)
	if err != nil {
		slog.Error("Failed to create training", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *Handler) ListTrainings(c *gin.Context) {
	category := c.Query("category")
	keyword := c.Query("keyword")
	status := c.Query("status")

	// If a standard participant requests, they should only see "active" trainings.
	// Check user roles in context (inserted by RequireAuth/RequireRole)
	userRolesVal, exists := c.Get("user_roles")
	isAdminOrTrainer := false
	if exists {
		if roles, ok := userRolesVal.([]string); ok {
			for _, r := range roles {
				if r == "admin" || r == "trainer" {
					isAdminOrTrainer = true
					break
				}
			}
		}
	}

	// Restrict non-admins/trainers to active courses only
	if !isAdminOrTrainer {
		status = "active"
	}

	res, err := h.service.ListTrainings(c.Request.Context(), category, keyword, status)
	if err != nil {
		slog.Error("Failed to list trainings", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *Handler) GetTraining(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training ID", "code": "INVALID_ID"})
		return
	}

	res, err := h.service.GetTraining(c.Request.Context(), id)
	if err != nil {
		slog.Error("Failed to get training", "id", id, "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "code": "NOT_FOUND"})
		return
	}

	c.JSON(http.StatusOK, res)
}

type CreateSessionRequest struct {
	Title       string    `json:"title" binding:"required,min=3,max=200"`
	Description string    `json:"description" binding:"omitempty"`
	StartTime   time.Time `json:"start_time" binding:"required"`
	EndTime     time.Time `json:"end_time" binding:"required"`
	MeetLink    *string   `json:"meet_link" binding:"omitempty,url"`
}

func (h *Handler) CreateSession(c *gin.Context) {
	trainingIDStr := c.Param("id")
	trainingID, err := uuid.Parse(trainingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training ID", "code": "INVALID_ID"})
		return
	}

	var req CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	if req.EndTime.Before(req.StartTime) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "end_time must be after start_time", "code": "INVALID_DATE_RANGE"})
		return
	}

	session := &Session{
		TrainingID:  trainingID,
		Title:       req.Title,
		Description: req.Description,
		StartTime:   req.StartTime,
		EndTime:     req.EndTime,
		MeetLink:    req.MeetLink,
	}

	res, err := h.service.CreateSession(c.Request.Context(), session)
	if err != nil {
		slog.Error("Failed to create session", "training_id", trainingID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (h *Handler) Enroll(c *gin.Context) {
	trainingIDStr := c.Param("id")
	trainingID, err := uuid.Parse(trainingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training ID", "code": "INVALID_ID"})
		return
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "UNAUTHORIZED"})
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user context type", "code": "UNAUTHORIZED"})
		return
	}

	res, err := h.service.EnrollUser(c.Request.Context(), userID, trainingID)
	if err != nil {
		slog.Error("Failed to enroll user", "user_id", userID, "training_id", trainingID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (h *Handler) GetMyEnrollments(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "UNAUTHORIZED"})
		return
	}

	userID, ok := userIDVal.(uuid.UUID)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user context type", "code": "UNAUTHORIZED"})
		return
	}

	res, err := h.service.GetMyEnrollments(c.Request.Context(), userID)
	if err != nil {
		slog.Error("Failed to fetch user enrollments", "user_id", userID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}

type MarkAttendanceRequest struct {
	EnrollmentID uuid.UUID `json:"enrollment_id" binding:"required"`
	Status       string    `json:"status" binding:"required,oneof=present absent"`
}

func (h *Handler) MarkAttendance(c *gin.Context) {
	sessionIDStr := c.Param("id")
	sessionID, err := uuid.Parse(sessionIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session ID", "code": "INVALID_ID"})
		return
	}

	var req MarkAttendanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	res, err := h.service.MarkAttendance(c.Request.Context(), sessionID, req.EnrollmentID, req.Status)
	if err != nil {
		slog.Error("Failed to mark attendance", "session_id", sessionID, "enrollment_id", req.EnrollmentID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}
