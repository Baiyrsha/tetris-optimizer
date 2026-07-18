package main

import (
	"os"
	"testing"
)

func TestParseFileValid(t *testing.T) {
	content := "#...\n#...\n#...\n#...\n\n....\n....\n..##\n..##\n"
	tmpFile := "test_valid.txt"
	os.WriteFile(tmpFile, []byte(content), 0644)
	defer os.Remove(tmpFile)

	tetrominoes, err := ParseFile(tmpFile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tetrominoes) != 2 {
		t.Fatalf("expected 2 tetrominoes, got %d", len(tetrominoes))
	}
}

func TestParseFileInvalid(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"empty file", ""},
		{"too many hashes", "#####\n....\n....\n....\n"},
		{"wrong char", "#ab#\n....\n....\n....\n"},
		{"short line", "#.\n....\n....\n....\n"},
		{"disconnected", "#...\n....\n....\n...#\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile := "test_invalid.txt"
			os.WriteFile(tmpFile, []byte(tt.content), 0644)
			defer os.Remove(tmpFile)

			_, err := ParseFile(tmpFile)
			if err == nil {
				t.Errorf("expected error for %s", tt.name)
			}
		})
	}
}

func TestParseFileBadPath(t *testing.T) {
	_, err := ParseFile("nonexistent.txt")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestIsValidTetromino(t *testing.T) {
	valid := [4]Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}
	if !isValidTetromino(valid) {
		t.Error("expected valid tetromino")
	}

	invalid := [4]Point{{0, 0}, {1, 1}, {2, 2}, {3, 3}}
	if isValidTetromino(invalid) {
		t.Error("expected invalid tetromino")
	}
}

func TestNormalize(t *testing.T) {
	cells := [4]Point{{2, 3}, {2, 4}, {2, 5}, {2, 6}}
	normalized := normalize(cells)
	expected := [4]Point{{0, 0}, {0, 1}, {0, 2}, {0, 3}}

	if normalized != expected {
		t.Errorf("expected %v, got %v", expected, normalized)
	}
}
