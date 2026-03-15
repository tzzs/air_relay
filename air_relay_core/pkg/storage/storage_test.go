package storage

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// helper: create a temp dir and a FileManager for a single test.
func newTestManager(t *testing.T) (*FileManager, string) {
	t.Helper()
	dir := t.TempDir()
	fm, err := NewFileManager(dir)
	if err != nil {
		t.Fatalf("NewFileManager: %v", err)
	}
	return fm, dir
}

// helper: write content to a temp file and return its path.
func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("writeTempFile: %v", err)
	}
	return path
}

// ─── NewFileManager ───────────────────────────────────────────────────────────

func TestNewFileManager_CreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "storage")
	fm, err := NewFileManager(dir)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if fm == nil {
		t.Fatal("expected non-nil FileManager")
	}
	if _, statErr := os.Stat(dir); os.IsNotExist(statErr) {
		t.Error("expected directory to be created")
	}
}

// ─── RegisterFile ─────────────────────────────────────────────────────────────

func TestRegisterFile_BasicMetadata(t *testing.T) {
	fm, dir := newTestManager(t)
	path := writeTempFile(t, dir, "hello.txt", "hello world")

	meta, err := fm.RegisterFile(path)
	if err != nil {
		t.Fatalf("RegisterFile: %v", err)
	}

	if meta.Name != "hello.txt" {
		t.Errorf("expected Name 'hello.txt', got %q", meta.Name)
	}
	if meta.Path != path {
		t.Errorf("expected Path %q, got %q", path, meta.Path)
	}
	if meta.Size != int64(len("hello world")) {
		t.Errorf("expected Size %d, got %d", len("hello world"), meta.Size)
	}
	if meta.Hash == "" {
		t.Error("expected non-empty Hash")
	}
	if meta.ID == "" {
		t.Error("expected non-empty ID")
	}
	if meta.ContentType != "text/plain" {
		t.Errorf("expected ContentType 'text/plain', got %q", meta.ContentType)
	}
}

func TestRegisterFile_DeterministicID(t *testing.T) {
	fm, dir := newTestManager(t)
	path := writeTempFile(t, dir, "data.bin", "fixed content")

	meta1, _ := fm.RegisterFile(path)
	meta2, _ := fm.RegisterFile(path)

	if meta1.ID != meta2.ID {
		t.Errorf("expected same ID for same file; got %q and %q", meta1.ID, meta2.ID)
	}
}

func TestRegisterFile_NonExistentFile(t *testing.T) {
	fm, _ := newTestManager(t)
	_, err := fm.RegisterFile("/this/does/not/exist.txt")
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

func TestRegisterFile_ChunkCount(t *testing.T) {
	fm, dir := newTestManager(t)

	// A 1-byte file should produce 1 chunk
	path := writeTempFile(t, dir, "tiny.bin", "x")
	meta, _ := fm.RegisterFile(path)
	if meta.ChunkCount != 1 {
		t.Errorf("expected 1 chunk for 1-byte file, got %d", meta.ChunkCount)
	}
}

// ─── GetFileBytes ─────────────────────────────────────────────────────────────

func TestGetFileBytes_FullRead(t *testing.T) {
	fm, dir := newTestManager(t)
	content := "abcdefghij"
	path := writeTempFile(t, dir, "seq.txt", content)

	data, err := fm.GetFileBytes(path, 0, int64(len(content)))
	if err != nil {
		t.Fatalf("GetFileBytes: %v", err)
	}
	if string(data) != content {
		t.Errorf("expected %q, got %q", content, string(data))
	}
}

func TestGetFileBytes_PartialRead(t *testing.T) {
	fm, dir := newTestManager(t)
	path := writeTempFile(t, dir, "seq2.txt", "0123456789")

	data, err := fm.GetFileBytes(path, 3, 4) // bytes 3-6 → "3456"
	if err != nil {
		t.Fatalf("GetFileBytes: %v", err)
	}
	if string(data) != "3456" {
		t.Errorf("expected '3456', got %q", string(data))
	}
}

func TestGetFileBytes_NonExistentFile(t *testing.T) {
	fm, _ := newTestManager(t)
	_, err := fm.GetFileBytes("/no/such/file.txt", 0, 10)
	if err == nil {
		t.Error("expected error for non-existent file")
	}
}

// ─── SaveFileFromStream ───────────────────────────────────────────────────────

func TestSaveFileFromStream_WritesData(t *testing.T) {
	fm, dir := newTestManager(t)
	savePath := filepath.Join(dir, "out", "result.txt")
	content := "stream content"

	err := fm.SaveFileFromStream(bytes.NewBufferString(content), savePath)
	if err != nil {
		t.Fatalf("SaveFileFromStream: %v", err)
	}

	got, err := os.ReadFile(savePath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != content {
		t.Errorf("expected %q, got %q", content, string(got))
	}
}

func TestSaveFileFromStream_CreatesIntermediateDirs(t *testing.T) {
	fm, dir := newTestManager(t)
	savePath := filepath.Join(dir, "a", "b", "c", "nested.txt")

	err := fm.SaveFileFromStream(strings.NewReader("data"), savePath)
	if err != nil {
		t.Fatalf("SaveFileFromStream should create intermediate dirs: %v", err)
	}
}

// ─── ValidateFileHash ─────────────────────────────────────────────────────────

func TestValidateFileHash_Match(t *testing.T) {
	fm, dir := newTestManager(t)
	path := writeTempFile(t, dir, "check.txt", "verify me")

	meta, _ := fm.RegisterFile(path)
	ok, err := fm.ValidateFileHash(path, meta.Hash)
	if err != nil {
		t.Fatalf("ValidateFileHash: %v", err)
	}
	if !ok {
		t.Error("expected hash to match")
	}
}

func TestValidateFileHash_Mismatch(t *testing.T) {
	fm, dir := newTestManager(t)
	path := writeTempFile(t, dir, "check2.txt", "original")

	ok, err := fm.ValidateFileHash(path, "deadbeef")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Error("expected hash mismatch to return false")
	}
}

// ─── getContentType ───────────────────────────────────────────────────────────

func TestGetContentType(t *testing.T) {
	fm, _ := newTestManager(t)

	cases := []struct {
		name     string
		expected string
	}{
		{"file.jpg", "image/jpeg"},
		{"file.jpeg", "image/jpeg"},
		{"file.png", "image/png"},
		{"file.gif", "image/gif"},
		{"file.pdf", "application/pdf"},
		{"file.txt", "text/plain"},
		{"file.zip", "application/zip"},
		{"file.mp4", "video/mp4"},
		{"file.mp3", "audio/mpeg"},
		{"file.bin", "application/octet-stream"},
		{"noextension", "application/octet-stream"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := fm.getContentType(tc.name)
			if got != tc.expected {
				t.Errorf("getContentType(%q) = %q, want %q", tc.name, got, tc.expected)
			}
		})
	}
}

// ─── GetFileInfo ──────────────────────────────────────────────────────────────

func TestGetFileInfo_AlwaysReturnsNotFound(t *testing.T) {
	fm, _ := newTestManager(t)
	_, err := fm.GetFileInfo("any-id")
	if err == nil {
		t.Error("expected error: GetFileInfo has no registry yet")
	}
}
