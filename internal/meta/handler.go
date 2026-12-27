// Package meta serves static game data the website needs: the supported
// languages with their letters and scores, the embedded avatar images and the
// roster of bots and the tile skins.
package meta

import (
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

// Embedded images never change for a given build, let browsers keep them.
const imageCacheControl = "public, max-age=86400"

type LanguageResponse struct {
	Code string `json:"code" example:"de"`
	// Letters a joker can stand for, in display order.
	Alphabet []string `json:"alphabet" example:"A,B,C"`
	// Points per letter.
	LetterScores map[string]int `json:"letterScores"`
	// How many tiles of each letter are in a fresh bag.
	LetterDistribution map[string]int `json:"letterDistribution"`
	Jokers             int            `json:"jokers" example:"2"`
}

type BoardPresetResponse struct {
	// Name to pass as board when creating a game.
	ID     string `json:"id"     example:"diamond"`
	Width  int    `json:"width"  example:"15"`
	Height int    `json:"height" example:"15"`
	// Mode of games on this board.
	Mode string `json:"mode" enums:"classic,blitz,marathon"`
	// One string per row, one character per cell: '#' no cell, '.' plain,
	// 'S' start, '1' double letter, '2' triple letter, '3' double word,
	// '4' triple word.
	Layout []string `json:"layout"`
}

type AvatarResponse struct {
	Name string `json:"name" example:"chester"`
}

type BotResponse struct {
	ID   string `json:"id"   example:"pip"`
	Name string `json:"name" example:"Pip"`
	// Skin on the back of the bot's tiles, see GET /skins/{name}.
	Skin string `json:"skin" example:"bluebubbles"`
	// Strength the bot plays at.
	Level string `json:"level" enums:"easy,medium,hard,expert"`
	// True for bots that can only be invited part of the year.
	Seasonal bool `json:"seasonal"`
}

type Handler struct{}

func NewHandler() *Handler {
	return &Handler{}
}

// Mount registers the public routes.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/languages", h.languages)
	r.Get("/languages/{code}/flag", h.flag)
	r.Get("/avatars", h.avatars)
	r.Get("/avatars/{name}", h.avatar)
	r.Get("/skins/{name}", h.skin)
	r.Get("/bots", h.bots)
	r.Get("/boards", h.boards)
	r.Get("/bots/{id}/avatar", h.botAvatar)
}

// boards lists the board presets a game can be played on, the default first.
//
//	@Summary	Boards
//	@Tags		meta
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]BoardPresetResponse}
//	@Router		/boards [get]
func (h *Handler) boards(w http.ResponseWriter, r *http.Request) {
	names := board.GamePresets()
	items := make([]BoardPresetResponse, 0, len(names))
	for _, name := range names {
		b, err := board.Preset(name)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		items = append(items, BoardPresetResponse{
			ID:     name,
			Width:  b.Width(),
			Height: b.Height(),
			Mode:   string(match.ModeOf(name)),
			Layout: strings.Split(b.Encode(), "\n"),
		})
	}
	httpx.JSON(w, http.StatusOK, httpx.List[BoardPresetResponse]{Items: items})
}

// bots lists the bots that can be invited to a game right now. Seasonal
// bots only show up during their season. Names are those of the bots'
// personas for the given game language, the default names without one.
//
//	@Summary	Bots
//	@Tags		meta
//	@Produce	json
//	@Param		language	query		string	false	"game language"	example(de)
//	@Success	200			{object}	httpx.ListDoc{items=[]BotResponse}
//	@Router		/bots [get]
func (h *Handler) bots(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("language")
	available := bots.Available(time.Now())
	items := make([]BotResponse, len(available))
	for i, b := range available {
		b = b.For(lang)
		items[i] = BotResponse{ID: b.ID, Name: b.Name, Skin: b.TileSkin(), Level: b.Level, Seasonal: b.Seasonal()}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[BotResponse]{Items: items})
}

// botAvatar returns the avatar image of a bot, also out of its season so
// past games keep showing it. With a language, the avatar of the bot's
// persona for that language, if it has one.
//
//	@Summary	Bot avatar
//	@Tags		meta
//	@Produce	image/svg+xml,jpeg,png
//	@Param		id			path	string	true	"bot id"
//	@Param		language	query	string	false	"game language"	example(de)
//	@Success	200
//	@Failure	404	{object}	httpx.Problem
//	@Router		/bots/{id}/avatar [get]
func (h *Handler) botAvatar(w http.ResponseWriter, r *http.Request) {
	data, contentType, err := bots.Avatar(chi.URLParam(r, "id"), r.URL.Query().Get("language"))
	if err != nil {
		httpx.Error(w, r, errBotNotFound)
		return
	}
	writeImage(w, contentType, data)
}

