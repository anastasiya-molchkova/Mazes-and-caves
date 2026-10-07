// Command maze shows a thin-walled maze loaded from a file.
package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"maze/maze"
	"maze/render"
)

const (
	fieldSize = 500 // Side of the square maze field, in pixels.
	wallWidth = 2
)

var (
	fieldColor = color.White
	wallColor  = color.Black
)

func main() {
	a := app.NewWithID("school21.maze")
	w := a.NewWindow("Maze")

	field := container.NewWithoutLayout()
	status := widget.NewLabel("")
	// show redraws the field; a nil maze leaves it empty.
	show := func(m *maze.Maze) {
		bg := canvas.NewRectangle(fieldColor)
		bg.Resize(fyne.NewSize(fieldSize, fieldSize))
		field.Objects = []fyne.CanvasObject{bg}
		if m != nil {
			for _, r := range render.Walls(m, fieldSize, wallWidth) {
				wall := canvas.NewRectangle(wallColor)
				wall.Move(fyne.NewPos(r.X, r.Y))
				wall.Resize(fyne.NewSize(r.W, r.H))
				field.Add(wall)
			}
		}
		field.Refresh()
	}
	show(nil)

	load := widget.NewButton("Load maze", func() {
		d := dialog.NewFileOpen(func(f fyne.URIReadCloser, err error) {
			if err != nil {
				status.SetText("Error: " + err.Error())
				return
			}
			if f == nil { // Dialog cancelled.
				return
			}
			defer f.Close()
			m, err := maze.Parse(f)
			if err != nil {
				status.SetText("Error: " + err.Error())
				return
			}
			status.SetText("")
			show(m)
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		d.Show()
		d.Resize(fyne.NewSize(700, 500)) // Only valid after Show.
	})

	w.SetContent(container.NewBorder(nil, container.NewHBox(load, status), nil, nil,
		container.NewGridWrap(fyne.NewSize(fieldSize, fieldSize), field)))
	w.SetFixedSize(true)
	w.ShowAndRun()
}
