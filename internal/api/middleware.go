package api

import (
	"net/http"
	"time"

	"streamliner/internal/models"

	"github.com/gin-gonic/gin"
)

// AuthRequired is a Gin middleware that validates session tokens sent as
// "Authorization: Bearer <token>" headers.
func (h *Handler) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractToken(c)
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var user models.User
		now := time.Now()
		if err := h.db.Where("session_token = ? AND token_expires_at > ?", token, now).First(&user).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		c.Set("user_id", user.ID)
		c.Next()
	}
}
