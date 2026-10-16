// Package generator is implemented as a separate block to generate new maze.
package generator

import (
	"fmt"
	"math/rand/v2"
	"maze/internal/maze"
)

// New creates an empty maze with the specified dimensions and outer walls.
// It returns an error if either dimension is outside the supported range.
func New(rows, cols int) (*maze.Maze, error) {
	// check for sizes
	if rows < 1 || cols < 1 || rows > maze.MaxSize || cols > maze.MaxSize {
		return nil, fmt.Errorf("generator: size %dx%d is outside 1..%d", rows, cols, maze.MaxSize)
	}

	m := &maze.Maze{Rows: rows, Cols: cols, Right: newGrid(rows, cols), Down: newGrid(rows, cols)}
	for r := 0; r < rows; r++ {
		m.Right[r][cols-1] = true
	}
	for c := 0; c < cols; c++ {
		m.Down[rows-1][c] = true
	}
	return m, nil
}

func newGrid(rows, cols int) [][]bool {
	g := make([][]bool, rows)
	for i := range g {
		g[i] = make([]bool, cols)
	}
	return g
}

// GenerateIdealMaze generates ideal maze by Eller algorithm
// "ideal" means without loops and isolated areas where there is only one way between two random points
// M and N parameters are potential maze sizes
func GenerateIdealMaze(M int, N int) (*maze.Maze, error) {

	maze, err := New(M, N)
	if err != nil {
		return nil, err
	}
	if M == 1 {
		return maze, nil
	}

	rowSets := make([]int, N) // множества для текущей строки
	firstRowCreation(rowSets)

	const noSet = 0
	uniqSetCount := N
	for row := 0; row < M-1; row++ {
		makeRowBySets(N, rowSets, maze.Right[row], maze.Down[row])
		// тут будет переделка множеств для следующей строки - уникальные номера для тех, что под стеной
	}
	// тут будет особая логика для последней строки (оставляем только вертикальные стенки между одинаковыми множествами)
}

// by Eller algorithm, the first row is fullfilled by unique sets
func firstRowCreation(sets []int, rowV []bool, rowH []bool) {
	for i := range sets {
		sets[i] = i + 1
	}
	makeRowBySets(len(sets), sets, rowV, rowH)
}

func makeRowBySets(N int, sets []int, rightWalls []bool, bottomWalls []bool) {
	// сперва расставляем стенки справа и снизу случайным образом
	for i := 0; i < N; i++ {
		if rand.IntN(2) == 1 {
			rightWalls[i] = true
		}
		if rand.IntN(2) == 1 {
			bottomWalls[i] = true
		}
	}
	rightWalls[N-1] = true

	// разбираемся с вертикальными (правыми) перегородками
	for i := 0; i < N-1; i++ {
		// если две соседних ячейки из одного множества, ставим стенку во избежании создания циклов
		if sets[i] == sets[i+1] && rightWalls[i] == false {
			rightWalls[i] = true
		}
		// если множества разные, но стенки нет - объединяем множества
		if sets[i] != sets[i+1] && rightWalls[i] == false {
			mergeSets(sets[i], sets[i+1], sets)
		}
	}
	// добавляем проходы вниз, если для каких-то множеств их нет
	correctBottomWalls(N, sets, bottomWalls)
}

// объединение двух множеств для ячеек всей строки
func mergeSets(firstSet int, secondSet int, sets []int) {
	for i, set := range sets {
		if set == secondSet {
			sets[i] = firstSet
		}
	}
}

func correctBottomWalls(N int, sets []int, bottomWalls []bool) {
	// проверяем, что для ячеек каждого множества есть хоть один проход вниз
	blockedSets := make(map[int]int) // мапа множеств без проходов вниз, значение - количество ячеек этого множества
	for _, set := range sets {
		blockedSets[set]++
	}
	for i := 0; i < N; i++ {
		if bottomWalls[i] == false {
			delete(blockedSets, sets[i])
		}
	}
	// открываем проход для произвольной ячейки
	for set, count := range blockedSets {
		randomIndex := rand.IntN(count) + 1
		counter := 0
		for i := 0; i < N; i++ {
			if sets[i] == set {
				counter++
			}
			if counter == randomIndex {
				bottomWalls[i] = false
				break
			}
		}
	}
}
