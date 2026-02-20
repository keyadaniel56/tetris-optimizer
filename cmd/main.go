package main

import (
	"fmt"
	"os"
	"tetris-optimizer/cmd/internal/models"
	"tetris-optimizer/cmd/internal/utils"
)

/* ===================== Solver ===================== */

func solve(tets []models.Tetromino) [][]rune {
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

func canPlace(board [][]rune, t models.Tetromino, x, y int) bool {
	for _, b := range t.Blocks {
		nx := x + b.X
		ny := y + b.Y

		if nx < 0 || ny < 0 || ny >= len(board) || nx >= len(board) {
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
		board[i] = []rune(make([]rune, size))
		for j := range board[i] {
			board[i][j] = '.'
		}
	}
	return board
}

func printBoard(board [][]rune) {
	for _, row := range board {
		fmt.Println(string(row))
	}
}

/* ===================== Main ===================== */

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: ./tetris <file>")
		os.Exit(1)
	}

	// Use the utils package to parse the file
	tets := utils.ParseFile(os.Args[1])
	board := solve(tets)
	printBoard(board)
}