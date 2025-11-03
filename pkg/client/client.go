package client

import (
	"context"

	"github.com/behnam/filestreamer/internal/reader"
)

// ChunkSender is the interface for sending chunks to a remote endpoint
type ChunkSender interface {
	// Send sends a chunk to the remote endpoint
	// Returns an error if the send fails
	Send(ctx context.Context, chunk reader.Chunk) error

	// Close closes the sender and releases resources
	Close() error
}

// SendResult represents the result of a send operation
type SendResult struct {
	Success   bool
	Retryable bool
	Error     error
}
