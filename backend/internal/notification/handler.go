package notification

import (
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

// Helper to safely extract user ID from context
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

// GetMyNotifications lists in-app notifications for the logged in user
// GET /api/v1/notifications/me
func (h *Handler) GetMyNotifications(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "UNAUTHORIZED"})
		return
	}

	res, err := h.service.GetInAppNotifications(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// MarkAsRead marks a specific notification as read, or all of them if no ID is specified
// PATCH /api/v1/notifications/me/read
func (h *Handler) MarkAsRead(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "UNAUTHORIZED"})
		return
	}

	idStr := c.Query("id")
	var notificationID *uuid.UUID

	if idStr != "" {
		parsedID, err := uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid notification ID", "code": "INVALID_ID"})
			return
		}
		notificationID = &parsedID
	}

	err := h.service.MarkAsRead(c.Request.Context(), userID, notificationID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notifications updated successfully"})
}
