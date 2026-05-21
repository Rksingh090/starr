package store

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/google/uuid"
)

type DiskStore struct {
	storageRoot string
}

func NewDiskStore(root string) (*DiskStore, error) {
	// Create storage root if it doesn't exist
	if err := os.MkdirAll(root, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage root directory: %w", err)
	}
	return &DiskStore{storageRoot: root}, nil
}

func (d *DiskStore) SaveFile(fileID uuid.UUID, originalFilename string, reader io.Reader) (string, int64, error) {
	// Create subfolder named after the fileID
	dirPath := filepath.Join(d.storageRoot, fileID.String())
	if err := os.MkdirAll(dirPath, 0755); err != nil {
		return "", 0, fmt.Errorf("failed to create file directory: %w", err)
	}

	// Clean original filename to prevent directory traversal
	cleanedFilename := filepath.Base(originalFilename)
	filePath := filepath.Join(dirPath, cleanedFilename)

	// Create and write file
	file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return "", 0, fmt.Errorf("failed to create target file: %w", err)
	}
	defer file.Close()

	written, err := io.Copy(file, reader)
	if err != nil {
		return "", 0, fmt.Errorf("failed to write file content to disk: %w", err)
	}

	return filePath, written, nil
}

type FileDetails struct {
	AbsolutePath     string
	OriginalFilename string
	FileSize         int64
}

func (d *DiskStore) GetFile(fileID uuid.UUID) (*FileDetails, error) {
	dirPath := filepath.Join(d.storageRoot, fileID.String())

	// List directory contents to find the original file
	files, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("file folder does not exist: %w", err)
	}

	if len(files) == 0 {
		return nil, fmt.Errorf("file not found in storage directory")
	}

	// Get first file (should be the only file in the directory)
	fileEntry := files[0]
	absPath := filepath.Join(dirPath, fileEntry.Name())
	info, err := fileEntry.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to read file metadata: %w", err)
	}

	return &FileDetails{
		AbsolutePath:     absPath,
		OriginalFilename: fileEntry.Name(),
		FileSize:         info.Size(),
	}, nil
}

func (d *DiskStore) DeleteFile(fileID uuid.UUID) error {
	dirPath := filepath.Join(d.storageRoot, fileID.String())
	err := os.RemoveAll(dirPath)
	if err != nil {
		return fmt.Errorf("failed to delete file folder: %w", err)
	}
	return nil
}
