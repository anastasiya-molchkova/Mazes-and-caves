// Package render converts maze geometry into rectangles for drawing.
package render

import (
	model "maze/internal/model"
)

// Rect represents a rectangle using its top-left corner and dimensions.
type Rect struct {
	X, Y, W, H float32
}

// Walls returns the rectangles needed to draw the outer boundaries
// and internal walls of m within a square field of the given size.
// Each wall has the specified thickness.
// Walls parameters: size - field size in pixels and width of wall in pixels.
func Walls(m *model.Maze, size, width float32) []Rect {
	hw := width / 2              // hw - half-width - половина толщины стенки
	cw := size / float32(m.Cols) // cw - cell width - ширина ячейки
	ch := size / float32(m.Rows) // ch - cell height - высота ячейки

	hline := func(x1, x2, y float32) Rect { return Rect{x1 - hw, y - hw, x2 - x1 + width, width} }
	vline := func(x, y1, y2 float32) Rect { return Rect{x - hw, y1 - hw, width, y2 - y1 + width} }

	walls := []Rect{
		hline(hw, size-hw, hw),
		hline(hw, size-hw, size-hw),
		vline(hw, hw, size-hw),
		vline(size-hw, hw, size-hw),
	}
	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			x, y := float32(c)*cw, float32(r)*ch
			if m.Right[r][c] && c < m.Cols-1 {
				walls = append(walls, vline(x+cw, y, y+ch))
			}
			if m.Down[r][c] && r < m.Rows-1 {
				walls = append(walls, hline(x, x+cw, y+ch))
			}
		}
	}
	return walls
}
