package validate

import (
	"testing"

	model "maze/internal/model"
)

// newMaze3x3 возвращает лабиринт 3×3 без внутренних стен.
// Нужен только для проверки диапазонов координат (1..3).
func newMaze3x3() *model.Maze {
	return &model.Maze{
		Rows: 3, Cols: 3,
		Right: [][]bool{
			{false, false, true},
			{false, false, true},
			{false, false, true},
		},
		Down: [][]bool{
			{false, false, false},
			{false, false, false},
			{true, true, true},
		},
	}
}

// TestCoords_Valid проверяет, что корректные координаты
// не дают ошибки.
func TestCoords_Valid(t *testing.T) {
	m := newMaze3x3()
	// старт (1,1), финиш (3,3) — в диапазоне, не совпадают
	if msg := Coords(m, 1, 1, 3, 3); msg != "" {
		t.Errorf("ожидалась пустая строка, получено %q", msg)
	}
}

// TestCoords_RowOutOfRange проверяет, что строка вне 1..Rows
// даёт сообщение об ошибке с правильным диапазоном.
func TestCoords_RowOutOfRange(t *testing.T) {
	m := newMaze3x3()
	// строка 0 — меньше 1
	if msg := Coords(m, 0, 1, 2, 2); msg != "Row must be between 1 and 3" {
		t.Errorf("ожидалось сообщение про Row, получено %q", msg)
	}
	// строка 4 — больше 3
	if msg := Coords(m, 4, 1, 2, 2); msg != "Row must be between 1 and 3" {
		t.Errorf("ожидалось сообщение про Row, получено %q", msg)
	}
}

// TestCoords_ColOutOfRange проверяет, что столбец вне 1..Cols
// даёт сообщение об ошибке с правильным диапазоном.
func TestCoords_ColOutOfRange(t *testing.T) {
	m := newMaze3x3()
	// столбец 0 — меньше 1
	if msg := Coords(m, 1, 0, 2, 2); msg != "Col must be between 1 and 3" {
		t.Errorf("ожидалось сообщение про Col, получено %q", msg)
	}
	// столбец 4 — больше 3
	if msg := Coords(m, 1, 4, 2, 2); msg != "Col must be between 1 and 3" {
		t.Errorf("ожидалось сообщение про Col, получено %q", msg)
	}
}

// TestCoords_SameStartFinish проверяет, что совпадение старта
// и финиша даёт сообщение об ошибке.
func TestCoords_SameStartFinish(t *testing.T) {
	m := newMaze3x3()
	if msg := Coords(m, 2, 2, 2, 2); msg != "Error: start and finish are the same" {
		t.Errorf("ожидалось сообщение про совпадение, получено %q", msg)
	}
}
