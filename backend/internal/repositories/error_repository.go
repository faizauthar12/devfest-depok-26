package repositories

import "errors"

var (
	ErrNotFound = errors.New("not found")
	ErrCap      = errors.New("render cap reached")
	ErrDailyCap = errors.New("daily render cap reached")
)
