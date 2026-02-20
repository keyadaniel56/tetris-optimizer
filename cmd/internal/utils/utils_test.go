package utils

import (
	"os"
	"testing"

	"tetris-optimizer/cmd/internal/models"
)

// Helper to create temporary test files
func createTempFile(t *testing.T, content string) string {
	t.Helper()

	file, err := os.CreateTemp("", "tetromino_test_*.txt")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer file.Close()

	_, err = file.WriteString(content)
	if err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	return file.Name()
}

// ===================== Valid Tetrominoes =====================
func TestParseFile_ValidTetrominoes(t *testing.T) {
	content := `...#
...#
...#
...#

....
....
....
####

.###
...#
....
....`

	file := createTempFile(t, content)
	defer os.Remove(file)

	tets := ParseFile(file)
	if len(tets) != 3 {
		t.Fatalf("expected 3 tetrominoes, got %d", len(tets))
	}

	// After normalize, vertical line will be at X=0
	expected := [][]models.Point{
		{
			{X: 0, Y: 0},
			{X: 0, Y: 1},
			{X: 0, Y: 2},
			{X: 0, Y: 3},
		},
		{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 2, Y: 0},
			{X: 3, Y: 0},
		},
		{
			{X: 0, Y: 0},
			{X: 1, Y: 0},
			{X: 2, Y: 0},
			{X: 2, Y: 1},
		},
	}

	for i, tet := range tets {
		for j, b := range tet.Blocks {
			exp := expected[i][j]
			if b != exp {
				t.Errorf("tetromino %d, block %d: expected %+v, got %+v", i, j, exp, b)
			}
		}
	}
}

// ===================== Invalid Row Length =====================
func TestParseFile_InvalidRowLength(t *testing.T) {
	content := `
...#
..##
...`

	file := createTempFile(t, content)
	defer os.Remove(file)

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected parse to panic on invalid tetromino format")
		}
	}()

	ParseFile(file)
}

// ===================== Invalid Character =====================
func TestParseFile_InvalidCharacter(t *testing.T) {
	content := `
...#
...X
...#
...#`

	file := createTempFile(t, content)
	defer os.Remove(file)

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected parse to panic on invalid character")
		}
	}()

	ParseFile(file)
}

// ===================== Disconnected Tetromino =====================
func TestParseFile_DisconnectedTetromino(t *testing.T) {
	content := `
#...
....
...#
....`

	file := createTempFile(t, content)
	defer os.Remove(file)

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected parse to panic on disconnected tetromino")
		}
	}()

	ParseFile(file)
}