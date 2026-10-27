package ui

import (
	"fmt"
	"maze/internal/creation/load"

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

// onCaveGenerate — обработчик кнопки "Generate".
func onCaveGenerate(status *widget.Label, st *caveState) {
	status.SetText("Generate pressed")
	// TODO: generate.GenerateCave(rows, cols, chance) → showCave
}

// onCaveStep — обработчик кнопки "Step".
func onCaveStep(status *widget.Label, st *caveState) {
	if st.currentCave == nil {
		status.SetText("Load or generate a cave first")
		return
	}
	//*** Заменить на перерасчёт
	st.currentCave.Cells[0][0] = false // проверка, что что-то происходит
	status.SetText("Step pressed")
	//***
	st.showCave(st.currentCave) // пока просто перерисовать
	// TODO: NextIteration(st.currentCave, ...) → st.currentCave, st.showCave
}

// onCaveAuto — обработчик кнопки "Auto".
func onCaveAuto(status *widget.Label, st *caveState) {
	status.SetText("Auto pressed")
	// TODO: цикл с интервалом N мс → NextIteration → showCave
}

// onCaveStop — обработчик кнопки "Stop".
func onCaveStop(status *widget.Label, st *caveState) {
	status.SetText("Stop pressed")
	// TODO: остановить авто-цикл
}
