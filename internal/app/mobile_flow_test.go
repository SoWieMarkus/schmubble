package app

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

// appClient is a native app: no cookies, no Origin header, a bearer token.
type appClient struct {
	t     *testing.T
	base  string
	token string
}

func (c *appClient) request(method, path, body string, header http.Header) *http.Response {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	for k, v := range header {
		req.Header[k] = v
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	c.t.Cleanup(func() { _ = res.Body.Close() })
	return res
}

func (c *appClient) do(method, path, body string, out any) int {
	c.t.Helper()
	res := c.request(method, path, body, nil)
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			c.t.Fatalf("%s %s: decode: %v", method, path, err)
		}
	}
	return res.StatusCode
}

func newAppClient(t *testing.T, srv *httptest.Server) *appClient {
	return &appClient{t: t, base: srv.URL + "/api/v1"}
}

func TestBearerSessions(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	app := newAppClient(t, srv)

	res := app.request("POST", "/auth/token/register", `{"username":"anna","password":"correct horse"}`, nil)
	var issued struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expiresAt"`
		User      struct {
			Username string `json:"username"`
		} `json:"user"`
	}
	if err := json.NewDecoder(res.Body).Decode(&issued); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusCreated || issued.Token == "" || issued.User.Username != "anna" || issued.ExpiresAt.IsZero() {
		t.Fatalf("register: %d, %+v", res.StatusCode, issued)
	}
	if cookies := res.Header.Values("Set-Cookie"); len(cookies) != 0 {
		t.Fatalf("a token session must not set cookies, got %v", cookies)
	}

	app.token = issued.Token
	var me struct {
		Username string `json:"username"`
	}
	if status := app.do("GET", "/account", "", &me); status != http.StatusOK || me.Username != "anna" {
		t.Fatalf("account with a token: %d, %+v", status, me)
	}

	// Logging in again gives a second session, listed like a browser session.
	other := newAppClient(t, srv)
	if status := other.do("POST", "/auth/token", `{"username":"anna","password":"correct horse"}`, &issued); status != http.StatusOK {
		t.Fatalf("login: %d", status)
	}
	other.token = issued.Token
	var sessions struct {
		Items []struct {
			Current bool `json:"current"`
		} `json:"items"`
	}
	if status := other.do("GET", "/account/sessions", "", &sessions); status != http.StatusOK || len(sessions.Items) != 2 {
		t.Fatalf("sessions: %d, %+v", status, sessions)
	}

	for name, header := range map[string]string{"unknown token": "Bearer nope", "other scheme": "Basic YW5uYTp4"} {
		res := app.request("GET", "/account", "", http.Header{"Authorization": {header}})
		if res.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: expected 401, got %d", name, res.StatusCode)
		}
	}
	if status := other.do("POST", "/auth/token", `{"username":"anna","password":"wrong"}`, nil); status != http.StatusUnauthorized {
		t.Fatalf("wrong password: expected 401, got %d", status)
	}

	// Logout ends only this session.
	if status := app.do("POST", "/auth/logout", "", nil); status != http.StatusNoContent {
		t.Fatalf("logout: %d", status)
	}
	if status := app.do("GET", "/account", "", nil); status != http.StatusUnauthorized {
		t.Fatalf("after logout: expected 401, got %d", status)
	}
	if status := other.do("GET", "/account", "", nil); status != http.StatusOK {
		t.Fatalf("the other session must stay: %d", status)
	}
}

