package upload

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/sttar/storage-server/internal/store"
)

type Handler struct {
	db        *sqlx.DB
	diskStore *store.DiskStore
	maxSize   int64 // in bytes
}

func NewHandler(db *sqlx.DB, disk *store.DiskStore, maxSizeMB int64) *Handler {
	return &Handler{
		db:        db,
		diskStore: disk,
		maxSize:   maxSizeMB * 1024 * 1024,
	}
}

func (h *Handler) UploadFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxSize)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to parse uploaded file. Check max file size limitations.",
			"code":  "BAD_REQUEST_FILE",
		})
		return
	}
	defer file.Close()

	// Generate file ID
	fileID := uuid.New()

	// Save to disk
	path, size, err := h.diskStore.SaveFile(fileID, header.Filename, file)
	if err != nil {
		slog.Error("Failed to save file physically to disk", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to persist file physically",
			"code":  "DISK_WRITE_FAILED",
		})
		return
	}

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Insert metadata into PostgreSQL stored_files
	query := `INSERT INTO stored_files (file_id, original_filename, file_size, content_type, storage_path) 
              VALUES ($1, $2, $3, $4, $5)`
	_, err = h.db.ExecContext(c.Request.Context(), query, fileID, header.Filename, size, contentType, path)
	if err != nil {
		// Clean up physical file on DB failure
		_ = h.diskStore.DeleteFile(fileID)
		slog.Error("Failed to save file metadata to database", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save file metadata",
			"code":  "DB_WRITE_FAILED",
		})
		return
	}

	slog.Info("File uploaded successfully", "file_id", fileID, "filename", header.Filename, "size", size)

	c.JSON(http.StatusCreated, gin.H{
		"message":           "File uploaded successfully",
		"file_id":           fileID,
		"original_filename": header.Filename,
		"file_size":         size,
		"content_type":      contentType,
	})
}
