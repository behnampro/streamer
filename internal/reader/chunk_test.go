package reader

import (
	"bytes"
	"testing"
)

func TestIsWhitespace(t *testing.T) {
	tests := []struct {
		name     string
		b        byte
		expected bool
	}{
		{"space", ' ', true},
		{"tab", '\t', true},
		{"newline", '\n', true},
		{"carriage return", '\r', true},
		{"letter", 'a', false},
		{"digit", '5', false},
		{"punctuation", '.', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isWhitespace(tt.b)
			if result != tt.expected {
				t.Errorf("isWhitespace(%q) = %v, expected %v", tt.b, result, tt.expected)
			}
		})
	}
}

func TestFindLastWordBoundary(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		expected int
	}{
		{
			name:     "empty data",
			data:     []byte{},
			expected: -1,
		},
		{
			name:     "no whitespace",
			data:     []byte("helloworld"),
			expected: -1,
		},
		{
			name:     "ends with space",
			data:     []byte("hello world "),
			expected: 12,
		},
		{
			name:     "ends with newline",
			data:     []byte("hello world\n"),
			expected: 12,
		},
		{
			name:     "space in middle",
			data:     []byte("hello world"),
			expected: 6,
		},
		{
			name:     "multiple spaces",
			data:     []byte("hello   world   foo"),
			expected: 16,
		},
		{
			name:     "tab separator",
			data:     []byte("hello\tworld"),
			expected: 6,
		},
		{
			name:     "mixed whitespace",
			data:     []byte("hello \t\n world"),
			expected: 9, // After the space at index 8
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := findLastWordBoundary(tt.data)
			if result != tt.expected {
				t.Errorf("findLastWordBoundary(%q) = %d, expected %d", tt.data, result, tt.expected)
			}
		})
	}
}

func TestSplitAtWordBoundary(t *testing.T) {
	tests := []struct {
		name          string
		data          []byte
		maxSize       int
		allowOverflow bool
		expectedChunk []byte
		expectedLeft  []byte
	}{
		{
			name:          "empty data",
			data:          []byte{},
			maxSize:       10,
			allowOverflow: true,
			expectedChunk: []byte{},
			expectedLeft:  nil,
		},
		{
			name:          "fits within maxSize with space at end",
			data:          []byte("hello "),
			maxSize:       10,
			allowOverflow: true,
			expectedChunk: []byte("hello "),
			expectedLeft:  nil,
		},
		{
			name:          "fits within maxSize no trailing space",
			data:          []byte("hello"),
			maxSize:       10,
			allowOverflow: true,
			expectedChunk: []byte("hello"),
			expectedLeft:  nil,
		},
		{
			name:          "split at space within maxSize",
			data:          []byte("hello world foo"),
			maxSize:       12,
			allowOverflow: true,
			expectedChunk: []byte("hello world "),
			expectedLeft:  []byte("foo"),
		},
		{
			name:          "no space within maxSize, overflow allowed",
			data:          []byte("verylongword more text"),
			maxSize:       5,
			allowOverflow: true,
			expectedChunk: []byte("verylongword more "),
			expectedLeft:  []byte("text"),
		},
		{
			name:          "no space within maxSize, overflow not allowed",
			data:          []byte("verylongword more text"),
			maxSize:       5,
			allowOverflow: false,
			expectedChunk: nil,
			expectedLeft:  []byte("verylongword more text"),
		},
		{
			name:          "exact split at word boundary",
			data:          []byte("hello "),
			maxSize:       6,
			allowOverflow: true,
			expectedChunk: []byte("hello "),
			expectedLeft:  nil,
		},
		{
			name:          "data larger than maxSize with space",
			data:          []byte("hello world this is a test"),
			maxSize:       15,
			allowOverflow: true,
			expectedChunk: []byte("hello world "),
			expectedLeft:  []byte("this is a test"),
		},
		{
			name:          "single word no whitespace, overflow allowed",
			data:          []byte("superlongword"),
			maxSize:       5,
			allowOverflow: true,
			expectedChunk: []byte("superlongword"),
			expectedLeft:  nil,
		},
		{
			name:          "newline as boundary",
			data:          []byte("line1\nline2"),
			maxSize:       8,
			allowOverflow: true,
			expectedChunk: []byte("line1\n"),
			expectedLeft:  []byte("line2"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chunk, leftover := splitAtWordBoundary(tt.data, tt.maxSize, tt.allowOverflow)

			if !bytes.Equal(chunk, tt.expectedChunk) {
				t.Errorf("chunk = %q, expected %q", chunk, tt.expectedChunk)
			}

			if !bytes.Equal(leftover, tt.expectedLeft) {
				t.Errorf("leftover = %q, expected %q", leftover, tt.expectedLeft)
			}

			// Verify that chunk + leftover = original data
			combined := append(chunk, leftover...)
			if !bytes.Equal(combined, tt.data) {
				t.Errorf("chunk + leftover != original data")
			}
		})
	}
}

func TestSplitAtWordBoundaryPreservesWords(t *testing.T) {
	text := []byte("The quick brown fox jumps over the lazy dog")
	maxSize := 15

	chunk, leftover := splitAtWordBoundary(text, maxSize, true)

	// Chunk should not be empty
	if len(chunk) == 0 {
		t.Error("chunk should not be empty")
	}

	// Chunk should end with whitespace or be at the end of data
	if len(leftover) > 0 && !isWhitespace(chunk[len(chunk)-1]) {
		t.Errorf("chunk should end with whitespace when there's leftover, got %q", chunk[len(chunk)-1])
	}

	// Leftover should not start with whitespace (it's been consumed)
	if len(leftover) > 0 && isWhitespace(leftover[0]) {
		t.Errorf("leftover should not start with whitespace, got %q", leftover[0])
	}

	// Verify concatenation
	if !bytes.Equal(append(chunk, leftover...), text) {
		t.Error("chunk + leftover should equal original text")
	}
}
