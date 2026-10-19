// package maze is the main linking part of the project, defines the Maze type.
package model

import (
	"fmt"
)

// const MaxSize is the maximum number of rows or columns in a maze.
const MaxSize = 50

// Maze represents a grid of cells and the walls between them.
//
// Right[r][c] indicates whether cell (r, c) has a right wall.
// Down[r][c] indicates whether cell (r, c) has a bottom wall.
type Maze struct {
	Rows, Cols int
	Right      [][]bool
	Down       [][]bool
}

func CheckSizes(rows, cols int) error {
	if rows < 1 || cols < 1 || rows > MaxSize || cols > MaxSize {
		return fmt.Errorf("maze: size %dx%d is outside 1..%d", rows, cols, MaxSize)
	}
	return nil
}
