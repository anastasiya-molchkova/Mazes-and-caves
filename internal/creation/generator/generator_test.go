package generator

import (
	"testing"

	"fyne.io/fyne/v2/test" // Импортируем тестовый пакет Fyne
)

func TestNew(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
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
}

func TestNewInvalidSize(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
	for _, s := range [][2]int{{0, 1}, {1, 0}, {51, 1}, {1, 51}, {-1, 5}} {
		if _, err := New(s[0], s[1]); err == nil {
			t.Errorf("New(%d, %d): expected error", s[0], s[1])
		}
	}
	if _, err := New(50, 50); err != nil {
		t.Errorf("New(50, 50): %v", err)
	}
}
