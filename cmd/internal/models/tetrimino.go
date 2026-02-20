package models

type Point struct {
	X, Y int
}

type Tetromino struct {
	Blocks []Point
	ID     rune
}