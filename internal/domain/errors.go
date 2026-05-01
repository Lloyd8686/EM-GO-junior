package domain

import "errors"

var (
	ErrNotFound   = errors.New("subscription not found")
	ErrValidation = errors.New("validation error")
)
