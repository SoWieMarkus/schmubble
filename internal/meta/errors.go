package meta

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrLanguageNotFound = apperr.New(apperr.KindNotFound, "language_not_found", "this language is not supported")

	errBotNotFound    = apperr.New(apperr.KindNotFound, "bot_not_found", "this bot does not exist")
	errSkinNotFound   = apperr.New(apperr.KindNotFound, "skin_not_found", "this skin does not exist")
	errAvatarNotFound = apperr.New(apperr.KindNotFound, "avatar_not_found", "this avatar does not exist")
)
