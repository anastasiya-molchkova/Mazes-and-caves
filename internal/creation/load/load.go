// Package load parses maze data and loads mazes from files.
package load

import (
	"errors"
	"fmt"
	"io"
	"os"

	"maze/internal/creation/generator"
	"maze/internal/model"
)

// Parse reads a maze from io.Reader and validates its dimensions and wall matrices.
func Parse(r io.Reader) (*model.Maze, error) {
	var rows, cols int
	if _, err := fmt.Fscan(r, &rows, &cols); err != nil {
		return nil, fmt.Errorf("maze: reading size: %w", err)
	}
	if err := model.CheckSizes(rows, cols); err != nil {
		return nil, err
	}
	m := &model.Maze{Rows: rows, Cols: cols, Right: generator.NewGrid(rows, cols), Down: generator.NewGrid(rows, cols)}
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
func Load(path string) (*model.Maze, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f)
}
