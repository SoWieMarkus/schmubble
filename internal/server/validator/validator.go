package validator

import (
	"net/http"
	"regexp"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
)

type BodyValidator struct {
	validator *validator.Validate
}

func NewBodyValidator() *BodyValidator {
	v := validator.New()
	err := v.RegisterValidation("password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()

		// Check minimum length
		if len(password) < 8 {
			return false
		}

		// Check for at least one lowercase letter
		if hasLower, err := regexp.MatchString(`[a-z]`, password); !hasLower || err != nil {
			return false
		}

		// Check for at least one uppercase letter
		if hasUpper, err := regexp.MatchString(`[A-Z]`, password); !hasUpper || err != nil {
			return false
		}

		// Check for at least one digit
		if hasDigit, err := regexp.MatchString(`\d`, password); !hasDigit || err != nil {
			return false
		}

		// Check for at least one special character
		if hasSpecial, err := regexp.MatchString(`[@$!%*?&#\.,]`, password); !hasSpecial || err != nil {
			return false
		}

		// Check that password only contains allowed characters
		if validChars, err := regexp.MatchString(`^[A-Za-z\d@$!%*?&#\.,]+$`, password); !validChars || err != nil {
			return false
		}
		return true
	})
	if err != nil {
		panic(err)
	}
	return &BodyValidator{
		validator: v,
	}
}

func (bv *BodyValidator) Validate(i any) error {
	if err := bv.validator.Struct(i); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	return nil
}
