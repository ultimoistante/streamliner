package api

import (
"bytes"
"fmt"
"io"
"net/http"
"os"
"path/filepath"
"strings"
"time"

"streamliner/internal/m3u"
"streamliner/internal/models"

"github.com/gin-gonic/gin"
cron "github.com/robfig/cron/v3"
)

const uploadsDir = "uploads"

// ── helpers ───────────────────────────────────────────────────────────────────

// fetchAndParseM3U downloads a URL and parses it as M3U.
// If userAgent is non-empty it is sent as the User-Agent request header.
func fetchAndParseM3U(rawURL, userAgent string) ([]m3u.Entry, error) {
client := &http.Client{Timeout: 60 * time.Second}
//nolint:gosec // URL is user-supplied and intentional; validated by caller context.
req, err := http.NewRequest(http.MethodGet, rawURL, nil)
if err != nil {
return nil, err
}
if userAgent != "" {
req.Header.Set("User-Agent", userAgent)
}
resp, err := client.Do(req)
if err != nil {
return nil, err
}
defer resp.Body.Close()

if resp.StatusCode != http.StatusOK {
return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, rawURL)
}
return m3u.Parse(resp.Body)
}

// computeNextRefresh returns the next scheduled refresh time for a source.
// Returns nil when no schedule is configured.
func computeNextRefresh(src *models.Source, from time.Time) *time.Time {
if src.RefreshCron != "" {
if t, err := nextCronTime(src.RefreshCron, from); err == nil {
return &t
}
}
if src.RefreshIntervalHours > 0 {
t := from.Add(time.Duration(src.RefreshIntervalHours) * time.Hour)
return &t
}
return nil
}

// nextCronTime returns the next time a standard 5-field cron expression fires
// after 'from', using the robfig/cron parser.
func nextCronTime(expr string, from time.Time) (time.Time, error) {
p := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
s, err := p.Parse(expr)
if err != nil {
return time.Time{}, err
}
return s.Next(from), nil
}

// doRefreshSource fetches fresh data for a URL-based source and re-imports
// streams. It updates LastRefreshedAt/NextRefreshAt in the DB.
func (h *Handler) doRefreshSource(source *models.Source) error {
entries, err := fetchAndParseM3U(source.URL, source.UserAgent)
if err != nil {
return fmt.Errorf("fetch/parse: %w", err)
}

h.replaceSourceStreams(source.ID, entries)

now := time.Now()
next := computeNextRefresh(source, now)
h.db.Model(source).Updates(map[string]interface{}{
"last_refreshed_at": now,
"next_refresh_at":   next,
})
source.LastRefreshedAt = &now
source.NextRefreshAt = next
source.StreamCount = len(entries)
return nil
}

// channelLink remembers which stream a channel pointed to before a source's
// streams are replaced, so the link can be rebuilt afterwards.
type channelLink struct {
ChannelID uint
URL       string
TvgID     string
Name      string
}

// replaceSourceStreams swaps all streams of a source for the given entries and
// re-attaches channels that pointed to the old streams. A channel is matched to
// the new stream with the same URL, else the same tvg-id, else the same name.
// Channels with no match end up with a NULL stream_id.
func (h *Handler) replaceSourceStreams(sourceID uint, entries []m3u.Entry) {
var links []channelLink
h.db.Raw(
`SELECT c.id AS channel_id, s.url AS url, s.tvg_id AS tvg_id, s.name AS name
FROM channels c JOIN streams s ON s.id = c.stream_id
WHERE s.source_id = ? AND s.deleted_at IS NULL AND c.deleted_at IS NULL`,
sourceID,
).Scan(&links)

h.db.Exec(
`UPDATE channels SET stream_id = NULL WHERE stream_id IN (SELECT id FROM streams WHERE source_id = ?)`,
sourceID,
)
h.db.Where("source_id = ?", sourceID).Delete(&models.Stream{})
h.importStreams(sourceID, entries)

if len(links) == 0 {
return
}
var streams []models.Stream
h.db.Where("source_id = ?", sourceID).Find(&streams)
byURL := make(map[string]uint, len(streams))
byTvg := make(map[string]uint, len(streams))
byName := make(map[string]uint, len(streams))
for _, s := range streams {
if _, ok := byURL[s.URL]; !ok {
byURL[s.URL] = s.ID
}
if _, ok := byTvg[s.TvgID]; !ok && s.TvgID != "" {
byTvg[s.TvgID] = s.ID
}
if _, ok := byName[s.Name]; !ok {
byName[s.Name] = s.ID
}
}
for _, l := range links {
id, ok := byURL[l.URL]
if !ok && l.TvgID != "" {
id, ok = byTvg[l.TvgID]
}
if !ok {
id, ok = byName[l.Name]
}
if ok {
h.db.Model(&models.Channel{}).Where("id = ?", l.ChannelID).Update("stream_id", id)
}
}
}

