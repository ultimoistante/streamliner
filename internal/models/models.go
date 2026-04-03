package models

import (
	"time"

	"gorm.io/gorm"
)

// Source represents an M3U source (URL or uploaded file).
type Source struct {
	ID                   uint           `gorm:"primaryKey" json:"id"`
	Name                 string         `gorm:"not null" json:"name"`
	URL                  string         `json:"url"`
	FilePath             string         `json:"file_path,omitempty"`
	UserAgent            string         `json:"user_agent"`
	RefreshIntervalHours int            `gorm:"default:0" json:"refresh_interval_hours"`
	RefreshCron          string         `json:"refresh_cron"`
	LastRefreshedAt      *time.Time     `json:"last_refreshed_at"`
	NextRefreshAt        *time.Time     `json:"next_refresh_at"`
	StreamCount          int            `gorm:"-" json:"stream_count"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`
}

// Stream represents a single entry parsed from an M3U source.
type Stream struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	SourceID  uint           `gorm:"not null;index" json:"source_id"`
	Name      string         `gorm:"not null" json:"name"`
	URL       string         `gorm:"not null" json:"url"`
	Group     string         `gorm:"index" json:"group"`
	Logo      string         `json:"logo"`
	TvgID     string         `json:"tvg_id"`
	TvgName   string         `json:"tvg_name"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Source    *Source        `gorm:"foreignKey:SourceID" json:"source,omitempty"`
}

// User holds login credentials for the UI.
type User struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	Username       string     `gorm:"not null;uniqueIndex" json:"username"`
	PasswordHash   string     `gorm:"not null" json:"-"`
	SessionToken   string     `gorm:"index" json:"-"`
	TokenExpiresAt *time.Time `json:"-"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Channel represents a user-created channel referencing a stream.
type Channel struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Number    int            `json:"number"`
	Logo      string         `json:"logo"`
	Group     string         `json:"group"`
	TvgID     string         `json:"tvg_id"`
	StreamID  *uint          `json:"stream_id"`
	Stream    *Stream        `gorm:"foreignKey:StreamID" json:"stream,omitempty"`
	SortOrder int            `gorm:"default:0;index" json:"sort_order"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
