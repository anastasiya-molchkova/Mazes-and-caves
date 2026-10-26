package model

// Point represents a cell location using zero-based row and column coordinates.
type Point struct {
	Row int
	Col int
}

// Solve returns a shortest path from the start cell to the finish cell
// using breadth-first search (BFS). Coordinates are zero-based.
// It returns nil if no path exists. All coordinates must be within maze bounds.
func (m *Maze) Solve(startRow, startCol, finishRow, finishCol int) []Point {
	start := Point{Row: startRow, Col: startCol}
	finish := Point{Row: finishRow, Col: finishCol}

	visited := make([][]bool, m.Rows)
	for i := range visited {
		visited[i] = make([]bool, m.Cols)
	}
	visited[start.Row][start.Col] = true

	prev := make(map[Point]Point)
	queue := []Point{start}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur == finish {
			return m.restorePath(prev, start, finish)
		}

		for _, nb := range m.neighbors(cur) {
			if !visited[nb.Row][nb.Col] {
				visited[nb.Row][nb.Col] = true
				prev[nb] = cur
				queue = append(queue, nb)
			}
		}
	}
	return nil
}

// restorePath восстанавливает путь от start до finish по карте prev.
func (m *Maze) restorePath(prev map[Point]Point, start, finish Point) []Point {
	path := []Point{finish}
	cur := finish
	for cur != start {
		cur = prev[cur]
		path = append(path, cur)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// neighbors возвращает соседей клетки p, между которыми нет стены.
func (m *Maze) neighbors(p Point) []Point {
	var res []Point

	// вверх
	if p.Row > 0 && !m.Down[p.Row-1][p.Col] {
		res = append(res, Point{Row: p.Row - 1, Col: p.Col})
	}
	// вниз
	if p.Row+1 < m.Rows && !m.Down[p.Row][p.Col] {
		res = append(res, Point{Row: p.Row + 1, Col: p.Col})
	}
	// влево
	if p.Col > 0 && !m.Right[p.Row][p.Col-1] {
		res = append(res, Point{Row: p.Row, Col: p.Col - 1})
	}
	// вправо
	if p.Col+1 < m.Cols && !m.Right[p.Row][p.Col] {
		res = append(res, Point{Row: p.Row, Col: p.Col + 1})
	}

	return res
}
