package load

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test" // Импортируем тестовый пакет Fyne
)

func TestSamples(t *testing.T) {
	testApp := test.NewApp()
	defer testApp.Quit()
	files, _ := filepath.Glob("../../data-samples/*.txt")
	if len(files) == 0 {
		t.Skip("no samples")
	}
	for _, f := range files {
		_, err := Load(f)
		if invalid := strings.Contains(filepath.Base(f), "invalid"); (err != nil) != invalid {
			t.Errorf("%s: err=%v, invalid=%v", f, err, invalid)
		}
	}
}
