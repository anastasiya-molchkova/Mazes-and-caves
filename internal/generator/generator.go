// Package generator is implemented as a separate block to generate new maze.
package generator

import (
	"fmt"

	"maze/internal/maze"
)

// New creates an empty maze with the specified dimensions and outer walls.
// It returns an error if either dimension is outside the supported range.
func New(rows, cols int) (*maze.Maze, error) {
	if rows < 1 || cols < 1 || rows > maze.MaxSize || cols > maze.MaxSize {
		return nil, fmt.Errorf("generator: size %dx%d is outside 1..%d", rows, cols, maze.MaxSize)
	}
	m := &maze.Maze{Rows: rows, Cols: cols, Right: newGrid(rows, cols), Down: newGrid(rows, cols)}
	for r := 0; r < rows; r++ {
		m.Right[r][cols-1] = true
	}
	for c := 0; c < cols; c++ {
		m.Down[rows-1][c] = true
	}
	return m, nil
}

func newGrid(rows, cols int) [][]bool {
	g := make([][]bool, rows)
	for i := range g {
		g[i] = make([]bool, cols)
	}
	return g
}
