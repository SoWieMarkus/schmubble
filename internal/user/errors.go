package user

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrNotFound      = apperr.New(apperr.KindNotFound, "user_not_found", "user does not exist")
	ErrUnknownAvatar = apperr.New(apperr.KindInvalid, "unknown_avatar", "this avatar does not exist")
	ErrAvatarLocked  = apperr.New(apperr.KindForbidden, "avatar_locked", "you have not unlocked this avatar yet")
)
