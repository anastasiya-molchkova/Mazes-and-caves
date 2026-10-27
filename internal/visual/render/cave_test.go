package render

import (
	"testing"

	model "maze/internal/model"
)

// newCave3x3 — пещера 3×3, все клетки мёртвые (false).
func newCave3x3() *model.Cave {
	cells := make([][]bool, 3)
	for i := range cells {
		cells[i] = make([]bool, 3)
	}
	return &model.Cave{Rows: 3, Cols: 3, Cells: cells}
}

// TestCave_Nil проверяет, что nil-пещера даёт nil.
func TestCave_Nil(t *testing.T) {
	if got := Cave(nil, 300); got != nil {
		t.Errorf("ожидался nil, получено %v", got)
	}
}

// TestCave_Count проверяет, что для Rows×Cols возвращается Rows*Cols клеток.
func TestCave_Count(t *testing.T) {
	m := newCave3x3()
	got := Cave(m, 300)
	if len(got) != 9 {
		t.Fatalf("ожидалось 9 клеток, получено %d", len(got))
	}
}

// TestCave_Square проверяет, что все клетки квадратные (W == H).
func TestCave_Square(t *testing.T) {
	m := newCave3x3()
	got := Cave(m, 300)
	for i, c := range got {
		if c.W != c.H {
			t.Errorf("клетка %d не квадратная: W=%f H=%f", i, c.W, c.H)
		}
	}
}

// TestCave_Coordinates проверяет координаты угловых клеток.
// Поле 300×300, пещера 3×3 → cell=100, offsetX=offsetY=0.
// (0,0): X=0,Y=0; (0,2): X=200,Y=0; (2,0): X=0,Y=200; (2,2): X=200,Y=200.
func TestCave_Coordinates(t *testing.T) {
	m := newCave3x3()
	got := Cave(m, 300)

	// клетки идут по строкам: индекс = r*Cols + c
	checks := []struct {
		idx  int
		x, y float32
	}{
		{0, 0, 0},     // (0,0)
		{2, 200, 0},   // (0,2)
		{6, 0, 200},   // (2,0)
		{8, 200, 200}, // (2,2)
	}
	for _, ch := range checks {
		c := got[ch.idx]
		if c.X != ch.x || c.Y != ch.y {
			t.Errorf("клетка %d: ожидалось (%f,%f), получено (%f,%f)", ch.idx, ch.x, ch.y, c.X, c.Y)
		}
	}
}

// TestCave_Centered проверяет центрирование неквадратной пещеры.
// Поле 300×300, пещера 2×4 → maxDim=4, cell=75.
// Ширина пещеры = 4*75=300 (offsetX=0), высота = 2*75=150 (offsetY=75).
func TestCave_Centered(t *testing.T) {
	cells := make([][]bool, 2)
	for i := range cells {
		cells[i] = make([]bool, 4)
	}
	m := &model.Cave{Rows: 2, Cols: 4, Cells: cells}

	got := Cave(m, 300)
	if len(got) != 8 {
		t.Fatalf("ожидалось 8 клеток, получено %d", len(got))
	}
	// первая клетка (0,0): X=0, Y=75
	if got[0].X != 0 || got[0].Y != 75 {
		t.Errorf("(0,0): ожидалось (0,75), получено (%f,%f)", got[0].X, got[0].Y)
	}
}

// TestCave_Alive проверяет, что Alive отражает Cells[r][c].
func TestCave_Alive(t *testing.T) {
	m := newCave3x3()
	m.Cells[1][1] = true // центральная клетка живая
	got := Cave(m, 300)
	// центр — индекс 1*3+1 = 4
	if !got[4].Alive {
		t.Errorf("центральная клетка должна быть живой")
	}
	if got[0].Alive {
		t.Errorf("(0,0) должна быть мёртвой")
	}
}
