// Package render computes the geometry used to draw a maze on a square field.
package render

import "maze/maze"

// Rect is an axis-aligned rectangle in field coordinates.
type Rect struct {
	X, Y, W, H float32
}

// Walls returns the wall rectangles of m scaled to fill a size x size field.
//
// Each wall is a rectangle of the given width centered on a cell edge and
// extended by half a width at both ends, so that corners join. The outer
// border is kept entirely inside the field.
func Walls(m *maze.Maze, size, width float32) []Rect {
	hw := width / 2
	cw := size / float32(m.Cols)
	ch := size / float32(m.Rows)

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
