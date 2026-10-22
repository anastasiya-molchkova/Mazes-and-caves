// Package ui provides the graphical user interface for the Maze application.
package ui

import (
	"image/color"
	generator "maze/internal/creation/generator"
	load "maze/internal/creation/load"
	model "maze/internal/model"
	render "maze/internal/visual/render"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	fieldSize = 500
	wallWidth = 2
)

var (
	fieldColor = color.White
	wallColor  = color.Black
	pathColor  = color.RGBA{R: 0, G: 128, B: 0, A: 255} // зелёный
)

type mazeState struct {
	currentMaze *model.Maze
	showMaze    func(*model.Maze)
	saved       bool
}

// Run creates and displays the Maze application window.
func Run() {
	a := app.NewWithID("school21.maze")
	a.Settings().SetTheme(theme.DarkTheme())

	w := a.NewWindow("Maze")

	var maze *model.Maze
	getMaze := func() *model.Maze { return maze }

	field, show := newField()
	state := &mazeState{
		currentMaze: nil,
		showMaze:    show,
		saved:       false,
	}
	status := widget.NewLabel("")
	rowsEntry, colsEntry := newSizeEntries()

	commandBoard := newCommandBoard(w, status, state, rowsEntry, colsEntry)
	content := newMainLayout(field, commandBoard, status)

	w.SetContent(content)
	w.Resize(fyne.NewSize(540, 600))
	w.SetFixedSize(true)
	w.ShowAndRun()
}

// newField - logic of a drawing field
func newField() (*fyne.Container, func(*model.Maze, []model.Point)) {
	field := container.NewWithoutLayout()
	show := func(m *model.Maze, path []model.Point) {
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
			for _, l := range render.Path(m, path, fieldSize) {
				line := canvas.NewLine(pathColor)
				line.StrokeWidth = 3
				line.Position1 = fyne.NewPos(l.X1, l.Y1)
				line.Position2 = fyne.NewPos(l.X2, l.Y2)
				field.Add(line)
			}
		}
		field.Refresh()
	}
	show(nil, nil)
	return field, show
}

// newLoadButton - button "Load maze" logic
func newLoadButton(w fyne.Window, status *widget.Label, state *mazeState) *widget.Button {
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
			m, err := load.Parse(f)
			if err != nil {
				status.SetText("Error: " + err.Error())
				return
			}
			status.SetText("")
			state.currentMaze = m
			state.showMaze(m)
			state.saved = true
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		d.Show()
		d.Resize(fyne.NewSize(700, 540))
	})
}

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
		state.showMaze(resMaze)
		state.saved = false
		status.SetText("")
	})
}

// newSizeEntries creates input fields for maze dimensions.
func newSizeEntries() (*widget.Entry, *widget.Entry) {
	rowsEntry := widget.NewEntry()
	rowsEntry.SetText("25")
	rowsEntry.SetPlaceHolder("Rows")

	colsEntry := widget.NewEntry()
	colsEntry.SetText("25")
	colsEntry.SetPlaceHolder("Columns")

	return rowsEntry, colsEntry
}

// newCommandBoard creates the rows of controls above the maze.
func newCommandBoard(w fyne.Window, status *widget.Label, state *mazeState,
	rowsEntry, colsEntry *widget.Entry,
) *fyne.Container {
	buttonSize := fyne.NewSize(125, 40)
	entrySize := fyne.NewSize(30, 40)

	generate := newGenerateButton(status, state, rowsEntry, colsEntry)
	random := newRandomButton(status, state, rowsEntry, colsEntry)
	loadMaze := newLoadButton(w, status, state)
	save := newSaveButton()
	solve := newSolveButton(status)

	firstRow := newGenerateBoard(generate, random, rowsEntry, colsEntry, buttonSize, entrySize)
	secondRow := newFilesSolveBoard(loadMaze, save, solve, buttonSize)

	return container.NewVBox(firstRow, secondRow)
}

// newGenerateBoard places generation buttons and dimension inputs in one row.
func newGenerateBoard(generate, random *widget.Button, rowsEntry, colsEntry *widget.Entry,
	buttonSize, entrySize fyne.Size,
) *fyne.Container {
	textColor := color.White
	lblVertical := canvas.NewText("Vertical:", textColor)
	lblVertical.TextStyle = fyne.TextStyle{Bold: true}
	lblHorizontal := canvas.NewText("Horizontal:", textColor)
	lblHorizontal.TextStyle = fyne.TextStyle{Bold: true}

	rightInputs := container.NewHBox(
		lblVertical, container.NewGridWrap(entrySize, rowsEntry),
		lblHorizontal, container.NewGridWrap(entrySize, colsEntry),
	)

	leftButtons := container.NewHBox(
		container.NewGridWrap(buttonSize, generate),
		container.NewGridWrap(buttonSize, random),
	)

	return container.NewBorder(
		nil, nil, leftButtons, rightInputs, layout.NewSpacer(),
	)
}

// newFilesSolveBoard places Load and Save on the left and Solve on the right.
func newFilesSolveBoard(loadMaze, save, solve *widget.Button, buttonSize fyne.Size) *fyne.Container {

	leftButtons := container.NewHBox(
		container.NewGridWrap(buttonSize, loadMaze),
		container.NewGridWrap(buttonSize, save),
	)

	return container.NewBorder(
		nil, nil,
		leftButtons,
		container.NewGridWrap(fyne.NewSize(210, 40), solve),
		layout.NewSpacer(),
	)
}

// newMainLayout combines the controls, maze field, status and background.
func newMainLayout(field *fyne.Container, commandBoard *fyne.Container, status *widget.Label) fyne.CanvasObject {
	statusBoard := newStatusBoard(status)
	mazeField := container.NewCenter(container.NewGridWrap(fyne.NewSize(fieldSize, fieldSize), field))

	commandBoard = container.NewGridWrap(fyne.NewSize(fieldSize, commandBoard.MinSize().Height), commandBoard)
	commandBoard = container.NewCenter(commandBoard)
	mainLayout := container.NewBorder(commandBoard, statusBoard, nil, nil, mazeField)
	paddedLayout := container.NewPadded(mainLayout)

	windowBg := canvas.NewRectangle(color.NRGBA{R: 122, G: 130, B: 171, A: 255})

	return container.NewStack(windowBg, paddedLayout)
}

// newStatusBoard creates the row for status messages.
func newStatusBoard(status *widget.Label) *fyne.Container {
	statusBoard := container.NewHBox(status)
	return container.NewGridWrap(fyne.NewSize(500, 30), statusBoard)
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
		state.showMaze(resMaze)
		state.saved = false
		status.SetText("")
	})
}

// newSaveButton creates the button for saving the displayed maze.
func newSaveButton() *widget.Button {
	return widget.NewButton("Save maze", func() {

	})
}

// newSolveButton creates the button for solving the displayed maze.
func newSolveButton(status *widget.Label) *widget.Button {
	return widget.NewButton("Solve maze", func() {
		status.SetText("Maze solving is not implemented yet")
	})
}
