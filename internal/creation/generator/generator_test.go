package generator

import (
	"testing"

	"maze/internal/model"
)

func TestNew(t *testing.T) {
	m, err := New(2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if m.Rows != 2 || m.Cols != 3 {
		t.Fatalf("size = %dx%d, want 2x3", m.Rows, m.Cols)
	}
	if !m.Right[0][2] || !m.Right[1][2] || !m.Down[1][0] || !m.Down[1][2] || m.Right[0][0] || m.Down[0][0] {
		t.Errorf("unexpected walls: right=%v down=%v", m.Right, m.Down)
	}

	m, err = New(3, 4)
	if err != nil {
		t.Fatalf("New(3, 4) returned an error: %v", err)
	}

	checkMazeSize(t, m, 3, 4)
	checkOuterWalls(t, m)
}

func TestNewInvalidSize(t *testing.T) {
	for _, s := range [][2]int{{0, 1}, {1, 0}, {51, 1}, {1, 51}, {-1, 5}} {
		if _, err := New(s[0], s[1]); err == nil {
			t.Errorf("New(%d, %d): expected error", s[0], s[1])
		}
	}
	if _, err := New(50, 50); err != nil {
		t.Errorf("New(50, 50): %v", err)
	}

	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "zero rows", rows: 0, cols: 4},
		{name: "zero columns", rows: 3, cols: 0},
		{name: "negative rows", rows: -1, cols: 4},
		{name: "negative columns", rows: 3, cols: -1},
		{name: "too many rows", rows: model.MaxSize + 1, cols: 4},
		{name: "too many columns", rows: 3, cols: model.MaxSize + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := New(tt.rows, tt.cols)
			if err == nil {
				t.Fatalf("New(%d, %d) expected an error", tt.rows, tt.cols)
			}
			if m != nil {
				t.Errorf("New(%d, %d) returned a maze with invalid size", tt.rows, tt.cols)
			}
		})
	}
}

func TestGenerateIdealMaze(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "rectangle", rows: 20, cols: 45},
		{name: "square", rows: 10, cols: 10},
		{name: "single cell", rows: 1, cols: 1},
		{name: "single row", rows: 1, cols: 5},
		{name: "single column", rows: 5, cols: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := GenerateIdealMaze(tt.rows, tt.cols)
			if err != nil {
				t.Fatalf("GenerateIdealMaze(%d, %d) returned an error: %v",
					tt.rows, tt.cols, err)
			}

			checkMazeSize(t, m, tt.rows, tt.cols)
			checkOuterWalls(t, m)

			passages := countPassages(m)
			wantedPassages := tt.rows*tt.cols - 1 // одно из свойств идеального лабиринта

			if passages != wantedPassages {
				t.Errorf("got %d passages, want %d", passages, wantedPassages)
			}

			if !isConnected(m) {
				t.Error("ideal maze is not connected: some cells cannot be reached")
			}
		})
	}
}

func TestGenerateIdealMazeInvalidSize(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "zero rows", rows: 0, cols: 4},
		{name: "zero columns", rows: 3, cols: 0},
		{name: "too many rows", rows: model.MaxSize + 1, cols: 4},
		{name: "too many columns", rows: 3, cols: model.MaxSize + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := GenerateIdealMaze(tt.rows, tt.cols)
			if err == nil {
				t.Fatalf("GenerateIdealMaze(%d, %d) expected an error",
					tt.rows, tt.cols)
			}
			if m != nil {
				t.Error("expected no maze when generation fails")
			}
		})
	}
}

func TestGenerateRandomMaze(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "rectangle", rows: 5, cols: 7},
		{name: "single cell", rows: 1, cols: 1},
		{name: "single row", rows: 1, cols: 5},
		{name: "single column", rows: 5, cols: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := GenerateRandomMaze(tt.rows, tt.cols)
			if err != nil {
				t.Fatalf("GenerateRandomMaze(%d, %d) returned an error: %v",
					tt.rows, tt.cols, err)
			}

			checkMazeSize(t, m, tt.rows, tt.cols)
			checkOuterWalls(t, m)
		})
	}
}

func TestGenerateRandomMazeInvalidSize(t *testing.T) {
	tests := []struct {
		name string
		rows int
		cols int
	}{
		{name: "zero rows", rows: 0, cols: 4},
		{name: "zero columns", rows: 3, cols: 0},
		{name: "too many rows", rows: model.MaxSize + 1, cols: 4},
		{name: "too many columns", rows: 3, cols: model.MaxSize + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, err := GenerateRandomMaze(tt.rows, tt.cols)
			if err == nil {
				t.Fatalf("GenerateRandomMaze(%d, %d) expected an error",
					tt.rows, tt.cols)
			}
			if m != nil {
				t.Error("expected no maze when generation fails")
			}
		})
	}
}

func checkMazeSize(t *testing.T, m *model.Maze, rows, cols int) {
	t.Helper()

	if m == nil {
		t.Fatal("maze is nil")
	}

	if m.Rows != rows || m.Cols != cols {
		t.Fatalf("got maze size %dx%d, want %dx%d",
			m.Rows, m.Cols, rows, cols)
	}

	if len(m.Right) != rows || len(m.Down) != rows {
		t.Fatal("wall matrices have an incorrect number of rows")
	}

	for r := 0; r < rows; r++ {
		if len(m.Right[r]) != cols || len(m.Down[r]) != cols {
			t.Fatalf("wall matrices have an incorrect number of columns in row %d", r)
		}
	}
}

func checkOuterWalls(t *testing.T, m *model.Maze) {
	t.Helper()

	for r := 0; r < m.Rows; r++ {
		if !m.Right[r][m.Cols-1] {
			t.Errorf("missing outer right wall at row %d", r)
		}
	}

	for c := 0; c < m.Cols; c++ {
		if !m.Down[m.Rows-1][c] {
			t.Errorf("missing outer bottom wall at column %d", c)
		}
	}
}

func countPassages(m *model.Maze) int {
	passages := 0

	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			if c < m.Cols-1 && !m.Right[r][c] {
				passages++
			}
			if r < m.Rows-1 && !m.Down[r][c] {
				passages++
			}
		}
	}

	return passages
}

// вспомогательная функция, проверяет связность лабиринта алгоритмом BFS
func isConnected(m *model.Maze) bool {
	type cell struct {
		r int
		c int
	}

	visited := make([][]bool, m.Rows)
	for r := range visited {
		visited[r] = make([]bool, m.Cols)
	}

	queue := []cell{{r: 0, c: 0}}
	visited[0][0] = true
	visitedCount := 0

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		visitedCount++

		r, c := current.r, current.c

		if c < m.Cols-1 && !m.Right[r][c] && !visited[r][c+1] {
			visited[r][c+1] = true
			queue = append(queue, cell{r: r, c: c + 1})
		}

		if c > 0 && !m.Right[r][c-1] && !visited[r][c-1] {
			visited[r][c-1] = true
			queue = append(queue, cell{r: r, c: c - 1})
		}

		if r < m.Rows-1 && !m.Down[r][c] && !visited[r+1][c] {
			visited[r+1][c] = true
			queue = append(queue, cell{r: r + 1, c: c})
		}

		if r > 0 && !m.Down[r-1][c] && !visited[r-1][c] {
			visited[r-1][c] = true
			queue = append(queue, cell{r: r - 1, c: c})
		}
	}

	return visitedCount == m.Rows*m.Cols
}
