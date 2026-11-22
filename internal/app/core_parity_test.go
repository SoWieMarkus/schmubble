package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/mobile/core"
	"github.com/SoWieMarkus/schmubble/mobile/core/schema"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// TestCoreMatchesServer checks moves in levels with the mobile core and with
// POST /levels/{language}/{number}/preview: both must agree on validity,
// score, words and error codes, so a move judged offline is judged the same
// way online.
func TestCoreMatchesServer(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	anna := newClient(t, srv)
	anna.do("POST", "/auth/register", `{"username":"anna","password":"correct horse"}`, nil)

	for _, code := range []language.Code{language.DE, language.EN} {
		meta, err := languages.Meta(code)
		if err != nil {
			t.Fatal(err)
		}
		dict, err := languages.Dictionary(code)
		if err != nil {
			t.Fatal(err)
		}
		dictID, err := core.LoadLanguage(meta, dict)
		if err != nil {
			t.Fatal(err)
		}
		for number := 1; number <= 3; number++ {
			l, err := levels.Get(string(code), number)
			if err != nil {
				t.Fatal(err)
			}
			pos := schema.PositionRequest{Board: l.Board, Tiles: l.Tiles, Rack: l.Rack}
			raw, err := core.Solve(dictID, mustJSON(t, schema.SolveRequest{PositionRequest: pos}))
			if err != nil {
				t.Fatal(err)
			}
			var moves []schema.SolvedMove
			if err := json.Unmarshal([]byte(raw), &moves); err != nil {
				t.Fatal(err)
			}

			// Best, middle and worst move, and moves that break the rules.
			cases := [][]schema.Placement{moves[0].Placements, moves[len(moves)/2].Placements, moves[len(moves)-1].Placements}
			first := moves[0].Placements[0]
			cases = append(cases,
				[]schema.Placement{{Row: 0, Column: 0, Letter: "Q"}, {Row: 0, Column: 1, Letter: "Q"}},
				append(slices.Clone(moves[0].Placements), schema.Placement{Row: first.Row, Column: first.Column, Letter: first.Letter}),
				[]schema.Placement{{Row: first.Row, Column: first.Column, Letter: "1"}},
			)
			for i, placements := range cases {
				name := fmt.Sprintf("%s level %d case %d", code, number, i)
				raw, err := core.Preview(dictID, mustJSON(t, schema.PreviewRequest{PositionRequest: pos, Placements: placements}))
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				var offline schema.PreviewResult
				if err := json.Unmarshal([]byte(raw), &offline); err != nil {
					t.Fatal(err)
				}
				var online schema.PreviewResult
				type placementBody struct {
					Row     int    `json:"row"`
					Column  int    `json:"column"`
					Letter  string `json:"letter"`
					IsJoker bool   `json:"isJoker"`
				}
				bodies := make([]placementBody, len(placements))
				for j, p := range placements {
					bodies[j] = placementBody{Row: p.Row, Column: p.Column, Letter: p.Letter, IsJoker: p.IsJoker}
				}
				body := mustJSON(t, map[string]any{"placements": bodies})
				if status := anna.do("POST", fmt.Sprintf("/levels/%s/%d/preview", code, number), body, &online); status != http.StatusOK {
					t.Fatalf("%s: preview status %d", name, status)
				}
				if mustJSON(t, offline) != mustJSON(t, online) {
					t.Errorf("%s: core and server disagree\ncore:   %s\nserver: %s", name, mustJSON(t, offline), mustJSON(t, online))
				}
				if i < 3 && (!offline.Valid || offline.Score != moves[[]int{0, len(moves) / 2, len(moves) - 1}[i]].Score) {
					t.Errorf("%s: a solved move must be valid with its score, got %+v", name, offline)
				}
				if i >= 3 && offline.Valid {
					t.Errorf("%s: expected an invalid move", name)
				}
			}
		}
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
