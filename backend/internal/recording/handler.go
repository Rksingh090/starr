package recording

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

// Helper to safely extract user ID from context as uuid.UUID
func getUserID(c *gin.Context) (uuid.UUID, bool) {
	val, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, false
	}
	switch v := val.(type) {
	case uuid.UUID:
		return v, true
	case string:
		uid, err := uuid.Parse(v)
		if err == nil {
			return uid, true
		}
	}
	return uuid.Nil, false
}

// CreateRecording godoc
// POST /api/v1/recordings
func (h *Handler) CreateRecording(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	// Parse multipart form
	err := c.Request.ParseMultipartForm(500 << 20) // 500 MB max
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse multipart form: " + err.Error()})
		return
	}

	trainingIDStr := c.Request.FormValue("training_id")
	title := c.Request.FormValue("title")
	sessionIDStr := c.Request.FormValue("session_id")
	durationStr := c.Request.FormValue("duration")

	if trainingIDStr == "" || title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "training_id and title are required"})
		return
	}

	trainingID, err := uuid.Parse(trainingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	var sessionID *uuid.UUID
	if sessionIDStr != "" {
		sID, err := uuid.Parse(sessionIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid session_id"})
			return
		}
		sessionID = &sID
	}

	duration := 0
	if durationStr != "" {
		if d, err := strconv.Atoi(durationStr); err == nil {
			duration = d
		}
	}

	// Retrieve file from form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required: " + err.Error()})
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "video/mp4"
	}

	fileID, err := h.service.storage.UploadFile(c.Request.Context(), file, header.Filename, contentType, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload recording to storage: " + err.Error()})
		return
	}

	rec := &Recording{
		TrainingID: trainingID,
		SessionID:  sessionID,
		Title:      title,
		FileID:     fileID,
		Duration:   duration,
	}

	result, err := h.service.CreateRecording(c.Request.Context(), rec)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save recording metadata: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// ListRecordings godoc
// GET /api/v1/trainings/:id/recordings
func (h *Handler) ListRecordings(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	rolesVal, _ := c.Get("roles")
	roles := rolesVal.([]string)
	primaryRole := "participant"
	if len(roles) > 0 {
		primaryRole = roles[0]
	}

	trainingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	recordings, err := h.service.ListRecordings(c.Request.Context(), trainingID, userID, primaryRole)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, recordings)
}

// GetStreamURL godoc
// GET /api/v1/recordings/:id/stream
func (h *Handler) GetStreamURL(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	rolesVal, _ := c.Get("roles")
	roles := rolesVal.([]string)
	primaryRole := "participant"
	if len(roles) > 0 {
		primaryRole = roles[0]
	}

	recordingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid recording_id"})
		return
	}

	streamURL, err := h.service.GetStreamURL(c.Request.Context(), recordingID, userID, primaryRole)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stream_url": streamURL})
}

// LogPlayback godoc
// POST /api/v1/recordings/:id/log
func (h *Handler) LogPlayback(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	recordingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid recording_id"})
		return
	}

	var req struct {
		ProgressSeconds int `json:"progress_seconds" binding:"required"`
		DurationSeconds int `json:"duration_seconds" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log, err := h.service.LogPlayback(c.Request.Context(), userID, recordingID, req.ProgressSeconds, req.DurationSeconds)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, log)
}

// GetPlaybackLog godoc
// GET /api/v1/recordings/:id/playback
func (h *Handler) GetPlaybackLog(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	recordingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid recording_id"})
		return
	}

	log, err := h.service.GetPlaybackLog(c.Request.Context(), userID, recordingID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if log == nil {
		c.JSON(http.StatusOK, gin.H{"progress_seconds": 0, "duration_seconds": 0})
		return
	}

	c.JSON(http.StatusOK, log)
}

// CreateResource godoc
// POST /api/v1/resources
func (h *Handler) CreateResource(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	err := c.Request.ParseMultipartForm(50 << 20) // 50 MB max
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse multipart form: " + err.Error()})
		return
	}

	trainingIDStr := c.Request.FormValue("training_id")
	title := c.Request.FormValue("title")
	accessLevel := c.Request.FormValue("access_level")

	if trainingIDStr == "" || title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "training_id and title are required"})
		return
	}

	trainingID, err := uuid.Parse(trainingIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	if accessLevel == "" {
		accessLevel = "enrolled"
	}

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required: " + err.Error()})
		return
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/pdf"
	}

	fileID, err := h.service.storage.UploadFile(c.Request.Context(), file, header.Filename, contentType, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to upload resource: " + err.Error()})
		return
	}

	res := &Resource{
		TrainingID:  trainingID,
		Title:       title,
		FileID:      fileID,
		AccessLevel: accessLevel,
	}

	result, err := h.service.CreateResource(c.Request.Context(), res)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save resource metadata: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, result)
}

// ListResources godoc
// GET /api/v1/trainings/:id/resources
func (h *Handler) ListResources(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	rolesVal, _ := c.Get("roles")
	roles := rolesVal.([]string)
	primaryRole := "participant"
	if len(roles) > 0 {
		primaryRole = roles[0]
	}

	trainingID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid training_id"})
		return
	}

	resources, err := h.service.ListResources(c.Request.Context(), trainingID, userID, primaryRole)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, resources)
}

// GetResourceDownloadURL godoc
// GET /api/v1/resources/:id/download
func (h *Handler) GetResourceDownloadURL(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User context invalid or missing"})
		return
	}

	rolesVal, _ := c.Get("roles")
	roles := rolesVal.([]string)
	primaryRole := "participant"
	if len(roles) > 0 {
		primaryRole = roles[0]
	}

	resourceID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource_id"})
		return
	}

	downloadURL, err := h.service.GetResourceDownloadURL(c.Request.Context(), resourceID, userID, primaryRole)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"download_url": downloadURL})
}
