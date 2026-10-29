package ui

import (
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"maze/internal/creation/caves"
	"maze/internal/creation/load"
	"maze/internal/model"
)

// onCaveLoad opens a file dialog, loads a cave, and displays it.
func onCaveLoad(w fyne.Window, status *widget.Label, st *caveState) {
	d := dialog.NewFileOpen(func(f fyne.URIReadCloser, err error) {
		if err != nil {
			status.SetText("Error: " + err.Error())
			return
		}
		if f == nil {
			return
		}
		defer f.Close()

		m, err := load.LoadCave(f.URI().Path())
		if err != nil {
			status.SetText("Error: " + err.Error())
			return
		}
		status.SetText(fmt.Sprintf("Loaded: %d×%d", m.Rows, m.Cols))
		st.currentCave = m
		st.showCave(m)
		st.saved = true
	}, w)
	d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
	d.Show()
	d.Resize(fyne.NewSize(700, 540))
}

// newCaveGenerate creates the button for generating an initial cave.
func newCaveGenerate(status *widget.Label, state *caveState, rowsEntry *widget.Entry, colsEntry *widget.Entry, chanceEntry *widget.Entry) *widget.Button {
	return widget.NewButton("New state", func() {
		rows, err := strconv.Atoi(rowsEntry.Text)
		if err != nil {
			status.SetText("Incorrect vertical size, must be natural number")
			return
		}
		cols, err := strconv.Atoi(colsEntry.Text)
		if err != nil {
			status.SetText("Incorrect horizontal size, must be natural number")
			return
		}
		chance, err := strconv.Atoi(chanceEntry.Text)
		if err != nil {
			status.SetText("Incorrect chance, must be percent from 0 to 100")
			return
		}

		resCave, err := caves.CaveBirth(rows, cols, chance)
		if err != nil {
			status.SetText(err.Error())
			return
		}
		state.currentCave = resCave
		state.showCave(resCave)
		status.SetText("Cave initial state has been generated successfully")
	})
}

// caveStepButton creates the button for advancing the cave by one generation.
func caveStepButton(status *widget.Label, state *caveState, deathEntry *widget.Entry, birthEntry *widget.Entry) *widget.Button {
	return widget.NewButton("Next step", func() {
		if state.currentCave == nil {
			status.SetText("Load or generate a cave first")
			return
		}
		deathLimit, err := strconv.Atoi(deathEntry.Text)
		if err != nil {
			status.SetText("Incorrect limit, must be natural number")
			return
		}
		birthLimit, err := strconv.Atoi(birthEntry.Text)
		if err != nil {
			status.SetText("Incorrect limit, must be natural number")
			return
		}

		resCave, err := caves.NextGeneration(state.currentCave, deathLimit, birthLimit)
		if err != nil {
			status.SetText(err.Error())
			return
		}
		state.currentCave = resCave
		state.showCave(resCave)
		status.SetText("Next step to cave generation was done!")
	})
}

// caveAutoButton creates the button for automatic cave generation.
func caveAutoButton(status *widget.Label, state *caveState, deathEntry *widget.Entry, birthEntry *widget.Entry, msEntry *widget.Entry) *widget.Button {
	return widget.NewButton("Automatic work", func() {
		if state.currentCave == nil {
			status.SetText("Load or generate a cave first")
			return
		}
		deathLimit, birthLimit, interval, err := getAutoParams(deathEntry, birthEntry, msEntry)
		if err != nil {
			status.SetText(err.Error())
			return
		}
		go cellularAutomaton(status, state, deathLimit, birthLimit, interval)
	})
}

func cavesAreEqual(cave1, cave2 *model.Cave) bool {
	for row := range cave1.Rows {
		for col := range cave1.Cols {
			if cave1.Cells[row][col] != cave2.Cells[row][col] {
				return false
			}
		}
	}
	return true
}

func getAutoParams(deathEntry *widget.Entry, birthEntry *widget.Entry, msEntry *widget.Entry) (int, int, time.Duration, error) {
	deathLimit, err := strconv.Atoi(deathEntry.Text)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid death limit")
	}
	birthLimit, err := strconv.Atoi(birthEntry.Text)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid birth limit")
	}
	ms, err := strconv.Atoi(msEntry.Text)
	if err != nil || ms < 0 {
		return 0, 0, 0, fmt.Errorf(
			"time interval must be a natural number",
		)
	}
	return deathLimit, birthLimit, time.Duration(ms) * time.Millisecond, nil
}

func cellularAutomaton(status *widget.Label, state *caveState, deathLimit, birthLimit int, ms time.Duration) {
	resCave := state.currentCave
	proceed := true
	stepCounter := 1
	for proceed {
		nextCave, err := caves.NextGeneration(resCave, deathLimit, birthLimit)
		if err != nil {
			fyne.Do(func() {
				status.SetText(err.Error())
			})
			return
		}

		unchanged := cavesAreEqual(nextCave, resCave)
		resCave = nextCave

		fyne.Do(func() {
			state.currentCave = resCave
			state.showCave(resCave)
			status.SetText(fmt.Sprintf("Step %d of automatic cave generation passed", stepCounter))
			stepCounter++
		})

		if unchanged {
			proceed = false
		}
		time.Sleep(ms)
	}
	fyne.Do(func() {
		status.SetText("Automatic cave generation finished successfully")
	})
}
