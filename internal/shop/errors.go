package shop

import "github.com/SoWieMarkus/gokit/apperr"

// Errors returned by this package. The HTTP layer maps their Kind to a
// status code, the Code strings are part of the API.
var (
	ErrUnknownItem       = apperr.New(apperr.KindNotFound, "unknown_item", "this item is not for sale")
	ErrAlreadyOwned      = apperr.New(apperr.KindConflict, "already_owned", "you own this item already")
	ErrInsufficientCoins = apperr.New(apperr.KindUnprocessable, "insufficient_coins", "you do not have enough coins for this item")
)
