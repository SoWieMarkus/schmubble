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
	shopassets "github.com/SoWieMarkus/schmubble/assets/shop"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/pkg/language"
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

func TestShopFlow(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	anna := newClient(t, srv)
	anna.do("POST", "/auth/register", `{"username":"anna","password":"correct horse"}`, nil)

	// Two champion medals pay 5 coins each.
	earned := 0
	for _, number := range []int{1, 2} {
		var attempt struct {
			Medal       string `json:"medal"`
			CoinsEarned int    `json:"coinsEarned"`
		}
		if status := anna.do("POST", "/levels/de/"+strconv.Itoa(number)+"/attempts", bestMoveBody(t, number), &attempt); status != http.StatusOK {
			t.Fatalf("level %d: %d", number, status)
		}
		if attempt.Medal != "champion" || attempt.CoinsEarned != 5 {
			t.Fatalf("level %d: %+v", number, attempt)
		}
		earned += attempt.CoinsEarned
	}

	var me struct {
		Coins int    `json:"coins"`
		Skin  string `json:"skin"`
	}
	if status := anna.do("GET", "/account", "", &me); status != http.StatusOK || me.Coins != earned {
		t.Fatalf("account: %d %+v", status, me)
	}

	if status := anna.do("PUT", "/account/skin", `{"skin":"wood"}`, nil); status != http.StatusForbidden {
		t.Fatalf("locked skin: expected 403, got %d", status)
	}

	price, _ := shopassets.Price(shopassets.KindSkin, "wood")
	var shop struct {
		Coins int `json:"coins"`
		Items []struct {
			Kind  string `json:"kind"`
			Name  string `json:"name"`
			Owned bool   `json:"owned"`
		} `json:"items"`
	}
	if status := anna.do("POST", "/shop/unlock", `{"kind":"skin","name":"wood"}`, &shop); status != http.StatusOK || shop.Coins != earned-price {
		t.Fatalf("unlock: %d %+v", status, shop.Coins)
	}
	if status := anna.do("PUT", "/account/skin", `{"skin":"wood"}`, &me); status != http.StatusOK || me.Skin != "wood" || me.Coins != earned-price {
		t.Fatalf("select bought skin: %d %+v", status, me)
	}

	if status := anna.do("POST", "/shop/unlock", `{"kind":"skin","name":"wood"}`, nil); status != http.StatusConflict {
		t.Fatalf("buy twice: expected 409, got %d", status)
	}
	if status := anna.do("POST", "/shop/unlock", `{"kind":"skin","name":"gold"}`, nil); status != http.StatusUnprocessableEntity {
		t.Fatalf("too expensive: expected 422, got %d", status)
	}
	if status := anna.do("POST", "/shop/unlock", `{"kind":"hat","name":"gold"}`, nil); status != http.StatusBadRequest {
		t.Fatalf("unknown kind: expected 400, got %d", status)
	}
	if status := anna.do("GET", "/shop", "", &shop); status != http.StatusOK || len(shop.Items) != len(shopassets.Items()) {
		t.Fatalf("shop: %d, %d items", status, len(shop.Items))
	}
}
