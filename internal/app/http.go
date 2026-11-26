package app

import (
	"errors"

	"github.com/SoWieMarkus/gokit/apperr"
	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/pkg/rules"
)

// pkg/rules is shared with the mobile app and does not know gokit, so its
// placement errors are mapped here: a move that breaks the rules is a 422
// whose code is the placement code of pkg/rules.
func init() {
	httpx.MapError(func(err error) *apperr.Error {
		var invalid *rules.InvalidMove
		if errors.As(err, &invalid) {
			return apperr.Unprocessable(invalid.Code, invalid.Error())
		}
		return nil
	})
}
