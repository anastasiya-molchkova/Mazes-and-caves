package model

import "testing"

// вспомогательная, проверяет, что got содержит ровно want (как множество, порядок не важен)
func checkNeighbors(t *testing.T, got []Point, want ...Point) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %d neighbors, got %d: %v", len(want), len(got), got)
	}
	wantSet := make(map[Point]bool, len(want))
	for _, p := range want {
		wantSet[p] = true
	}
	for _, p := range got {
		if !wantSet[p] {
			t.Errorf("unexpected neighbor: %v", p)
		}
	}
}

// open3x3 — лабиринт 3×3 без внутренних стен (стены только по границам).
func open3x3() *Maze {
	return &Maze{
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

// TestNeighbors_Corner проверяет соседей в левом верхнем углу (0,0).
// Из угла можно пойти только вниз и вправо; вверх и влево — граница лабиринта.
func TestNeighbors_Corner(t *testing.T) {
	m := open3x3()
	got := m.neighbors(Point{Row: 0, Col: 0})
	checkNeighbors(t, got, Point{Row: 1, Col: 0}, Point{Row: 0, Col: 1})
}

// TestNeighbors_Middle проверяет соседей в центре (1,1).
// В лабиринте без внутренних стен из центра можно пойти во все четыре стороны.
func TestNeighbors_Middle(t *testing.T) {
	m := open3x3()
	got := m.neighbors(Point{Row: 1, Col: 1})
	checkNeighbors(t, got,
		Point{Row: 0, Col: 1}, // вверх
		Point{Row: 2, Col: 1}, // вниз
		Point{Row: 1, Col: 0}, // влево
		Point{Row: 1, Col: 2}, // вправо
	)
}

// TestNeighbors_RightWall проверяет, что стена справа от (1,1)
// блокирует ход вправо, в клетку (1,2).
func TestNeighbors_RightWall(t *testing.T) {
	m := open3x3()
	m.Right[1][1] = true // стена между (1,1) и (1,2)
	got := m.neighbors(Point{Row: 1, Col: 1})
	checkNeighbors(t, got,
		Point{Row: 0, Col: 1},
		Point{Row: 2, Col: 1},
		Point{Row: 1, Col: 0},
		// (1,2) отсутствует — стена справа
	)
}

// TestNeighbors_DownWall проверяет, что стена снизу от (1,1)
// блокирует ход вниз, в клетку (2,1).
func TestNeighbors_DownWall(t *testing.T) {
	m := open3x3()
	m.Down[1][1] = true // стена между (1,1) и (2,1)
	got := m.neighbors(Point{Row: 1, Col: 1})
	checkNeighbors(t, got,
		Point{Row: 0, Col: 1},
		// (2,1) отсутствует — стена снизу
		Point{Row: 1, Col: 0},
		Point{Row: 1, Col: 2},
	)
}

// --- Тесты Solve ---

// TestSolve_StraightPath проверяет простой путь по прямой.
// Лабиринт 1×3: (0,0) → (0,1) → (0,2), все проходы открыты.
// Ожидаем 3 точки, первая — старт, последняя — финиш.
func TestSolve_StraightPath(t *testing.T) {
	m := &Maze{
		Rows: 1, Cols: 3,
		Right: [][]bool{{false, false, true}},
		Down:  [][]bool{{false, false, false}},
	}

	path := m.Solve(0, 0, 0, 2)

	if len(path) != 3 {
		t.Fatalf("ожидалось 3 точки, получено %d: %v", len(path), path)
	}
	if path[0] != (Point{Row: 0, Col: 0}) {
		t.Errorf("первая точка должна быть старт (0,0), получено %v", path[0])
	}
	if path[len(path)-1] != (Point{Row: 0, Col: 2}) {
		t.Errorf("последняя точка должна быть финиш (0,2), получено %v", path[len(path)-1])
	}
}

// TestSolve_Detour проверяет обход стены.
// Лабиринт 2×2:
//
//	(0,0) — (0,1)
//	  |       |
//	(1,0) — (1,1)
//
// Стена справа от (0,0) блокирует прямой ход вправо.
// Путь из (0,0) в (0,1) должен идти через (1,0) и (1,1): 4 точки.
func TestSolve_Detour(t *testing.T) {
	m := &Maze{
		Rows: 2, Cols: 2,
		Right: [][]bool{
			{true, true}, // стена справа от (0,0) — блокирует прямой ход
			{false, true},
		},
		Down: [][]bool{
			{false, false},
			{true, true},
		},
	}

	path := m.Solve(0, 0, 0, 1)

	if len(path) != 4 {
		t.Fatalf("ожидалось 4 точки (обход), получено %d: %v", len(path), path)
	}
	if path[0] != (Point{Row: 0, Col: 0}) {
		t.Errorf("первая точка должна быть старт (0,0), получено %v", path[0])
	}
	if path[len(path)-1] != (Point{Row: 0, Col: 1}) {
		t.Errorf("последняя точка должна быть финиш (0,1), получено %v", path[len(path)-1])
	}
}

// TestSolve_NoPath проверяет, что при отсутствии пути возвращается nil.
// Лабиринт 2×2, финиш (0,1) полностью отрезан стенами:
// стена справа от (0,0) и стена снизу от (0,1).
func TestSolve_NoPath(t *testing.T) {
	m := &Maze{
		Rows: 2, Cols: 2,
		Right: [][]bool{
			{true, true}, // стена справа от (0,0)
			{false, true},
		},
		Down: [][]bool{
			{false, true}, // стена снизу от (0,1) — отрезает финиш
			{true, true},
		},
	}

	path := m.Solve(0, 0, 0, 1)

	if path != nil {
		t.Fatalf("ожидался nil (пути нет), получено %v", path)
	}
}

// TestSolve_StartEqualsFinish проверяет случай, когда старт совпадает с финишем.
// Ожидается путь из одной точки.
func TestSolve_StartEqualsFinish(t *testing.T) {
	m := &Maze{
		Rows: 1, Cols: 1,
		Right: [][]bool{{true}},
		Down:  [][]bool{{true}},
	}

	path := m.Solve(0, 0, 0, 0)

	if len(path) != 1 {
		t.Fatalf("ожидалась 1 точка, получено %d: %v", len(path), path)
	}
	if path[0] != (Point{Row: 0, Col: 0}) {
		t.Errorf("ожидалась точка (0,0), получено %v", path[0])
	}
}

// TestSolve_Shortest проверяет, что BFS находит именно кратчайший путь.
// Лабиринт 3×3 без внутренних стен, старт (0,0), финиш (2,2).
// Кратчайший путь — 5 точек (например, вниз-вниз-вправо-вправо).
// Более длинный путь (змейкой) был бы 9 точек — BFS его не должен вернуть.
func TestSolve_Shortest(t *testing.T) {
	m := open3x3()

	path := m.Solve(0, 0, 2, 2)

	if len(path) != 5 {
		t.Fatalf("ожидалось 5 точек (кратчайший путь), получено %d: %v", len(path), path)
	}
	if path[0] != (Point{Row: 0, Col: 0}) {
		t.Errorf("первая точка должна быть старт (0,0), получено %v", path[0])
	}
	if path[len(path)-1] != (Point{Row: 2, Col: 2}) {
		t.Errorf("последняя точка должна быть финиш (2,2), получено %v", path[len(path)-1])
	}
}
