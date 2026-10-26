// Package generator creates maze grids and generates ideal or random mazes.
package generator

import (
	"math/rand/v2"

	"maze/internal/model"
)

// New creates an empty maze with the specified dimensions and outer walls.
// It returns an error if either dimension is outside the supported range.
func New(rows, cols int) (*model.Maze, error) {

	err := model.CheckSizes(rows, cols)
	if err != nil {
		return nil, err
	}

	m := &model.Maze{Rows: rows, Cols: cols, Right: NewGrid(rows, cols), Down: NewGrid(rows, cols)}
	for r := range rows {
		m.Right[r][cols-1] = true
	}
	for c := range cols {
		m.Down[rows-1][c] = true
	}
	return m, nil
}

// NewGrid allocates a rows-by-cols boolean grid initialized to false.
func NewGrid(rows, cols int) [][]bool {
	g := make([][]bool, rows)
	for i := range g {
		g[i] = make([]bool, cols)
	}
	return g
}

// GenerateIdealMaze generates an ideal maze using Eller’s algorithm.
// An ideal maze is connected and has exactly one path between any two cells.
func GenerateIdealMaze(rows int, cols int) (*model.Maze, error) {

	mazeIdeal, err := New(rows, cols)
	if err != nil {
		return nil, err
	}
	if rows == 1 || cols == 1 {
		return mazeIdeal, nil
	}

	rowSets := make([]int, cols) // множества для текущей строки
	firstRowSets(rowSets)
	uniqueSetCount := cols + 1

	for row := 0; row < rows-1; row++ {
		makeWallsBySets(cols, rowSets, mazeIdeal.Right[row], mazeIdeal.Down[row])
		nextRowSets(rowSets, mazeIdeal.Down[row], &uniqueSetCount)
	}
	lastRowWalls(cols, rowSets, mazeIdeal.Right[rows-1])
	return mazeIdeal, nil
}

// первая строка заполняется уникальными множествами
func firstRowSets(sets []int) {
	for i := range sets {
		sets[i] = i + 1
	}
}

// расставляет стенки для всех ячеек строки исходя из множеств для них
func makeWallsBySets(cols int, sets []int, rightWalls []bool, bottomWalls []bool) {
	// сперва расставляем стенки справа и снизу случайным образом
	for i := range cols {
		if rand.IntN(2) == 1 {
			rightWalls[i] = true
		}
		if rand.IntN(2) == 1 {
			bottomWalls[i] = true
		}
	}
	rightWalls[cols-1] = true

	// разбираемся с вертикальными (правыми) перегородками
	for i := range cols - 1 {
		// если две соседних ячейки из одного множества, ставим стенку во избежании создания циклов
		if sets[i] == sets[i+1] && !rightWalls[i] {
			rightWalls[i] = true
		}
		// если множества разные, но стенки нет - объединяем множества
		if sets[i] != sets[i+1] && !rightWalls[i] {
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
		if bottomWalls[i] {
			// заполняем количество ячеек без прохода для каждого множества
			blockedSets[set]++
		}
	}
	// если проход вниз есть (т е стены нет) - удаляем из мапы
	for i, set := range sets {
		if !bottomWalls[i] {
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
func nextRowSets(sets []int, bottomWalls []bool, uniqueSetCount *int) {
	for i := range sets {
		if bottomWalls[i] {
			sets[i] = *uniqueSetCount
			(*uniqueSetCount)++
		}
	}
}

// для последней строки оставляем только перегородки между одинаковыми множествами
func lastRowWalls(cols int, sets []int, rightWalls []bool) {
	// сперва расставляем стенки справа случайным образом
	for i := range cols - 1 {
		if rand.IntN(2) == 1 {
			rightWalls[i] = true
		}
	}
	// делаем с вертикальными стенами то же, что и для предыдущих строк
	for i := range cols - 1 {
		// если две соседних ячейки из одного множества, ставим стенку во избежании создания циклов
		if sets[i] == sets[i+1] && !rightWalls[i] {
			rightWalls[i] = true
		}
		// если множества разные, но стенки нет - объединяем множества
		if sets[i] != sets[i+1] && !rightWalls[i] {
			mergeSets(sets[i], sets[i+1], sets)
		}
	}
	// и второй проход - для последней строки
	for i := range cols - 1 {
		if sets[i] != sets[i+1] {
			mergeSets(sets[i], sets[i+1], sets)
			rightWalls[i] = false
		}
	}
}

// GenerateRandomMaze generates a maze by placing internal walls randomly.
func GenerateRandomMaze(rows int, cols int) (*model.Maze, error) {

	randMaze, err := New(rows, cols)
	if err != nil {
		return nil, err
	}
	if rows == 1 || cols == 1 {
		return randMaze, nil
	}

	for row := range rows {
		for col := range cols {
			if col < cols-1 && rand.IntN(2) == 1 {
				randMaze.Right[row][col] = true
			}
			if row < rows-1 && rand.IntN(2) == 1 {
				randMaze.Down[row][col] = true
			}
		}
	}
	return randMaze, nil
}
