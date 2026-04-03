package api

import (
	"net/http"
	"strconv"

	"streamliner/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type streamsResponse struct {
	Data  []models.Stream `json:"data"`
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
}

func (h *Handler) ListStreams(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	search := c.Query("search")
	group := c.Query("group")
	sourceID := c.Query("source_id")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = 50
	}

	q := h.db.Model(&models.Stream{}).Preload("Source")

	if sourceID != "" {
		q = q.Where("source_id = ?", sourceID)
	}
	if group != "" {
		q = q.Where("streams.\"group\" = ?", group)
	}
	if search != "" {
		q = q.Where("streams.name LIKE ?", "%"+search+"%")
	}

	var total int64
	q.Count(&total)

	var streams []models.Stream
	q.Order("streams.name ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&streams)

	c.JSON(http.StatusOK, streamsResponse{
		Data:  streams,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

func (h *Handler) ListStreamGroups(c *gin.Context) {
	var groups []string
	h.db.Model(&models.Stream{}).
		Where("\"group\" != ''").
		Distinct("\"group\"").
		Order("\"group\" ASC").
		Pluck("\"group\"", &groups)

	if groups == nil {
		groups = []string{}
	}
	c.JSON(http.StatusOK, groups)
}

// GetStream returns a single stream by ID (used internally).
func getStream(db *gorm.DB, id uint) (*models.Stream, error) {
	var s models.Stream
	if err := db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}
