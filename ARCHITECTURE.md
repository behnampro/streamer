# Architecture Documentation

## Overview

The File Streamer is a concurrent, memory-efficient system for streaming large text files to remote endpoints. It's designed to handle files of any size by processing them in chunks while maintaining word boundaries and preserving chunk order.

## Design Principles

1. **Memory Efficiency**: Never load entire files into memory
2. **Concurrency**: Process multiple files in parallel
3. **Reliability**: Retry failed operations with exponential backoff
4. **Correctness**: Maintain word boundaries and chunk ordering
5. **Observability**: Comprehensive logging and metrics
6. **Graceful Degradation**: Handle errors and shutdown cleanly

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                        Coordinator                           │
│  ┌────────────────────────────────────────────────────────┐ │
│  │  Semaphore (Limits Concurrent Files)                   │ │
│  │  ErrorGroup (Cancellation & Error Propagation)         │ │
│  │  Metrics Collector                                     │ │
│  └────────────────────────────────────────────────────────┘ │
└──────────────┬──────────────┬──────────────┬────────────────┘
               │              │              │
       ┌───────▼──────┐ ┌─────▼──────┐ ┌────▼───────┐
       │  File 1      │ │  File 2    │ │  File N    │
       │  Processor   │ │  Processor │ │  Processor │
       └───────┬──────┘ └─────┬──────┘ └────┬───────┘
               │              │              │
        ┌──────▼──────┐       │              │
        │             │       │              │
    ┌───▼───┐    ┌───▼───┐   │              │
    │Reader │    │Sender │   │              │
    │Routine│───▶│Routine│   │              │
    └───┬───┘    └───┬───┘   │              │
        │            │        │              │
        │  Chunk     │        │              │
        │  Channel   │        │              │
        │ (Bounded)  │        │              │
        └────────────┘        │              │
                              │              │
                      ┌───────▼──────────────▼────┐
                      │    HTTP Client Pool        │
                      │  (Connection Reuse)        │
                      └────────────┬───────────────┘
                                   │
                            ┌──────▼──────┐
                            │   Remote    │
                            │   Server    │
                            └─────────────┘
```

## Component Details

### 1. Coordinator

**Location**: [internal/coordinator/coordinator.go](internal/coordinator/coordinator.go)

**Responsibilities**:
- Orchestrate concurrent file processing
- Enforce parallel file limits using semaphore
- Manage global error handling and cancellation
- Collect and aggregate metrics
- Coordinate graceful shutdown

**Key Features**:
- Uses `golang.org/x/sync/errgroup` for coordinated error handling
- Semaphore limits concurrent file processing
- Configurable error policy (cancel all vs. continue)
- Per-file goroutine pair (reader + sender)

**Concurrency Control**:
```go
sem := semaphore.NewWeighted(MaxFilesInParallel)
g, ctx := errgroup.WithContext(ctx)

for each file {
    g.Go(func() {
        sem.Acquire(ctx, 1)
        defer sem.Release(1)
        processFile(ctx, file)
    })
}
```

### 2. FileReader

**Location**: [internal/reader/reader.go](internal/reader/reader.go)

**Responsibilities**:
- Stream file contents chunk-by-chunk
- Detect and preserve word boundaries
- Emit ordered chunks with sequence numbers
- Handle EOF and file errors

**Algorithm**:
1. Open file with buffered reader (2x chunk size)
2. Read up to `ChunkSizeBytes` into buffer
3. Combine with leftover from previous read
4. Find last word boundary in chunk
5. Split: emit chunk up to boundary, keep rest as leftover
6. Repeat until EOF
7. Emit final chunk with `IsFinal = true`

**Word Boundary Detection**:
```go
// Scan backwards from end to find last whitespace
for i := len(data) - 1; i >= 0; i-- {
    if isWhitespace(data[i]) {
        return i + 1 // Index after whitespace
    }
}
return -1 // No whitespace found
```

**Edge Cases Handled**:
- Empty files (no chunks emitted)
- Files with no whitespace (force split with warning)
- Very long words (allow overflow up to `MaxChunkExtraBytes`)
- Proper UTF-8 handling (ASCII whitespace by default)

### 3. Sender

**Location**: [internal/sender/sender.go](internal/sender/sender.go)

**Responsibilities**:
- Consume chunks from per-file channel
- Send chunks in order to remote endpoint
- Handle retries and backpressure
- Respect context cancellation

**Ordering Guarantee**:
- Single goroutine per file
- Consumes from ordered channel
- Sequential processing ensures order preservation

**Error Handling**:
- Retryable errors: network failures, 429, 5xx
- Non-retryable errors: 4xx client errors
- Exponential backoff: `backoff = base * 2^(attempt-1)`

### 4. HTTP Client

**Location**: [pkg/client/http.go](pkg/client/http.go)

**Responsibilities**:
- Send chunks via HTTP POST
- Implement retry logic with backoff
- Manage HTTP connection pool
- Set appropriate headers per protocol spec

**HTTP Protocol**:
```
POST /upload HTTP/1.1
Content-Type: application/octet-stream
X-File-Name: example.txt
X-Chunk-Seq: 42
X-Chunk-Final: false

