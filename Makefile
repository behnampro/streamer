.PHONY: build test clean run-server run-streamer install help

# Build variables
BINARY_DIR=bin
STREAMER_BINARY=$(BINARY_DIR)/streamer
SERVER_BINARY=$(BINARY_DIR)/testserver

# Go variables
GOFLAGS=-v
TESTFLAGS=-v -race -coverprofile=coverage.out

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build all binaries
	@echo "Building streamer..."
	@mkdir -p $(BINARY_DIR)
	go build $(GOFLAGS) -o $(STREAMER_BINARY) ./cmd/streamer
	@echo "Building test server..."
	go build $(GOFLAGS) -o $(SERVER_BINARY) ./cmd/testserver
	@echo "Build complete!"

install: ## Install dependencies
	go mod download
	go mod tidy

test: ## Run all tests
	go test $(TESTFLAGS) ./...

test-unit: ## Run unit tests only
	go test $(TESTFLAGS) ./internal/reader

test-integration: ## Run integration tests
	go test $(TESTFLAGS) ./internal/coordinator

test-coverage: ## Run tests and show coverage
	go test $(TESTFLAGS) ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

bench: ## Run benchmarks
	go test -bench=. -benchmem ./...

run-server: build ## Run the test server
	./$(SERVER_BINARY) -port 8080 -upload-dir ./uploads

run-streamer: build ## Run the streamer (requires files as arguments)
	@if [ -z "$(FILES)" ]; then \
		echo "Usage: make run-streamer FILES=\"file1.txt file2.txt\""; \
		exit 1; \
	fi
	./$(STREAMER_BINARY) -endpoint http://localhost:8080/upload $(FILES)

demo: build ## Run a complete demo (server + streamer)
	@echo "Creating test files..."
	@mkdir -p testdata
	@for i in 1 2 3; do \
		echo "Generating testdata/file$$i.txt..."; \
		yes "This is test file $$i with repeated content. " | head -n 1000 > testdata/file$$i.txt; \
	done
	@echo ""
	@echo "Starting test server in background..."
	@./$(SERVER_BINARY) -port 8080 -upload-dir ./uploads > server.log 2>&1 & \
	SERVER_PID=$$!; \
	echo "Server PID: $$SERVER_PID"; \
	sleep 2; \
	echo ""; \
	echo "Running streamer..."; \
	./$(STREAMER_BINARY) \
		-endpoint http://localhost:8080/upload \
		-chunk-size 1024 \
		-max-files 2 \
		testdata/file1.txt testdata/file2.txt testdata/file3.txt || true; \
	echo ""; \
	echo "Stopping server..."; \
	kill $$SERVER_PID 2>/dev/null || true; \
	echo ""; \
	echo "Demo complete! Check ./uploads for received files."

clean: ## Clean build artifacts and test data
	rm -rf $(BINARY_DIR)
	rm -rf uploads
	rm -rf testdata
	rm -f coverage.out coverage.html
	rm -f server.log

fmt: ## Format code
	go fmt ./...

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint (requires golangci-lint installed)
	golangci-lint run

.DEFAULT_GOAL := help
