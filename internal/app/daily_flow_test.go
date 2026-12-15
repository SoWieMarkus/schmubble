package app

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
)

func TestDailyFlow(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	today := pkgdaily.Today(time.Now())
	// The example position of the repository, as the challenge of today.
	matches, err := filepath.Glob(filepath.Join("..", "..", "dev", "daily", "de", "*.json"))
	if err != nil || len(matches) == 0 {
		t.Fatalf("no example challenge: %v", err)
	}
	raw, err := os.ReadFile(matches[0])
	if err != nil {
		t.Fatal(err)
	}
	c, err := pkgdaily.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	fixed := strings.Replace(string(raw), `"date": "`+c.Date+`"`, `"date": "`+pkgdaily.FormatDate(today)+`"`, 1)
	path := pkgdaily.Path(dir, "de", today)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(fixed), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := newTestServerWith(t, func(cfg *Config) { cfg.DailyDir = dir })
	anna := newClient(t, srv)
	anna.do("POST", "/auth/register", `{"username":"anna","password":"correct horse"}`, nil)

	var overview struct {
		Today      string `json:"today"`
		Challenges []struct {
			Language  string `json:"language"`
			Available bool   `json:"available"`
		} `json:"challenges"`
		Streak struct {
			Current int `json:"current"`
		} `json:"streak"`
	}
	if status := anna.do("GET", "/daily", "", &overview); status != http.StatusOK || overview.Today != pkgdaily.FormatDate(today) {
		t.Fatalf("overview: %d %+v", status, overview)
	}
	for _, ch := range overview.Challenges {
		if ch.Available != (ch.Language == "de") {
			t.Fatalf("only de has a challenge today: %+v", overview.Challenges)
		}
	}

	base := "/daily/de/" + pkgdaily.FormatDate(today)
	var challenge struct {
		Revealed bool       `json:"revealed"`
		Solution *struct{}  `json:"solution"`
		Rack     []struct{} `json:"rack"`
	}
	if status := anna.do("GET", base, "", &challenge); status != http.StatusOK || challenge.Revealed || challenge.Solution != nil || len(challenge.Rack) != 7 {
		t.Fatalf("challenge of today: %d %+v", status, challenge)
	}
	if status := anna.do("GET", base+"/friends", "", nil); status != http.StatusForbidden {
		t.Fatalf("friends of today are not revealed: %d", status)
	}

	placements, err := c.SolutionPlacements()
	if err != nil {
		t.Fatal(err)
	}
	parts := make([]string, len(placements))
	for i, p := range placements {
		parts[i] = `{"row":` + itoa(int64(p.Coordinate.Row)) + `,"column":` + itoa(int64(p.Coordinate.Column)) + `,"letter":"` + string(p.Tile.Letter) + `"}`
	}
	body := `{"placements":[` + strings.Join(parts, ",") + `]}`
	var attempt struct {
		Score   int  `json:"score"`
		NewBest bool `json:"newBest"`
	}
	if status := anna.do("POST", base+"/attempts", body, &attempt); status != http.StatusOK || attempt.Score != c.Solution.Score || !attempt.NewBest {
		t.Fatalf("attempt: %d %+v", status, attempt)
	}

	var calendar struct {
		Month string `json:"month"`
		First string `json:"first"`
		Days  []struct {
			Date string `json:"date"`
			Best *struct {
				Score int `json:"score"`
			} `json:"best"`
			SolutionScore int `json:"solutionScore"`
		} `json:"days"`
	}
	status := anna.do("GET", "/daily/calendar", "", &calendar)
	if status != http.StatusOK || calendar.Month != today.Format("2006-01") || calendar.First != pkgdaily.FormatDate(today) || len(calendar.Days) != 1 {
		t.Fatalf("calendar: %d %+v", status, calendar)
	}
	if d := calendar.Days[0]; d.Best == nil || d.Best.Score != attempt.Score || d.SolutionScore != 0 {
		t.Fatalf("calendar of today: %+v", d)
	}
	if status := anna.do("GET", "/daily/calendar?month=2026-13", "", nil); status != http.StatusBadRequest {
		t.Fatalf("invalid month: %d", status)
	}

	var profile struct {
		Stats struct {
			Streak struct {
				Current int `json:"current"`
				Longest int `json:"longest"`
			} `json:"streak"`
		} `json:"stats"`
	}
	if status := anna.do("GET", "/users/anna", "", &profile); status != http.StatusOK || profile.Stats.Streak.Current != 1 || profile.Stats.Streak.Longest != 1 {
		t.Fatalf("profile streak: %d %+v", status, profile)
	}

	tomorrow := "/daily/de/" + pkgdaily.FormatDate(today.AddDate(0, 0, 1))
	if status := anna.do("GET", tomorrow, "", nil); status != http.StatusNotFound {
		t.Fatalf("tomorrow is not out yet: %d", status)
	}
	if status := anna.do("GET", "/daily/de/someday", "", nil); status != http.StatusBadRequest {
		t.Fatalf("invalid date: %d", status)
	}
}
