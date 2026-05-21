package stream

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"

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

func (h *Handler) StreamFile(c *gin.Context) {
	fileIDStr := c.Param("file_id")
	fileID, err := uuid.Parse(fileIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid file UUID format",
			"code":  "INVALID_UUID",
		})
		return
	}

	// 1. Locate physical details
	details, err := h.diskStore.GetFile(fileID)
	if err != nil {
		slog.Warn("Physical file not found for streaming", "file_id", fileID, "error", err)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Video file not found physically",
			"code":  "FILE_NOT_FOUND",
		})
		return
	}

	// 2. Fetch contentType from DB
	var contentType string
	_ = h.db.GetContext(c.Request.Context(), &contentType, "SELECT content_type FROM stored_files WHERE file_id = $1", fileID)
	if contentType == "" {
		contentType = "video/mp4" // Default to MP4 streaming
	}

	// 3. Open the file
	file, err := os.Open(details.AbsolutePath)
	if err != nil {
		slog.Error("Failed to open file for streaming", "path", details.AbsolutePath, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to access video stream source",
			"code":  "STREAM_ACCESS_FAILED",
		})
		return
	}
	defer file.Close()

	fileSize := details.FileSize
	rangeHeader := c.GetHeader("Range")

	// If no Range header, serve the full file with 200 OK
	if rangeHeader == "" {
		c.Header("Content-Type", contentType)
		c.Header("Content-Length", strconv.FormatInt(fileSize, 10))
		c.Header("Accept-Ranges", "bytes")
		c.Status(http.StatusOK)

		_, err = io.Copy(c.Writer, file)
		if err != nil {
			slog.Error("Error streaming full file content", "file_id", fileID, "error", err)
		}
		return
	}

	// Parse range header e.g., "bytes=0-1023", "bytes=2048-"
	rangeSpec := strings.TrimPrefix(rangeHeader, "bytes=")
	parts := strings.Split(rangeSpec, "-")
	if len(parts) != 2 {
		c.JSON(http.StatusRequestedRangeNotSatisfiable, gin.H{
			"error": "Invalid Range header format",
			"code":  "INVALID_RANGE",
		})
		return
	}

	var start, end int64
	var parseErr error

	// Parse start byte
	startStr := strings.TrimSpace(parts[0])
	if startStr == "" {
		start = 0
	} else {
		start, parseErr = strconv.ParseInt(startStr, 10, 64)
		if parseErr != nil || start < 0 || start >= fileSize {
			c.Status(http.StatusRequestedRangeNotSatisfiable)
			return
		}
	}

	// Parse end byte
	endStr := strings.TrimSpace(parts[1])
	if endStr == "" {
		end = fileSize - 1
	} else {
		end, parseErr = strconv.ParseInt(endStr, 10, 64)
		if parseErr != nil || end < start || end >= fileSize {
			end = fileSize - 1
		}
	}

	// Seek to the starting byte
	_, err = file.Seek(start, io.SeekStart)
	if err != nil {
		slog.Error("Failed to seek file stream location", "file_id", fileID, "start", start, "error", err)
		c.Status(http.StatusInternalServerError)
		return
	}

	chunkSize := end - start + 1

	// Set range streaming headers
	c.Header("Content-Type", contentType)
	c.Header("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, fileSize))
	c.Header("Accept-Ranges", "bytes")
	c.Header("Content-Length", strconv.FormatInt(chunkSize, 10))
	c.Status(http.StatusPartialContent)

	// Direct seek chunk copy using constant memory (no full buffers)
	_, err = io.CopyN(c.Writer, file, chunkSize)
	if err != nil {
		// Connection aborts are common during seek playback, log as debug level
		slog.Debug("Range stream chunk ended", "file_id", fileID, "start", start, "end", end, "error", err)
	}
}