[chunk bytes]
```

**Connection Pooling**:
```go
Transport: &http.Transport{
    MaxIdleConns:        100,
    MaxIdleConnsPerHost: 10,
    IdleConnTimeout:     90 * time.Second,
}
```

### 5. Metrics Collector

**Location**: [internal/metrics/metrics.go](internal/metrics/metrics.go)

**Responsibilities**:
- Track file processing statistics
- Count chunks and bytes
- Measure throughput
- Record send success/failure rates

**Metrics Collected**:
- Files: started, completed, failed
- Chunks: total count, bytes per file
- Sends: successful, failed, retried
- Performance: bytes/sec, elapsed time

**Thread Safety**:
- All methods protected by `sync.Mutex`
- Lock-free reads via snapshot in `GetStats()`

## Data Flow

### Chunk Lifecycle

```
1. File Read
   ┌──────────────┐
   │ File on Disk │
   └──────┬───────┘
          │
   ┌──────▼─────────┐
   │  bufio.Reader  │ (buffered I/O)
   └──────┬─────────┘
          │
2. Chunking
   ┌──────▼─────────────────┐
   │ Word Boundary Detection│
   └──────┬─────────────────┘
          │
   ┌──────▼─────┐
   │   Chunk    │ {Seq, Data, IsFinal}
   └──────┬─────┘
          │
3. Channel
   ┌──────▼──────────┐
   │ Buffered Channel│ (capacity: 16)
   └──────┬──────────┘
          │
4. Sender
   ┌──────▼─────────┐
   │ HTTP POST      │
   │ + Retry Logic  │
   └──────┬─────────┘
          │
5. Remote
   ┌──────▼────────┐
   │ Remote Server │
   └───────────────┘
```

### Error Flow

```
┌──────────────┐
│ Error Occurs │
└──────┬───────┘
       │
   ┌───▼────┐
   │Retryable?│
   └───┬────┘
       │
   Yes─┼─No
       │   │
   ┌───▼───▼──────┐
   │ Retry Logic  │
   │ (Exponential │
   │  Backoff)    │
   └───┬──────────┘
       │
   Success─┼─Failure
           │
      ┌────▼──────┐
      │Error Policy│
      └────┬───────┘
           │
   CancelAll─┼─ContinueAndLog
             │
   ┌─────────▼─────────┐
   │ Propagate Error   │
   │ Cancel Context    │
   └───────────────────┘
```

## Concurrency Model

### Goroutine Structure

For N files with M=MaxFilesInParallel:

```
Main Goroutine
├── Coordinator
│   ├── Semaphore (limit M)
│   └── ErrorGroup
│       ├── File 1 Processing
│       │   ├── Reader Goroutine
│       │   └── Sender Goroutine
│       ├── File 2 Processing
│       │   ├── Reader Goroutine
│       │   └── Sender Goroutine
│       └── ...
│           (max M files active)
└── Signal Handler
```

### Synchronization Primitives

1. **Channels**: Per-file bounded channels for chunks
2. **Semaphore**: Limit concurrent file processing
3. **ErrorGroup**: Coordinate cancellation and errors
4. **Context**: Propagate cancellation signals
5. **Mutex**: Protect shared metrics

### Shutdown Sequence

1. Signal received (SIGINT/SIGTERM) or error occurs
2. Context cancelled
3. All goroutines check context and exit:
   - Readers stop reading
   - Senders stop sending
4. Channels are closed
5. WaitGroups drain
6. Resources cleaned up (files, connections)
7. Final metrics printed

## Memory Management

### Memory Profile

For processing N files with:
- Chunk size: C bytes
- Channel capacity: Q
- Active files: M

**Total memory**:
```
Base:        ~10 MB (program overhead)
Read buffers: M * 2C (buffered readers)
Chunks:       M * Q * C (in-flight chunks)
Leftover:     M * MaxChunkExtra (word boundary buffers)
─────────────────────────────────────────
Total ≈ 10MB + M * (2C + QC + 4KB)

