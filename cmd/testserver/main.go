package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type Server struct {
	uploadDir string
	mu        sync.Mutex
	files     map[string]*os.File
	chunks    map[string]int
}

func NewServer(uploadDir string) *Server {
	return &Server{
		uploadDir: uploadDir,
		files:     make(map[string]*os.File),
		chunks:    make(map[string]int),
	}
}

func (s *Server) uploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	fileName := r.Header.Get("X-File-Name")
	chunkSeq := r.Header.Get("X-Chunk-Seq")
	isFinal := r.Header.Get("X-Chunk-Final")

	if fileName == "" {
		http.Error(w, "Missing X-File-Name header", http.StatusBadRequest)
		return
	}

	log.Printf("Received chunk %s for file %s (final=%s)", chunkSeq, fileName, isFinal)

	// Read chunk data
	data, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading body: %v", err)
		http.Error(w, "Failed to read body", http.StatusInternalServerError)
		return
	}

	// Get or create file handle
	s.mu.Lock()
	f, exists := s.files[fileName]
	if !exists {
		outPath := filepath.Join(s.uploadDir, fileName)
		f, err = os.Create(outPath)
		if err != nil {
			s.mu.Unlock()
			log.Printf("Error creating file: %v", err)
			http.Error(w, "Failed to create file", http.StatusInternalServerError)
			return
		}
		s.files[fileName] = f
		s.chunks[fileName] = 0
	}

	// Write data
	if _, err := f.Write(data); err != nil {
		s.mu.Unlock()
		log.Printf("Error writing data: %v", err)
		http.Error(w, "Failed to write data", http.StatusInternalServerError)
		return
	}

	s.chunks[fileName]++
	chunkCount := s.chunks[fileName]

	// Close file if final chunk
	if isFinal == "true" {
		f.Close()
		delete(s.files, fileName)
		log.Printf("Completed file %s (%d chunks)", fileName, chunkCount)
	}

	s.mu.Unlock()

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}

func (s *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "=== Server Statistics ===\n")
	fmt.Fprintf(w, "Active uploads: %d\n", len(s.files))
	fmt.Fprintf(w, "\nChunks received per file:\n")

	for fileName, count := range s.chunks {
		status := "in progress"
		if _, active := s.files[fileName]; !active {
			status = "completed"
		}
		fmt.Fprintf(w, "  %s: %d chunks (%s)\n", fileName, count, status)
	}
}

func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for name, f := range s.files {
		f.Close()
		log.Printf("Closed file: %s", name)
	}
}

func main() {
	port := flag.Int("port", 8080, "Server port")
	uploadDir := flag.String("upload-dir", "./uploads", "Directory to store uploaded files")
	flag.Parse()

	// Create upload directory
	if err := os.MkdirAll(*uploadDir, 0755); err != nil {
		log.Fatalf("Failed to create upload directory: %v", err)
	}

	server := NewServer(*uploadDir)
	defer server.Close()

	http.HandleFunc("/upload", server.uploadHandler)
	http.HandleFunc("/stats", server.statsHandler)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Test server listening on %s", addr)
	log.Printf("Upload directory: %s", *uploadDir)
	log.Printf("Endpoints:")
	log.Printf("  POST /upload - Receive file chunks")
	log.Printf("  GET  /stats  - View statistics")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
