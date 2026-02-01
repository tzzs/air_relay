// Package storage handles file operations, chunking, and hash verification for AirRelay
package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// FileMetadata contains metadata about a file
type FileMetadata struct {
	ID          string
	Path        string
	Size        int64
	Name        string
	Hash        string
	ChunkCount  int
	CreatedAt   int64
	ContentType string
}

// FileManager handles file operations and metadata management
type FileManager struct {
	baseDir string
}

// NewFileManager creates a new file manager with the specified base directory
func NewFileManager(baseDir string) (*FileManager, error) {
	// Create the base directory if it doesn't exist
	err := os.MkdirAll(baseDir, 0755)
	if err != nil {
		return nil, fmt.Errorf("failed to create base directory %s: %w", baseDir, err)
	}

	return &FileManager{
		baseDir: baseDir,
	}, nil
}

// RegisterFile registers a file for sharing, calculates its hash, and returns metadata
func (fm *FileManager) RegisterFile(filePath string) (*FileMetadata, error) {
	// Check if file exists
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("file does not exist: %w", err)
	}

	// Calculate file hash
	hash, err := fm.calculateFileHash(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate file hash: %w", err)
	}

	// Generate a unique ID based on the file path and hash
	fileID := fm.generateFileID(filePath, hash)

	// Get the file name from the path
	fileName := filepath.Base(filePath)

	// Create file metadata
	metadata := &FileMetadata{
		ID:          fileID,
		Path:        filePath,
		Size:        fileInfo.Size(),
		Name:        fileName,
		Hash:        hash,
		ChunkCount:  int((fileInfo.Size() + (1024*1024 - 1)) / (1024 * 1024)), // Approximate 1MB chunks
		CreatedAt:   fileInfo.ModTime().Unix(),
		ContentType: fm.getContentType(fileName),
	}

	return metadata, nil
}

// GetFileBytes reads and returns a portion of a file
func (fm *FileManager) GetFileBytes(filePath string, offset, length int64) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	// Seek to the specified offset
	_, err = file.Seek(offset, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to seek to offset %d: %w", offset, err)
	}

	// Limit the reader to the specified length
	limitReader := io.LimitReader(file, length)

	// Read the bytes
	bytes, err := io.ReadAll(limitReader)
	if err != nil {
		return nil, fmt.Errorf("failed to read %d bytes from offset %d: %w", length, offset, err)
	}

	return bytes, nil
}

// SaveFileFromStream saves data from an io.Reader to a file
func (fm *FileManager) SaveFileFromStream(data io.Reader, savePath string) error {
	// Create the directory for the save path if it doesn't exist
	dir := filepath.Dir(savePath)
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", savePath, err)
	}

	// Create the output file
	outFile, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("failed to create file %s: %w", savePath, err)
	}
	defer outFile.Close()

	// Copy data from reader to the output file
	_, err = io.Copy(outFile, data)
	if err != nil {
		return fmt.Errorf("failed to write data to %s: %w", savePath, err)
	}

	return nil
}

// ValidateFileHash checks if a file's hash matches the expected hash
func (fm *FileManager) ValidateFileHash(filePath, expectedHash string) (bool, error) {
	actualHash, err := fm.calculateFileHash(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to calculate file hash: %w", err)
	}

	return actualHash == expectedHash, nil
}

// calculateFileHash calculates the SHA256 hash of a file
func (fm *FileManager) calculateFileHash(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, file); err != nil {
		return "", fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// generateFileID creates a unique ID for a file based on its path and hash
func (fm *FileManager) generateFileID(filePath, fileHash string) string {
	// Combine file path and hash to create a unique identifier
	combined := filePath + fileHash
	hasher := sha256.New()
	hasher.Write([]byte(combined))

	return hex.EncodeToString(hasher.Sum(nil))
}

// getContentType attempts to determine the content type based on file extension
func (fm *FileManager) getContentType(fileName string) string {
	ext := filepath.Ext(fileName)
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".zip":
		return "application/zip"
	case ".mp4":
		return "video/mp4"
	case ".mp3":
		return "audio/mpeg"
	default:
		return "application/octet-stream"
	}
}

// GetFileInfo returns metadata for a registered file
func (fm *FileManager) GetFileInfo(fileID string) (*FileMetadata, error) {
	// This would normally look up in a registry, but for simplicity
	// we'll return an error indicating the file isn't registered
	return nil, fmt.Errorf("file ID %s not found in registry", fileID)
}

// DeleteTemporaryFiles removes temporary files from the storage directory
func (fm *FileManager) DeleteTemporaryFiles(prefix string) error {
	files, err := os.ReadDir(fm.baseDir)
	if err != nil {
		return fmt.Errorf("failed to read storage directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		if prefix != "" && !filepath.HasPrefix(file.Name(), prefix) {
			continue
		}

		// Skip if it's not a temporary file (you could define your own criteria)
		filePath := filepath.Join(fm.baseDir, file.Name())
		if err := os.Remove(filePath); err != nil {
			log.Printf("Warning: failed to delete temporary file %s: %v", filePath, err)
		}
	}

	return nil
}