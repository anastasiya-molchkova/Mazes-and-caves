// package model defines the Maze type and checks maze dimensions.
package model

import (
	"fmt"
)

// MaxSize is the maximum number of rows or columns in a maze.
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

// CheckSizes reports an error if rows or cols is outside the range [1, MaxSize].
func CheckSizes(rows, cols int) error {
	if rows < 1 || cols < 1 || rows > MaxSize || cols > MaxSize {
		return fmt.Errorf("invalid size: size %dx%d is outside of (1 ... %d)", rows, cols, MaxSize)
	}
	return nil
}
