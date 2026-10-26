package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sampleMaze = `4 4
0 0 0 1
1 0 1 1
0 1 0 1
0 0 0 1

1 0 1 0
0 0 1 0
1 1 0 1
1 1 1 1
`

func post(t *testing.T, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var raw []byte
	switch v := body.(type) {
	case string:
		raw = []byte(v)
	default:
		var err error
		if raw, err = json.Marshal(v); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("bad JSON %q: %v", rec.Body.String(), err)
	}
	return v
}

func parseSample(t *testing.T) MazeDTO {
	t.Helper()
	rec := post(t, "/api/parse", parseRequest{Text: sampleMaze})
	if rec.Code != http.StatusOK {
		t.Fatalf("parse: status %d: %s", rec.Code, rec.Body)
	}
	return decode[MazeDTO](t, rec)
}

func TestGenerate(t *testing.T) {
	rec := post(t, "/api/generate", generateRequest{Rows: 6, Cols: 9})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	m := decode[MazeDTO](t, rec)
	if m.Rows != 6 || m.Cols != 9 || len(m.Right) != 6 || len(m.Down[0]) != 9 {
		t.Errorf("unexpected maze %+v", m)
	}
	if _, err := fromDTO(m); err != nil {
		t.Errorf("generated maze does not round-trip: %v", err)
	}
}

func TestGenerateErrors(t *testing.T) {
	for name, body := range map[string]any{
		"too big":       generateRequest{Rows: 51, Cols: 5},
		"zero":          generateRequest{Rows: 0, Cols: 5},
		"bad json":      "{",
		"unknown field": `{"rows":3,"cols":3,"x":1}`,
	} {
		t.Run(name, func(t *testing.T) {
			rec := post(t, "/api/generate", body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400", rec.Code)
			}
			if e := decode[map[string]string](t, rec); e["error"] == "" {
				t.Error("empty error message")
			}
		})
	}
}

func TestParse(t *testing.T) {
	m := parseSample(t)
	if m.Rows != 4 || m.Cols != 4 || m.Right[1][0] != 1 || m.Right[0][0] != 0 || m.Down[0][0] != 1 {
		t.Errorf("unexpected maze %+v", m)
	}
}

func TestParseErrors(t *testing.T) {
	for name, text := range map[string]string{
		"empty":     "",
		"bad value": "1 1\n2\n1\n",
		"too big":   "51 51\n",
	} {
		t.Run(name, func(t *testing.T) {
			if rec := post(t, "/api/parse", parseRequest{Text: text}); rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400", rec.Code)
			}
		})
	}
}

func TestSolve(t *testing.T) {
	m := parseSample(t)
	rec := post(t, "/api/solve", solveRequest{Maze: m, Start: PointDTO{0, 0}, Finish: PointDTO{3, 3}})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	resp := decode[solveResponse](t, rec)
	if !resp.Found || len(resp.Path) < 2 {
		t.Fatalf("no path found: %+v", resp)
	}
	if resp.Path[0] != (PointDTO{0, 0}) || resp.Path[len(resp.Path)-1] != (PointDTO{3, 3}) {
		t.Errorf("path endpoints wrong: %+v", resp.Path)
	}
}

func TestSolveNotFound(t *testing.T) {
	m := MazeDTO{Rows: 1, Cols: 2, Right: [][]int{{1, 1}}, Down: [][]int{{1, 1}}}
	rec := post(t, "/api/solve", solveRequest{Maze: m, Start: PointDTO{0, 0}, Finish: PointDTO{0, 1}})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if resp := decode[solveResponse](t, rec); resp.Found || len(resp.Path) != 0 {
		t.Errorf("expected no path, got %+v", resp)
	}
}

func TestSolveErrors(t *testing.T) {
	m := parseSample(t)
	badShape := m
	badShape.Right = m.Right[:2]
	badRow := m
	badRow.Down = [][]int{{1}, {1}, {1}, {1}}
	badValue := MazeDTO{Rows: 1, Cols: 1, Right: [][]int{{2}}, Down: [][]int{{1}}}
	badSize := MazeDTO{Rows: 0, Cols: 0}

	tests := map[string]solveRequest{
		"out of range": {Maze: m, Start: PointDTO{0, 0}, Finish: PointDTO{4, 0}},
		"negative":     {Maze: m, Start: PointDTO{-1, 0}, Finish: PointDTO{1, 1}},
		"same cell":    {Maze: m, Start: PointDTO{1, 1}, Finish: PointDTO{1, 1}},
		"short matrix": {Maze: badShape, Start: PointDTO{0, 0}, Finish: PointDTO{1, 1}},
		"short row":    {Maze: badRow, Start: PointDTO{0, 0}, Finish: PointDTO{1, 1}},
		"bad value":    {Maze: badValue, Start: PointDTO{0, 0}, Finish: PointDTO{0, 0}},
		"bad size":     {Maze: badSize, Start: PointDTO{0, 0}, Finish: PointDTO{0, 0}},
	}
	for name, req := range tests {
		t.Run(name, func(t *testing.T) {
			if rec := post(t, "/api/solve", req); rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400: %s", rec.Code, rec.Body)
			}
		})
	}
	if rec := post(t, "/api/solve", "{"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad json: status %d, want 400", rec.Code)
	}
}

func TestExport(t *testing.T) {
	rec := post(t, "/api/export", parseSample(t))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if got := rec.Body.String(); strings.TrimSpace(got) != strings.TrimSpace(sampleMaze) {
		t.Errorf("exported text differs:\n%s\nwant:\n%s", got, sampleMaze)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment") {
		t.Errorf("Content-Disposition = %q", cd)
	}
}

func TestExportErrors(t *testing.T) {
	if rec := post(t, "/api/export", MazeDTO{Rows: 0}); rec.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400", rec.Code)
	}
	if rec := post(t, "/api/export", "{"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad json: status %d, want 400", rec.Code)
	}
}

func TestMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/generate", nil)
	rec := httptest.NewRecorder()
	NewHandler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", rec.Code)
	}
}