type manifest struct {
	MinCoreVersion int `json:"minCoreVersion"`
	Languages      []struct {
		Code       string `json:"code"`
		Dictionary struct {
			ID   string `json:"id"`
			Size int    `json:"size"`
			URL  string `json:"url"`
		} `json:"dictionary"`
		Meta struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"meta"`
		Levels *struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		} `json:"levels"`
	} `json:"languages"`
	Bots struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	} `json:"bots"`
}

func TestContentFiles(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	app := newAppClient(t, srv)

	res := app.request("GET", "/content/manifest", "", nil)
	var m manifest
	if err := json.NewDecoder(res.Body).Decode(&m); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK || m.MinCoreVersion < 1 || len(m.Languages) != 2 || m.Bots.URL == "" {
		t.Fatalf("manifest: %d, %+v", res.StatusCode, m)
	}
	etag := res.Header.Get("ETag")
	if again := app.request("GET", "/content/manifest", "", http.Header{"If-None-Match": {etag}}); etag == "" || again.StatusCode != http.StatusNotModified {
		t.Fatalf("expected 304 for etag %q, got %d", etag, again.StatusCode)
	}

	fetch := func(path, wantID string) []byte {
		t.Helper()
		res := app.request("GET", path, "", nil)
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != http.StatusOK || content.ID(data) != wantID {
			t.Fatalf("%s: %d, id %s, want %s", path, res.StatusCode, content.ID(data), wantID)
		}
		if !strings.Contains(res.Header.Get("Cache-Control"), "immutable") {
			t.Fatalf("%s: files must be cached forever, got %q", path, res.Header.Get("Cache-Control"))
		}
		return data
	}
	for _, l := range m.Languages {
		dict := fetch(l.Dictionary.URL, l.Dictionary.ID)
		if len(dict) != l.Dictionary.Size {
			t.Fatalf("%s: size %d, manifest says %d", l.Code, len(dict), l.Dictionary.Size)
		}
		lang, err := language.New(fetch(l.Meta.URL, l.Meta.ID), dict)
		if err != nil || string(lang.Code) != l.Code {
			t.Fatalf("%s: the files must make a language: %v", l.Code, err)
		}
		if l.Levels == nil {
			t.Fatalf("%s: missing levels", l.Code)
		}
		parsed, err := levels.Parse(fetch(l.Levels.URL, l.Levels.ID))
		if err != nil || len(parsed.Levels) == 0 || parsed.Levels[0].DictionaryID != l.Dictionary.ID {
			t.Fatalf("%s: levels must be rated with the served dictionary: %v", l.Code, err)
		}
	}
	fetch(m.Bots.URL, m.Bots.ID)

	for _, path := range []string{"/content/dictionaries/de/0000000000000000", "/content/levels/de/0000000000000000", "/content/meta/xx/1", "/content/bots/1"} {
		if res := app.request("GET", path, "", nil); res.StatusCode != http.StatusNotFound {
			t.Errorf("%s: expected 404, got %d", path, res.StatusCode)
		}
	}
}

func TestOfflineLevelSync(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	app := newAppClient(t, srv)
	var issued struct {
		Token string `json:"token"`
	}
	if status := app.do("POST", "/auth/token/register", `{"username":"anna","password":"correct horse"}`, &issued); status != http.StatusCreated {
		t.Fatalf("register: %d", status)
	}
	app.token = issued.Token

	// Played offline: the best move of level 1, solved on the device.
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	lvl, err := levels.Get("de", 1)
	if err != nil {
		t.Fatal(err)
	}
	b, rack, err := lvl.Position()
	if err != nil {
		t.Fatal(err)
	}
	moves := solver.NewSolver(b, lang).Solve(rack)
	best := moves[0]
	for _, m := range moves {
		if m.Score > best.Score {
			best = m
		}
	}
	placements := []string{}
	for _, p := range best.Placements {
		placements = append(placements, fmt.Sprintf(`{"row":%d,"column":%d,"letter":%q,"isJoker":%t}`,
			p.Coordinate.Row, p.Coordinate.Column, string(p.Tile.Letter), p.Tile.IsJoker))
	}
	played := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339Nano)
	attempt := fmt.Sprintf(`{"id":"0193a1f0-0000-7000-8000-000000000001","language":"de","level":1,"positionId":%q,"dictionaryId":%q,"placements":[%s],"playedAt":%q}`,
		lvl.PositionID, lang.DictionaryID, strings.Join(placements, ","), played)

	var results struct {
		Items []struct {
			Status string `json:"status"`
			Score  int    `json:"score"`
			Medal  string `json:"medal"`
		} `json:"items"`
	}
	body := `{"attempts":[` + attempt + `,` + attempt + `]}`
	if status := app.do("POST", "/levels/sync", body, &results); status != http.StatusOK || len(results.Items) != 2 {
		t.Fatalf("sync: %d, %+v", status, results)
	}
	if results.Items[0].Status != "accepted" || results.Items[0].Score != best.Score || results.Items[0].Medal != "champion" {
		t.Fatalf("expected an accepted champion move, got %+v", results.Items[0])
	}
	if results.Items[1].Status != "duplicate" {
		t.Fatalf("the same attempt twice must count once, got %+v", results.Items[1])
	}

	var page struct {
		Items []struct {
			Language string `json:"language"`
			Level    int    `json:"level"`
			Best     struct {
				Score    int `json:"score"`
				Attempts int `json:"attempts"`
			} `json:"best"`
		} `json:"items"`
		Cursor time.Time `json:"cursor"`
		More   bool      `json:"more"`
	}
	if status := app.do("GET", "/levels/scores", "", &page); status != http.StatusOK || len(page.Items) != 1 || page.More {
		t.Fatalf("scores: %d, %+v", status, page)
	}
	if it := page.Items[0]; it.Language != "de" || it.Level != 1 || it.Best.Score != best.Score || it.Best.Attempts != 1 {
		t.Fatalf("unexpected score %+v", it)
	}
	if status := app.do("GET", "/levels/scores?since="+url.QueryEscape(page.Cursor.Format(time.RFC3339Nano)), "", &page); status != http.StatusOK || len(page.Items) != 0 {
		t.Fatalf("nothing changed since the cursor: %d, %+v", status, page)
	}
	if status := app.do("GET", "/levels/scores?since=yesterday", "", nil); status != http.StatusBadRequest {
		t.Fatalf("invalid since: expected 400, got %d", status)
	}

	// The website sees the synced best move.
	var lvlResp struct {
		Best *struct {
			Score int `json:"score"`
		} `json:"best"`
	}
	if status := app.do("GET", "/levels/de/1", "", &lvlResp); status != http.StatusOK || lvlResp.Best == nil || lvlResp.Best.Score != best.Score {
		t.Fatalf("level after sync: %d, %+v", status, lvlResp.Best)
	}
}
