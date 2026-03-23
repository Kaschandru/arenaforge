package validator

import "github.com/go-playground/validator/v10"

var validate = validator.New()

// Validate validates a struct and returns the first error as a human-readable string.
func Validate(s any) error {
	return validate.Struct(s)
}
