package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"english-learning/src/utils"
)

// AuthMiddleware is a Gin middleware that validates JWT tokens from the Authorization header.
// If the token is valid, it sets the user_id in the Gin context.
// If the token is invalid or missing, it returns a 401 Unauthorized response.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			c.Abort()
			return
		}

		// Expect format: "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header must be in format: Bearer <token>",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			c.Abort()
			return
		}

		// Store the user_id in the context for downstream handlers
		c.Set("user_id", claims.UserID)

		c.Next()
	}
}
