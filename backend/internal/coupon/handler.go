package coupon

import (
	"database/sql"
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

type CreateCouponRequest struct {
	Code          string    `json:"code" binding:"required,min=3,max=50"`
	DiscountType  string    `json:"discount_type" binding:"required,oneof=fixed percent"`
	DiscountValue float64   `json:"discount_value" binding:"required,gt=0"`
	ExpiryDate    time.Time `json:"expiry_date" binding:"required"`
	UsageLimit    int       `json:"usage_limit" binding:"min=0"`
}

// CreateCoupon creates a coupon (Admin only)
// POST /api/v1/coupons
func (h *Handler) CreateCoupon(c *gin.Context) {
	var req CreateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	coupon := &Coupon{
		Code:          req.Code,
		DiscountType:  req.DiscountType,
		DiscountValue: req.DiscountValue,
		ExpiryDate:    req.ExpiryDate,
		UsageLimit:    req.UsageLimit,
	}

	res, err := h.service.CreateCoupon(c.Request.Context(), coupon)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusCreated, res)
}

// ListCoupons lists all coupons (Admin only)
// GET /api/v1/coupons
func (h *Handler) ListCoupons(c *gin.Context) {
	res, err := h.service.ListCoupons(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetCoupon gets a coupon by ID (Admin only)
// GET /api/v1/coupons/:id
func (h *Handler) GetCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coupon ID", "code": "INVALID_ID"})
		return
	}

	res, err := h.service.GetCoupon(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Coupon not found", "code": "NOT_FOUND"})
		return
	}

	c.JSON(http.StatusOK, res)
}

type UpdateCouponRequest struct {
	DiscountType  string    `json:"discount_type" binding:"required,oneof=fixed percent"`
	DiscountValue float64   `json:"discount_value" binding:"required,gt=0"`
	ExpiryDate    time.Time `json:"expiry_date" binding:"required"`
	UsageLimit    int       `json:"usage_limit" binding:"min=0"`
}

// UpdateCoupon updates an existing coupon (Admin only)
// PUT /api/v1/coupons/:id
func (h *Handler) UpdateCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coupon ID", "code": "INVALID_ID"})
		return
	}

	var req UpdateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	coupon := &Coupon{
		ID:            id,
		DiscountType:  req.DiscountType,
		DiscountValue: req.DiscountValue,
		ExpiryDate:    req.ExpiryDate,
		UsageLimit:    req.UsageLimit,
	}

	res, err := h.service.UpdateCoupon(c.Request.Context(), coupon)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, res)
}

// DeleteCoupon deletes a coupon by ID (Admin only)
// DELETE /api/v1/coupons/:id
func (h *Handler) DeleteCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid coupon ID", "code": "INVALID_ID"})
		return
	}

	err = h.service.DeleteCoupon(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": "INTERNAL_ERROR"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Coupon deleted successfully"})
}

type ValidateCouponRequest struct {
	Code         string    `json:"code" binding:"required"`
	EnrollmentID uuid.UUID `json:"enrollment_id" binding:"required"`
}

// ValidateCoupon validates coupon and returns the potential discount amount and final price (without saving)
// POST /api/v1/coupons/validate
func (h *Handler) ValidateCoupon(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "UNAUTHORIZED"})
		return
	}

	var req ValidateCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	// Fetch enrollment to get original training price
	var originalPrice float64
	err := h.service.db.GetContext(c.Request.Context(), &originalPrice,
		`SELECT t.price FROM enrollments e JOIN trainings t ON t.id = e.training_id WHERE e.id = $1`, req.EnrollmentID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Enrollment not found", "code": "NOT_FOUND"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch enrollment training: " + err.Error(), "code": "INTERNAL_ERROR"})
		}
		return
	}

	coupon, finalPrice, err := h.service.ValidateCoupon(c.Request.Context(), req.Code, userID, originalPrice)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "INVALID_COUPON"})
		return
	}

	discountAmount := originalPrice - finalPrice

	c.JSON(http.StatusOK, gin.H{
		"coupon_id":       coupon.ID,
		"code":            coupon.Code,
		"discount_type":   coupon.DiscountType,
		"discount_value":  coupon.DiscountValue,
		"original_price":  originalPrice,
		"discount_amount": discountAmount,
		"final_price":     finalPrice,
	})
}

type ApplyCouponRequest struct {
	Code string `json:"code" binding:"required"`
}

// ApplyCoupon applies coupon to a pending enrollment, saving changes. If price becomes 0, it auto-enrolls.
// POST /api/v1/enrollments/:id/coupon
func (h *Handler) ApplyCoupon(c *gin.Context) {
	userID, ok := getUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized", "code": "UNAUTHORIZED"})
		return
	}

	enrollmentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid enrollment ID", "code": "INVALID_ID"})
		return
	}

	var req ApplyCouponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "BAD_REQUEST"})
		return
	}

	finalPrice, err := h.service.ApplyCouponToEnrollment(c.Request.Context(), enrollmentID, req.Code, userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": "COUPON_APPLICATION_FAILED"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Coupon applied successfully",
		"final_price": finalPrice,
	})
}
