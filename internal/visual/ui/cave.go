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

// newCaveContent собирает вкладку пещер: пока только панель 1.
func newCaveContent(w fyne.Window, status *widget.Label, st *caveState) *fyne.Container {
	rowsEntry := widget.NewEntry()
	rowsEntry.SetText("50")
	rowsEntry.SetPlaceHolder("Rows")

	colsEntry := widget.NewEntry()
	colsEntry.SetText("50")
	colsEntry.SetPlaceHolder("Columns")

	chanceEntry := widget.NewEntry()
	chanceEntry.SetText("40")
	chanceEntry.SetPlaceHolder("Chance %")

	loadBtn := widget.NewButton("Load cave", func() { onCaveLoad(w, status, st) })
	generateBtn := newCaveGenerate(status, st, rowsEntry, colsEntry, chanceEntry)

	birthEntry := widget.NewEntry()
	birthEntry.SetText("4")
	birthEntry.SetPlaceHolder("Birth")

	deathEntry := widget.NewEntry()
	deathEntry.SetText("3")
	deathEntry.SetPlaceHolder("Death")

	intervalEntry := widget.NewEntry()
	intervalEntry.SetText("500")
	intervalEntry.SetPlaceHolder("ms")

	stepBtn := caveStepButton(status, st, deathEntry, birthEntry)
	autoBtn := caveAutoButton(status, st, deathEntry, birthEntry, intervalEntry)

	buttonSize := fyne.NewSize(100, 40)
	entrySize := fyne.NewSize(34, 40)

	labels := container.NewHBox(
		widget.NewLabel("Rows:"), container.NewGridWrap(entrySize, rowsEntry),
		widget.NewLabel("Cols:"), container.NewGridWrap(entrySize, colsEntry),
		widget.NewLabel("Chance%"), container.NewGridWrap(entrySize, chanceEntry),
	)

	buttons := container.NewHBox(
		container.NewGridWrap(buttonSize, loadBtn),
		container.NewGridWrap(buttonSize, generateBtn),
	)

	panel1 := container.NewBorder(nil, nil, buttons, labels, layout.NewSpacer())

	offset1 := container.NewGridWrap(fyne.NewSize(42, 1), canvas.NewRectangle(color.Transparent))
	offset2 := container.NewGridWrap(fyne.NewSize(6, 1), canvas.NewRectangle(color.Transparent))
	labels2 := container.NewHBox(
		container.NewGridWrap(buttonSize, stepBtn),
		offset1,
		widget.NewLabel("Interval (ms):"), container.NewGridWrap(entrySize, intervalEntry),
		widget.NewLabel("Birth:"), container.NewGridWrap(entrySize, birthEntry),
		offset2,
		widget.NewLabel("Death:"), container.NewGridWrap(entrySize, deathEntry),
	)

	panel2 := container.NewHBox(labels2)

	//offset15 := container.NewGridWrap(fyne.NewSize(40, 1), canvas.NewRectangle(color.Transparent))
	controls := container.NewHBox(
		// container.NewGridWrap(buttonSize, stepBtn),
		// offset15, offset15, offset15,
		container.NewGridWrap(buttonSize, autoBtn),
	)
	panel3 := container.NewHBox(controls)

	//return container.NewVBox(panel1, panel2, panel3, widget.NewLabel("Cave field will be here"))
	return container.NewVBox(panel1, panel2, panel3)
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
// Пока showCave умеет рисовать только фон — матрица будет на следующем шаге.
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
