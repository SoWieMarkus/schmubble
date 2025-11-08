package avatars

import (
	"reflect"
	"testing"
)

func Test_GetAvailableAvatars(t *testing.T) {
	expected := []string{"chester", "default"}
	avatars := GetAvailableAvatars()
	if !reflect.DeepEqual(avatars, expected) {
		t.Errorf("Expected %v, got %v", expected, avatars)
	}
}
