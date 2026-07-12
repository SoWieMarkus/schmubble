package httpx

import (
	"net/http"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())

// BindJSON decodes the request body into v and validates it using struct tags.
// On failure it writes an appropriate error response and returns false.
func BindJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := Decode(r, v); err != nil {
		Error(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	if err := validate.Struct(v); err != nil {
		Error(w, http.StatusBadRequest, "validation failed: "+err.Error())
		return false
	}
	return true
}
