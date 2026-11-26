package level

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrNotFound = apperr.New(apperr.KindNotFound, "level_not_found", "level does not exist")
)
