package skin

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrUnknown = apperr.New(apperr.KindInvalid, "unknown_skin", "this skin does not exist")
	ErrLocked  = apperr.New(apperr.KindForbidden, "skin_locked", "you have not unlocked this skin yet")
)
