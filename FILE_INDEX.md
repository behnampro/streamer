# File Index

Complete listing of all files in the File Streamer project with descriptions.

## Documentation (5 files)

| File | Lines | Purpose |
|------|-------|---------|
| [README.md](README.md) | ~350 | Main documentation, features, usage, examples |
| [QUICKSTART.md](QUICKSTART.md) | ~200 | Getting started guide with step-by-step instructions |
| [ARCHITECTURE.md](ARCHITECTURE.md) | ~400 | Detailed architecture, design decisions, internals |
| [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) | ~350 | High-level overview, implementation summary |
| FILE_INDEX.md | - | This file - comprehensive file listing |

## Build & Configuration (3 files)

| File | Lines | Purpose |
|------|-------|---------|
| [go.mod](go.mod) | 5 | Go module definition and dependencies |
| [go.sum](go.sum) | 4 | Dependency checksums for reproducible builds |
| [Makefile](Makefile) | ~100 | Build automation, testing, demo targets |

## Source Code - Command Line Tools (2 files)

### [cmd/streamer/main.go](cmd/streamer/main.go) (~100 lines)
**Purpose**: Main application entry point
- Command-line argument parsing
- Configuration setup
- Signal handling (SIGINT/SIGTERM)
- Graceful shutdown with timeout
- Final metrics display

### [cmd/testserver/main.go](cmd/testserver/main.go) (~150 lines)
**Purpose**: Test HTTP server for development/testing
- Receives file chunks via HTTP POST
- Reconstructs files from chunks
- Tracks chunk counts and statistics
- Provides stats endpoint
- File handle management

## Source Code - Configuration (2 files)

### [internal/config/config.go](internal/config/config.go) (~80 lines)
**Purpose**: Configuration types and defaults
- Config struct with all parameters
- Default configuration values
- Configuration validation
- Error handling modes (CancelAll, ContinueAndLog)

### [internal/config/errors.go](internal/config/errors.go) (~10 lines)
**Purpose**: Configuration error definitions
- Validation error types
- Configuration-specific errors

## Source Code - Coordination (2 files)

### [internal/coordinator/coordinator.go](internal/coordinator/coordinator.go) (~150 lines)
**Purpose**: Main orchestration logic
- Manages concurrent file processing
- Semaphore-based concurrency limiting
- Error handling and propagation
- Per-file goroutine spawning
- Metrics aggregation
- Graceful error handling modes

### [internal/coordinator/coordinator_test.go](internal/coordinator/coordinator_test.go) (~250 lines)
**Purpose**: Integration tests
- Single file processing
- Multiple file concurrency
- Word boundary preservation
- Context cancellation
- Empty file handling
- End-to-end data verification

## Source Code - Metrics (1 file)

### [internal/metrics/metrics.go](internal/metrics/metrics.go) (~100 lines)
**Purpose**: Performance metrics collection
- Thread-safe metric tracking
- File processing statistics
- Chunk and byte counters
- Send success/failure rates
- Throughput calculation
- Snapshot-based stats retrieval

## Source Code - File Reading (3 files)

### [internal/reader/chunk.go](internal/reader/chunk.go) (~120 lines)
**Purpose**: Chunk type and word boundary logic
- Chunk struct definition
- Whitespace detection (ASCII and Unicode)
- Last word boundary finding
- Chunk splitting algorithm
- Word-safe splitting with overflow

### [internal/reader/reader.go](internal/reader/reader.go) (~150 lines)
**Purpose**: Streaming file reader
- Buffered file reading
- Chunk-by-chunk emission
- Word boundary detection and splitting
- Leftover management across reads
- Sequence number assignment
- EOF and error handling
- Final chunk marking

### [internal/reader/chunk_test.go](internal/reader/chunk_test.go) (~200 lines)
**Purpose**: Unit tests for chunking logic
- Whitespace detection tests
- Word boundary finding tests
- Chunk splitting tests
- Edge case coverage (empty, no whitespace, overflow)
- Data integrity verification

## Source Code - Sending (1 file)

### [internal/sender/sender.go](internal/sender/sender.go) (~70 lines)
**Purpose**: Ordered chunk transmission
- Consumes chunks from channel
- Sends chunks in order (single goroutine)
- Delegates to HTTP client
- Metrics recording
- Error propagation
- Context cancellation handling

## Source Code - HTTP Client (3 files)

### [pkg/client/client.go](pkg/client/client.go) (~25 lines)
**Purpose**: ChunkSender interface definition
- Send method interface
- Close method for cleanup
- SendResult type for detailed results

### [pkg/client/http.go](pkg/client/http.go) (~120 lines)
**Purpose**: HTTP-based chunk sender
- HTTP POST implementation
- Retry logic with exponential backoff
- Connection pooling configuration
- Header setting per protocol spec
- Retryable vs. non-retryable error handling
- Context-aware timeouts

