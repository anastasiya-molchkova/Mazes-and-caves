package render

import model "maze/internal/model"

// Line represents a line segment from (X1,Y1) to (X2,Y2).
type Line struct {
	X1, Y1, X2, Y2 float32
}

// Path returns rectangles marking each cell of the path.
// thickness — размер квадратика в пикселях (маркер клетки).
// Path returns rectangles marking each cell of the path.
// size — field size in pixels, thickness — marker size in pixels.
func Path(m *model.Maze, path []model.Point, size float32) []Line {
	if len(path) < 2 {
		return nil
	}
	cw := size / float32(m.Cols)
	ch := size / float32(m.Rows)

	center := func(p model.Point) (float32, float32) {
		return float32(p.Col)*cw + cw/2, float32(p.Row)*ch + ch/2
	}

	lines := make([]Line, 0, len(path)-1)
	for i := 0; i < len(path)-1; i++ {
		x1, y1 := center(path[i])
		x2, y2 := center(path[i+1])
		lines = append(lines, Line{X1: x1, Y1: y1, X2: x2, Y2: y2})
	}
	return lines
}
