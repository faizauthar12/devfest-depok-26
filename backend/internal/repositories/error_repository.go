package repositories

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrCap      = errors.New("render cap reached")
)
