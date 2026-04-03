package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"streamliner/internal/models"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const tokenTTL = 30 * 24 * time.Hour // 30 days

// GetAuthStatus returns whether the app has been initialised (user created)
// and whether the current request carries a valid session token.
// This endpoint is intentionally public.
func (h *Handler) GetAuthStatus(c *gin.Context) {
	var count int64
	h.db.Model(&models.User{}).Count(&count)
	if count == 0 {
		c.JSON(http.StatusOK, gin.H{"initialized": false, "authenticated": false})
		return
	}

	token := extractToken(c)
	if token == "" {
		c.JSON(http.StatusOK, gin.H{"initialized": true, "authenticated": false})
		return
	}

	var user models.User
	now := time.Now()
	if err := h.db.Where("session_token = ? AND token_expires_at > ?", token, now).First(&user).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"initialized": true, "authenticated": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"initialized": true, "authenticated": true, "username": user.Username})
}

// Setup creates the first and only user. Only allowed when no users exist.
func (h *Handler) Setup(c *gin.Context) {
	var count int64
	h.db.Model(&models.User{}).Count(&count)
	if count > 0 {
		c.JSON(http.StatusForbidden, gin.H{"error": "Already initialized"})
		return
	}

	var body struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(body.Username) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Username must be at least 2 characters"})
		return
	}
	if len(body.Password) < 4 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Password must be at least 4 characters"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate session token"})
		return
	}

	exp := time.Now().Add(tokenTTL)
	user := models.User{
		Username:       body.Username,
		PasswordHash:   string(hash),
		SessionToken:   token,
		TokenExpiresAt: &exp,
	}
	if err := h.db.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"token": token, "username": user.Username})
}

// Login validates credentials and issues a new session token.
func (h *Handler) Login(c *gin.Context) {
	var body struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := h.db.Where("username = ?", body.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(body.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token, err := generateToken()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate session token"})
		return
	}

	exp := time.Now().Add(tokenTTL)
	h.db.Model(&user).Updates(map[string]interface{}{
		"session_token":    token,
		"token_expires_at": exp,
	})

	c.JSON(http.StatusOK, gin.H{"token": token, "username": user.Username})
}

// Logout invalidates the current session token.
func (h *Handler) Logout(c *gin.Context) {
	token := extractToken(c)
	if token != "" {
		h.db.Model(&models.User{}).Where("session_token = ?", token).Updates(map[string]interface{}{
			"session_token":    "",
			"token_expires_at": nil,
		})
	}
	c.JSON(http.StatusOK, gin.H{"message": "Logged out"})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func extractToken(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	return ""
}
