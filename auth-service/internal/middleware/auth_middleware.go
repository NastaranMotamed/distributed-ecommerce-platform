package middleware

import (
	"net/http"
	"strings"

	"github.com/NastaranMotamed/auth-service/internal/token"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware(maker *token.JWTMaker) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "no token"})
			c.Abort()
			return
		}

		if !strings.HasPrefix(auth, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(auth, "Bearer ")

		payload, err := maker.Verify(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		// Validate claims
		if payload.UserID <= 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
			c.Abort()
			return
		}

		if payload.Email == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid email in token"})
			c.Abort()
			return
		}

		c.Set("user_id", payload.UserID)
		c.Set("email", payload.Email)
		c.Set("role", payload.Role)

		c.Next()
	}
}
