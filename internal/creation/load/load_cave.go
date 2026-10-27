// Package load parses cave data and loads caves from files.
package load

import (
	"errors"
	"fmt"
	"io"
	"os"

	"maze/internal/model"
)

// Parse reads a cave from io.Reader and validates its dimensions and cells matrice.
func ParseCave(r io.Reader) (*model.Cave, error) {
	var rows, cols int
	if _, err := fmt.Fscan(r, &rows, &cols); err != nil {
		return nil, fmt.Errorf("cave: reading size: %w", err)
	}
	if err := model.CheckSizes(rows, cols); err != nil {
		return nil, err
	}

	m := &model.Cave{Rows: rows, Cols: cols, Cells: model.NewGrid(rows, cols)}
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			var v int
			if _, err := fmt.Fscan(r, &v); err != nil {
				return nil, fmt.Errorf("cave: reading matrix at (%d, %d): %w", row, col, err)
			}
			if v != 0 && v != 1 {
				return nil, fmt.Errorf("cave: matrix at (%d, %d): value %d is not 0 or 1", row, col, v)
			}
			m.Cells[row][col] = v == 1
		}
	}

	var extra int
	if _, err := fmt.Fscan(r, &extra); err == nil {
		return nil, errors.New("cave: unexpected data after the matrices")
	} else if !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("cave: reading trailing data: %w", err)
	}

	return m, nil
}

// Load opens the file at path and parses its contents as a cave.
func LoadCave(path string) (*model.Cave, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseCave(f)
}
