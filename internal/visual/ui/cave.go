package ui

import (
	"image/color"
	"maze/internal/model"
	"maze/internal/visual/render"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// newCaveContent собирает вкладку пещер
func newCaveContent(w fyne.Window, status *widget.Label, st *caveState) *fyne.Container {
	rowsEntry := widget.NewEntry()
	colsEntry := widget.NewEntry()
	chanceEntry := widget.NewEntry()
	birthEntry := widget.NewEntry()
	deathEntry := widget.NewEntry()
	intervalEntry := widget.NewEntry()
	initEntry(rowsEntry, colsEntry, chanceEntry, birthEntry, deathEntry, intervalEntry)

	generateBtn := newCaveGenerate(status, st, rowsEntry, colsEntry, chanceEntry)
	stepBtn := caveStepButton(status, st, deathEntry, birthEntry)
	autoBtn := caveAutoButton(status, st, deathEntry, birthEntry, intervalEntry)

	panel1 := firstRowPanel(stepBtn, generateBtn, rowsEntry, colsEntry, chanceEntry)
	panel2 := secondRowPanel(autoBtn, birthEntry, deathEntry, intervalEntry)

	return container.NewVBox(panel1, panel2)
}

func newCaveLayout(field fyne.CanvasObject, panels *fyne.Container, status *widget.Label) fyne.CanvasObject {
	statusBoard := newStatusBoard(status)

	caveField := container.NewCenter(container.NewGridWrap(fyne.NewSize(fieldSize, fieldSize), field))

	panels = container.NewGridWrap(fyne.NewSize(fieldSize, panels.MinSize().Height), panels)
	panels = container.NewCenter(panels)
	mainLayout := container.NewBorder(panels, statusBoard, nil, nil, caveField)
	paddedLayout := container.NewPadded(mainLayout)

	windowBg := canvas.NewRectangle(windowBgColor)

	return container.NewStack(windowBg, paddedLayout)
}

// newCaveField создаёт поле для отрисовки пещеры и функцию showCave.
func newCaveField() (*fyne.Container, func(*model.Cave)) {
	field := container.NewWithoutLayout()
	show := func(m *model.Cave) {
		bg := canvas.NewRectangle(fieldColor)
		bg.Resize(fyne.NewSize(fieldSize, fieldSize))
		field.Objects = []fyne.CanvasObject{bg}
		if m != nil {
			for _, c := range render.Cave(m, fieldSize) {
				col := fieldColor
				if c.Alive {
					col = wallColor // чёрный — живая клетка
				}
				rect := canvas.NewRectangle(col)
				rect.Move(fyne.NewPos(c.X, c.Y))
				rect.Resize(fyne.NewSize(c.W, c.H))
				field.Add(rect)
			}
		}
		field.Refresh()
	}
	show(nil)
	return field, show
}

func initEntry(rowsEntry, colsEntry, chanceEntry, birthEntry, deathEntry, intervalEntry *widget.Entry) {
	rowsEntry.SetText("50")
	rowsEntry.SetPlaceHolder("Rows")

	colsEntry.SetText("50")
	colsEntry.SetPlaceHolder("Columns")

	chanceEntry.SetText("40")
	chanceEntry.SetPlaceHolder("Chance %")

	birthEntry.SetText("4")
	birthEntry.SetPlaceHolder("Birth")

	deathEntry.SetText("3")
	deathEntry.SetPlaceHolder("Death")

	intervalEntry.SetText("500")
	intervalEntry.SetPlaceHolder("ms")
}

func firstRowPanel(stepBtn, generateBtn *widget.Button, rowsEntry, colsEntry, chanceEntry *widget.Entry) *fyne.Container {
	entrySize := fyne.NewSize(34, 40)
	buttonSize := fyne.NewSize(105, 40)

	textColor := color.White
	lblRows := canvas.NewText("Rows:", textColor)
	lblRows.TextStyle = fyne.TextStyle{Bold: true}
	lblCols := canvas.NewText("  Cols:", textColor)
	lblCols.TextStyle = fyne.TextStyle{Bold: true}
	lblChance := canvas.NewText("Chance, %:", textColor)
	lblChance.TextStyle = fyne.TextStyle{Bold: true}

	rightInputs := container.NewHBox(
		lblRows, container.NewGridWrap(entrySize, rowsEntry),
		lblCols, container.NewGridWrap(entrySize, colsEntry),
		lblChance, container.NewGridWrap(entrySize, chanceEntry),
	)

	leftButtons := container.NewHBox(
		container.NewGridWrap(buttonSize, generateBtn),
		container.NewGridWrap(buttonSize, stepBtn),
	)

	return container.NewBorder(
		nil, nil, leftButtons, rightInputs, layout.NewSpacer(),
	)
}

func secondRowPanel(autoBtn *widget.Button, birthEntry, deathEntry, intervalEntry *widget.Entry) *fyne.Container {
	entrySize := fyne.NewSize(34, 40)
	entrySizeInterval := fyne.NewSize(42, 40)
	buttonSize := fyne.NewSize(150, 40)

	textColor := color.White
	lblBirth := canvas.NewText("Birth:", textColor)
	lblBirth.TextStyle = fyne.TextStyle{Bold: true}
	lblDeath := canvas.NewText("        Death:", textColor)
	lblDeath.TextStyle = fyne.TextStyle{Bold: true}
	lblInterval := canvas.NewText("Interval, ms:", textColor)
	lblInterval.TextStyle = fyne.TextStyle{Bold: true}

	rightInputs := container.NewHBox(
		lblInterval, container.NewGridWrap(entrySizeInterval, intervalEntry),
		lblBirth, container.NewGridWrap(entrySize, birthEntry),
		lblDeath, container.NewGridWrap(entrySize, deathEntry),
	)

	leftButtons := container.NewHBox(
		container.NewGridWrap(buttonSize, autoBtn),
	)

	return container.NewBorder(
		nil, nil, leftButtons, rightInputs, layout.NewSpacer(),
	)
}
