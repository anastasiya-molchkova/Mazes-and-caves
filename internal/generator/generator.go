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
// gets M and N parameters as potential maze sizes
func GenerateIdealMaze(M int, N int) (*maze.Maze, error) {

	maze, err := New(M, N)
	if err != nil {
		return nil, err
	}
	if M == 1 || N == 1 {
		return maze, nil
	}

	rowSets := make([]int, N) // множества для текущей строки
	firstRowSets(rowSets)
	uniqSetCount := N + 1

	for row := 0; row < M-1; row++ {
		makeWallsBySets(N, rowSets, maze.Right[row], maze.Down[row])
		nextRowSets(rowSets, maze.Down[row], &uniqSetCount)
	}
	lastRowWalls(N, rowSets, maze.Right[M-1])
	return maze, nil
}

// первая строка заполняется уникальными множествами
func firstRowSets(sets []int) {
	for i := range sets {
		sets[i] = i + 1
	}
}

// расставляет стенки для всех ячеек строки исходя из множеств для них
func makeWallsBySets(N int, sets []int, rightWalls []bool, bottomWalls []bool) {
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
	correctBottomWalls(sets, bottomWalls)
}

// объединение двух множеств для ячеек всей строки
func mergeSets(firstSet int, secondSet int, sets []int) {
	for i, set := range sets {
		if set == secondSet {
			sets[i] = firstSet
		}
	}
}

// проверяет и гарантирует, что для ячеек каждого множества есть хоть один проход вниз
func correctBottomWalls(sets []int, bottomWalls []bool) {
	// создадим мапу множеств без проходов вниз, значение - количество ячеек этого множества
	blockedSets := make(map[int]int, len(sets))
	for i, set := range sets {
		if bottomWalls[i] == true {
			// заполняем количество ячеек без прохода для каждого множества
			blockedSets[set]++
		}
	}
	// если проход вниз есть (т е стены нет) - удаляем из мапы
	for i, set := range sets {
		if bottomWalls[i] == false {
			delete(blockedSets, set)
		}
	}
	// для заблокированных множеств открываем проход для произвольной ячейки
	for set, count := range blockedSets {
		randomIndex := rand.IntN(count) + 1
		counter := 0
		// ищем ячейку с этим порядковым номером
		for i := range sets {
			if sets[i] == set {
				counter++
			}
			if counter == randomIndex {
				// убираем стенку и переходим к следующему множеству
				bottomWalls[i] = false
				break
			}
		}
	}
}

// изменяет множества для очередной строки, присваивая ячейкам под стенкой уникальные номера
func nextRowSets(sets []int, bottomWalls []bool, uniqSetCount *int) {
	for i := range sets {
		if bottomWalls[i] == true {
			sets[i] = *uniqSetCount
			*uniqSetCount++
		}
	}
}

// для последней строки оставляем только перегородки между одинаковыми множествами
func lastRowWalls(N int, sets []int, rightWalls []bool) {
	for i := 0; i < N-1; i++ {
		if sets[i] != sets[i+1] {
			mergeSets(sets[i], sets[i+1], sets)
		} else {
			rightWalls[i] = true
		}
	}
}
