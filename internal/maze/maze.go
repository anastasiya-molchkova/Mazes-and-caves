// package maze is the main linking part of the project, defines the Maze type.
package maze

import (
	"errors"
	"fmt"
	"io"
	"os"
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

// Parse reads a maze from io.Reader and validates its dimensions and wall matrices.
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
	} else if !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("maze: reading trailing data: %w", err)
	}

	return m, nil
}

// Load opens the file at path and parses its contents as a maze.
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
