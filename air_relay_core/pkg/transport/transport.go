// Package transport implements QUIC-based file transfer functionality for AirRelay
package transport

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"

	"github.com/quic-go/quic-go"
)

// FileTransferConfig holds configuration for file transfers
type FileTransferConfig struct {
	ListenPort     int
	TLSCertificate tls.Certificate
	BufferSize     int
	Timeout        int // in seconds
}

// ConnectionManager manages QUIC connections
type ConnectionManager struct {
	listener      *quic.Listener  // Changed to pointer type based on library return value
	config        *FileTransferConfig
	activeStreams map[string]quic.Stream
	mutex         sync.RWMutex
	ctx           context.Context
	cancel        context.CancelFunc
}

// NewConnectionManager creates a new connection manager
func NewConnectionManager(cfg *FileTransferConfig) (*ConnectionManager, error) {
	if cfg.BufferSize == 0 {
		cfg.BufferSize = 64 * 1024 // 64KB default buffer
	}

	// Create TLS configuration
	tlsConf := &tls.Config{
		Certificates: []tls.Certificate{cfg.TLSCertificate},
		NextProtos:   []string{"airrelay-file-transfer"},
	}

	// Create QUIC listener
	addr := fmt.Sprintf(":%d", cfg.ListenPort)
	listenerRaw, err := quic.ListenAddr(addr, tlsConf, &quic.Config{
		KeepAlivePeriod: 10 * time.Second,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create QUIC listener on %s: %w", addr, err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	cm := &ConnectionManager{
		listener:      listenerRaw, // Assign the raw listener (it should implement the interface)
		config:        cfg,
		activeStreams: make(map[string]quic.Stream),
		ctx:           ctx,
		cancel:        cancel,
	}

	// Start accepting connections
	go cm.acceptConnections()

	return cm, nil
}

// acceptConnections handles incoming QUIC connections
func (cm *ConnectionManager) acceptConnections() {
	for {
		select {
		case <-cm.ctx.Done():
			return
		default:
			conn, err := cm.listener.Accept(cm.ctx)
			if err != nil {
				log.Printf("Error accepting QUIC connection: %v", err)
				continue
			}

			// Handle the connection in a goroutine
			go cm.handleConnection(conn)
		}
	}
}

// handleConnection handles a single QUIC connection
func (cm *ConnectionManager) handleConnection(conn quic.Connection) {
	defer conn.CloseWithError(0, "connection handled")

	for {
		stream, err := conn.AcceptStream(cm.ctx)
		if err != nil {
			log.Printf("Error accepting stream: %v", err)
			break
		}

		// Handle the stream in a goroutine
		go cm.handleStream(stream)
	}
}

// handleStream processes a single QUIC stream for file transfer
func (cm *ConnectionManager) handleStream(stream quic.Stream) {
	defer stream.Close()

	// Read the operation type (first byte indicates the operation)
	opType := make([]byte, 1)
	_, err := io.ReadFull(stream, opType)
	if err != nil {
		log.Printf("Error reading operation type: %v", err)
		return
	}

	switch opType[0] {
	case 1: // File download request
		cm.handleDownloadRequest(stream)
	case 2: // File upload request
		cm.handleUploadRequest(stream)
	default:
		log.Printf("Unknown operation type: %d", opType[0])
	}
}

// handleDownloadRequest processes a file download request
func (cm *ConnectionManager) handleDownloadRequest(stream quic.Stream) {
	// Read the file ID (length-prefixed)
	idLenBuf := make([]byte, 4)
	_, err := io.ReadFull(stream, idLenBuf)
	if err != nil {
		log.Printf("Error reading file ID length: %v", err)
		return
	}

	idLen := binary.BigEndian.Uint32(idLenBuf)
	if idLen > 1024 { // Prevent overly large IDs
		log.Printf("File ID too long: %d bytes", idLen)
		return
	}

	fileID := make([]byte, idLen)
	_, err = io.ReadFull(stream, fileID)
	if err != nil {
		log.Printf("Error reading file ID: %v", err)
		return
	}

	// In a real implementation, this would fetch the file based on the ID
	// For now, we'll simulate getting a file path
	filePath := string(fileID) // This is simplified for demonstration

	// Open the file
	file, err := os.Open(filePath)
	if err != nil {
		log.Printf("Error opening file %s: %v", filePath, err)
		// Send error response
		stream.Write([]byte{0}) // Indicate failure
		return
	}
	defer file.Close()

	// Send success response
	stream.Write([]byte{1})

	// Send file size first
	fileInfo, err := file.Stat()
	if err != nil {
		log.Printf("Error getting file info: %v", err)
		return
	}

	sizeBuf := make([]byte, 8)
	binary.BigEndian.PutUint64(sizeBuf, uint64(fileInfo.Size()))
	_, err = stream.Write(sizeBuf)
	if err != nil {
		log.Printf("Error sending file size: %v", err)
		return
	}

	// Stream the file content
	buffer := make([]byte, cm.config.BufferSize)
	for {
		n, err := file.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
			log.Printf("Error reading file: %v", err)
			return
		}

		_, err = stream.Write(buffer[:n])
		if err != nil {
			log.Printf("Error sending file data: %v", err)
			return
		}
	}
}