// languages lists the languages games can be played in.
//
//	@Summary	Languages
//	@Tags		meta
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]LanguageResponse}
//	@Router		/languages [get]
func (h *Handler) languages(w http.ResponseWriter, _ *http.Request) {
	all := languages.GetAllLanguages()
	slices.SortFunc(all, func(a, b *language.Language) int { return strings.Compare(string(a.Code), string(b.Code)) })
	items := make([]LanguageResponse, len(all))
	for i, l := range all {
		items[i] = ToLanguageResponse(l)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[LanguageResponse]{Items: items})
}

// flag returns the flag image of a language.
//
//	@Summary	Language flag
//	@Tags		meta
//	@Produce	jpeg
//	@Param		code	path	string	true	"language code"
//	@Success	200
//	@Failure	404	{object}	httpx.Problem
//	@Router		/languages/{code}/flag [get]
func (h *Handler) flag(w http.ResponseWriter, r *http.Request) {
	data, err := languages.GetFlag(language.Code(chi.URLParam(r, "code")))
	if errors.Is(err, languages.ErrLanguageNotFound) {
		httpx.Error(w, r, ErrLanguageNotFound)
		return
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	writeImage(w, "image/jpeg", data)
}

// avatars lists the avatars a user can choose from, the default first, then
// by the level that unlocks them.
//
//	@Summary	Avatars
//	@Tags		meta
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]AvatarResponse}
//	@Router		/avatars [get]
func (h *Handler) avatars(w http.ResponseWriter, _ *http.Request) {
	names := slices.Clone(cosmetics.GetAvailableAvatars())
	cosmetics.SortByLevel(cosmetics.KindAvatar, names)
	items := make([]AvatarResponse, len(names))
	for i, n := range names {
		items[i] = AvatarResponse{Name: n}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[AvatarResponse]{Items: items})
}

// avatar returns an avatar image.
//
//	@Summary	Avatar image
//	@Tags		meta
//	@Produce	jpeg
//	@Param		name	path	string	true	"avatar name"
//	@Success	200
//	@Failure	404	{object}	httpx.Problem
//	@Router		/avatars/{name} [get]
func (h *Handler) avatar(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !slices.Contains(cosmetics.GetAvailableAvatars(), name) {
		httpx.Error(w, r, errAvatarNotFound)
		return
	}
	data, err := cosmetics.GetAvatar(name)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	writeImage(w, "image/jpeg", data)
}

// skin returns the image of a tile skin. The default skin has no image.
//
//	@Summary	Skin image
//	@Tags		meta
//	@Produce	png
//	@Param		name	path	string	true	"skin name"
//	@Success	200
//	@Failure	404	{object}	httpx.Problem
//	@Router		/skins/{name} [get]
func (h *Handler) skin(w http.ResponseWriter, r *http.Request) {
	name := chi.URLParam(r, "name")
	if !slices.Contains(cosmetics.GetAvailableSkins(), name) {
		httpx.Error(w, r, errSkinNotFound)
		return
	}
	data, err := cosmetics.GetSkin(name)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	writeImage(w, "image/png", data)
}

// ToLanguageResponse is exported for the game package, which embeds the
// language of a game in its state.
func ToLanguageResponse(l *language.Language) LanguageResponse {
	resp := LanguageResponse{
		Code:               string(l.Code),
		Alphabet:           make([]string, len(l.Alphabet)),
		LetterScores:       make(map[string]int, len(l.LetterScores)),
		LetterDistribution: make(map[string]int, len(l.LetterDistribution)),
		Jokers:             l.Joker,
	}
	for i, r := range l.Alphabet {
		resp.Alphabet[i] = string(r)
	}
	for r, s := range l.LetterScores {
		resp.LetterScores[string(r)] = s
	}
	for r, n := range l.LetterDistribution {
		resp.LetterDistribution[string(r)] = n
	}
	return resp
}

func writeImage(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", imageCacheControl)
	// SVGs opened directly must not run scripts.
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