### [pkg/client/mock.go](pkg/client/mock.go) (~90 lines)
**Purpose**: Mock sender for testing
- In-memory chunk storage
- Configurable error injection
- Send count tracking
- Thread-safe operations
- Reset capability

## File Statistics

### By Category
- Documentation: 5 files (~1300 lines)
- Build/Config: 3 files (~110 lines)
- Applications: 2 files (~250 lines)
- Library Code: 13 files (~1,400 lines)
- Tests: 2 files (~450 lines)

**Total**: 25 files, ~3,500 lines of code + documentation

### Code Distribution
```
Documentation:     37%
Source Code:       48%
Tests:             13%
Build/Config:       2%
```

### Language Breakdown
```
Go code:           ~1,900 lines (20 files)
Markdown:          ~1,300 lines (5 files)
Makefile:          ~100 lines (1 file)
Go module files:   ~10 lines (2 files)
```

## Import Graph

```
main.go
  └─> coordinator
       ├─> config
       ├─> metrics
       ├─> reader
       │    └─> chunk
       ├─> sender
       │    └─> client (interface)
       └─> client/http
            └─> reader (for Chunk type)

testserver/main.go
  └─> (standard library only)
```

## Key Interfaces

### ChunkSender (pkg/client/client.go)
```go
type ChunkSender interface {
    Send(ctx context.Context, chunk reader.Chunk) error
    Close() error
}
```

**Implementations**:
- HTTPSender (pkg/client/http.go)
- MockSender (pkg/client/mock.go)

## Test Files

### Unit Tests
- [internal/reader/chunk_test.go](internal/reader/chunk_test.go)
  - 4 test functions
  - 20+ test cases
  - Covers word boundary logic exhaustively

### Integration Tests
- [internal/coordinator/coordinator_test.go](internal/coordinator/coordinator_test.go)
  - 5 test functions
  - End-to-end workflow testing
  - Concurrency and error handling

## Build Artifacts (generated, not in repo)

```
bin/
  ├── streamer      # Main executable
  └── testserver    # Test server executable

uploads/            # Test server upload directory
testdata/           # Test files (generated by demo)
coverage.out        # Test coverage data
coverage.html       # Coverage report
server.log          # Test server logs
```

## Navigating the Code

### Starting Points

**To understand the system**:
1. Start with [README.md](README.md) for overview
2. Read [ARCHITECTURE.md](ARCHITECTURE.md) for design
3. Check [cmd/streamer/main.go](cmd/streamer/main.go) for entry point
4. Follow [internal/coordinator/coordinator.go](internal/coordinator/coordinator.go) for orchestration

**To modify behavior**:
- Configuration: [internal/config/config.go](internal/config/config.go)
- Chunking logic: [internal/reader/chunk.go](internal/reader/chunk.go)
- File reading: [internal/reader/reader.go](internal/reader/reader.go)
- Network sending: [pkg/client/http.go](pkg/client/http.go)

**To add tests**:
- Unit tests: [internal/reader/chunk_test.go](internal/reader/chunk_test.go)
- Integration: [internal/coordinator/coordinator_test.go](internal/coordinator/coordinator_test.go)

## Quick Reference

### Running the Code
```bash
# Build
make build

# Test
make test

# Demo
make demo

# Manual
./bin/streamer -endpoint http://localhost:8080/upload file.txt
```

### Reading Order (for newcomers)
1. README.md - understand what it does
2. QUICKSTART.md - learn how to use it
3. cmd/streamer/main.go - see how it starts
4. internal/coordinator/coordinator.go - see how it works
5. internal/reader/reader.go - understand file processing
6. pkg/client/http.go - understand network communication
7. ARCHITECTURE.md - deep dive into design
8. Tests - see it in action

## File Relationships

```
Documentation Layer
├── README.md (user-facing)
├── QUICKSTART.md (getting started)
├── ARCHITECTURE.md (deep technical)
├── PROJECT_SUMMARY.md (overview)
└── FILE_INDEX.md (navigation)

Application Layer
├── cmd/streamer/main.go (entry point)
└── cmd/testserver/main.go (test server)

Business Logic Layer
├── internal/coordinator (orchestration)
├── internal/reader (file processing)
└── internal/sender (chunk transmission)

Infrastructure Layer
├── pkg/client (network abstraction)
├── internal/config (configuration)
└── internal/metrics (observability)

Test Layer
├── *_test.go (unit/integration tests)
└── pkg/client/mock.go (test doubles)

Build Layer
├── go.mod/go.sum (dependencies)
└── Makefile (automation)
```

---

**Last Updated**: 2025-11-03
**Total Files**: 25
**Total Lines**: ~3,500
