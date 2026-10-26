package ui

import (
	"fmt"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"maze/internal/model"
	"maze/internal/validate"
)

// newSolveButton - button "Solve maze" logic
func newSolveButton(w fyne.Window, status *widget.Label, getMaze func() *model.Maze, show func(*model.Maze, []model.Point)) *widget.Button {
	return widget.NewButton("Solve maze", func() {
		maze := getMaze() // ← вызывается ПРИ НАЖАТИИ
		if maze == nil {  // ← проверяется ПРИ НАЖАТИИ
			status.SetText("Load or generate a maze first")
			return
		}
		status.SetText("")
		showCoordDialog(w, status, maze, show)
	})
}

func showCoordDialog(w fyne.Window, status *widget.Label, maze *model.Maze, show func(*model.Maze, []model.Point)) {
	startRow := widget.NewEntry()
	startCol := widget.NewEntry()
	finishRow := widget.NewEntry()
	finishCol := widget.NewEntry()

	startRow.SetText("1")
	startCol.SetText("1")
	finishRow.SetText(strconv.Itoa(maze.Rows))
	finishCol.SetText(strconv.Itoa(maze.Cols))

	items := []*widget.FormItem{
		widget.NewFormItem("", newSectionTitle("Start")),
		widget.NewFormItem("", coordRow(startRow, startCol, maze.Rows, maze.Cols)),
		widget.NewFormItem("", newSectionTitle("Finish")),
		widget.NewFormItem("", coordRow(finishRow, finishCol, maze.Rows, maze.Cols)),
	}

	d := dialog.NewForm("Coordinates solve", "Solve", "Cancel", items, func(ok bool) {
		if !ok {
			return
		}

		sr, err1 := strconv.Atoi(startRow.Text)
		sc, err2 := strconv.Atoi(startCol.Text)
		fr, err3 := strconv.Atoi(finishRow.Text)
		fc, err4 := strconv.Atoi(finishCol.Text)
		if err1 != nil || err2 != nil || err3 != nil || err4 != nil {
			status.SetText("Error: coordinates must be integers")
			return
		}
		if errMsg := validate.Coords(maze, sr, sc, fr, fc); errMsg != "" {
			status.SetText(errMsg)
			return
		}

		path := maze.Solve(sr-1, sc-1, fr-1, fc-1)
		if path == nil {
			status.SetText("Solution not found")
			return
		}
		status.SetText("Solution has been found")
		show(maze, path)
	}, w)
	d.Show()
	d.Resize(fyne.NewSize(420, 300))
}

func coordRow(row, col *widget.Entry, maxRow, maxCol int) fyne.CanvasObject {
	return container.NewHBox(
		widget.NewLabel(fmt.Sprintf("Row: (1-%d)", maxRow)),
		container.NewGridWrap(fyne.NewSize(80, row.MinSize().Height), row),
		widget.NewLabel(fmt.Sprintf("Col: (1-%d)", maxCol)),
		container.NewGridWrap(fyne.NewSize(80, col.MinSize().Height), col),
	)
}

func newSectionTitle(text string) *canvas.Text {
	t := canvas.NewText(text, color.RGBA{R: 0, G: 100, B: 200, A: 255}) // синий цвет
	t.TextStyle = fyne.TextStyle{Bold: true}
	return t
}
