package render

import "maze/internal/model"

// Cell — прямоугольник клетки пещеры с признаком «живая».
type Cell struct {
	Rect
	Alive bool
}

// Cave возвращает прямоугольники для отрисовки клеток пещеры.
// Клетки квадратные, пещера центрируется в поле size×size.
func Cave(m *model.Cave, size float32) []Cell {
	if m == nil || m.Rows == 0 || m.Cols == 0 {
		return nil
	}

	maxDim := m.Rows
	if m.Cols > maxDim {
		maxDim = m.Cols
	}
	cell := size / float32(maxDim)

	offsetX := (size - float32(m.Cols)*cell) / 2
	offsetY := (size - float32(m.Rows)*cell) / 2

	cells := make([]Cell, 0, m.Rows*m.Cols)
	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			cells = append(cells, Cell{
				Rect: Rect{
					X: offsetX + float32(c)*cell,
					Y: offsetY + float32(r)*cell,
					W: cell,
					H: cell,
				},
				Alive: m.Cells[r][c],
			})
		}
	}
	return cells
}
