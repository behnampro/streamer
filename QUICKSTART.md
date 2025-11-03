# Quick Start Guide

This guide will help you get the file streamer up and running in minutes.

## Prerequisites

- Go 1.21 or higher
- Make (optional, for convenience)

## Installation

```bash
# Clone or navigate to the project directory
cd filestreamer

# Install dependencies
go mod download

# Build the binaries
make build
# OR without make:
go build -o bin/streamer ./cmd/streamer
go build -o bin/testserver ./cmd/testserver
```

## Quick Demo

Run the built-in demo to see the system in action:

```bash
make demo
```

This will:
1. Create 3 test files with sample data
2. Start a test HTTP server on port 8080
3. Stream the files to the server
4. Display metrics and results

## Manual Testing

### Step 1: Start the Test Server

In one terminal:

```bash
./bin/testserver -port 8080 -upload-dir ./uploads
```

The server will:
- Listen on `http://localhost:8080/upload`
- Save received files to `./uploads/`
- Provide stats at `http://localhost:8080/stats`

### Step 2: Create Test Files

```bash
# Create a directory for test files
mkdir -p testdata

# Generate a test file
echo "The quick brown fox jumps over the lazy dog. " | \
  perl -ne 'print $_ x 10000' > testdata/large.txt

# Or create multiple files
for i in {1..3}; do
  yes "This is test file $i with some sample content. " | \
    head -n 1000 > testdata/file$i.txt
done
```

### Step 3: Run the Streamer

In another terminal:

```bash
# Stream a single file
./bin/streamer testdata/large.txt

# Stream multiple files
./bin/streamer testdata/file1.txt testdata/file2.txt testdata/file3.txt

# With custom options
./bin/streamer \
  -endpoint http://localhost:8080/upload \
  -chunk-size 32768 \
  -max-files 2 \
  -retries 3 \
  testdata/*.txt
```

### Step 4: Verify Results

Check the uploaded files:

```bash
# List uploaded files
ls -lh uploads/

# Compare with original
diff testdata/large.txt uploads/large.txt

# View server stats
curl http://localhost:8080/stats
```

## Command-Line Options

```bash
./bin/streamer -h
```

Available options:
- `-endpoint`: Server URL (default: `http://localhost:8080/upload`)
- `-chunk-size`: Bytes per chunk (default: `65536`)
- `-max-files`: Parallel file limit (default: `4`)
- `-retries`: Send retry attempts (default: `3`)
- `-continue-on-error`: Keep going on errors (default: `false`)

## Running Tests

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests
make test-integration

# With coverage report
make test-coverage
```

## Example: Processing Large Files

```bash
# Generate a 100MB test file
dd if=/dev/urandom bs=1M count=100 | base64 > testdata/100mb.txt

# Start server
./bin/testserver -port 8080 &
SERVER_PID=$!

# Stream with optimized settings
./bin/streamer \
  -chunk-size 1048576 \
  -max-files 1 \
  testdata/100mb.txt

# Cleanup
kill $SERVER_PID
```

## Troubleshooting

### Connection Refused
- Ensure the test server is running
- Check the endpoint URL matches the server

### Memory Issues
- Reduce `-chunk-size` (e.g., `-chunk-size 32768`)
- Reduce `-max-files` (e.g., `-max-files 1`)

### Slow Performance
- Increase `-chunk-size` (e.g., `-chunk-size 262144`)
- Increase `-max-files` for multiple files

### Word Boundary Issues
- Check logs for "word too long" warnings
- Files should be text with regular whitespace
- Binary files are not supported

## Monitoring

Watch logs in real-time:

```bash
# Streamer logs show:
# - File processing start/completion
# - Chunk counts and sizes
# - Send operations
# - Final statistics

# Example output:
# 2024/01/01 12:00:00 Starting to process 3 files
# 2024/01/01 12:00:00 Started reading file: test.txt
# 2024/01/01 12:00:00 Sending chunk 0 for file test.txt (1024 bytes)
# ...
# 2024/01/01 12:00:01 Processing complete: 3 files, 487 chunks, 30.00 MB
```

## Next Steps

- Read the full [README.md](README.md) for architecture details
- Review the [API specification](README.md#http-api-specification)
- Explore the [configuration options](README.md#configuration)
- Check out the [source code](internal/) for implementation details

## Clean Up

```bash
# Remove build artifacts and test data
make clean

# Or manually:
rm -rf bin/ uploads/ testdata/ coverage.* server.log
```
