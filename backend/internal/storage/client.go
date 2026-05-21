package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type Client struct {
	serverInternalURL string
	serverPublicURL   string
	jwtSecret         string
}

func NewClient(internalURL, publicURL, secret string) *Client {
	return &Client{
		serverInternalURL: internalURL,
		serverPublicURL:   publicURL,
		jwtSecret:         secret,
	}
}

type UploadResponse struct {
	Message          string    `json:"message"`
	FileID           uuid.UUID `json:"file_id"`
	OriginalFilename string    `json:"original_filename"`
	FileSize         int64     `json:"file_size"`
	ContentType      string    `json:"content_type"`
}

// generateStorageToken locally signs a JWT with user, file, action and role claims for the storage-server to verify.
func (c *Client) generateStorageToken(userID uuid.UUID, fileID uuid.UUID, action string, role string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.String(),
		"action":  action,
		"role":    role,
		"exp":     time.Now().Add(expiry).Unix(),
		"iat":     time.Now().Unix(),
	}

	if fileID != uuid.Nil {
		claims["file_id"] = fileID.String()
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(c.jwtSecret))
}

// UploadFile signs a short-lived upload token, builds a multipart post request, and sends the stream to the storage server.
func (c *Client) UploadFile(ctx context.Context, file io.Reader, filename string, contentType string, adminUserID uuid.UUID) (uuid.UUID, error) {
	// 1. Generate upload token (valid for 10 minutes)
	token, err := c.generateStorageToken(adminUserID, uuid.Nil, "upload", "admin", 10*time.Minute)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to sign upload token: %w", err)
	}

	// 2. Prepare multipart body
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create multipart form file: %w", err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to copy file reader to multipart: %w", err)
	}
	_ = writer.Close()

	// 3. Perform POST request
	reqURL := fmt.Sprintf("%s/storage/upload", c.serverInternalURL)
	req, err := http.NewRequestWithContext(ctx, "POST", reqURL, body)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to build upload HTTP request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+token)

	httpClient := &http.Client{Timeout: 1 * time.Hour} // Support large file uploads
	resp, err := httpClient.Do(req)
	if err != nil {
		return uuid.Nil, fmt.Errorf("upload HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return uuid.Nil, fmt.Errorf("storage server upload returned status %d: %s", resp.StatusCode, string(respBody))
	}

	// 4. Decode response
	var uploadResp UploadResponse
	if err := json.NewDecoder(resp.Body).Decode(&uploadResp); err != nil {
		return uuid.Nil, fmt.Errorf("failed to decode upload response JSON: %w", err)
	}

	return uploadResp.FileID, nil
}

// GetDownloadURL signs a short-lived download token and returns a public URL for fetching files.
func (c *Client) GetDownloadURL(fileID uuid.UUID, userID uuid.UUID, role string) (string, error) {
	token, err := c.generateStorageToken(userID, fileID, "download", role, 15*time.Minute)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/storage/files/%s?token=%s", c.serverPublicURL, fileID.String(), token), nil
}

// GetStreamURL signs a stream token and returns a public URL for Range-request video playback.
func (c *Client) GetStreamURL(fileID uuid.UUID, userID uuid.UUID, role string) (string, error) {
	token, err := c.generateStorageToken(userID, fileID, "stream", role, 3*time.Hour) // Longer expiry for streaming playback
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/storage/stream/%s?token=%s", c.serverPublicURL, fileID.String(), token), nil
}

// DeleteFile signs an admin delete token and makes a DELETE call to the storage server.
func (c *Client) DeleteFile(ctx context.Context, fileID uuid.UUID) error {
	// 1. Generate delete token (valid for 2 minutes)
	systemAdminID := uuid.Nil // System system operations use nil UUID
	token, err := c.generateStorageToken(systemAdminID, fileID, "delete", "admin", 2*time.Minute)
	if err != nil {
		return fmt.Errorf("failed to sign delete token: %w", err)
	}

	// 2. Perform DELETE request
	reqURL := fmt.Sprintf("%s/storage/files/%s", c.serverInternalURL, fileID.String())
	req, err := http.NewRequestWithContext(ctx, "DELETE", reqURL, nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	httpClient := &http.Client{Timeout: 30 * time.Second}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("delete HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("storage server delete returned status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}
