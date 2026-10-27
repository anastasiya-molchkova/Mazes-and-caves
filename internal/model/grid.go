package model

// NewGrid allocates a rows-by-cols boolean grid initialized to false.
func NewGrid(rows, cols int) [][]bool {
	g := make([][]bool, rows)
	for i := range g {
		g[i] = make([]bool, cols)
	}
	return g
}
