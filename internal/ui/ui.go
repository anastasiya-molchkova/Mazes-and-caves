// Package ui provides the graphical user interface for the Maze application.
package ui

import (
	"image/color"
	"maze/internal/generator"
	"maze/internal/maze"
	"maze/internal/render"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"
)

const (
	fieldSize = 500
	wallWidth = 2
)

var (
	fieldColor = color.White
	wallColor  = color.Black
)

// Run creates and displays the Maze application window.
func Run() {
	a := app.NewWithID("school21.maze")
	w := a.NewWindow("Maze")

	field, show := newField()
	status := widget.NewLabel("")
	load := newLoadButton(w, status, show)

	w.SetContent(container.NewBorder(nil, container.NewHBox(load, status), nil, nil,
		container.NewGridWrap(fyne.NewSize(fieldSize, fieldSize), field)))
	w.SetFixedSize(true)
	w.ShowAndRun()
}

// newField - logic of a drawing field
func newField() (*fyne.Container, func(*maze.Maze)) {
	field := container.NewWithoutLayout()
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
	return field, show
}

// newLoadButton - button "Load maze" logic
func newLoadButton(w fyne.Window, status *widget.Label, show func(*maze.Maze)) *widget.Button {
	return widget.NewButton("Load maze", func() {
		d := dialog.NewFileOpen(func(f fyne.URIReadCloser, err error) {
			if err != nil {
				status.SetText("Error: " + err.Error())
				return
			}
			if f == nil {
				return
			}
			defer f.Close()
			m, err := generator.Parse(f)
			if err != nil {
				status.SetText("Error: " + err.Error())
				return
			}
			status.SetText("")
			show(m)
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		d.Show()
		d.Resize(fyne.NewSize(700, 500))
	})
}
