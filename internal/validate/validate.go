// Package validate validates user-provided maze coordinates.
package validate

import (
	"fmt"
	"maze/internal/model"
)

// Coords validates the one-based start and finish coordinates for m.
// It returns an empty string when the coordinates are valid and the start
// differs from the finish. Otherwise, it returns an error message.
func Coords(m *model.Maze, sr, sc, fr, fc int) string {
	if sr > m.Rows || fr > m.Rows || sr < 1 || fr < 1 {
		return fmt.Sprintf("Row must be between 1 and %d", m.Rows)
	}
	if sc > m.Cols || fc > m.Cols || sc < 1 || fc < 1 {
		return fmt.Sprintf("Col must be between 1 and %d", m.Cols)
	}
	if sr == fr && sc == fc {
		return "Error: start and finish are the same"
	}
	return ""
}
