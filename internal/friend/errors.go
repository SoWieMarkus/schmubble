package friend

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrSelf           = apperr.New(apperr.KindInvalid, "friend_self", "you cannot befriend yourself")
	ErrAlreadyFriends = apperr.New(apperr.KindConflict, "already_friends", "you are already friends")
	ErrRequestExists  = apperr.New(apperr.KindConflict, "friend_request_exists", "you already sent a friend request to this user")
	ErrRequestMissing = apperr.New(apperr.KindNotFound, "friend_request_not_found", "there is no open friend request from this user")
	ErrNotFound       = apperr.New(apperr.KindNotFound, "friendship_not_found", "there is no friendship or request with this user")
)
