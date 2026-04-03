package api

import (
	"fmt"
	"strings"

	"streamliner/internal/models"

	"github.com/gin-gonic/gin"
)

// buildPlaylist queries channels with assigned streams (sorted by sort_order)
// and returns the M3U playlist content as a string.
func (h *Handler) buildPlaylist() string {
	var channels []models.Channel
	h.db.Preload("Stream").
		Where("stream_id IS NOT NULL").
		Order("sort_order ASC, number ASC, id ASC").
		Find(&channels)

	var sb strings.Builder
	sb.WriteString("#EXTM3U\n")

	for _, ch := range channels {
		if ch.Stream == nil {
			continue
		}
		tvgID := ch.TvgID
		if tvgID == "" {
			tvgID = ch.Stream.TvgID
		}
		logo := ch.Logo
		if logo == "" {
			logo = ch.Stream.Logo
		}
		group := ch.Group
		if group == "" {
			group = ch.Stream.Group
		}
		sb.WriteString(fmt.Sprintf(
			`#EXTINF:-1 tvg-id="%s" tvg-name="%s" tvg-logo="%s" group-title="%s",%s`+"\n",
			escapeAttr(tvgID),
			escapeAttr(ch.Name),
			escapeAttr(logo),
			escapeAttr(group),
			ch.Name,
		))
		sb.WriteString(ch.Stream.URL + "\n")
	}
	return sb.String()
}

// OutputM3U returns the playlist with a .m3u filename.
func (h *Handler) OutputM3U(c *gin.Context) {
	c.Header("Content-Type", "application/x-mpegurl; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="playlist.m3u"`)
	c.Header("Cache-Control", "no-store")
	c.String(200, h.buildPlaylist())
}

// OutputM3U8 returns the same playlist with a .m3u8 filename for HLS-aware players.
func (h *Handler) OutputM3U8(c *gin.Context) {
	c.Header("Content-Type", "application/x-mpegurl; charset=utf-8")
	c.Header("Content-Disposition", `attachment; filename="playlist.m3u8"`)
	c.Header("Cache-Control", "no-store")
	c.String(200, h.buildPlaylist())
}

// escapeAttr replaces double-quote chars that would break the M3U attribute syntax.
func escapeAttr(s string) string {
	return strings.ReplaceAll(s, `"`, `'`)
}

