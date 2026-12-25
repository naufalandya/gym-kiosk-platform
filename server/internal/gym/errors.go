package gym

import "errors"

var (
	ErrUnauthenticated = errors.New("authentication required")
	ErrForbidden       = errors.New("action is outside actor scope")
	ErrNotFound        = errors.New("record not found")
	ErrConflict        = errors.New("record state conflict")
	ErrInvalidInput    = errors.New("invalid input")
)
