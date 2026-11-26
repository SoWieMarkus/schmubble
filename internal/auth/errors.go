package auth

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrUnauthenticated     = apperr.New(apperr.KindUnauthenticated, "unauthenticated", "you need to log in first")
	ErrInvalidCredentials  = apperr.New(apperr.KindUnauthenticated, "invalid_credentials", "username or password is wrong")
	ErrWrongPassword       = apperr.New(apperr.KindForbidden, "wrong_password", "the password is wrong")
	ErrRegistrationClosed  = apperr.New(apperr.KindForbidden, "registration_closed", "registration is disabled on this server")
	ErrUsernameTaken       = apperr.New(apperr.KindConflict, "username_taken", "this username is already taken")
	ErrSessionNotFound     = apperr.New(apperr.KindNotFound, "session_not_found", "session does not exist")
	ErrTooManyLoginAttempt = apperr.New(apperr.KindTooManyRequests, "too_many_attempts", "too many attempts, try again in a minute")
)
