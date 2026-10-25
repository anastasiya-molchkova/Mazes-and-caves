package render

import (
	"testing"

	model "maze/internal/model"
)

// approxEqual сравнивает два float32 с допуском.
// Нужно потому, что float32 не всегда точно представляет результат деления
// (например, size/Cols может дать 166.66667 вместо 166.66666...).
func approxEqual(a, b float32) bool {
	const eps = 0.01
	d := a - b
	if d < 0 {
		d = -d
	}
	return d < eps
}

// TestPath_EmptyAndSingle проверяет краевые случаи:
// пустой путь и путь из одной точки не дают отрезков.
func TestPath_EmptyAndSingle(t *testing.T) {
	m := &model.Maze{Rows: 3, Cols: 3}

	if got := Path(m, nil, 300); got != nil {
		t.Errorf("для пустого пути ожидался nil, получено %v", got)
	}
	if got := Path(m, []model.Point{{Row: 0, Col: 0}}, 300); got != nil {
		t.Errorf("для одной точки ожидался nil, получено %v", got)
	}
}

// TestPath_Count проверяет, что для пути из N точек возвращается N-1 отрезок.
func TestPath_Count(t *testing.T) {
	m := &model.Maze{Rows: 3, Cols: 3}
	path := []model.Point{
		{Row: 0, Col: 0},
		{Row: 0, Col: 1},
		{Row: 1, Col: 1},
		{Row: 2, Col: 1},
	}

	got := Path(m, path, 300)

	if len(got) != len(path)-1 {
		t.Fatalf("ожидалось %d отрезков, получено %d", len(path)-1, len(got))
	}
}

// TestPath_Coordinates проверяет координаты отрезков.
// Поле 300×300, лабиринт 3×3 → клетка 100×100, центр клетки (r,c):
//
//	cx = c*100 + 50, cy = r*100 + 50.
//
// Путь (0,0) → (0,1) → (1,1):
//
//	отрезок 1: (50,50) → (150,50)
//	отрезок 2: (150,50) → (150,150)
func TestPath_Coordinates(t *testing.T) {
	m := &model.Maze{Rows: 3, Cols: 3}
	path := []model.Point{
		{Row: 0, Col: 0},
		{Row: 0, Col: 1},
		{Row: 1, Col: 1},
	}

	got := Path(m, path, 300)

	if len(got) != 2 {
		t.Fatalf("ожидалось 2 отрезка, получено %d: %v", len(got), got)
	}

	want := []Line{
		{X1: 50, Y1: 50, X2: 150, Y2: 50},   // (0,0) → (0,1)
		{X1: 150, Y1: 50, X2: 150, Y2: 150}, // (0,1) → (1,1)
	}

	for i, w := range want {
		g := got[i]
		if !approxEqual(g.X1, w.X1) || !approxEqual(g.Y1, w.Y1) ||
			!approxEqual(g.X2, w.X2) || !approxEqual(g.Y2, w.Y2) {
			t.Errorf("отрезок %d: ожидался %+v, получен %+v", i, w, g)
		}
	}
}
