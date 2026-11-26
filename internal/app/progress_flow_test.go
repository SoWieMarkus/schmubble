package app

import (
	"cmp"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/assets/unlocks"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

// bestMoveBody returns the attempt body of the best move of a German level.
func bestMoveBody(t *testing.T, number int) string {
	t.Helper()
	l, err := levels.Get("de", number)
	if err != nil {
		t.Fatal(err)
	}
	b, rack, err := l.Position()
	if err != nil {
		t.Fatal(err)
	}
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	moves := solver.NewSolver(b, lang).Solve(rack)
	best := slices.MaxFunc(moves, func(a, b solver.SolverResult) int { return cmp.Compare(a.Score, b.Score) })
	body := struct {
		Placements []game.PlacementBody `json:"placements"`
	}{}
	for _, p := range best.Placements {
		body.Placements = append(body.Placements, game.PlacementBody{
			Row: p.Coordinate.Row, Column: p.Coordinate.Column, Letter: string(p.Tile.Letter), IsJoker: p.Tile.IsJoker,
		})
	}
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestProgressFlow(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	anna := newClient(t, srv)
	anna.do("POST", "/auth/register", `{"username":"anna","password":"correct horse"}`, nil)

	var me struct {
		XP    int    `json:"xp"`
		Level int    `json:"level"`
		Skin  string `json:"skin"`
	}
	if status := anna.do("GET", "/account", "", &me); status != http.StatusOK || me.XP != 0 || me.Level != 1 {
		t.Fatalf("new account: %d %+v", status, me)
	}
	if status := anna.do("PUT", "/account/skin", `{"skin":"bluebubbles"}`, nil); status != http.StatusForbidden {
		t.Fatalf("locked skin: expected 403, got %d", status)
	}

	// Two champion medals reach level 2.
	earned := 0
	for _, number := range []int{1, 2} {
		var attempt struct {
			Medal    string `json:"medal"`
			XPEarned int    `json:"xpEarned"`
		}
		if status := anna.do("POST", "/levels/de/"+strconv.Itoa(number)+"/attempts", bestMoveBody(t, number), &attempt); status != http.StatusOK {
			t.Fatalf("level %d: %d", number, status)
		}
		if attempt.Medal != "champion" || attempt.XPEarned != pkglevel.MedalChampion.XP() {
			t.Fatalf("level %d: %+v", number, attempt)
		}
		earned += attempt.XPEarned
	}

	var progress struct {
		XP          int `json:"xp"`
		Level       int `json:"level"`
		NextLevelXP int `json:"nextLevelXp"`
		MaxLevel    int `json:"maxLevel"`
		Items       []struct {
			Kind     string `json:"kind"`
			Name     string `json:"name"`
			Level    int    `json:"level"`
			Unlocked bool   `json:"unlocked"`
		} `json:"items"`
	}
	if status := anna.do("GET", "/progress", "", &progress); status != http.StatusOK || progress.XP != earned || progress.Level != 2 || progress.MaxLevel != 50 {
		t.Fatalf("progress: %d %+v", status, progress)
	}
	if len(progress.Items) != len(unlocks.Items()) {
		t.Fatalf("expected every item, got %d", len(progress.Items))
	}
	for _, it := range progress.Items {
		if it.Unlocked != (it.Level <= 2) {
			t.Errorf("%s %s: unlocked %v at level %d", it.Kind, it.Name, it.Unlocked, it.Level)
		}
	}

	if status := anna.do("PUT", "/account/skin", `{"skin":"bluebubbles"}`, &me); status != http.StatusOK || me.Skin != "bluebubbles" || me.Level != 2 {
		t.Fatalf("select unlocked skin: %d %+v", status, me)
	}
	if status := anna.do("PUT", "/account/skin", `{"skin":"wood"}`, nil); status != http.StatusForbidden {
		t.Fatalf("skin of a higher level: expected 403, got %d", status)
	}
}
