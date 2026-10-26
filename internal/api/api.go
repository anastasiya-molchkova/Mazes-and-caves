// Package api exposes maze generation, loading, solving and export over HTTP.
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"maze/internal/creation/generator"
	"maze/internal/creation/load"
	"maze/internal/creation/save"
	"maze/internal/model"
	"maze/internal/validate"
)

const maxBodyBytes = 1 << 20

// MazeDTO is the JSON form of a maze: Right and Down hold 0/1 values.
type MazeDTO struct {
	Rows  int     `json:"rows"`
	Cols  int     `json:"cols"`
	Right [][]int `json:"right"`
	Down  [][]int `json:"down"`
}

// PointDTO is a zero-based cell position.
type PointDTO struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

type generateRequest struct {
	Rows int `json:"rows"`
	Cols int `json:"cols"`
}

type parseRequest struct {
	Text string `json:"text"`
}

type solveRequest struct {
	Maze   MazeDTO  `json:"maze"`
	Start  PointDTO `json:"start"`
	Finish PointDTO `json:"finish"`
}

type solveResponse struct {
	Found bool       `json:"found"`
	Path  []PointDTO `json:"path"`
}

// NewHandler returns the HTTP handler serving the /api/ routes.
func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/generate", handleGenerate)
	mux.HandleFunc("POST /api/parse", handleParse)
	mux.HandleFunc("POST /api/solve", handleSolve)
	mux.HandleFunc("POST /api/export", handleExport)
	return mux
}

func handleGenerate(w http.ResponseWriter, r *http.Request) {
	var req generateRequest
	if !readJSON(w, r, &req) {
		return
	}
	m, err := generator.GenerateIdealMaze(req.Rows, req.Cols)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(m))
}

func handleParse(w http.ResponseWriter, r *http.Request) {
	var req parseRequest
	if !readJSON(w, r, &req) {
		return
	}
	m, err := load.Parse(strings.NewReader(req.Text))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, toDTO(m))
}

func handleSolve(w http.ResponseWriter, r *http.Request) {
	var req solveRequest
	if !readJSON(w, r, &req) {
		return
	}
	m, err := fromDTO(req.Maze)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	s, f := req.Start, req.Finish
	if msg := validate.Coords(m, s.Row+1, s.Col+1, f.Row+1, f.Col+1); msg != "" {
		writeError(w, http.StatusBadRequest, errors.New(msg))
		return
	}
	path := m.Solve(s.Row, s.Col, f.Row, f.Col)
	resp := solveResponse{Found: path != nil, Path: make([]PointDTO, len(path))}
	for i, p := range path {
		resp.Path[i] = PointDTO{Row: p.Row, Col: p.Col}
	}
	writeJSON(w, http.StatusOK, resp)
}

func handleExport(w http.ResponseWriter, r *http.Request) {
	var dto MazeDTO
	if !readJSON(w, r, &dto) {
		return
	}
	m, err := fromDTO(dto)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	var buf bytes.Buffer
	if err := save.Encode(&buf, m); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="maze.txt"`)
	w.Write(buf.Bytes())
}

func toDTO(m *model.Maze) MazeDTO {
	return MazeDTO{Rows: m.Rows, Cols: m.Cols, Right: boolsToInts(m.Right), Down: boolsToInts(m.Down)}
}

func fromDTO(d MazeDTO) (*model.Maze, error) {
	if err := model.CheckSizes(d.Rows, d.Cols); err != nil {
		return nil, err
	}
	right, err := intsToBools("right", d.Right, d.Rows, d.Cols)
	if err != nil {
		return nil, err
	}
	down, err := intsToBools("down", d.Down, d.Rows, d.Cols)
	if err != nil {
		return nil, err
	}
	return &model.Maze{Rows: d.Rows, Cols: d.Cols, Right: right, Down: down}, nil
}

func boolsToInts(g [][]bool) [][]int {
	out := make([][]int, len(g))
	for i, row := range g {
		out[i] = make([]int, len(row))
		for j, v := range row {
			if v {
				out[i][j] = 1
			}
		}
	}
	return out
}

func intsToBools(name string, g [][]int, rows, cols int) ([][]bool, error) {
	if len(g) != rows {
		return nil, fmt.Errorf("maze: %s matrix has %d rows, want %d", name, len(g), rows)
	}
	out := make([][]bool, rows)
	for i, row := range g {
		if len(row) != cols {
			return nil, fmt.Errorf("maze: %s matrix row %d has %d values, want %d", name, i, len(row), cols)
		}
		out[i] = make([]bool, cols)
		for j, v := range row {
			if v != 0 && v != 1 {
				return nil, fmt.Errorf("maze: %s matrix at (%d, %d): value %d is not 0 or 1", name, i, j, v)
			}
			out[i][j] = v == 1
		}
	}
	return out, nil
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request: %w", err))
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
