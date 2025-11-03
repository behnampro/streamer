package client

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/behnam/filestreamer/internal/config"
	"github.com/behnam/filestreamer/internal/reader"
)

// HTTPSender sends chunks via HTTP POST
type HTTPSender struct {
	endpoint   string
	httpClient *http.Client
	cfg        *config.Config
}

// NewHTTPSender creates a new HTTP-based chunk sender
func NewHTTPSender(cfg *config.Config) *HTTPSender {
	return &HTTPSender{
		endpoint: cfg.Endpoint,
		cfg:      cfg,
		httpClient: &http.Client{
			Timeout: cfg.SenderTimeoutPerRequest,
			// Configure transport for better performance
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
	}
}

// Send sends a chunk via HTTP POST with retry logic
func (s *HTTPSender) Send(ctx context.Context, chunk reader.Chunk) error {
	var lastErr error

	for attempt := 0; attempt <= s.cfg.SendRetries; attempt++ {
		if attempt > 0 {
			// Exponential backoff
			backoff := s.cfg.SendRetryBackoff * time.Duration(1<<uint(attempt-1))
			log.Printf("Retrying send for %s chunk %d (attempt %d/%d) after %v",
				chunk.FileName, chunk.Seq, attempt, s.cfg.SendRetries, backoff)

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		result := s.sendOnce(ctx, chunk)
		if result.Success {
			return nil
		}

		lastErr = result.Error

		// If not retryable, fail immediately
		if !result.Retryable {
			return fmt.Errorf("non-retryable error sending chunk: %w", lastErr)
		}
	}

	return fmt.Errorf("failed to send chunk after %d retries: %w", s.cfg.SendRetries, lastErr)
}

// sendOnce attempts to send a chunk once
func (s *HTTPSender) sendOnce(ctx context.Context, chunk reader.Chunk) SendResult {
	req, err := http.NewRequestWithContext(ctx, "POST", s.endpoint, bytes.NewReader(chunk.Data))
	if err != nil {
		return SendResult{
			Success:   false,
			Retryable: false,
			Error:     fmt.Errorf("failed to create request: %w", err),
		}
	}

	// Set headers according to protocol specification
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("X-File-Name", chunk.FileName)
	req.Header.Set("X-Chunk-Seq", strconv.FormatUint(chunk.Seq, 10))
	req.Header.Set("X-Chunk-Final", strconv.FormatBool(chunk.IsFinal))

	resp, err := s.httpClient.Do(req)
	if err != nil {
		// Network errors are retryable
		return SendResult{
			Success:   false,
			Retryable: true,
			Error:     fmt.Errorf("request failed: %w", err),
		}
	}
	defer resp.Body.Close()

	// Drain response body to allow connection reuse
	_, _ = io.Copy(io.Discard, resp.Body)

	// Check status code
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return SendResult{Success: true}
	}

	// 429 and 5xx are retryable
	retryable := resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode >= 500

	return SendResult{
		Success:   false,
		Retryable: retryable,
		Error: fmt.Errorf("server returned status %d: %s",
			resp.StatusCode, resp.Status),
	}
}

// Close closes the HTTP client
func (s *HTTPSender) Close() error {
	s.httpClient.CloseIdleConnections()
	return nil
}
