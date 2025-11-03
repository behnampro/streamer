package reader

import (
	"unicode"
)

// Chunk represents a piece of file content with metadata
type Chunk struct {
	// FileName is the name of the source file
	FileName string

	// Seq is the sequence number (0-based) for ordering
	Seq uint64

	// Data contains the actual chunk bytes
	Data []byte

	// IsFinal indicates if this is the last chunk for this file
	IsFinal bool
}

// isWhitespace checks if a byte is ASCII whitespace
// For performance, we check only ASCII whitespace (space, tab, newline, carriage return)
// For full Unicode support, use unicode.IsSpace on runes
func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

// findLastWordBoundary finds the index after the last whitespace character in data
// Returns -1 if no whitespace is found
// The returned index points to the first byte after the whitespace (start of the next word)
func findLastWordBoundary(data []byte) int {
	// Scan backwards from the end to find the last whitespace
	for i := len(data) - 1; i >= 0; i-- {
		if isWhitespace(data[i]) {
			// Return the index after the whitespace
			// This is where the next word starts (or where we should split)
			return i + 1
		}
	}
	return -1 // No whitespace found
}

// findLastWordBoundaryUnicode finds the last word boundary considering full Unicode
// This is slower but more correct for non-ASCII text
func findLastWordBoundaryUnicode(data []byte) int {
	if len(data) == 0 {
		return -1
	}

	// Convert to string to handle UTF-8 properly
	s := string(data)
	runes := []rune(s)

	// Scan backwards through runes
	bytePos := len(data)
	for i := len(runes) - 1; i >= 0; i-- {
		r := runes[i]
		// Get the byte size of this rune
		runeSize := len(string(r))
		bytePos -= runeSize

		if unicode.IsSpace(r) {
			// Return position after this whitespace
			return bytePos + runeSize
		}
	}

	return -1 // No whitespace found
}

// splitAtWordBoundary splits data at a word boundary near maxSize
// Returns (chunk, leftover)
// If no whitespace is found and allowOverflow is true, returns entire data as chunk
func splitAtWordBoundary(data []byte, maxSize int, allowOverflow bool) (chunk, leftover []byte) {
	if len(data) <= maxSize {
		// Check if the end is already at a word boundary
		if len(data) == 0 || isWhitespace(data[len(data)-1]) {
			return data, nil
		}

		// Find last word boundary within the data
		splitIdx := findLastWordBoundary(data)
		if splitIdx > 0 {
			return data[:splitIdx], data[splitIdx:]
		}

		// No whitespace found
		if allowOverflow {
			return data, nil
		}
		return nil, data
	}

	// Data is larger than maxSize, try to split at maxSize
	splitIdx := findLastWordBoundary(data[:maxSize])
	if splitIdx > 0 {
		return data[:splitIdx], data[splitIdx:]
	}

	// No whitespace in first maxSize bytes
	// Try to find first whitespace after maxSize (within allowOverflow limit)
	if allowOverflow {
		splitIdx = findLastWordBoundary(data)
		if splitIdx > 0 {
			return data[:splitIdx], data[splitIdx:]
		}
		// No whitespace at all - return everything
		return data, nil
	}

	// Can't split, return nothing and keep as leftover
	return nil, data
}