// importStreams bulk-inserts stream entries in batches.
func (h *Handler) importStreams(sourceID uint, entries []m3u.Entry) {
const batchSize = 500
batch := make([]models.Stream, 0, batchSize)

flush := func() {
if len(batch) > 0 {
h.db.Create(&batch)
batch = batch[:0]
}
}

for _, e := range entries {
batch = append(batch, models.Stream{
SourceID: sourceID,
Name:     e.Name,
URL:      e.URL,
Group:    e.Group,
Logo:     e.Logo,
TvgID:    e.TvgID,
TvgName:  e.TvgName,
})
if len(batch) >= batchSize {
flush()
}
}
flush()
}

// ── handlers ──────────────────────────────────────────────────────────────────

func (h *Handler) ListSources(c *gin.Context) {
var sources []models.Source
h.db.Find(&sources)

for i := range sources {
var count int64
h.db.Model(&models.Stream{}).Where("source_id = ? AND deleted_at IS NULL", sources[i].ID).Count(&count)
sources[i].StreamCount = int(count)
}

c.JSON(http.StatusOK, sources)
}

func (h *Handler) CreateSource(c *gin.Context) {
ct := c.ContentType()

var source models.Source
var entries []m3u.Entry

if strings.Contains(ct, "multipart/form-data") {
name := c.PostForm("name")

file, header, err := c.Request.FormFile("file")
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "file is required for multipart uploads"})
return
}
defer file.Close()

if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot create uploads directory"})
return
}

// Sanitize filename to prevent path traversal.
safeFilename := filepath.Base(header.Filename)
destPath := filepath.Join(uploadsDir, fmt.Sprintf("%d-%s", time.Now().UnixNano(), safeFilename))

var buf bytes.Buffer
if _, err := io.Copy(&buf, file); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to read uploaded file"})
return
}

if err := os.WriteFile(destPath, buf.Bytes(), 0o644); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save uploaded file"})
return
}

entries, err = m3u.Parse(bytes.NewReader(buf.Bytes()))
if err != nil {
_ = os.Remove(destPath)
c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse M3U file: " + err.Error()})
return
}

if name == "" {
name = safeFilename
}
source = models.Source{Name: name, FilePath: destPath}

} else {
var req struct {
Name                 string `json:"name"`
URL                  string `json:"url"`
UserAgent            string `json:"user_agent"`
RefreshIntervalHours int    `json:"refresh_interval_hours"`
RefreshCron          string `json:"refresh_cron"`
}
if err := c.ShouldBindJSON(&req); err != nil || req.URL == "" {
c.JSON(http.StatusBadRequest, gin.H{"error": "url is required"})
return
}

// Validate cron expression if provided.
if req.RefreshCron != "" {
if _, err := nextCronTime(req.RefreshCron, time.Now()); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cron expression: " + err.Error()})
return
}
}

var err error
entries, err = fetchAndParseM3U(req.URL, req.UserAgent)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "failed to fetch/parse M3U: " + err.Error()})
return
}

name := req.Name
if name == "" {
name = req.URL
}
source = models.Source{
Name:                 name,
URL:                  req.URL,
UserAgent:            req.UserAgent,
RefreshIntervalHours: req.RefreshIntervalHours,
RefreshCron:          req.RefreshCron,
}
}

if err := h.db.Create(&source).Error; err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create source"})
return
}

h.importStreams(source.ID, entries)
source.StreamCount = len(entries)

