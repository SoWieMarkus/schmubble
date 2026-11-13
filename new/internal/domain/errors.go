// Package domain holds transport independent business errors.
//
// Services return these errors and the HTTP layer translates their Kind into
// a status code, so no service ever has to know about HTTP. The Code is
// stable and machine readable: the website translates it into the user's
// language.
package domain

import "fmt"

// Kind classifies an error for the transport layer.
type Kind int

const (
	KindInvalid Kind = iota + 1
	KindNotFound
	KindConflict
	KindUnprocessable
	KindUnauthenticated
	KindForbidden
	KindTooManyRequests
)

// Error is a business rule violation with a stable machine readable code.
type Error struct {
	Kind    Kind
	Code    string
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Invalid creates a validation error for input that breaks a business rule.
func Invalid(code, message string) *Error {
	return &Error{Kind: KindInvalid, Code: code, Message: message}
}

// Unprocessable creates an error for well formed input the server cannot act on.
func Unprocessable(code, message string) *Error {
	return &Error{Kind: KindUnprocessable, Code: code, Message: message}
}

// Auth and accounts.
var (
	ErrUnauthenticated     = &Error{Kind: KindUnauthenticated, Code: "unauthenticated", Message: "you need to log in first"}
	ErrInvalidCredentials  = &Error{Kind: KindUnauthenticated, Code: "invalid_credentials", Message: "username or password is wrong"}
	ErrWrongPassword       = &Error{Kind: KindForbidden, Code: "wrong_password", Message: "the password is wrong"}
	ErrRegistrationClosed  = &Error{Kind: KindForbidden, Code: "registration_closed", Message: "registration is disabled on this server"}
	ErrCrossOrigin         = &Error{Kind: KindForbidden, Code: "cross_origin", Message: "cross origin requests are not allowed"}
	ErrUsernameTaken       = &Error{Kind: KindConflict, Code: "username_taken", Message: "this username is already taken"}
	ErrSessionNotFound     = &Error{Kind: KindNotFound, Code: "session_not_found", Message: "session does not exist"}
	ErrUserNotFound        = &Error{Kind: KindNotFound, Code: "user_not_found", Message: "user does not exist"}
	ErrUnknownAvatar       = &Error{Kind: KindInvalid, Code: "unknown_avatar", Message: "this avatar does not exist"}
	ErrTooManyLoginAttempt = &Error{Kind: KindTooManyRequests, Code: "too_many_attempts", Message: "too many attempts, try again in a minute"}
)

// Friends.
var (
	ErrFriendSelf           = &Error{Kind: KindInvalid, Code: "friend_self", Message: "you cannot befriend yourself"}
	ErrAlreadyFriends       = &Error{Kind: KindConflict, Code: "already_friends", Message: "you are already friends"}
	ErrFriendRequestExists  = &Error{Kind: KindConflict, Code: "friend_request_exists", Message: "you already sent a friend request to this user"}
	ErrFriendRequestMissing = &Error{Kind: KindNotFound, Code: "friend_request_not_found", Message: "there is no open friend request from this user"}
	ErrFriendshipNotFound   = &Error{Kind: KindNotFound, Code: "friendship_not_found", Message: "there is no friendship or request with this user"}
)

// Languages.
var (
	ErrLanguageNotFound = &Error{Kind: KindNotFound, Code: "language_not_found", Message: "this language is not supported"}
)
