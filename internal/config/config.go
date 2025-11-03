package config

import (
	"time"
)

// ErrorHandlingMode defines how the system handles errors
type ErrorHandlingMode string

const (
	// CancelAll stops all processing on first fatal error
	CancelAll ErrorHandlingMode = "cancel_all"
	// ContinueAndLog continues processing other files on error
	ContinueAndLog ErrorHandlingMode = "continue_and_log"
)

// Config holds all configuration parameters for the file streamer
type Config struct {
	// ChunkSizeBytes is the target size for each chunk (default 64KB)
	ChunkSizeBytes int

	// MaxFilesInParallel limits concurrent file processing
	MaxFilesInParallel int

	// PerFileChannelCapacity is the buffer size for per-file chunk channels
	PerFileChannelCapacity int

	// MaxChunkExtraBytes is the maximum extra bytes to read when extending
	// a chunk to complete a word (default 4KB)
	MaxChunkExtraBytes int

	// SendRetries is the number of retry attempts for sending chunks
	SendRetries int

	// SendRetryBackoff is the base duration for exponential backoff
	SendRetryBackoff time.Duration

	// SenderTimeoutPerRequest is the timeout for each send operation
	SenderTimeoutPerRequest time.Duration

	// OnError defines error handling behavior
	OnError ErrorHandlingMode

	// Endpoint is the remote server URL
	Endpoint string

	// Protocol specifies the transfer protocol (http or grpc)
	Protocol string
}

// DefaultConfig returns a configuration with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		ChunkSizeBytes:          64 * 1024, // 64KB
		MaxFilesInParallel:      4,
		PerFileChannelCapacity:  16,
		MaxChunkExtraBytes:      4 * 1024, // 4KB
		SendRetries:             3,
		SendRetryBackoff:        100 * time.Millisecond,
		SenderTimeoutPerRequest: 30 * time.Second,
		OnError:                 CancelAll,
		Protocol:                "http",
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.ChunkSizeBytes <= 0 {
		return ErrInvalidChunkSize
	}
	if c.MaxFilesInParallel <= 0 {
		return ErrInvalidMaxFiles
	}
	if c.PerFileChannelCapacity <= 0 {
		return ErrInvalidChannelCapacity
	}
	if c.Endpoint == "" {
		return ErrEmptyEndpoint
	}
	return nil
}
