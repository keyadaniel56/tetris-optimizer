package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"tetris-optimizer/cmd/internal/models"
)

/* ===================== File Parsing ===================== */

func ParseFile(path string) []models.Tetromino {
	file, err := os.Open(path)
	if err != nil {
		ErrorExit(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var lines []string

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		ErrorExit(err)
	}

	// Remove trailing empty lines
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	if len(lines) == 0 {
		ErrorExit(fmt.Errorf("empty file"))
	}

	var tets []models.Tetromino

	for i := 0; i < len(lines); {
		if i+4 > len(lines) {
			ErrorExit(fmt.Errorf("invalid tetromino format"))
		}

		grid := make([]string, 4)
		for j := 0; j < 4; j++ {
			grid[j] = strings.TrimSpace(lines[i+j])
		}

		tet := ParseTetromino(grid, rune('A'+len(tets)))
		tets = append(tets, tet)

		i += 4

		// Separator (if not end of file)
		if i < len(lines) {
			if strings.TrimSpace(lines[i]) != "" {
				ErrorExit(fmt.Errorf("missing separator line"))
			}
			i++
		}
	}

	if len(tets) == 0 {
		ErrorExit(fmt.Errorf("no tetromino found"))
	}

	return tets
}

/* ===================== Tetromino Parsing ===================== */

func ParseTetromino(grid []string, id rune) models.Tetromino {
	var blocks []models.Point

	for y, row := range grid {
		if len(row) != 4 {
			ErrorExit(fmt.Errorf("invalid row length"))
		}

		for x, c := range row {
			if c == '#' {
				blocks = append(blocks, models.Point{X: x, Y: y})
			} else if c != '.' {
				ErrorExit(fmt.Errorf("invalid character"))
			}
		}
	}

	if len(blocks) != 4 || !isConnected(blocks) {
		ErrorExit(fmt.Errorf("invalid tetromino shape"))
	}

	normalize(blocks)

	return models.Tetromino{
		Blocks: blocks,
		ID:     id,
	}
}

/* ===================== Validation ===================== */

func isConnected(blocks []models.Point) bool {
	visited := make(map[models.Point]bool)

	var dfs func(models.Point)
	dfs = func(p models.Point) {
		visited[p] = true

		directions := []models.Point{
			{X: 1, Y: 0}, {X: -1, Y: 0},
			{X: 0, Y: 1}, {X: 0, Y: -1},
		}

		for _, d := range directions {
			np := models.Point{X: p.X + d.X, Y: p.Y + d.Y}
			if contains(blocks, np) && !visited[np] {
				dfs(np)
			}
		}
	}

	dfs(blocks[0])
	return len(visited) == 4
}

func contains(blocks []models.Point, p models.Point) bool {
	for _, b := range blocks {
		if b == p {
			return true
		}
	}
	return false
}

func normalize(blocks []models.Point) {
	minX, minY := blocks[0].X, blocks[0].Y

	for _, b := range blocks {
		if b.X < minX {
			minX = b.X
		}
		if b.Y < minY {
			minY = b.Y
		}
	}

	for i := range blocks {
		blocks[i].X -= minX
		blocks[i].Y -= minY
	}
}

/* ===================== Solver ===================== */

func Solve(tets []models.Tetromino) [][]rune {
	size := minSquareSize(len(tets))

	for {
		board := makeBoard(size)
		if backtrack(board, tets, 0) {
			return board
		}
		size++
	}
}

func backtrack(board [][]rune, tets []models.Tetromino, idx int) bool {
	if idx == len(tets) {
		return true
	}

	t := tets[idx]

	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board); x++ {
			if canPlace(board, t, x, y) {
				place(board, t, x, y)
				if backtrack(board, tets, idx+1) {
					return true
				}
				remove(board, t, x, y)
			}
		}
	}

	return false
}

/* ===================== Board Helpers ===================== */

func canPlace(board [][]rune, t models.Tetromino, x, y int) bool {
	for _, b := range t.Blocks {
		nx := x + b.X
		ny := y + b.Y

		if nx < 0 || ny < 0 || nx >= len(board) || ny >= len(board) {
			return false
		}
		if board[ny][nx] != '.' {
			return false
		}
	}

	return true
}

func place(board [][]rune, t models.Tetromino, x, y int) {
	for _, b := range t.Blocks {
		board[y+b.Y][x+b.X] = t.ID
	}
}

func remove(board [][]rune, t models.Tetromino, x, y int) {
	for _, b := range t.Blocks {
		board[y+b.Y][x+b.X] = '.'
	}
}

/* ===================== Board Utils ===================== */

func minSquareSize(n int) int {
	size := 2
	for size*size < n*4 {
		size++
	}
	return size
}

func makeBoard(size int) [][]rune {
	board := make([][]rune, size)
	for i := range board {
		board[i] = []rune(strings.Repeat(".", size))
	}
	return board
}

func PrintBoard(board [][]rune) {
	for _, row := range board {
		fmt.Println(string(row))
	}
}

/* ===================== Error Helper ===================== */

