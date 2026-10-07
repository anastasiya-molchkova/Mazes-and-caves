// Package maze implements the thin-walled maze model and its file format.
package maze

import (
	"errors"
	"fmt"
	"io"
	"os"
)

// MaxSize is the maximum number of rows and columns of a maze.
const MaxSize = 50

// Maze is a rows x cols table of cells separated by thin walls.
//
// Right[r][c] reports a wall to the right of cell (r, c); Down[r][c] reports
// a wall below it. The outer border is always walled, as it is in the file
// format, where the last column of Right and the last row of Down are ones.
type Maze struct {
	Rows, Cols int
	Right      [][]bool
	Down       [][]bool
}

// New returns a maze of the given size with all inner walls absent and the
// outer border present.
func New(rows, cols int) (*Maze, error) {
	if err := checkSize(rows, cols); err != nil {
		return nil, err
	}
	m := &Maze{Rows: rows, Cols: cols, Right: newGrid(rows, cols), Down: newGrid(rows, cols)}
	for r := 0; r < rows; r++ {
		m.Right[r][cols-1] = true
	}
	for c := 0; c < cols; c++ {
		m.Down[rows-1][c] = true
	}
	return m, nil
}

// Parse reads a maze in the project file format: "rows cols", the matrix of
// walls to the right of each cell, then the matrix of walls below each cell.
func Parse(r io.Reader) (*Maze, error) {
	var rows, cols int
	if _, err := fmt.Fscan(r, &rows, &cols); err != nil {
		return nil, fmt.Errorf("maze: reading size: %w", err)
	}
	if err := checkSize(rows, cols); err != nil {
		return nil, err
	}
	m := &Maze{Rows: rows, Cols: cols, Right: newGrid(rows, cols), Down: newGrid(rows, cols)}
	for i, grid := range [][][]bool{m.Right, m.Down} {
		for row := 0; row < rows; row++ {
			for col := 0; col < cols; col++ {
				var v int
				if _, err := fmt.Fscan(r, &v); err != nil {
					return nil, fmt.Errorf("maze: reading matrix %d at (%d, %d): %w", i+1, row, col, err)
				}
				if v != 0 && v != 1 {
					return nil, fmt.Errorf("maze: matrix %d at (%d, %d): value %d is not 0 or 1", i+1, row, col, v)
				}
				grid[row][col] = v == 1
			}
		}
	}
	var extra int
	if _, err := fmt.Fscan(r, &extra); err == nil {
		return nil, errors.New("maze: unexpected data after the matrices")
	}
	return m, nil
}

// Load reads a maze from the named file.
func Load(path string) (*Maze, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}

func checkSize(rows, cols int) error {
	if rows < 1 || cols < 1 || rows > MaxSize || cols > MaxSize {
		return fmt.Errorf("maze: size %dx%d is outside 1..%d", rows, cols, MaxSize)
	}
	return nil
}

func newGrid(rows, cols int) [][]bool {
	g := make([][]bool, rows)
	for i := range g {
		g[i] = make([]bool, cols)
	}
	return g
}
