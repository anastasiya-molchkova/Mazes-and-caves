// Package save writes maze data to files.
package save

import (
	"fmt"
	"os"

	"maze/internal/model"
)

// Save creates or truncates the file at path and writes the maze dimensions
// and wall matrices to it.
func Save(path string, maze *model.Maze) error {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("unable to create file %s: %w", path, err)
	}
	defer f.Close()

	// первая строка - кол-во строк кол-во столбцов
	_, err = fmt.Fprintf(f, "%d %d\n", maze.Rows, maze.Cols)
	if err != nil {
		return fmt.Errorf("error %w during writing rows and columns values to file %s", err, path)
	}

	// заносим значения правых границ
	if err = writeBoardMatrix(f, maze.Right); err != nil {
		return fmt.Errorf("failed to write right borders: %w", err)
	}

	if _, err := fmt.Fprint(f, "\n"); err != nil {
		return fmt.Errorf("error %w during writing new line symbol between two matrices", err)
	}

	// заносим значения нижних границ
	if err = writeBoardMatrix(f, maze.Down); err != nil {
		return fmt.Errorf("failed to write bottom borders: %w", err)
	}
	return nil
}

// Вспомогательная функция для записи матрицы значений bool
func writeBoardMatrix(f *os.File, matrix [][]bool) error {
	for i := range matrix {
		for j := range matrix[i] {
			// пробел между значениями
			if j > 0 {
				if _, err := fmt.Fprint(f, " "); err != nil {
					return fmt.Errorf("error %w during writing space", err)
				}
			}
			// само значение
			board := 0
			if matrix[i][j] {
				board = 1
			}
			if _, err := fmt.Fprintf(f, "%d", board); err != nil {
				return fmt.Errorf("error %w during writing board %dx%d value", err, i+1, j+1)
			}
		}
		// перенос строки
		if _, err := fmt.Fprint(f, "\n"); err != nil {
			return fmt.Errorf("error %w during writing new line symbol", err)
		}
	}
	return nil
}
