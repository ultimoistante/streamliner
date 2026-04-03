package api

import (
	"net/http"

	"streamliner/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type channelInput struct {
	Name      string `json:"name" binding:"required"`
	Number    int    `json:"number"`
	Logo      string `json:"logo"`
	Group     string `json:"group"`
	TvgID     string `json:"tvg_id"`
	StreamID  *uint  `json:"stream_id"`
	SortOrder int    `json:"sort_order"`
}

func (h *Handler) ListChannels(c *gin.Context) {
	var channels []models.Channel
	h.db.Preload("Stream").Order("sort_order ASC, number ASC, id ASC").Find(&channels)
	c.JSON(http.StatusOK, channels)
}

func (h *Handler) CreateChannel(c *gin.Context) {
	var input channelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate stream reference if provided.
	if input.StreamID != nil {
		if _, err := getStream(h.db, *input.StreamID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "stream not found"})
			return
		}
	}

	ch := models.Channel{
		Name:      input.Name,
		Number:    input.Number,
		Logo:      input.Logo,
		Group:     input.Group,
		TvgID:     input.TvgID,
		StreamID:  input.StreamID,
		SortOrder: input.SortOrder,
	}

	if err := h.db.Create(&ch).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create channel"})
		return
	}

	h.db.Preload("Stream").First(&ch, ch.ID)
	c.JSON(http.StatusCreated, ch)
}

func (h *Handler) UpdateChannel(c *gin.Context) {
	var ch models.Channel
	if err := h.db.First(&ch, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	var input channelInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.StreamID != nil {
		if _, err := getStream(h.db, *input.StreamID); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "stream not found"})
			return
		}
	}

	ch.Name = input.Name
	ch.Number = input.Number
	ch.Logo = input.Logo
	ch.Group = input.Group
	ch.TvgID = input.TvgID
	ch.StreamID = input.StreamID
	ch.SortOrder = input.SortOrder

	if err := h.db.Save(&ch).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update channel"})
		return
	}

	h.db.Preload("Stream").First(&ch, ch.ID)
	c.JSON(http.StatusOK, ch)
}

func (h *Handler) DeleteChannel(c *gin.Context) {
	var ch models.Channel
	if err := h.db.First(&ch, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}
	h.db.Delete(&ch)
	c.JSON(http.StatusOK, gin.H{"message": "channel deleted"})
}

type reorderItem struct {
	ID        uint `json:"id"`
	SortOrder int  `json:"sort_order"`
}

func (h *Handler) ReorderChannels(c *gin.Context) {
	var input []reorderItem
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.db.Transaction(func(tx *gorm.DB) error {
		for _, item := range input {
			if err := tx.Model(&models.Channel{}).
				Where("id = ?", item.ID).
				UpdateColumn("sort_order", item.SortOrder).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save order"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok"})
}
