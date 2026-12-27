package board

import (
	"slices"
	"testing"
)

func TestPresets(t *testing.T) {
	names := Presets()
	if len(names) == 0 || names[0] != DefaultPreset {
		t.Fatalf("Presets() = %v, want the default first", names)
	}
	if slices.Contains(names, "marathon") {
		t.Error("levels must not use the marathon board")
	}
	if !slices.Contains(GamePresets(), "marathon") {
		t.Error("games must offer the marathon board")
	}
	for _, name := range GamePresets() {
		if _, err := Preset(name); err != nil {
			t.Errorf("Preset(%q) returned an error: %v", name, err)
		}
	}
	for _, name := range []string{"test", "missing", "../default", ""} {
		if _, err := Preset(name); err == nil {
			t.Errorf("Preset(%q) returned no error", name)
		}
	}
}

// The marathon board looks the same mirrored and turned.
func TestMarathonIsSymmetric(t *testing.T) {
	b, err := Preset("marathon")
	if err != nil {
		t.Fatal(err)
	}
	if b.Width() != 21 || b.Height() != 21 {
		t.Fatalf("marathon is %d x %d, want 21 x 21", b.Width(), b.Height())
	}
	code := func(row, column int) rune {
		return CodeFromEffect(b.GetCell(Coordinate{Row: row, Column: column}).Effect)
	}
	for r := range 21 {
		for c := range 21 {
			if code(r, c) != code(c, r) || code(r, c) != code(20-r, c) {
				t.Errorf("(%d, %d) breaks the symmetry", r, c)
			}
		}
	}
}