Example (defaults):
10MB + 4 * (128KB + 1024KB + 4KB) ≈ 15MB
```

### Memory Optimization Strategies

1. **Bounded Channels**: Prevent unbounded queuing
2. **Streaming**: Never load full files
3. **Buffer Reuse**: Reuse read buffers per goroutine
4. **Backpressure**: Channel full = reader blocks
5. **Configurable Limits**: Tune chunk size and concurrency

## Performance Characteristics

### Throughput

**Factors affecting throughput**:
- Network bandwidth
- Disk I/O speed
- Server processing time
- Chunk size (larger = fewer HTTP requests)
- Concurrency (more files in parallel)

**Typical performance**:
- Single file: 50-200 MB/s (local network)
- Multi-file: Scales linearly up to network/disk limits
- Overhead: <5% for chunk sizes >32KB

### Latency

**Per-chunk latency**:
```
Total = Read + Queue + Send + Network + Server

Read:    ~0.1ms  (SSD)
Queue:   ~0.01ms (channel operation)
Send:    ~1ms    (HTTP overhead)
Network: 1-100ms (depends on distance)
Server:  varies  (depends on implementation)
```

### Scalability

**Horizontal**:
- Run multiple instances against different file sets
- Load balance across multiple servers

**Vertical**:
- Increase `MaxFilesInParallel` (limited by CPU/network)
- Increase chunk size (fewer HTTP requests)
- Tune channel capacity (trade memory for throughput)

## Testing Strategy

### Unit Tests

**Location**: [internal/reader/chunk_test.go](internal/reader/chunk_test.go)

**Coverage**:
- Word boundary detection
- Chunk splitting logic
- Edge cases (empty, no whitespace, etc.)

### Integration Tests

**Location**: [internal/coordinator/coordinator_test.go](internal/coordinator/coordinator_test.go)

**Coverage**:
- End-to-end file processing
- Multi-file concurrency
- Error handling and cancellation
- Empty files and edge cases
- Mock sender for isolation

### Testing Approach

1. **Unit**: Fast, isolated, deterministic
2. **Integration**: Real files, mock network
3. **Manual**: Real server, real files
4. **Load**: Large files, many files, stress testing

## Configuration

### Tuning Guide

**For high throughput**:
```go
ChunkSizeBytes:     1MB      // Fewer HTTP requests
MaxFilesInParallel: 8        // More concurrency
PerFileChannelCapacity: 32   // More buffering
```

**For low memory**:
```go
ChunkSizeBytes:     32KB     // Smaller chunks
MaxFilesInParallel: 1        // Sequential processing
PerFileChannelCapacity: 4    // Less buffering
```

**For reliability**:
```go
SendRetries:        5        // More retry attempts
SendRetryBackoff:   500ms    // Longer backoff
OnError:            CancelAll // Fail fast
```

## Future Enhancements

Potential improvements:

1. **gRPC Support**: Bidirectional streaming
2. **Compression**: Gzip chunks before sending
3. **Checksums**: Verify chunk integrity
4. **Resume**: Checkpoint progress, resume interrupted uploads
5. **Encryption**: TLS client certificates, encrypted chunks
6. **Rate Limiting**: Token bucket for send rate
7. **Dynamic Tuning**: Auto-adjust chunk size based on latency
8. **Binary Support**: Handle binary files (disable word boundaries)
9. **Distributed**: Shard large files across multiple workers
10. **Prometheus Metrics**: Export metrics for monitoring

## References

- [Go Concurrency Patterns](https://go.dev/blog/pipelines)
- [errgroup Package](https://pkg.go.dev/golang.org/x/sync/errgroup)
- [Semaphore Pattern](https://pkg.go.dev/golang.org/x/sync/semaphore)
- [HTTP Keep-Alive](https://developer.mozilla.org/en-US/docs/Web/HTTP/Headers/Keep-Alive)
