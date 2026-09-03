package domain

import "errors"

var (
	ErrTargetNotFound = errors.New("target not found")
	ErrInvalidURL     = errors.New("invalid URL")
	ErrInvalidName    = errors.New("invalid name")
)
