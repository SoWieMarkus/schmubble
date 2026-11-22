package app

import (
	"net/http"
	"testing"
)

func TestLevelFlow(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	anna := newClient(t, srv)
	anna.do("POST", "/auth/register", `{"username":"anna","password":"correct horse"}`, nil)

	var list struct {
		Items []struct {
			Number int    `json:"number"`
			Medal  string `json:"medal"`
		} `json:"items"`
	}
	if status := anna.do("GET", "/levels/de", "", &list); status != http.StatusOK || len(list.Items) == 0 {
		t.Fatalf("list levels: %d, %d levels", status, len(list.Items))
	}
	if list.Items[0].Number != 1 || list.Items[0].Medal != "none" {
		t.Fatalf("unexpected first level %+v", list.Items[0])
	}

	var lvl struct {
		Board struct {
			Tiles []struct{} `json:"tiles"`
		} `json:"board"`
		Rack       []struct{} `json:"rack"`
		Thresholds struct {
			Champion int `json:"champion"`
		} `json:"thresholds"`
	}
	if status := anna.do("GET", "/levels/de/1", "", &lvl); status != http.StatusOK {
		t.Fatalf("get level: %d", status)
	}
	if len(lvl.Board.Tiles) == 0 || len(lvl.Rack) != 7 || lvl.Thresholds.Champion == 0 {
		t.Fatalf("incomplete level %+v", lvl)
	}

	var preview struct {
		Valid bool `json:"valid"`
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	body := `{"placements":[{"row":0,"column":0,"letter":"Q"}]}`
	if status := anna.do("POST", "/levels/de/1/preview", body, &preview); status != http.StatusOK || preview.Valid {
		t.Fatalf("preview of an invalid move: %d, %+v", status, preview)
	}
	if status := anna.do("POST", "/levels/de/1/attempts", body, nil); status != http.StatusUnprocessableEntity {
		t.Fatalf("invalid attempt: expected 422, got %d", status)
	}
	if status := anna.do("GET", "/levels/de/99999", "", nil); status != http.StatusNotFound {
		t.Fatalf("unknown level: expected 404, got %d", status)
	}
	if status := anna.do("GET", "/levels/xx", "", nil); status != http.StatusNotFound {
		t.Fatalf("unknown language: expected 404, got %d", status)
	}
}
