package ui

import (
	"fmt"
	"maze/internal/creation/caves"
	"maze/internal/creation/load"
	"maze/internal/model"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

// onCaveLoad — обработчик кнопки "Load cave".
// onCaveLoad — обработчик кнопки "Load cave": диалог файла → парсинг → отрисовка.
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

// newCaveGenerate кнопка "New state".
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
			status.SetText("Incorrect chance, must be percent from 1 to 100")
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

// caveStepButton — обработчик кнопки "Next step".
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

// caveAutoButton — обработчик кнопки "Automatic work".
func caveAutoButton(status *widget.Label, state *caveState, deathEntry *widget.Entry, birthEntry *widget.Entry, msEntry *widget.Entry) *widget.Button {
	return widget.NewButton("Automatic work", func() {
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
		ms, err := strconv.Atoi(msEntry.Text)
		if err != nil {
			status.SetText("Incorrect time interval, must be natural number")
			return
		}

		proceed := true
		stepCounter := 1
		go func() {
			resCave := state.currentCave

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
				time.Sleep(time.Duration(ms) * time.Millisecond)
			}
			fyne.Do(func() {
				status.SetText("Automatic cave generation finished successfully")
			})
		}()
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
