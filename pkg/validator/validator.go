// Package validator provides struct validation using go-playground/validator/v10 with human-readable error formatting.
package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// validate is the single shared validator instance.
var validate = validator.New()

// ValidationError represents validation failures mapped by field name.
type ValidationError struct {
	Errors map[string]string `json:"errors"`
}

func (v *ValidationError) Error() string {
	var msgs []string
	for field, msg := range v.Errors {
		msgs = append(msgs, fmt.Sprintf("%s: %s", field, msg))
	}
	return strings.Join(msgs, "; ")
}

// ValidateStruct checks any struct using its `validate:"..."` tags.
// Returns nil if valid, or a structured *ValidationError containing human-friendly field messages.
func ValidateStruct(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return err
	}

	fieldErrors := make(map[string]string)
	for _, fe := range validationErrors {
		field := fe.Field()
		tag := fe.Tag()
		param := fe.Param()

		var message string
		switch tag {
		case "required":
			message = fmt.Sprintf("%s is required", field)
		case "email":
			message = fmt.Sprintf("%s must be a valid email address", field)
		case "min":
			message = fmt.Sprintf("%s must be at least %s characters", field, param)
		case "max":
			message = fmt.Sprintf("%s cannot exceed %s characters", field, param)
		case "oneof":
			message = fmt.Sprintf("%s must be one of [%s]", field, param)
		default:
			message = fmt.Sprintf("%s failed validation on '%s'", field, tag)
		}

		fieldErrors[strings.ToLower(field)] = message
	}

	return &ValidationError{Errors: fieldErrors}
}
