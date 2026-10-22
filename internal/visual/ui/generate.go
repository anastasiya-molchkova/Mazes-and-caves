// Package ui provides the graphical user interface for the Maze application.
package ui

import (
	generator "maze/internal/creation/generator"
	"strconv"

	"fyne.io/fyne/v2/widget"
)

// newGenerateButton - button "Generate maze" logic
func newGenerateButton(status *widget.Label, state *mazeState, rowsEntry *widget.Entry, colsEntry *widget.Entry) *widget.Button {
	return widget.NewButton("Generate ideal", func() {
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

		resMaze, err := generator.GenerateIdealMaze(rows, cols)
		if err != nil {
			status.SetText(err.Error())
			return
		}
		state.currentMaze = resMaze
		state.showMaze(resMaze, nil)
		state.saved = false
		status.SetText("")
	})
}

// newRandomButton creates the button for random maze generation.
func newRandomButton(status *widget.Label, state *mazeState, rowsEntry *widget.Entry, colsEntry *widget.Entry) *widget.Button {
	return widget.NewButton("Generate random", func() {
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

		resMaze, err := generator.GenerateRandomMaze(rows, cols)
		if err != nil {
			status.SetText(err.Error())
			return
		}
		state.currentMaze = resMaze
		state.showMaze(resMaze, nil)
		state.saved = false
		status.SetText("")
	})
}
