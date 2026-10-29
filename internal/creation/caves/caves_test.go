package caves

import (
	"testing"

	"maze/internal/model"
)

func TestCaveBirthChanceBoundaries(t *testing.T) {
	tests := []struct {
		name      string
		chance    int
		wantAlive bool
	}{
		{name: "no live cells", chance: 0, wantAlive: false},
		{name: "all live cells", chance: 100, wantAlive: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cave, err := CaveBirth(3, 4, tt.chance)
			if err != nil {
				t.Fatalf("CaveBirth returned an error: %v", err)
			}

			if cave.Rows != 3 || cave.Cols != 4 {
				t.Fatalf("got size %dx%d, want 3x4",
					cave.Rows, cave.Cols)
			}

			for row := range cave.Rows {
				for col := range cave.Cols {
					if cave.Cells[row][col] != tt.wantAlive {
						t.Errorf("cell (%d, %d) = %t, want %t",
							row, col, cave.Cells[row][col], tt.wantAlive)
					}
				}
			}
		})
	}
}

func TestCaveBirthInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		rows   int
		cols   int
		chance int
	}{
		{name: "zero rows", rows: 0, cols: 3, chance: 50},
		{name: "zero columns", rows: 3, cols: 0, chance: 50},
		{name: "negative chance", rows: 3, cols: 3, chance: -1},
		{name: "chance above 100", rows: 3, cols: 3, chance: 101},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cave, err := CaveBirth(tt.rows, tt.cols, tt.chance)
			if err == nil {
				t.Fatal("expected an error")
			}
			if cave != nil {
				t.Fatal("expected a nil cave when input is invalid")
			}
		})
	}
}

func TestNextGenerationNilCave(t *testing.T) {
	cave, err := NextGeneration(nil, 3, 3)
	if err == nil {
		t.Fatal("expected an error for a nil cave")
	}
	if cave != nil {
		t.Fatal("expected a nil result")
	}
}

func TestNextGenerationInvalidLimits(t *testing.T) {
	cave := &model.Cave{
		Rows:  1,
		Cols:  1,
		Cells: [][]bool{{false}},
	}

	tests := []struct {
		name       string
		deathLimit int
		birthLimit int
	}{
		{name: "negative death limit", deathLimit: -1, birthLimit: 3},
		{name: "birth limit too high", deathLimit: 3, birthLimit: model.MaxLimit + 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next, err := NextGeneration(cave, tt.deathLimit, tt.birthLimit)
			if err == nil {
				t.Fatal("expected an error for invalid limits")
			}
			if next != nil {
				t.Fatal("expected a nil result")
			}
		})
	}
}

func TestNextGenerationBirthRule(t *testing.T) {
	cells := [][]bool{
		{true, true, true},
		{true, false, true},
		{true, true, true},
	}
	cave := &model.Cave{Rows: 3, Cols: 3, Cells: cells}

	next, err := NextGeneration(cave, 0, 7)
	if err != nil {
		t.Fatalf("NextGeneration returned an error: %v", err)
	}

	if !next.Cells[1][1] {
		t.Error("center cell should become alive with eight live neighbors")
	}
	if cave.Cells[1][1] {
		t.Error("NextGeneration modified the input cave")
	}
}

func TestNextGenerationDeathRule(t *testing.T) {
	cave := &model.Cave{
		Rows: 3,
		Cols: 3,
		Cells: [][]bool{
			{false, false, false},
			{false, true, false},
			{false, false, false},
		},
	}

	next, err := NextGeneration(cave, 1, 7)
	if err != nil {
		t.Fatalf("NextGeneration returned an error: %v", err)
	}

	if next.Cells[1][1] {
		t.Error("center cell should die with zero live neighbors")
	}
}
