package domain

import "errors"

// ErrNotFound is returned by driven adapters when a requested entity does
// not exist. Driving adapters map it to their own transport error.
var ErrNotFound = errors.New("not found")

// ValidationError marks an error caused by invalid input.
type ValidationError struct {
	Message string
}

func NewValidationError(message string) *ValidationError {
	return &ValidationError{Message: message}
}

func (e *ValidationError) Error() string {
	return e.Message
}

// IsValidationError reports whether err (or any error it wraps) is a
// ValidationError.
func IsValidationError(err error) bool {
	var target *ValidationError
	return errors.As(err, &target)
}