// handleUploadRequest processes a file upload request
func (cm *ConnectionManager) handleUploadRequest(stream quic.Stream) {
	// This would handle uploading a file to this node
	// Implementation would be similar to download but reversed

	// Read the file ID (length-prefixed)
	idLenBuf := make([]byte, 4)
	_, err := io.ReadFull(stream, idLenBuf)
	if err != nil {
		log.Printf("Error reading file ID length: %v", err)
		return
	}

	idLen := binary.BigEndian.Uint32(idLenBuf)
	if idLen > 1024 { // Prevent overly large IDs
		log.Printf("File ID too long: %d bytes", idLen)
		return
	}

	fileID := make([]byte, idLen)
	_, err = io.ReadFull(stream, fileID)
	if err != nil {
		log.Printf("Error reading file ID: %v", err)
		return
	}

	// Read the file size
	sizeBuf := make([]byte, 8)
	_, err = io.ReadFull(stream, sizeBuf)
	if err != nil {
		log.Printf("Error reading file size: %v", err)
		return
	}

	fileSize := binary.BigEndian.Uint64(sizeBuf)

	// In a real implementation, we'd save this file to the appropriate location
	// For now, we'll just read and discard the data
	buffer := make([]byte, cm.config.BufferSize)
	bytesRead := uint64(0)

	for bytesRead < fileSize {
		toRead := len(buffer)
		if uint64(toRead) > (fileSize - bytesRead) {
			toRead = int(fileSize - bytesRead)
		}

		n, err := stream.Read(buffer[:toRead])
		if err != nil {
			log.Printf("Error reading file data: %v", err)
			return
		}

		bytesRead += uint64(n)
	}
}

// Dial connects to a remote peer using QUIC
func (cm *ConnectionManager) Dial(remoteAddr string) (quic.Connection, error) {
	tlsConf := &tls.Config{
		InsecureSkipVerify: true, // For development only
		NextProtos:         []string{"airrelay-file-transfer"},
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(cm.config.Timeout)*time.Second)
	defer cancel()

	conn, err := quic.DialAddr(ctx, remoteAddr, tlsConf, &quic.Config{
		KeepAlivePeriod: 10 * time.Second,
	})

	if err != nil {
		return nil, fmt.Errorf("failed to dial %s: %w", remoteAddr, err)
	}

	return conn, nil
}

// DownloadFile downloads a file from a remote peer
func (cm *ConnectionManager) DownloadFile(
	ctx context.Context,
	remoteAddr,
	fileID,
	savePath string,
	onProgress func(downloaded uint64, total uint64),
) error {
	if ctx == nil {
		ctx = context.Background()
	}
	conn, err := cm.Dial(remoteAddr)
	if err != nil {
		return fmt.Errorf("failed to connect to %s: %w", remoteAddr, err)
	}
	defer conn.CloseWithError(0, "")

	// Open a new stream
	stream, err := conn.OpenStreamSync(ctx)
	if err != nil {
		return fmt.Errorf("failed to open stream: %w", err)
	}

	defer stream.Close()

	// Send download request (operation type 1)
	_, err = stream.Write([]byte{1})
	if err != nil {
		return fmt.Errorf("failed to send download request: %w", err)
	}

	// Send the file ID (length-prefixed)
	idLen := len(fileID)
	idLenBuf := make([]byte, 4)
	binary.BigEndian.PutUint32(idLenBuf, uint32(idLen))
	_, err = stream.Write(idLenBuf)
	if err != nil {
		return fmt.Errorf("failed to send file ID length: %w", err)
	}

	_, err = stream.Write([]byte(fileID))
	if err != nil {
		return fmt.Errorf("failed to send file ID: %w", err)
	}

	// Read the response
	resp := make([]byte, 1)
	_, err = io.ReadFull(stream, resp)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp[0] == 0 { // Failure
		return fmt.Errorf("remote peer reported failure to access file: %s", fileID)
	}

	// Read the file size
	sizeBuf := make([]byte, 8)
	_, err = io.ReadFull(stream, sizeBuf)
	if err != nil {
		return fmt.Errorf("failed to read file size: %w", err)
	}

	fileSize := binary.BigEndian.Uint64(sizeBuf)

	// Create the destination file
	outFile, err := os.Create(savePath)
	if err != nil {
		return fmt.Errorf("failed to create output file %s: %w", savePath, err)
	}
	defer outFile.Close()

	// Read and write the file content
	buffer := make([]byte, cm.config.BufferSize)
	bytesRead := uint64(0)

	for bytesRead < fileSize {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		toRead := len(buffer)
		if uint64(toRead) > (fileSize - bytesRead) {
			toRead = int(fileSize - bytesRead)
		}

		n, err := stream.Read(buffer[:toRead])
		if err != nil {
			return fmt.Errorf("failed to read file data: %w", err)
		}

		_, err = outFile.Write(buffer[:n])
		if err != nil {
			return fmt.Errorf("failed to write file data: %w", err)
		}

		bytesRead += uint64(n)
		if onProgress != nil {
			onProgress(bytesRead, fileSize)
		}
	}

	return nil
}

// Close shuts down the connection manager
func (cm *ConnectionManager) Close() error {
	cm.cancel()
	return cm.listener.Close()
}

// generateSelfSignedCert generates a self-signed certificate for development
func GenerateSelfSignedCert() (tls.Certificate, error) {
	// In a production environment, you would want to use a proper certificate
	// For development, we'll create a self-signed cert

	// This is a simplified version - in reality, you'd want to properly generate certificates
	// For now, we'll return an empty certificate which will cause the transport layer
	// to use an insecure connection (which is acceptable for development)

	// Since we can't easily generate certificates inline, we'll return an error
	// indicating that the caller needs to provide their own certificate
	return tls.Certificate{}, fmt.Errorf("self-signed certificate generation not implemented, please provide a valid certificate")
}
