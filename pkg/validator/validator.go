package validator

import (
	"unicode"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New(validator.WithRequiredStructEnabled())

func init() {
	_ = Validate.RegisterValidation("username", validateUsername)
	_ = Validate.RegisterValidation("password", validatePassword)
	_ = Validate.RegisterValidation("phone", validatePhone)
	_ = Validate.RegisterValidation("strong_password", validateStrongPassword)
}

func validateUsername(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	n := utf8.RuneCountInString(val)

	if n < 3 || n > 255 {
		return false
	}

	for _, r := range val {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '-' {
			return false
		}
	}

	return true
}

func validatePhone(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	if len(val) != 10 {
		return false
	}

	if val[0] != '0' {
		return false
	}

	for _, r := range val {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	return true
}

func validatePassword(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	n := utf8.RuneCountInString(val)

	if n < 8 || n > 255 {
		return false
	}

	var hasUpper, hasLower, hasDigit bool
	for _, s := range val {
		if s > unicode.MaxASCII {
			return false
		}

		switch {
		case unicode.IsUpper(s):
			hasUpper = true
		case unicode.IsLower(s):
			hasLower = true
		case unicode.IsDigit(s):
			hasDigit = true
		default:
			return false
		}
	}

	return hasUpper && hasLower && hasDigit
}

func validateStrongPassword(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	n := utf8.RuneCountInString(val)

	if n < 8 || n > 255 {
		return false
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, s := range val {
		if s > unicode.MaxASCII {
			return false
		}

		switch {
		case unicode.IsUpper(s):
			hasUpper = true
		case unicode.IsLower(s):
			hasLower = true
		case unicode.IsDigit(s):
			hasDigit = true
		case unicode.IsPunct(s) || unicode.IsSymbol(s):
			hasSpecial = true
		default:
			return false
		}
	}

	return hasUpper && hasLower && hasDigit && hasSpecial
}
