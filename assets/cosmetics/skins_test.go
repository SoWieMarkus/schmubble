package cosmetics

import (
	"slices"
	"testing"
)

func Test_GetAvailableSkins(t *testing.T) {
	names := GetAvailableSkins()
	if len(names) == 0 {
		t.Fatal("expected embedded skins")
	}
	if slices.Contains(names, DefaultSkin) {
		t.Errorf("the default skin must not be an embedded image")
	}
	for _, n := range names {
		data, err := GetSkin(n)
		if err != nil || len(data) == 0 {
			t.Errorf("skin %s: expected image data, got err %v", n, err)
		}
	}
}

func Test_SkinExists(t *testing.T) {
	if !SkinExists(DefaultSkin) {
		t.Error("default skin must exist")
	}
	if !SkinExists("wood") {
		t.Error("wood skin must exist")
	}
	if SkinExists("nope") || SkinExists("") || SkinExists("../embed") {
		t.Error("unknown skins must not exist")
	}
}
