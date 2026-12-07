package cosmetics

import (
	"reflect"
	"testing"
)

func Test_GetAvailableAvatars(t *testing.T) {
	expected := []string{
		"checker", "chester", "chill", "collar", "cutie", "czech", "default", "duck",
		"flower", "player", "playful", "scared", "scary", "schleck", "scream",
	}
	avatars := GetAvailableAvatars()
	if !reflect.DeepEqual(avatars, expected) {
		t.Errorf("Expected %v, got %v", expected, avatars)
	}
}

func Test_GetAvatar(t *testing.T) {
	avatarName := "default"
	data, err := GetAvatar(avatarName)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(data) == 0 {
		t.Errorf("Expected non-empty data for avatar %s", avatarName)
	}
}
