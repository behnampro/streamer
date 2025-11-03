package metrics

import (
	"sync"
	"time"
)

// Collector collects metrics about file streaming operations
type Collector struct {
	mu sync.Mutex

	// Per-file metrics
	filesStarted   int
	filesCompleted int
	filesFailed    int

	// Chunk metrics
	totalChunks     uint64
	totalBytes      uint64
	chunksPerFile   map[string]uint64
	bytesPerFile    map[string]uint64

	// Send metrics
	totalSends      uint64
	failedSends     uint64
	retriedSends    uint64

	// Timing
	startTime       time.Time
}

// NewCollector creates a new metrics collector
func NewCollector() *Collector {
	return &Collector{
		chunksPerFile: make(map[string]uint64),
		bytesPerFile:  make(map[string]uint64),
		startTime:     time.Now(),
	}
}

// FileStarted records that a file has started processing
func (c *Collector) FileStarted() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.filesStarted++
}

// FileCompleted records successful file completion
func (c *Collector) FileCompleted() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.filesCompleted++
}

// FileFailed records file processing failure
func (c *Collector) FileFailed() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.filesFailed++
}

// RecordChunk records a chunk being read
func (c *Collector) RecordChunk(fileName string, bytes int) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.totalChunks++
	c.totalBytes += uint64(bytes)
	c.chunksPerFile[fileName]++
	c.bytesPerFile[fileName] += uint64(bytes)
}

// RecordSend records a successful send
func (c *Collector) RecordSend() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.totalSends++
}

// RecordFailedSend records a failed send
func (c *Collector) RecordFailedSend() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.failedSends++
}

// RecordRetry records a retry attempt
func (c *Collector) RecordRetry() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.retriedSends++
}

// Stats returns a snapshot of current metrics
type Stats struct {
	FilesStarted    int
	FilesCompleted  int
	FilesFailed     int
	TotalChunks     uint64
	TotalBytes      uint64
	TotalSends      uint64
	FailedSends     uint64
	RetriedSends    uint64
	ElapsedTime     time.Duration
	BytesPerSecond  float64
}

// GetStats returns current statistics
func (c *Collector) GetStats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()

	elapsed := time.Since(c.startTime)
	bytesPerSec := float64(0)
	if elapsed.Seconds() > 0 {
		bytesPerSec = float64(c.totalBytes) / elapsed.Seconds()
	}

	return Stats{
		FilesStarted:   c.filesStarted,
		FilesCompleted: c.filesCompleted,
		FilesFailed:    c.filesFailed,
		TotalChunks:    c.totalChunks,
		TotalBytes:     c.totalBytes,
		TotalSends:     c.totalSends,
		FailedSends:    c.failedSends,
		RetriedSends:   c.retriedSends,
		ElapsedTime:    elapsed,
		BytesPerSecond: bytesPerSec,
	}
}
