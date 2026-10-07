package maze

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sample = `4 4
0 0 0 1
1 0 1 1
0 1 0 1
0 0 0 1

1 0 1 0
0 0 1 0
1 1 0 1
1 1 1 1
`

func TestParse(t *testing.T) {
	m, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if m.Rows != 4 || m.Cols != 4 {
		t.Fatalf("size = %dx%d, want 4x4", m.Rows, m.Cols)
	}
	if !m.Right[1][0] || m.Right[0][0] || !m.Down[0][0] || m.Down[0][1] {
		t.Errorf("walls parsed incorrectly: right=%v down=%v", m.Right, m.Down)
	}
}

func TestParseErrors(t *testing.T) {
	tests := map[string]string{
		"empty":        "",
		"zero size":    "0 3\n",
		"too big":      "51 3\n",
		"short matrix": "1 2\n0 1\n1\n",
		"bad value":    "1 1\n2\n1\n",
		"trailing":     "1 1\n1\n1\n0\n",
		"non number":   "1 1\nx\n1\n",
	}
	for name, in := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse(strings.NewReader(in)); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "m.txt")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path + ".missing"); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestNew(t *testing.T) {
	m, err := New(2, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Right[0][2] || !m.Right[1][2] || !m.Down[1][0] || !m.Down[1][2] || m.Right[0][0] || m.Down[0][0] {
		t.Errorf("unexpected walls: right=%v down=%v", m.Right, m.Down)
	}
	if _, err := New(0, 1); err == nil {
		t.Error("expected error for zero size")
	}
}
