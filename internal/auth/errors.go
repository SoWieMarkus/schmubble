package auth

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrUnauthenticated            = apperr.New(apperr.KindUnauthenticated, "unauthenticated", "you need to log in first")
	ErrInvalidCredentials         = apperr.New(apperr.KindUnauthenticated, "invalid_credentials", "username or password is wrong")
	ErrWrongPassword              = apperr.New(apperr.KindForbidden, "wrong_password", "the password is wrong")
	ErrPasswordRegistrationClosed = apperr.New(apperr.KindForbidden, "password_registration_closed", "new accounts need the login provider on this server")
	ErrPasswordLoginClosed        = apperr.New(apperr.KindForbidden, "password_login_closed", "this server only allows logging in through the login provider")
	ErrUsernameTaken              = apperr.New(apperr.KindConflict, "username_taken", "this username is already taken")
	ErrSessionNotFound            = apperr.New(apperr.KindNotFound, "session_not_found", "session does not exist")
	ErrTooManyLoginAttempt        = apperr.New(apperr.KindTooManyRequests, "too_many_attempts", "too many attempts, try again in a minute")

	ErrSSODisabled      = apperr.New(apperr.KindNotFound, "sso_disabled", "this server has no login provider")
	ErrSSOUsernameTaken = apperr.New(apperr.KindConflict, "sso_username_taken", "an account with this username exists, log in with its password and link it")
	ErrSSOAlreadyLinked = apperr.New(apperr.KindConflict, "sso_already_linked", "this account or login is already linked")
	ErrPasswordRequired = apperr.New(apperr.KindConflict, "password_required", "set a password first, otherwise you could not log in anymore")
	ErrReauthRequired   = apperr.New(apperr.KindForbidden, "reauth_required", "log out and in again to confirm this")
	errInvalidChallenge = apperr.Invalid("invalid_challenge", "challenge must be a SHA-256 hash in base64url")
	ErrSSOCodeInvalid   = apperr.New(apperr.KindInvalid, "sso_code_invalid", "the login took too long or was started on another device")
)
