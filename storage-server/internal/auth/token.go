package auth

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type StorageClaims struct {
	UserID uuid.UUID `json:"user_id"`
	FileID uuid.UUID `json:"file_id,omitempty"`
	Action string    `json:"action"` // upload, download, stream, delete
	Role   string    `json:"role"`
	jwt.RegisteredClaims
}

func ParseToken(tokenStr, secret string) (*StorageClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &StorageClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*StorageClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errors.New("invalid storage token")
}

// RequireStorageAuth intercepts storage HTTP calls, validating the signed JWT from query parameters or Authorization headers.
func RequireStorageAuth(jwtSecret, requiredAction string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string

		// 1. Try reading from Authorization Header
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			parts := strings.Split(authHeader, " ")
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenStr = parts[1]
			}
		}

		// 2. Fallback to reading from query parameter '?token=...' (essential for `<video src="...">` or downloads)
		if tokenStr == "" {
			tokenStr = c.Query("token")
		}

		if tokenStr == "" {
			c.JSON(401, gin.H{
				"error": "Storage authorization token is required",
				"code":  "UNAUTHORIZED_STORAGE",
			})
			c.Abort()
			return
		}

		claims, err := ParseToken(tokenStr, jwtSecret)
		if err != nil {
			c.JSON(401, gin.H{
				"error": fmt.Sprintf("Invalid storage token: %v", err),
				"code":  "INVALID_STORAGE_TOKEN",
			})
			c.Abort()
			return
		}

		// 3. Verify action match (special-case download can allow stream, and stream can allow download if needed, but strictly matching action is best)
		if claims.Action != requiredAction {
			c.JSON(403, gin.H{
				"error": fmt.Sprintf("Forbidden: token action is '%s', but endpoint requires '%s'", claims.Action, requiredAction),
				"code":  "FORBIDDEN_ACTION_MISMATCH",
			})
			c.Abort()
			return
		}

		// 4. Verify file_id match in route (if file_id parameter is present in path)
		fileIDStr := c.Param("file_id")
		if fileIDStr != "" {
			routeFileID, err := uuid.Parse(fileIDStr)
			if err == nil && claims.FileID != uuid.Nil && claims.FileID != routeFileID {
				c.JSON(403, gin.H{
					"error": "Forbidden: token file ID does not match request file ID",
					"code":  "FORBIDDEN_FILE_MISMATCH",
				})
				c.Abort()
				return
			}
		}

		// 5. Admin deletion check
		if requiredAction == "delete" && claims.Role != "admin" {
			c.JSON(403, gin.H{
				"error": "Forbidden: admin role is required for file deletion",
				"code":  "FORBIDDEN_ADMIN_ONLY",
			})
			c.Abort()
			return
		}

		// Save claims to context
		c.Set("storage_claims", claims)
		c.Next()
	}
}
