// Package save writes maze data to files.
package save

import (
	"fmt"
	"io"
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
	if err := Encode(f, maze); err != nil {
		f.Close()
		return fmt.Errorf("%w (file %s)", err, path)
	}
	return f.Close()
}

// Encode writes maze to w in the project file format:
// "rows cols", the matrix of right walls, an empty line, the matrix of bottom walls.
func Encode(w io.Writer, maze *model.Maze) error {
	// первая строка - кол-во строк кол-во столбцов
	_, err = fmt.Fprintf(f, "%d %d\n", maze.Rows, maze.Cols)
	if err != nil {
		return fmt.Errorf("error %w during writing rows and columns values to file %s", err, path)
	}

	// заносим значения правых границ
	if err = writeBoardMatrix(f, maze.Right); err != nil {
		return fmt.Errorf("failed to write right borders: %w", err)
	}

	if _, err := fmt.Fprint(w, "\n"); err != nil {
		return fmt.Errorf("error %w during writing new line symbol between two matrices", err)
	}

	// заносим значения нижних границ
	if err = writeBoardMatrix(f, maze.Down); err != nil {
		return fmt.Errorf("failed to write bottom borders: %w", err)
	}
	return nil
}

// Вспомогательная функция для записи матрицы значений bool
func writeBoardMatrix(w io.Writer, matrix [][]bool) error {
	for i := range matrix {
		for j := range matrix[i] {
			// пробел между значениями
			if j > 0 {
				if _, err := fmt.Fprint(w, " "); err != nil {
					return fmt.Errorf("error %w during writing space", err)
				}
			}
			// само значение
			board := 0
			if matrix[i][j] {
				board = 1
			}
			if _, err := fmt.Fprintf(w, "%d", board); err != nil {
				return fmt.Errorf("error %w during writing board %dx%d value", err, i+1, j+1)
			}
		}
		// перенос строки
		if _, err := fmt.Fprint(w, "\n"); err != nil {
			return fmt.Errorf("error %w during writing new line symbol", err)
		}
	}
	return nil
}
