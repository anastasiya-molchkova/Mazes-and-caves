package generator

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSamples(t *testing.T) {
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
