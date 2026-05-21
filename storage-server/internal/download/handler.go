package download

import (
	"database/sql"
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
}

func NewHandler(db *sqlx.DB, disk *store.DiskStore) *Handler {
	return &Handler{
		db:        db,
		diskStore: disk,
	}
}

type MetadataResponse struct {
	FileID           uuid.UUID `db:"file_id" json:"file_id"`
	OriginalFilename string    `db:"original_filename" json:"original_filename"`
	FileSize         int64     `db:"file_size" json:"file_size"`
	ContentType      string    `db:"content_type" json:"content_type"`
	CreatedAt        string    `db:"created_at" json:"created_at"`
}

func (h *Handler) GetMetadata(c *gin.Context) {
	fileIDStr := c.Param("file_id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file UUID format",
			"code":  "INVALID_UUID",
		})
		return
	}

	var meta MetadataResponse
	query := `SELECT file_id, original_filename, file_size, content_type, created_at 
              FROM stored_files WHERE file_id = $1`
	err = h.db.GetContext(c.Request.Context(), &meta, query, fileID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "File metadata not found in database",
			"code":  "FILE_NOT_FOUND",
		})
		return
	} else if err != nil {
		slog.Error("Database fetch error for file metadata", "file_id", fileID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database lookup failed",
			"code":  "DB_READ_FAILED",
		})
		return
	}

	c.JSON(http.StatusOK, meta)
}

func (h *Handler) DownloadFile(c *gin.Context) {
	fileIDStr := c.Param("file_id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file UUID format",
			"code":  "INVALID_UUID",
		})
		return
	}

	// 1. Locate physical details from local disk crawler
	details, err := h.diskStore.GetFile(fileID)
	if err != nil {
		slog.Warn("Physical file not found in storage directory", "file_id", fileID, "error", err)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Physical file not found on disk",
			"code":  "FILE_NOT_FOUND_ON_DISK",
		})
		return
	}

	// 2. Fetch contentType from DB to be precise
	var contentType string
	_ = h.db.GetContext(c.Request.Context(), &contentType, "SELECT content_type FROM stored_files WHERE file_id = $1", fileID)
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// 3. Set headers for file attachment downloads
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename=\""+details.OriginalFilename+"\"")
	c.Header("Content-Type", contentType)
	c.Header("Content-Length", string(details.FileSize))

	// Serve the file directly
	c.File(details.AbsolutePath)
}

func (h *Handler) DeleteFile(c *gin.Context) {
	fileIDStr := c.Param("file_id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file UUID format",
			"code":  "INVALID_UUID",
		})
		return
	}

	tx, err := h.db.BeginTxx(c.Request.Context(), nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to open database transaction",
			"code":  "DB_TRANSACTION_FAILED",
		})
		return
	}
	defer tx.Rollback()

	// 1. Delete DB metadata
	result, err := tx.ExecContext(c.Request.Context(), "DELETE FROM stored_files WHERE file_id = $1", fileID)
	if err != nil {
		slog.Error("Database failed to delete file metadata", "file_id", fileID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database deletion failed",
			"code":  "DB_WRITE_FAILED",
		})
		return
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "File not found in database",
			"code":  "FILE_NOT_FOUND",
		})
		return
	}

	// 2. Physically remove folder from disk
	err = h.diskStore.DeleteFile(fileID)
	if err != nil {
		slog.Error("Failed to physically remove file from disk", "file_id", fileID, "error", err)
		// We proceed as metadata is already transactionally deleted, but return status warn or clear message
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to commit database changes",
			"code":  "DB_COMMIT_FAILED",
		})
		return
	}

	slog.Info("File deleted successfully", "file_id", fileID)
	c.JSON(http.StatusOK, gin.H{
		"message": "File deleted successfully",
		"file_id": fileID,
	})
}
