// Command maze shows a thin-walled maze loaded from a file.
package main

import (
	"image"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/sqweek/dialog"

	"maze/maze"
)

const (
	fieldSize = 500 // Side of the square maze field, in pixels.
	wallWidth = 2
	margin    = 10
	panelH    = 50
	winW      = fieldSize + 2*margin
	winH      = fieldSize + 2*margin + panelH
)

var (
	bgColor    = color.RGBA{0xee, 0xee, 0xee, 0xff}
	fieldColor = color.RGBA{0xff, 0xff, 0xff, 0xff}
	wallColor  = color.RGBA{0x00, 0x00, 0x00, 0xff}
	btnColor   = color.RGBA{0x40, 0x70, 0xc0, 0xff}

	fieldRect = image.Rect(margin, margin, margin+fieldSize, margin+fieldSize)
	loadBtn   = image.Rect(margin, fieldRect.Max.Y+margin, margin+120, fieldRect.Max.Y+margin+30)
)

type picked struct {
	m   *maze.Maze
	err error
}

type game struct {
	maze    *maze.Maze
	status  string
	results chan picked
	busy    bool
}

func (g *game) Update() error {
	select {
	case p := <-g.results:
		g.busy = false
		if p.err != nil {
			g.status = "Error: " + p.err.Error()
		} else if p.m != nil {
			g.maze, g.status = p.m, ""
		}
	default:
	}
	if !g.busy && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		if image.Pt(x, y).In(loadBtn) {
			g.busy = true
			go pickMaze(g.results)
		}
	}
	return nil
}

// pickMaze asks for a file in a native dialog and reports the parsed maze.
func pickMaze(out chan<- picked) {
	path, err := dialog.File().Title("Open maze").Filter("Text files", "txt").Filter("All files", "*").Load()
	if err != nil {
		// Cancelling the dialog is not an error.
		out <- picked{}
		return
	}
	m, err := maze.Load(path)
	out <- picked{m: m, err: err}
}

func (g *game) Draw(screen *ebiten.Image) {
	screen.Fill(bgColor)
	vector.FillRect(screen, float32(fieldRect.Min.X), float32(fieldRect.Min.Y), fieldSize, fieldSize, fieldColor, false)
	if g.maze != nil {
		drawMaze(screen, g.maze)
	}
	vector.FillRect(screen, float32(loadBtn.Min.X), float32(loadBtn.Min.Y),
		float32(loadBtn.Dx()), float32(loadBtn.Dy()), btnColor, false)
	ebitenutil.DebugPrintAt(screen, "Load maze", loadBtn.Min.X+25, loadBtn.Min.Y+8)
	ebitenutil.DebugPrintAt(screen, g.status, loadBtn.Max.X+15, loadBtn.Min.Y+8)
}

// drawMaze scales the maze to fill the whole field and draws its walls.
func drawMaze(screen *ebiten.Image, m *maze.Maze) {
	cw := float32(fieldSize) / float32(m.Cols)
	ch := float32(fieldSize) / float32(m.Rows)
	ox, oy := float32(fieldRect.Min.X), float32(fieldRect.Min.Y)
	hw := float32(wallWidth) / 2

	// Walls are centered on cell edges and extended by half a width so that
	// corners join.
	hline := func(x1, x2, y float32) {
		vector.FillRect(screen, x1-hw, y-hw, x2-x1+wallWidth, wallWidth, wallColor, false)
	}
	vline := func(x, y1, y2 float32) {
		vector.FillRect(screen, x-hw, y1-hw, wallWidth, y2-y1+wallWidth, wallColor, false)
	}
	// Outer border, kept inside the field so it is not clipped.
	hline(ox+hw, ox+fieldSize-hw, oy+hw)
	hline(ox+hw, ox+fieldSize-hw, oy+fieldSize-hw)
	vline(ox+hw, oy+hw, oy+fieldSize-hw)
	vline(ox+fieldSize-hw, oy+hw, oy+fieldSize-hw)

	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			x, y := ox+float32(c)*cw, oy+float32(r)*ch
			if m.Right[r][c] && c < m.Cols-1 {
				vline(x+cw, y, y+ch)
			}
			if m.Down[r][c] && r < m.Rows-1 {
				hline(x, x+cw, y+ch)
			}
		}
	}
}

func (g *game) Layout(int, int) (int, int) { return winW, winH }

func main() {
	ebiten.SetWindowSize(winW, winH)
	ebiten.SetWindowTitle("Maze")
	g := &game{results: make(chan picked, 1)}
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}
