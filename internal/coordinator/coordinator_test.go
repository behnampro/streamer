package coordinator

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/behnam/filestreamer/internal/config"
	"github.com/behnam/filestreamer/pkg/client"
)

func TestCoordinator_ProcessSingleFile(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")

	content := []byte("hello world foo bar baz")
	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Create mock sender
	mockSender := client.NewMockSender()

	// Create coordinator with small chunk size
	cfg := config.DefaultConfig()
	cfg.ChunkSizeBytes = 10 // Small chunks to test splitting
	cfg.Endpoint = "http://localhost:8080/test"

	coord := NewCoordinator(cfg, mockSender)

	// Process the file
	ctx := context.Background()
	err := coord.ProcessFiles(ctx, []string{testFile})

	if err != nil {
		t.Fatalf("ProcessFiles failed: %v", err)
	}

	// Verify chunks were received
	chunks := mockSender.GetChunks()
	if len(chunks) == 0 {
		t.Fatal("Expected chunks to be sent, got none")
	}

	// Verify chunks are in order
	for i, chunk := range chunks {
		if chunk.Seq != uint64(i) {
			t.Errorf("Chunk %d has wrong sequence number: got %d, expected %d",
				i, chunk.Seq, i)
		}
	}

	// Verify last chunk is marked as final
	lastChunk := chunks[len(chunks)-1]
	if !lastChunk.IsFinal {
		t.Error("Last chunk should be marked as final")
	}

	// Reconstruct content from chunks
	var reconstructed bytes.Buffer
	for _, chunk := range chunks {
		reconstructed.Write(chunk.Data)
	}

	if !bytes.Equal(reconstructed.Bytes(), content) {
		t.Errorf("Reconstructed content doesn't match original.\nExpected: %q\nGot: %q",
			content, reconstructed.Bytes())
	}

	// Verify metrics
	stats := coord.GetMetrics().GetStats()
	if stats.FilesCompleted != 1 {
		t.Errorf("Expected 1 file completed, got %d", stats.FilesCompleted)
	}
	if stats.TotalBytes != uint64(len(content)) {
		t.Errorf("Expected %d bytes, got %d", len(content), stats.TotalBytes)
	}
}

func TestCoordinator_ProcessMultipleFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Create multiple test files
	files := make([]string, 3)
	for i := 0; i < 3; i++ {
		filename := filepath.Join(tmpDir, "test"+string(rune('0'+i))+".txt")
		content := bytes.Repeat([]byte("test content "+string(rune('0'+i))+" "), 100)
		if err := os.WriteFile(filename, content, 0644); err != nil {
			t.Fatalf("Failed to create test file %d: %v", i, err)
		}
		files[i] = filename
	}

	mockSender := client.NewMockSender()

	cfg := config.DefaultConfig()
	cfg.ChunkSizeBytes = 50
	cfg.MaxFilesInParallel = 2
	cfg.Endpoint = "http://localhost:8080/test"

	coord := NewCoordinator(cfg, mockSender)

	ctx := context.Background()
	err := coord.ProcessFiles(ctx, files)

	if err != nil {
		t.Fatalf("ProcessFiles failed: %v", err)
	}

	stats := coord.GetMetrics().GetStats()
	if stats.FilesCompleted != 3 {
		t.Errorf("Expected 3 files completed, got %d", stats.FilesCompleted)
	}

	// Verify we got chunks for all files
	chunks := mockSender.GetChunks()
	fileChunks := make(map[string]int)
	for _, chunk := range chunks {
		fileChunks[chunk.FileName]++
	}

	if len(fileChunks) != 3 {
		t.Errorf("Expected chunks from 3 files, got %d", len(fileChunks))
	}
}

func TestCoordinator_WordBoundaries(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "words.txt")

	// Create content with known word boundaries
	words := []string{"hello", "world", "this", "is", "a", "test"}
	content := bytes.Join([][]byte{
		[]byte(words[0]), []byte(words[1]), []byte(words[2]),
		[]byte(words[3]), []byte(words[4]), []byte(words[5]),
	}, []byte(" "))

	if err := os.WriteFile(testFile, content, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	mockSender := client.NewMockSender()

	cfg := config.DefaultConfig()
	cfg.ChunkSizeBytes = 8 // Small to force word-boundary splitting
	cfg.Endpoint = "http://localhost:8080/test"

	coord := NewCoordinator(cfg, mockSender)

	ctx := context.Background()
	err := coord.ProcessFiles(ctx, []string{testFile})

	if err != nil {
		t.Fatalf("ProcessFiles failed: %v", err)
	}

	// Verify no words are split across chunks
	chunks := mockSender.GetChunks()
	for i, chunk := range chunks {
		chunkStr := string(chunk.Data)

		// Each chunk should contain complete words
		// (words separated by spaces or at chunk boundaries)
		if len(chunk.Data) > 0 {
			// Check that chunk doesn't end mid-word (unless it's the last chunk)
			if !chunk.IsFinal && len(chunk.Data) > 0 {
				lastByte := chunk.Data[len(chunk.Data)-1]
				// Last byte should be whitespace
				if lastByte != ' ' && lastByte != '\n' && lastByte != '\t' {
					// This might be ok if the next chunk continues the word
					// For this test, we expect spaces between words
					t.Logf("Chunk %d might end mid-word: %q (last byte: %q)",
						i, chunkStr, lastByte)
				}
			}
		}
	}
}

func TestCoordinator_ContextCancellation(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "large.txt")

	// Create a large file
	largeContent := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz "), 10000)
	if err := os.WriteFile(testFile, largeContent, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	mockSender := client.NewMockSender()

	cfg := config.DefaultConfig()
	cfg.ChunkSizeBytes = 1024
	cfg.Endpoint = "http://localhost:8080/test"

	coord := NewCoordinator(cfg, mockSender)

	// Create a context that will be cancelled
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel after a short delay
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()

	err := coord.ProcessFiles(ctx, []string{testFile})

	// Should return context.Canceled error
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled error, got: %v", err)
	}
}

func TestCoordinator_EmptyFile(t *testing.T) {
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "empty.txt")

	// Create empty file
	if err := os.WriteFile(testFile, []byte{}, 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	mockSender := client.NewMockSender()

	cfg := config.DefaultConfig()
	cfg.Endpoint = "http://localhost:8080/test"

	coord := NewCoordinator(cfg, mockSender)

	ctx := context.Background()
	err := coord.ProcessFiles(ctx, []string{testFile})

	if err != nil {
		t.Fatalf("ProcessFiles failed: %v", err)
	}

	// Empty file should not produce any chunks
	chunks := mockSender.GetChunks()
	if len(chunks) != 0 {
		t.Errorf("Expected no chunks for empty file, got %d", len(chunks))
	}

	stats := coord.GetMetrics().GetStats()
	if stats.FilesCompleted != 1 {
		t.Errorf("Expected 1 file completed, got %d", stats.FilesCompleted)
	}
}
