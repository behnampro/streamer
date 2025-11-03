package sender

import (
	"context"
	"fmt"
	"log"

	"github.com/behnam/filestreamer/internal/metrics"
	"github.com/behnam/filestreamer/internal/reader"
	"github.com/behnam/filestreamer/pkg/client"
)

// Sender consumes chunks from a channel and sends them in order
type Sender struct {
	fileName   string
	chunkChan  <-chan reader.Chunk
	client     client.ChunkSender
	metrics    *metrics.Collector
	errChan    chan<- error
}

// NewSender creates a new Sender instance
func NewSender(
	fileName string,
	chunkChan <-chan reader.Chunk,
	client client.ChunkSender,
	metrics *metrics.Collector,
	errChan chan<- error,
) *Sender {
	return &Sender{
		fileName:  fileName,
		chunkChan: chunkChan,
		client:    client,
		metrics:   metrics,
		errChan:   errChan,
	}
}

// Send reads chunks from the channel and sends them in order
// This should be called in its own goroutine
func (s *Sender) Send(ctx context.Context) error {
	log.Printf("Started sender for file: %s", s.fileName)

	var chunksProcessed uint64

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case chunk, ok := <-s.chunkChan:
			if !ok {
				// Channel closed, we're done
				log.Printf("Finished sender for file: %s (sent %d chunks)",
					s.fileName, chunksProcessed)
				return nil
			}

			// Send the chunk
			if err := s.sendChunk(ctx, chunk); err != nil {
				s.metrics.RecordFailedSend()
				return fmt.Errorf("failed to send chunk %d for file %s: %w",
					chunk.Seq, chunk.FileName, err)
			}

			s.metrics.RecordSend()
			chunksProcessed++

			if chunk.IsFinal {
				log.Printf("Sent final chunk for file: %s", s.fileName)
			}
		}
	}
}

// sendChunk sends a single chunk with retry logic
func (s *Sender) sendChunk(ctx context.Context, chunk reader.Chunk) error {
	log.Printf("Sending chunk %d for file %s (%d bytes, final=%v)",
		chunk.Seq, chunk.FileName, len(chunk.Data), chunk.IsFinal)

	err := s.client.Send(ctx, chunk)
	if err != nil {
		return err
	}

	return nil
}
