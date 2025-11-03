package coordinator

import (
	"context"
	"fmt"
	"log"
	"sync"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/semaphore"

	"github.com/behnam/filestreamer/internal/config"
	"github.com/behnam/filestreamer/internal/metrics"
	"github.com/behnam/filestreamer/internal/reader"
	"github.com/behnam/filestreamer/internal/sender"
	"github.com/behnam/filestreamer/pkg/client"
)

// Coordinator orchestrates concurrent file processing
type Coordinator struct {
	cfg     *config.Config
	metrics *metrics.Collector
	client  client.ChunkSender
}

// NewCoordinator creates a new Coordinator
func NewCoordinator(cfg *config.Config, client client.ChunkSender) *Coordinator {
	return &Coordinator{
		cfg:     cfg,
		metrics: metrics.NewCollector(),
		client:  client,
	}
}

// ProcessFiles processes multiple files concurrently
func (c *Coordinator) ProcessFiles(ctx context.Context, filePaths []string) error {
	if len(filePaths) == 0 {
		return fmt.Errorf("no files to process")
	}

	log.Printf("Starting to process %d files", len(filePaths))

	// Create a cancellable context
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Use errgroup for coordinated error handling and cancellation
	g, ctx := errgroup.WithContext(ctx)

	// Limit concurrent file processing
	sem := semaphore.NewWeighted(int64(c.cfg.MaxFilesInParallel))

	// Error channel for non-fatal errors (when OnError = ContinueAndLog)
	errChan := make(chan error, len(filePaths))

	// Process each file
	for _, filePath := range filePaths {
		filePath := filePath // Capture loop variable

		g.Go(func() error {
			// Acquire semaphore
			if err := sem.Acquire(ctx, 1); err != nil {
				return err
			}
			defer sem.Release(1)

			return c.processFile(ctx, filePath, errChan)
		})
	}

	// Wait for all files to complete
	err := g.Wait()

	// Close error channel
	close(errChan)

	// Collect any non-fatal errors
	var nonFatalErrors []error
	for e := range errChan {
		nonFatalErrors = append(nonFatalErrors, e)
	}

	if err != nil {
		log.Printf("Processing failed with error: %v", err)
		return err
	}

	if len(nonFatalErrors) > 0 {
		log.Printf("Processing completed with %d non-fatal errors", len(nonFatalErrors))
		for _, e := range nonFatalErrors {
			log.Printf("  - %v", e)
		}
	}

	stats := c.metrics.GetStats()
	log.Printf("Processing complete: %d files completed, %d failed, %d chunks sent, %d bytes (%.2f MB/s)",
		stats.FilesCompleted, stats.FilesFailed, stats.TotalSends, stats.TotalBytes,
		stats.BytesPerSecond/1024/1024)

	return nil
}

// processFile processes a single file
func (c *Coordinator) processFile(ctx context.Context, filePath string, errChan chan<- error) error {
	c.metrics.FileStarted()

	// Create a buffered channel for chunks
	chunkChan := make(chan reader.Chunk, c.cfg.PerFileChannelCapacity)

	// Error channel for this file's goroutines
	fileErrChan := make(chan error, 2)

	// Create reader
	fileReader := reader.NewFileReader(filePath, c.cfg, c.metrics, chunkChan, fileErrChan)

	// Create sender
	fileSender := sender.NewSender(filePath, chunkChan, c.client, c.metrics, fileErrChan)

	// Use a WaitGroup to wait for both reader and sender
	var wg sync.WaitGroup
	wg.Add(2)

	// Start reader goroutine
	go func() {
		defer wg.Done()
		if err := fileReader.Read(ctx); err != nil {
			select {
			case fileErrChan <- fmt.Errorf("reader error for %s: %w", filePath, err):
			default:
			}
		}
	}()

	// Start sender goroutine
	go func() {
		defer wg.Done()
		if err := fileSender.Send(ctx); err != nil {
			select {
			case fileErrChan <- fmt.Errorf("sender error for %s: %w", filePath, err):
			default:
			}
		}
	}()

	// Wait for completion
	doneCh := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneCh)
	}()

	// Wait for either completion or error
	select {
	case <-ctx.Done():
		c.metrics.FileFailed()
		return ctx.Err()

	case err := <-fileErrChan:
		c.metrics.FileFailed()

		// Handle based on error policy
		if c.cfg.OnError == config.CancelAll {
			return err
		}

		// ContinueAndLog
		log.Printf("Error processing file %s (continuing): %v", filePath, err)
		select {
		case errChan <- err:
		default:
		}
		return nil

	case <-doneCh:
		c.metrics.FileCompleted()
		log.Printf("Successfully processed file: %s", filePath)
		return nil
	}
}

// GetMetrics returns the metrics collector
func (c *Coordinator) GetMetrics() *metrics.Collector {
	return c.metrics
}
