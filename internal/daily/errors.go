package daily

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrNotFound     = apperr.New(apperr.KindNotFound, "daily_not_found", "there is no daily challenge for this day")
	ErrInvalidDate  = apperr.New(apperr.KindInvalid, "invalid_date", "the date must be YYYY-MM-DD")
	ErrInvalidMonth = apperr.New(apperr.KindInvalid, "invalid_month", "the month must be YYYY-MM")
	ErrClosed       = apperr.New(apperr.KindConflict, "daily_closed", "the daily challenge of this day is over")
	ErrNotRevealed  = apperr.New(apperr.KindForbidden, "daily_not_revealed", "results are revealed the day after")
)
