package push

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrNotSupported        = apperr.New(apperr.KindConflict, "push_not_supported", "this server does not send notifications to this kind of device")
	ErrInvalidSubscription = apperr.New(apperr.KindInvalid, "invalid_push_subscription", "the push subscription is not valid")
	ErrInvalidTimeZone     = apperr.New(apperr.KindInvalid, "invalid_time_zone", "the time zone must be an IANA name like Europe/Berlin")
	ErrInvalidTime         = apperr.New(apperr.KindInvalid, "invalid_time", "the time must be HH:MM")
)
