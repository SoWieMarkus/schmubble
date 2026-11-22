// Package content serves the data apps keep offline: per language the
// dictionary, the description of its tiles and the single player levels,
// plus the roster of bots.
//
// Every file is addressed by its content id (see pkg/content). Its URL never
// serves anything else, so clients cache it forever. The manifest lists the
// current ids; a client compares them with what it has and downloads only
// what changed. Replaced dictionaries stay available, games and offline
// moves refer to them by id.
package content

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/internal/platform/httpx"
	pkgcontent "github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// MinCoreVersion is the oldest version of the mobile core that understands
// the files served here. Raise it when the format of a file changes in a
// way older apps cannot read; they keep their files and ask for an update.
const MinCoreVersion = 1

const (
	manifestCacheControl = "no-cache"
	fileCacheControl     = "public, max-age=31536000, immutable"
)

// Kinds of files.
const (
	KindDictionary = "dictionaries"
	KindMeta       = "meta"
	KindLevels     = "levels"
	KindBots       = "bots"
)

type FileResponse struct {
	// Content id of the file.
	ID   string `json:"id"   example:"088a1b860e19eeb2"`
	Size int    `json:"size" example:"1523409"`
	// Path of the file below /api/v1.
	URL string `json:"url" example:"/content/dictionaries/de/088a1b860e19eeb2"`
}

type LanguageContentResponse struct {
	Code string `json:"code" example:"de"`
	// The dictionary in the binary DAWG format of pkg/language.
	Dictionary FileResponse `json:"dictionary"`
	// Alphabet, letter scores, tile distribution and jokers as JSON.
	Meta FileResponse `json:"meta"`
	// The single player levels as JSON. Missing for languages without levels.
	Levels *FileResponse `json:"levels,omitempty" binding:"optional"`
}

type ManifestResponse struct {
	// Apps with an older core must not use these files.
	MinCoreVersion int                       `json:"minCoreVersion" example:"1"`
	Languages      []LanguageContentResponse `json:"languages"`
	// The roster of bots as JSON.
	Bots FileResponse `json:"bots"`
}

type Handler struct {
	manifest []byte
	etag     string
}

func NewHandler() (*Handler, error) {
	m, err := buildManifest()
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return &Handler{manifest: raw, etag: `"` + pkgcontent.ID(raw) + `"`}, nil
}

// Mount registers the public routes under /content.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/content", func(r chi.Router) {
		r.Get("/manifest", h.serveManifest)
		r.Get("/dictionaries/{language}/{id}", h.dictionary)
		r.Get("/meta/{language}/{id}", h.meta)
		r.Get("/levels/{language}/{id}", h.levels)
		r.Get("/bots/{id}", h.bots)
	})
}

func file(kind, path string, data []byte) FileResponse {
	id := pkgcontent.ID(data)
	return FileResponse{ID: id, Size: len(data), URL: "/content/" + kind + "/" + path + id}
}

func buildManifest() (ManifestResponse, error) {
	m := ManifestResponse{MinCoreVersion: MinCoreVersion, Bots: file(KindBots, "", bots.RosterJSON())}
	codes := languages.GetAvailableLanguageCodes()
	slices.Sort(codes)
	for _, code := range codes {
		dict, err := languages.Dictionary(code)
		if err != nil {
			return ManifestResponse{}, err
		}
		meta, err := languages.Meta(code)
		if err != nil {
			return ManifestResponse{}, err
		}
		lc := LanguageContentResponse{
			Code:       string(code),
			Dictionary: file(KindDictionary, string(code)+"/", dict),
			Meta:       file(KindMeta, string(code)+"/", meta),
		}
		if raw, ok := levels.Raw(string(code)); ok {
			f := file(KindLevels, string(code)+"/", raw)
			lc.Levels = &f
		}
		m.Languages = append(m.Languages, lc)
	}
	return m, nil
}

// serveManifest lists the current content files with their ids.
//
//	@Summary	Content manifest
//	@Tags		content
//	@Produce	json
//	@Success	200	{object}	ManifestResponse
//	@Success	304	"not modified (If-None-Match)"
//	@Router		/content/manifest [get]
func (h *Handler) serveManifest(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", manifestCacheControl)
	w.Header().Set("ETag", h.etag)
	if r.Header.Get("If-None-Match") == h.etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(h.manifest)))
	_, _ = w.Write(h.manifest)
}

// dictionary serves a dictionary by id, the current one or a replaced one.
//
//	@Summary	Dictionary
//	@Tags		content
//	@Produce	application/octet-stream
//	@Param		language	path		string	true	"language code"	example(de)
//	@Param		id			path		string	true	"content id"
//	@Success	200			{file}		binary
//	@Failure	404			{object}	httpx.Problem
//	@Router		/content/dictionaries/{language}/{id} [get]
func (h *Handler) dictionary(w http.ResponseWriter, r *http.Request) {
	data, err := languages.DictionaryData(language.Code(chi.URLParam(r, "language")), chi.URLParam(r, "id"))
	if errors.Is(err, languages.ErrDictionaryNotFound) || errors.Is(err, languages.ErrLanguageNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	serveFile(w, "application/octet-stream", data)
}

// meta serves the description of the tiles of a language. Only the current
// id exists, fetch the manifest for it.
//
//	@Summary	Language tiles
//	@Tags		content
//	@Produce	json
//	@Param		language	path		string	true	"language code"	example(de)
//	@Param		id			path		string	true	"content id"
//	@Success	200			{file}		binary
//	@Failure	404			{object}	httpx.Problem
//	@Router		/content/meta/{language}/{id} [get]
func (h *Handler) meta(w http.ResponseWriter, r *http.Request) {
	data, err := languages.Meta(language.Code(chi.URLParam(r, "language")))
	if err != nil || pkgcontent.ID(data) != chi.URLParam(r, "id") {
		notFound(w, r)
		return
	}
	serveFile(w, "application/json", data)
}

// levels serves the single player levels of a language. Only the current id
// exists, fetch the manifest for it.
//
//	@Summary	Levels file
//	@Tags		content
//	@Produce	json
//	@Param		language	path		string	true	"language code"	example(de)
//	@Param		id			path		string	true	"content id"
//	@Success	200			{file}		binary
//	@Failure	404			{object}	httpx.Problem
//	@Router		/content/levels/{language}/{id} [get]
func (h *Handler) levels(w http.ResponseWriter, r *http.Request) {
	data, ok := levels.Raw(chi.URLParam(r, "language"))
	if !ok || pkgcontent.ID(data) != chi.URLParam(r, "id") {
		notFound(w, r)
		return
	}
	serveFile(w, "application/json", data)
}

// bots serves the roster of bots. Only the current id exists, fetch the
// manifest for it.
//
//	@Summary	Bot roster
//	@Tags		content
//	@Produce	json
//	@Param		id	path		string	true	"content id"
//	@Success	200	{file}		binary
//	@Failure	404	{object}	httpx.Problem
//	@Router		/content/bots/{id} [get]
func (h *Handler) bots(w http.ResponseWriter, r *http.Request) {
	data := bots.RosterJSON()
	if pkgcontent.ID(data) != chi.URLParam(r, "id") {
		notFound(w, r)
		return
	}
	serveFile(w, "application/json", data)
}

func serveFile(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", fileCacheControl)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	httpx.WriteProblem(w, r, http.StatusNotFound, "content_not_found", "no content with this id, fetch the manifest again", nil)
}
