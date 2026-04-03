package main

import (
	"embed"
	"io"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"

	"streamliner/internal/api"
	"streamliner/internal/database"

	"github.com/gin-gonic/gin"
)

//go:embed all:frontend/dist
var frontendFS embed.FS

func main() {
	dsn := os.Getenv("DATABASE_PATH")
	if dsn == "" {
		dsn = "streamliner.db"
	}

	db, err := database.Init(dsn)
	if err != nil {
		log.Fatalf("database init: %v", err)
	}

	if err := os.MkdirAll("uploads", 0o755); err != nil {
		log.Fatalf("create uploads dir: %v", err)
	}

	r := gin.Default()
	api.SetupRoutes(r, db)

	// Serve the built SvelteKit SPA.
	distFS, err := fs.Sub(frontendFS, "frontend/dist")
	if err != nil {
		log.Fatalf("sub fs: %v", err)
	}

	r.NoRoute(func(c *gin.Context) {
		filePath := strings.TrimPrefix(c.Request.URL.Path, "/")

		// Try to serve an exact file from the embedded dist directory.
		// We read and write directly to avoid http.FileServer's redirect
		// behaviour, which can fight with Gin's router path-cleaning.
		if filePath != "" {
			f, err := distFS.Open(filePath)
			if err == nil {
				stat, sterr := f.Stat()
				if sterr == nil && !stat.IsDir() {
					data, rerr := io.ReadAll(f)
					f.Close()
					if rerr == nil {
						mType := mime.TypeByExtension(path.Ext(filePath))
						if mType == "" {
							mType = "application/octet-stream"
						}
						c.Data(http.StatusOK, mType, data)
						return
					}
				} else {
					f.Close()
				}
			}
		}

		// SPA fallback: let the SvelteKit client-side router handle the path.
		f, err := distFS.Open("index.html")
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		data, _ := io.ReadAll(f)
		f.Close()
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("Streamliner listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server: %v", err)
	}
}
