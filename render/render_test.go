package render

import (
	"testing"

	"maze/maze"
)

func TestWallsEmptyMaze(t *testing.T) {
	m, err := maze.New(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	got := Walls(m, 100, 2)
	if len(got) != 4 {
		t.Fatalf("got %d walls, want only the 4 border walls", len(got))
	}
	if got[0] != (Rect{0, 0, 100, 2}) {
		t.Errorf("top border = %+v", got[0])
	}
}

func TestWallsInnerAndFill(t *testing.T) {
	m, _ := maze.New(2, 4)
	m.Right[0][0] = true // Vertical wall between columns 0 and 1, row 0.
	m.Down[0][3] = true  // Horizontal wall under column 3, row 0.
	got := Walls(m, 100, 2)
	if len(got) != 6 {
		t.Fatalf("got %d walls, want 6", len(got))
	}
	// Cells are 25 wide and 50 tall.
	if want := (Rect{24, -1, 2, 52}); got[4] != want {
		t.Errorf("vertical wall = %+v, want %+v", got[4], want)
	}
	if want := (Rect{74, 49, 27, 2}); got[5] != want {
		t.Errorf("horizontal wall = %+v, want %+v", got[5], want)
	}
}
