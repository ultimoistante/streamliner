package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"streamliner/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const backupVersion = 1

// ── payload types ─────────────────────────────────────────────────────────────

type backupManifest struct {
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

type sourceBackup struct {
	OldID                uint   `json:"old_id"`
	Name                 string `json:"name"`
	URL                  string `json:"url,omitempty"`
	UserAgent            string `json:"user_agent,omitempty"`
	RefreshIntervalHours int    `json:"refresh_interval_hours"`
	RefreshCron          string `json:"refresh_cron,omitempty"`
}

type streamBackup struct {
	OldID       uint   `json:"old_id"`
	OldSourceID uint   `json:"old_source_id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Group       string `json:"group,omitempty"`
	Logo        string `json:"logo,omitempty"`
	TvgID       string `json:"tvg_id,omitempty"`
	TvgName     string `json:"tvg_name,omitempty"`
}

type channelBackup struct {
	OldStreamID *uint  `json:"old_stream_id,omitempty"`
	Name        string `json:"name"`
	Number      int    `json:"number"`
	Logo        string `json:"logo,omitempty"`
	Group       string `json:"group,omitempty"`
	TvgID       string `json:"tvg_id,omitempty"`
	SortOrder   int    `json:"sort_order"`
}

// ── helpers ───────────────────────────────────────────────────────────────────

func addJSONToZip(zw *zip.Writer, name string, v any) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(v)
}

func readJSONFromZip(f *zip.File, v any) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	return json.NewDecoder(rc).Decode(v)
}

// ── handlers ──────────────────────────────────────────────────────────────────

// Backup exports all sources, streams and channels as a ZIP file download.
// User credentials are never included.
func (h *Handler) Backup(c *gin.Context) {
	var sources []models.Source
	if err := h.db.Find(&sources).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read sources"})
		return
	}

	var streams []models.Stream
	if err := h.db.Find(&streams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read streams"})
		return
	}

	var channels []models.Channel
	if err := h.db.Find(&channels).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read channels"})
		return
	}

	srcBacks := make([]sourceBackup, 0, len(sources))
	for _, s := range sources {
		srcBacks = append(srcBacks, sourceBackup{
			OldID:                s.ID,
			Name:                 s.Name,
			URL:                  s.URL,
			UserAgent:            s.UserAgent,
			RefreshIntervalHours: s.RefreshIntervalHours,
			RefreshCron:          s.RefreshCron,
		})
	}

	stmBacks := make([]streamBackup, 0, len(streams))
	for _, s := range streams {
		stmBacks = append(stmBacks, streamBackup{
			OldID:       s.ID,
			OldSourceID: s.SourceID,
			Name:        s.Name,
			URL:         s.URL,
			Group:       s.Group,
			Logo:        s.Logo,
			TvgID:       s.TvgID,
			TvgName:     s.TvgName,
		})
	}

	chBacks := make([]channelBackup, 0, len(channels))
	for _, ch := range channels {
		chBacks = append(chBacks, channelBackup{
			OldStreamID: ch.StreamID,
			Name:        ch.Name,
			Number:      ch.Number,
			Logo:        ch.Logo,
			Group:       ch.Group,
			TvgID:       ch.TvgID,
			SortOrder:   ch.SortOrder,
		})
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	if err := addJSONToZip(zw, "manifest.json", backupManifest{Version: backupVersion, CreatedAt: time.Now().UTC()}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build backup"})
		return
	}
	if err := addJSONToZip(zw, "sources.json", srcBacks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build backup"})
		return
	}
	if err := addJSONToZip(zw, "streams.json", stmBacks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build backup"})
		return
	}
	if err := addJSONToZip(zw, "channels.json", chBacks); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build backup"})
		return
	}
	if err := zw.Close(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to build backup"})
		return
	}

	fname := fmt.Sprintf("streamliner-backup-%s.zip", time.Now().UTC().Format("2006-01-02T150405Z"))
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, fname))
	c.Data(http.StatusOK, "application/zip", buf.Bytes())
}

// Restore replaces all data with the contents of a backup ZIP upload.
// The operation runs inside a single transaction; on any error the database
// is left unchanged.
func (h *Handler) Restore(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing backup file: " + err.Error()})
		return
	}
	f, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot open uploaded file"})
		return
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot read uploaded file"})
		return
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ZIP file: " + err.Error()})
		return
	}

	fileMap := make(map[string]*zip.File, len(zr.File))
	for _, zf := range zr.File {
		fileMap[zf.Name] = zf
	}

	// Validate manifest.
	mf, ok := fileMap["manifest.json"]
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing manifest.json in backup"})
		return
	}
	var manifest backupManifest
	if err := readJSONFromZip(mf, &manifest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid manifest: " + err.Error()})
		return
	}
	if manifest.Version != backupVersion {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Unsupported backup version: %d", manifest.Version)})
		return
	}

	var srcBacks []sourceBackup
	if sf, ok := fileMap["sources.json"]; ok {
		if err := readJSONFromZip(sf, &srcBacks); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid sources.json: " + err.Error()})
			return
		}
	}

	var stmBacks []streamBackup
	if sf, ok := fileMap["streams.json"]; ok {
		if err := readJSONFromZip(sf, &stmBacks); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid streams.json: " + err.Error()})
			return
		}
	}

	var chBacks []channelBackup
	if sf, ok := fileMap["channels.json"]; ok {
		if err := readJSONFromZip(sf, &chBacks); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid channels.json: " + err.Error()})
			return
		}
	}

	txErr := h.db.Transaction(func(tx *gorm.DB) error {
		// Wipe in reverse dependency order to avoid FK violations.
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.Channel{}).Error; err != nil {
			return err
		}
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.Stream{}).Error; err != nil {
			return err
		}
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&models.Source{}).Error; err != nil {
			return err
		}

		// Recreate sources and build old→new ID map.
		sourceIDMap := make(map[uint]uint, len(srcBacks))
		for _, sb := range srcBacks {
			src := models.Source{
				Name:                 sb.Name,
				URL:                  sb.URL,
				UserAgent:            sb.UserAgent,
				RefreshIntervalHours: sb.RefreshIntervalHours,
				RefreshCron:          sb.RefreshCron,
			}
			if src.URL != "" {
				src.NextRefreshAt = computeNextRefresh(&src, time.Now())
			}
			if err := tx.Create(&src).Error; err != nil {
				return err
			}
			sourceIDMap[sb.OldID] = src.ID
		}

		// Recreate streams and build old→new ID map.
		streamIDMap := make(map[uint]uint, len(stmBacks))
		for _, sb := range stmBacks {
			newSourceID, ok := sourceIDMap[sb.OldSourceID]
			if !ok {
				continue // orphaned stream — skip
			}
			stream := models.Stream{
				SourceID: newSourceID,
				Name:     sb.Name,
				URL:      sb.URL,
				Group:    sb.Group,
				Logo:     sb.Logo,
				TvgID:    sb.TvgID,
				TvgName:  sb.TvgName,
			}
			if err := tx.Create(&stream).Error; err != nil {
				return err
			}
			streamIDMap[sb.OldID] = stream.ID
		}

		// Recreate channels with remapped stream IDs.
		for _, cb := range chBacks {
			var newStreamID *uint
			if cb.OldStreamID != nil {
				if mapped, ok := streamIDMap[*cb.OldStreamID]; ok {
					newStreamID = &mapped
				}
			}
			ch := models.Channel{
				Name:      cb.Name,
				Number:    cb.Number,
				Logo:      cb.Logo,
				Group:     cb.Group,
				TvgID:     cb.TvgID,
				StreamID:  newStreamID,
				SortOrder: cb.SortOrder,
			}
			if err := tx.Create(&ch).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if txErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Restore failed: " + txErr.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Restore completed successfully",
		"sources":  len(srcBacks),
		"streams":  len(stmBacks),
		"channels": len(chBacks),
	})
}
