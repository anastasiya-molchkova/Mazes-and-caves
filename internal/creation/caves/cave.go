// Package caves generates initial random caves and uses a cellular automaton to get caves look like real.
package caves

import (
	"fmt"
	"math/rand/v2"

	"maze/internal/model"
)

func chanceIsOk(chance int) bool {
	return chance >= model.MinChance && chance <= model.MaxChance
}

func criteriaIsOk(criteria int) bool {
	return criteria >= model.MinLimit && criteria <= model.MaxLimit
}

// CaveBirth is random first creation of a cave.
// It validates cave sizes and cell chance to be initialized as alive.
func CaveBirth(rows, cols, chance int) (*model.Cave, error) {

	err := model.CheckSizes(rows, cols)
	if err != nil {
		return nil, err
	}

	if !chanceIsOk(chance) {
		return nil, fmt.Errorf("invalid chance for alive cell, should be from %d to %d", model.MinChance, model.MaxChance)
	}

	cave := &model.Cave{Rows: rows, Cols: cols, Cells: model.NewGrid(rows, cols)}
	for i := range rows {
		for j := range cols {
			if rand.IntN(model.MaxChance) < chance {
				cave.Cells[i][j] = true
			}
		}
	}
	return cave, nil
}

// ValidateCriterias returns an error if at least one of two death and birth criterias is invalid.
func validateCriterias(death, birth int) error {
	if !criteriaIsOk(death) || !criteriaIsOk(birth) {
		return fmt.Errorf("invalid death or birth criterias, should be from %d to %d", model.MinLimit, model.MaxLimit)
	}
	return nil
}

// NextGeneration generates new cave, using cellular automaton and death/birth criterias.
func NextGeneration(curr *model.Cave, deathLimit, birthLimit int) (*model.Cave, error) {
	if curr == nil {
		return nil, fmt.Errorf("initial cave is empty")
	}
	if err := validateCriterias(deathLimit, birthLimit); err != nil {
		return nil, err
	}

	newCave := &model.Cave{Rows: curr.Rows, Cols: curr.Cols, Cells: model.NewGrid(curr.Rows, curr.Cols)}
	rows := newCave.Rows
	cols := newCave.Cols
	for row := range rows {
		for col := range cols {
			aliveNeighbCount := aliveNeighbors(curr, row, col)
			currCell := curr.Cells[row][col]
			if currCell {
				newCave.Cells[row][col] = (aliveNeighbCount >= deathLimit)
			} else {
				newCave.Cells[row][col] = (aliveNeighbCount > birthLimit)
			}
		}
	}
	return newCave, nil
}

// aliveNeighbors counts alive neighbours for cell[row][col] in the cave, assuming that outside cells are alive
func aliveNeighbors(cave *model.Cave, row, col int) int {
	res := 0
	for i := row - 1; i <= row+1; i++ {
		for j := col - 1; j <= col+1; j++ {
			if i == row && j == col {
				continue
			}
			if i < 0 || i >= cave.Rows || j < 0 || j >= cave.Cols || cave.Cells[i][j] {
				res++
			}
		}
	}
	return res
}
