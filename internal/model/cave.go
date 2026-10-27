package model

// limits for cellular automaton criterias
const (
	MinChance int = 0
	MaxChance int = 100
	MinLimit      = 0
	MaxLimit      = 7
)

// Cave model contains from 2 sizes and boolean cells matrice, where false means dead, true means alive
type Cave struct {
	Rows, Cols int
	Cells      [][]bool
}
