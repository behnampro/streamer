package reader

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"

	"github.com/behnam/filestreamer/internal/config"
	"github.com/behnam/filestreamer/internal/metrics"
)

// FileReader reads a file and emits word-safe chunks to a channel
type FileReader struct {
	filePath   string
	cfg        *config.Config
	metrics    *metrics.Collector
	chunkChan  chan<- Chunk
	errChan    chan<- error
}

// NewFileReader creates a new FileReader instance
func NewFileReader(
	filePath string,
	cfg *config.Config,
	metrics *metrics.Collector,
	chunkChan chan<- Chunk,
	errChan chan<- error,
) *FileReader {
	return &FileReader{
		filePath:  filePath,
		cfg:       cfg,
		metrics:   metrics,
		chunkChan: chunkChan,
		errChan:   errChan,
	}
}

// Read reads the file and streams chunks to the channel
// This function should be called in its own goroutine
func (fr *FileReader) Read(ctx context.Context) error {
	defer close(fr.chunkChan)

	file, err := os.Open(fr.filePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", fr.filePath, err)
	}
	defer file.Close()

	fileName := filepath.Base(fr.filePath)
	log.Printf("Started reading file: %s", fileName)

	// Create a buffered reader with 2x chunk size for efficiency
	reader := bufio.NewReaderSize(file, fr.cfg.ChunkSizeBytes*2)

	var leftover []byte
	var seq uint64

	readBuffer := make([]byte, fr.cfg.ChunkSizeBytes)

	for {
		// Check for cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		// Read chunk from file
		n, err := reader.Read(readBuffer)
		if n > 0 {
			// Combine leftover from previous iteration with new data
			combined := make([]byte, len(leftover)+n)
			copy(combined, leftover)
			copy(combined[len(leftover):], readBuffer[:n])

			// If we're at EOF, emit everything
			if err == io.EOF {
				if len(combined) > 0 {
					chunk := Chunk{
						FileName: fileName,
						Seq:      seq,
						Data:     combined,
						IsFinal:  true,
					}

					if err := fr.emitChunk(ctx, chunk); err != nil {
						return err
					}
					fr.metrics.RecordChunk(fileName, len(combined))
					seq++
				}
				break
			}

			// Find word boundary to split the chunk
			// Allow overflow up to MaxChunkExtraBytes
			maxSizeWithExtra := fr.cfg.ChunkSizeBytes + fr.cfg.MaxChunkExtraBytes
			allowOverflow := len(combined) <= maxSizeWithExtra

			chunkData, newLeftover := splitAtWordBoundary(
				combined,
				fr.cfg.ChunkSizeBytes,
				allowOverflow,
			)

			// If we got a chunk, emit it
			if len(chunkData) > 0 {
				chunk := Chunk{
					FileName: fileName,
					Seq:      seq,
					Data:     chunkData,
					IsFinal:  false,
				}

				if err := fr.emitChunk(ctx, chunk); err != nil {
					return err
				}
				fr.metrics.RecordChunk(fileName, len(chunkData))
				seq++
			}

			// Update leftover for next iteration
			leftover = newLeftover

			// If leftover is too large (no whitespace found), we need to handle it
			if len(leftover) > maxSizeWithExtra {
				// Force emit the leftover as a chunk (word is too long)
				log.Printf("Warning: word too long in %s, forcing chunk split at %d bytes",
					fileName, len(leftover))

				chunk := Chunk{
					FileName: fileName,
					Seq:      seq,
					Data:     leftover,
					IsFinal:  false,
				}

				if err := fr.emitChunk(ctx, chunk); err != nil {
					return err
				}
				fr.metrics.RecordChunk(fileName, len(leftover))
				seq++
				leftover = nil
			}
		}

		if err == io.EOF {
			// Emit any remaining leftover
			if len(leftover) > 0 {
				chunk := Chunk{
					FileName: fileName,
					Seq:      seq,
					Data:     leftover,
					IsFinal:  true,
				}

				if err := fr.emitChunk(ctx, chunk); err != nil {
					return err
				}
				fr.metrics.RecordChunk(fileName, len(leftover))
			}
			break
		}

		if err != nil {
			return fmt.Errorf("error reading file %s: %w", fileName, err)
		}
	}

	log.Printf("Finished reading file: %s (emitted %d chunks)", fileName, seq)
	return nil
}

// emitChunk sends a chunk to the channel, respecting context cancellation
func (fr *FileReader) emitChunk(ctx context.Context, chunk Chunk) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case fr.chunkChan <- chunk:
		return nil
	}
}
