package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/behnam/filestreamer/internal/config"
	"github.com/behnam/filestreamer/internal/coordinator"
	"github.com/behnam/filestreamer/pkg/client"
)

func main() {
	// Parse command-line flags
	endpoint := flag.String("endpoint", "http://localhost:8080/upload", "Remote endpoint URL")
	chunkSize := flag.Int("chunk-size", 64*1024, "Chunk size in bytes")
	maxFiles := flag.Int("max-files", 4, "Maximum files to process in parallel")
	retries := flag.Int("retries", 3, "Number of retry attempts for sending")
	continueOnError := flag.Bool("continue-on-error", false, "Continue processing other files on error")
	flag.Parse()

	files := flag.Args()
	if len(files) == 0 {
		log.Fatal("Usage: streamer [options] <file1> [file2] ...")
	}

	// Create configuration
	cfg := config.DefaultConfig()
	cfg.Endpoint = *endpoint
	cfg.ChunkSizeBytes = *chunkSize
	cfg.MaxFilesInParallel = *maxFiles
	cfg.SendRetries = *retries

	if *continueOnError {
		cfg.OnError = config.ContinueAndLog
	}

	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Create HTTP client
	httpClient := client.NewHTTPSender(cfg)
	defer httpClient.Close()

	// Create coordinator
	coord := coordinator.NewCoordinator(cfg, httpClient)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Channel to signal completion
	doneChan := make(chan error, 1)

	// Start processing in a goroutine
	go func() {
		doneChan <- coord.ProcessFiles(ctx, files)
	}()

	// Wait for completion or signal
	select {
	case sig := <-sigChan:
		log.Printf("Received signal %v, shutting down gracefully...", sig)
		cancel()

		// Wait for graceful shutdown with timeout
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer shutdownCancel()

		select {
		case err := <-doneChan:
			if err != nil && err != context.Canceled {
				log.Printf("Shutdown completed with error: %v", err)
				os.Exit(1)
			}
			log.Println("Graceful shutdown completed")

		case <-shutdownCtx.Done():
			log.Println("Shutdown timeout exceeded, forcing exit")
			os.Exit(1)
		}

	case err := <-doneChan:
		if err != nil {
			log.Printf("Processing failed: %v", err)
			os.Exit(1)
		}

		// Print final metrics
		stats := coord.GetMetrics().GetStats()
		log.Printf("\n=== Final Statistics ===")
		log.Printf("Files: %d started, %d completed, %d failed",
			stats.FilesStarted, stats.FilesCompleted, stats.FilesFailed)
		log.Printf("Chunks: %d total, %d bytes (%.2f MB)",
			stats.TotalChunks, stats.TotalBytes, float64(stats.TotalBytes)/1024/1024)
		log.Printf("Sends: %d successful, %d failed, %d retried",
			stats.TotalSends, stats.FailedSends, stats.RetriedSends)
		log.Printf("Performance: %.2f MB/s over %v",
			stats.BytesPerSecond/1024/1024, stats.ElapsedTime)

		log.Println("Processing completed successfully")
	}
}
