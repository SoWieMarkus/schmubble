package board

import "testing"

func TestPresets(t *testing.T) {
	names := Presets()
	if len(names) == 0 || names[0] != DefaultPreset {
		t.Fatalf("Presets() = %v, want the default first", names)
	}
	for _, name := range names {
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
