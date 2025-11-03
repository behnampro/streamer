package client

import (
	"context"
	"sync"

	"github.com/behnam/filestreamer/internal/reader"
)

// MockSender is a mock implementation of ChunkSender for testing
type MockSender struct {
	mu            sync.Mutex
	chunks        []reader.Chunk
	sendError     error
	sendCount     int
	failOnAttempt int // Fail on this attempt number (0-based, -1 = never fail)
}

// NewMockSender creates a new mock sender
func NewMockSender() *MockSender {
	return &MockSender{
		chunks:        make([]reader.Chunk, 0),
		failOnAttempt: -1,
	}
}

// Send implements ChunkSender.Send
func (m *MockSender) Send(ctx context.Context, chunk reader.Chunk) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if we should fail on this attempt
	if m.failOnAttempt >= 0 && m.sendCount == m.failOnAttempt {
		m.sendCount++
		return m.sendError
	}

	m.sendCount++

	// Make a copy of the chunk data to avoid issues with buffer reuse
	chunkCopy := reader.Chunk{
		FileName: chunk.FileName,
		Seq:      chunk.Seq,
		Data:     make([]byte, len(chunk.Data)),
		IsFinal:  chunk.IsFinal,
	}
	copy(chunkCopy.Data, chunk.Data)

	m.chunks = append(m.chunks, chunkCopy)
	return nil
}

// Close implements ChunkSender.Close
func (m *MockSender) Close() error {
	return nil
}

// GetChunks returns all received chunks
func (m *MockSender) GetChunks() []reader.Chunk {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.chunks
}

// SetError sets an error to be returned on send
func (m *MockSender) SetError(err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sendError = err
}

// SetFailOnAttempt sets which attempt should fail (0-based)
func (m *MockSender) SetFailOnAttempt(attempt int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.failOnAttempt = attempt
}

// GetSendCount returns the number of send attempts
func (m *MockSender) GetSendCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sendCount
}

// Reset resets the mock sender state
func (m *MockSender) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chunks = make([]reader.Chunk, 0)
	m.sendError = nil
	m.sendCount = 0
	m.failOnAttempt = -1
}