// Set initial refresh timestamps for URL sources.
if source.URL != "" {
now := time.Now()
source.LastRefreshedAt = &now
source.NextRefreshAt = computeNextRefresh(&source, now)
h.db.Model(&source).Updates(map[string]interface{}{
"last_refreshed_at": source.LastRefreshedAt,
"next_refresh_at":   source.NextRefreshAt,
})
}

c.JSON(http.StatusCreated, source)
}

func (h *Handler) UpdateSource(c *gin.Context) {
var source models.Source
if err := h.db.First(&source, c.Param("id")).Error; err != nil {
c.JSON(http.StatusNotFound, gin.H{"error": "source not found"})
return
}

// File sources: only name can be changed.
if source.FilePath != "" {
var req struct {
Name string `json:"name"`
}
if err := c.ShouldBindJSON(&req); err == nil && req.Name != "" {
source.Name = req.Name
h.db.Save(&source)
}
var count int64
h.db.Model(&models.Stream{}).Where("source_id = ? AND deleted_at IS NULL", source.ID).Count(&count)
source.StreamCount = int(count)
c.JSON(http.StatusOK, source)
return
}

var req struct {
Name                 string `json:"name"`
URL                  string `json:"url"`
UserAgent            string `json:"user_agent"`
RefreshIntervalHours int    `json:"refresh_interval_hours"`
RefreshCron          string `json:"refresh_cron"`
}
if err := c.ShouldBindJSON(&req); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
return
}

// Validate cron expression if provided.
if req.RefreshCron != "" {
if _, err := nextCronTime(req.RefreshCron, time.Now()); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "invalid cron expression: " + err.Error()})
return
}
}

urlChanged := req.URL != "" && req.URL != source.URL

if req.Name != "" {
source.Name = req.Name
}
if req.URL != "" {
source.URL = req.URL
}
source.UserAgent = req.UserAgent
source.RefreshIntervalHours = req.RefreshIntervalHours
source.RefreshCron = req.RefreshCron
source.NextRefreshAt = computeNextRefresh(&source, time.Now())

if urlChanged {
entries, err := fetchAndParseM3U(source.URL, source.UserAgent)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "failed to fetch/parse M3U: " + err.Error()})
return
}
h.replaceSourceStreams(source.ID, entries)
source.StreamCount = len(entries)
now := time.Now()
source.LastRefreshedAt = &now
} else {
var count int64
h.db.Model(&models.Stream{}).Where("source_id = ? AND deleted_at IS NULL", source.ID).Count(&count)
source.StreamCount = int(count)
}

h.db.Save(&source)
c.JSON(http.StatusOK, source)
}

func (h *Handler) DeleteSource(c *gin.Context) {
var source models.Source
if err := h.db.First(&source, c.Param("id")).Error; err != nil {
c.JSON(http.StatusNotFound, gin.H{"error": "source not found"})
return
}

// Nullify stream_id on channels that referenced this source's streams.
h.db.Exec(
`UPDATE channels SET stream_id = NULL WHERE stream_id IN (SELECT id FROM streams WHERE source_id = ?)`,
source.ID,
)

h.db.Where("source_id = ?", source.ID).Delete(&models.Stream{})
h.db.Delete(&source)

if source.FilePath != "" {
_ = os.Remove(source.FilePath)
}

c.JSON(http.StatusOK, gin.H{"message": "source deleted"})
}

func (h *Handler) RefreshSource(c *gin.Context) {
var source models.Source
if err := h.db.First(&source, c.Param("id")).Error; err != nil {
c.JSON(http.StatusNotFound, gin.H{"error": "source not found"})
return
}

if source.URL != "" {
if err := h.doRefreshSource(&source); err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to refresh: " + err.Error()})
return
}
c.JSON(http.StatusOK, source)
return
}

// File source: re-parse stored file.
f, err := os.Open(source.FilePath)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "cannot open source file"})
return
}
defer f.Close()

entries, err := m3u.Parse(f)
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse M3U: " + err.Error()})
return
}

h.replaceSourceStreams(source.ID, entries)
source.StreamCount = len(entries)
c.JSON(http.StatusOK, source)
}
