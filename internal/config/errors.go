package config

import "errors"

var (
	ErrInvalidChunkSize       = errors.New("chunk size must be positive")
	ErrInvalidMaxFiles        = errors.New("max files in parallel must be positive")
	ErrInvalidChannelCapacity = errors.New("channel capacity must be positive")
	ErrEmptyEndpoint          = errors.New("endpoint cannot be empty")
)
