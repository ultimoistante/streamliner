package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Handler holds shared dependencies for all API handlers.
type Handler struct {
	db *gorm.DB
}

// SetupRoutes registers all API and output routes on the provided engine.
func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
	}))

	h := &Handler{db: db}

	// ── Public auth routes ────────────────────────────────────────────────────
	authGroup := r.Group("/api/auth")
	{
		authGroup.GET("/status", h.GetAuthStatus)
		authGroup.POST("/setup", h.Setup)
		authGroup.POST("/login", h.Login)
	}

	// ── Protected API routes ──────────────────────────────────────────────────
	api := r.Group("/api", h.AuthRequired())
	{
		// Auth
		api.POST("/auth/logout", h.Logout)

		// Server info (public-ish but guarded so it loads after login)
		api.GET("/server-info", h.ServerInfo)

		// Sources
		api.GET("/sources", h.ListSources)
		api.POST("/sources", h.CreateSource)
		api.PUT("/sources/:id", h.UpdateSource)
		api.DELETE("/sources/:id", h.DeleteSource)
		api.POST("/sources/:id/refresh", h.RefreshSource)

		// Streams
		api.GET("/streams", h.ListStreams)
		api.GET("/streams/groups", h.ListStreamGroups)

		// Channels
		api.GET("/channels", h.ListChannels)
		api.POST("/channels", h.CreateChannel)
		api.PUT("/channels/reorder", h.ReorderChannels)
		api.PUT("/channels/:id", h.UpdateChannel)
		api.DELETE("/channels/:id", h.DeleteChannel)

		// Backup / Restore
		api.GET("/backup", h.Backup)
		api.POST("/restore", h.Restore)
	}

	// Output endpoints — intentionally public so IPTV players can access them.
	r.GET("/output/m3u", h.OutputM3U)
	r.GET("/output/m3u8", h.OutputM3U8)

	// Start background scheduler for periodic source refreshes.
	h.StartScheduler()
}
