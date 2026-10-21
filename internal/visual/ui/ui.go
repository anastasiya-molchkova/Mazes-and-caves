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

// Run creates and displays the Maze application window.
func Run() {
	a := app.NewWithID("school21.maze")
	a.Settings().SetTheme(theme.DarkTheme())
	w := a.NewWindow("Maze")

	var maze *model.Maze
	getMaze := func() *model.Maze { return maze }

	field, show := newField()
	status := widget.NewLabel("")

	rowsEntry := widget.NewEntry()
	rowsEntry.SetText("25")
	rowsEntry.SetPlaceHolder("Rows")

	colsEntry := widget.NewEntry()
	colsEntry.SetText("25")
	colsEntry.SetPlaceHolder("Colomns")

	//load := newLoadButton(w, status, show)
	load := newLoadButton(w, status, func(m *model.Maze) {
		maze = m
		show(m, nil)
	})
	// solve := widget.NewButton("Solve maze", func() {
	// 	status.SetText("Maze solving is not implemented yet")
	// })
	solve := newSolveButton(w, status, getMaze, show)
	// solve := newSolveButton(w, status, getMaze, func(m *model.Maze) {
	// 	show(m, nil)
	// })
	//generate := newGenerateButton(status, show, rowsEntry, colsEntry)
	generate := newGenerateButton(status, func(m *model.Maze) {
		maze = m
		show(m, nil)
	}, rowsEntry, colsEntry)
	if maze == nil {
	}

	buttonSize := fyne.NewSize(220, 40)
	entrySize := fyne.NewSize(30, 40) // Ограничиваем размер полей ввода, чтобы они не растягивались

	// Задаем белый жирный текст
	textColor := color.White
	lblVertical := canvas.NewText("Vertical:", textColor)
	lblVertical.TextStyle = fyne.TextStyle{Bold: true} // Делаем жирным
	lblHorizontal := canvas.NewText("Horizontal:", textColor)
	lblHorizontal.TextStyle = fyne.TextStyle{Bold: true} // Делаем жирным

	// Правая часть первой панели - лейблы и поля ввода
	rightInputs := container.NewHBox(
		lblVertical, container.NewGridWrap(entrySize, rowsEntry),
		lblHorizontal, container.NewGridWrap(entrySize, colsEntry))

	// Первая горизонтальная панель: Generate слева, инпуты справа
	firstHBoard := container.NewBorder(
		nil, nil,
		container.NewGridWrap(buttonSize, generate), // Слева
		rightInputs,        // Справа
		layout.NewSpacer(), // Пустое пространство по центру
	)

	// Вторая горизонтальная панель: Load слева, Solve справа
	secondHBoard := container.NewBorder(
		nil, nil,
		container.NewGridWrap(buttonSize, load),  // Слева
		container.NewGridWrap(buttonSize, solve), // Справа
		layout.NewSpacer(),                       // Пустое пространство по центру
	)

	commandBoard := container.NewVBox(firstHBoard, secondHBoard)

	// Третья горизонтальная панель для сообщений.
	statusBoard := container.NewHBox(status)
	statusSize := fyne.NewSize(540, 30)
	thirdHBoard := container.NewGridWrap(statusSize, statusBoard)

	// Создаем общий фоновый прямоугольник для всего окна
	windowBg := canvas.NewRectangle(color.NRGBA{R: 122, G: 130, B: 171, A: 255})
	windowBg.Refresh() // принудительно перерисовать канвас

	// Собираем основной каркас интерфейса.
	// Используем container.NewCenter для лабиринта, чтобы вокруг него оставался фон.
	mainLayout := container.NewBorder(commandBoard, thirdHBoard, nil, nil,
		container.NewCenter(container.NewGridWrap(fyne.NewSize(fieldSize, fieldSize), field)),
	)

	// Добавляем небольшие внутренние отступы от краев окна, чтобы интерфейс выглядел аккуратно
	paddedLayout := container.NewPadded(mainLayout)

	// Объединяем фон (нижний слой) и интерфейс (верхний слой)
	fullWindowContent := container.NewMax(windowBg, paddedLayout)

	// Устанавливаем итоговый контент в окно
	w.SetContent(fullWindowContent)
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
func newLoadButton(w fyne.Window, status *widget.Label, show func(*model.Maze)) *widget.Button {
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
			show(m)
		}, w)
		d.SetFilter(storage.NewExtensionFileFilter([]string{".txt"}))
		d.Show()
		d.Resize(fyne.NewSize(700, 540))
	})
}

// newGenerateButton - button "Generate maze" logic
func newGenerateButton(status *widget.Label, show func(*model.Maze), rowsEntry *widget.Entry, colsEntry *widget.Entry) *widget.Button {
	return widget.NewButton("Generate maze", func() {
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
		show(resMaze)
		status.SetText("")
	})
}
