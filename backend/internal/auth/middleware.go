package auth

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequireAuth(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header required",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header must be Bearer token",
				"code":  "UNAUTHORIZED_FORMAT",
			})
			c.Abort()
			return
		}

		tokenStr := parts[1]
		claims, err := ParseAccessToken(tokenStr, jwtSecret)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired access token",
				"code":  "INVALID_TOKEN",
			})
			c.Abort()
			return
		}

		// Save user details to Gin Context
		c.Set("user_id", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("roles", claims.Roles)

		c.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRolesVal, exists := c.Get("roles")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied: missing roles",
				"code":  "FORBIDDEN",
			})
			c.Abort()
			return
		}

		userRoles, ok := userRolesVal.([]string)
		if !ok {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied: invalid roles structure",
				"code":  "FORBIDDEN",
			})
			c.Abort()
			return
		}

		// Check if user has at least one of the allowed roles
		authorized := false
		for _, allowedRole := range allowedRoles {
			for _, userRole := range userRoles {
				if userRole == allowedRole {
					authorized = true
					break
				}
			}
			if authorized {
				break
			}
		}

		if !authorized {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied: insufficient permissions",
				"code":  "FORBIDDEN_INSUFFICIENT_ROLE",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
