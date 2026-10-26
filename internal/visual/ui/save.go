// Package ui provides the graphical user interface for the Maze application.
package ui

import (
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"maze/internal/creation/save"
)

// newSaveButton creates a button for saving the current maze.
func newSaveButton(w fyne.Window, status *widget.Label, state *mazeState) *widget.Button {
	return widget.NewButton("Save maze", func() {
		if state.currentMaze == nil {
			status.SetText("There is no maze to save")
			return
		}
		showSaveDialog(w, func(name string) {
			handleSaveRequest(w, name, status, state)
		})
	})
}

// showSaveDialog displays a dialog for entering the file name.
// The entered name is passed to onConfirm parameter when the user clicks OK.
func showSaveDialog(w fyne.Window, onConfirm func(string)) {
	filenameField := widget.NewEntry()
	filenameField.SetPlaceHolder("Enter a filename here")

	content := container.NewVBox(
		widget.NewLabel("File name:"),
		filenameField,
	)

	d := dialog.NewCustomConfirm(
		"Maze saving",
		"OK",
		"Cancel",
		content,
		func(confirmed bool) {
			if confirmed {
				onConfirm(filenameField.Text)
			}
		},
		w,
	)
	d.Resize(fyne.NewSize(500, 100))
	d.Show()
}

// handleSaveRequest validates the file name and prepares the save path.
func handleSaveRequest(
	w fyne.Window,
	name string,
	status *widget.Label,
	state *mazeState,
) {
	name = strings.TrimSpace(name)

	if name == "" || filepath.Base(name) != name {
		status.SetText("Enter a valid file name without /")
		return
	}

	if filepath.Ext(name) == "" {
		name += ".txt"
	}

	// 0777 - все права всем, !os.IsExist(err) ошибка не связана с тем, что эта папка уже есть
	if err := os.Mkdir(savedFilesStorage, 0777); err != nil && !os.IsExist(err) {
		status.SetText("Cannot create save directory: " + err.Error())
		return
	}

	path := filepath.Join(savedFilesStorage, name)
	confirmOverwrite(w, path, status, state)
}

// confirmOverwrite checks whether the file exists and asks before overwriting it.
func confirmOverwrite(w fyne.Window, path string, status *widget.Label, state *mazeState) {

	_, err := os.Stat(path)
	if err == nil {
		dialog.ShowConfirm(
			"File overwriting",
			"File already exists. Overwrite it?",
			func(overwrite bool) {
				if overwrite {
					writeMaze(path, status, state)
				}
			},
			w,
		)
		return
	}

	if !os.IsNotExist(err) {
		status.SetText("Cannot check file: " + err.Error())
		return
	}
	writeMaze(path, status, state)
}

// writeMaze saves the maze and updates the application state.
func writeMaze(path string, status *widget.Label, state *mazeState) {
	if err := save.Save(path, state.currentMaze); err != nil {
		status.SetText("Cannot save maze: " + err.Error())
		return
	}
	state.saved = true
	status.SetText("Maze saved: " + filepath.Base(path))
}
