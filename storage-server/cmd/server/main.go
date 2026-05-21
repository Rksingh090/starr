package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/sttar/storage-server/config"
	"github.com/sttar/storage-server/internal/auth"
	"github.com/sttar/storage-server/internal/download"
	"github.com/sttar/storage-server/internal/store"
	"github.com/sttar/storage-server/internal/stream"
	"github.com/sttar/storage-server/internal/upload"
)

func main() {
	// 1. Load Configurations
	cfg := config.Load()
	cfg.Validate()

	// 2. Initialize Logging
	var handler slog.Handler
	if cfg.Env == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	slog.Info("STTAR Custom File Storage Server starting up...")

	// 3. Initialize Shared Database (for stored_files registry updates)
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		slog.Error("Storage Server database connection critical failure", "error", err)
		log.Fatalf("Could not connect to database: %v", err)
	}
	defer db.Close()
	slog.Info("Storage Server database connected successfully")

	// 4. Initialize Disk Storage Directory
	diskStore, err := store.NewDiskStore(cfg.StorageRoot)
	if err != nil {
		slog.Error("Failed to initialize physical disk store", "error", err)
		log.Fatalf("Disk store error: %v", err)
	}
	slog.Info("Physical disk store initialized", "root", cfg.StorageRoot)

	// 5. Setup Gin engine
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(LoggerMiddleware())
	r.Use(CORSMiddleware())

	// Handlers
	uploadHandler := upload.NewHandler(db, diskStore, cfg.MaxFileSizeMB)
	downloadHandler := download.NewHandler(db, diskStore)
	streamHandler := stream.NewHandler(db, diskStore)

	// Routes group
	storage := r.Group("/storage")
	{
		// Health Check
		storage.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "STTAR Storage Server"})
		})

		// 1. Upload File
		storage.POST("/upload", auth.RequireStorageAuth(cfg.StorageJWTSecret, "upload"), uploadHandler.UploadFile)

		// 2. Download File
		storage.GET("/files/:file_id", auth.RequireStorageAuth(cfg.StorageJWTSecret, "download"), downloadHandler.DownloadFile)

		// 3. Get Metadata
		storage.GET("/files/:file_id/meta", auth.RequireStorageAuth(cfg.StorageJWTSecret, "download"), downloadHandler.GetMetadata)

		// 4. Stream Video / Audio
		storage.GET("/stream/:file_id", auth.RequireStorageAuth(cfg.StorageJWTSecret, "stream"), streamHandler.StreamFile)

		// 5. Delete File (Admin only)
		storage.DELETE("/files/:file_id", auth.RequireStorageAuth(cfg.StorageJWTSecret, "delete"), downloadHandler.DeleteFile)
	}

	// 6. Start HTTP Server
	slog.Info("Storage Server is listening", "port", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		slog.Error("Failed to run Storage Server", "error", err)
		log.Fatalf("Server startup failed: %v", err)
	}
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		slog.Info("Storage telemetry",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
		)
	}
}

func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, Range")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
