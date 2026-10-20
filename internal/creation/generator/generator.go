// Package generator is implemented as a separate block to generate new maze.
package generator

import (
	"math/rand/v2"
	model "maze/internal/model"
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

func NewGrid(rows, cols int) [][]bool {
	g := make([][]bool, rows)
	for i := range g {
		g[i] = make([]bool, cols)
	}
	return g
}

// GenerateIdealMaze generates ideal maze by Eller algorithm
// "ideal" means without cycles and isolated blocked areas where there is only one way between two any random cells
// gets M and N parameters as potential maze sizes
func GenerateIdealMaze(M int, N int) (*model.Maze, error) {

	mazeIdeal, err := New(M, N)
	if err != nil {
		return nil, err
	}
	if M == 1 || N == 1 {
		return mazeIdeal, nil
	}

	rowSets := make([]int, N) // множества для текущей строки
	firstRowSets(rowSets)
	uniqSetCount := N + 1

	for row := 0; row < M-1; row++ {
		makeWallsBySets(N, rowSets, mazeIdeal.Right[row], mazeIdeal.Down[row])
		nextRowSets(rowSets, mazeIdeal.Down[row], &uniqSetCount)
	}
	lastRowWalls(N, rowSets, mazeIdeal.Right[M-1])
	return mazeIdeal, nil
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
	for i := range N {
		if rand.IntN(2) == 1 {
			rightWalls[i] = true
		}
		if rand.IntN(2) == 1 {
			bottomWalls[i] = true
		}
	}
	rightWalls[N-1] = true

	// разбираемся с вертикальными (правыми) перегородками
	for i := range N - 1 {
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
			(*uniqSetCount)++
		}
	}
}

// для последней строки оставляем только перегородки между одинаковыми множествами
func lastRowWalls(N int, sets []int, rightWalls []bool) {
	// сперва расставляем стенки справа случайным образом
	for i := range N - 1 {
		if rand.IntN(2) == 1 {
			rightWalls[i] = true
		}
	}
	// делаем с вертикальными стенами то же, что и для предыдущих строк
	for i := range N - 1 {
		// если две соседних ячейки из одного множества, ставим стенку во избежании создания циклов
		if sets[i] == sets[i+1] && rightWalls[i] == false {
			rightWalls[i] = true
		}
		// если множества разные, но стенки нет - объединяем множества
		if sets[i] != sets[i+1] && rightWalls[i] == false {
			mergeSets(sets[i], sets[i+1], sets)
		}
	}
	// и второй проход - для последней строки
	for i := range N - 1 {
		if sets[i] != sets[i+1] {
			mergeSets(sets[i], sets[i+1], sets)
			rightWalls[i] = false
		}
	}
}

// GenerateRandomMaze generates fully random maze.
func GenerateRandomMaze(M int, N int) (*model.Maze, error) {

	randMaze, err := New(M, N)
	if err != nil {
		return nil, err
	}
	if M == 1 || N == 1 {
		return randMaze, nil
	}

	for row := range M {
		for col := range N {
			if col < N-1 && rand.IntN(2) == 1 {
				randMaze.Right[row][col] = true
			}
			if row < M-1 && rand.IntN(2) == 1 {
				randMaze.Down[row][col] = true
			}
		}
	}
	return randMaze, nil
}
