package apperr

import (
	"errors"
	"fmt"
	"strconv"
)

// AppError carries a six digit code; the leading three digits are the HTTP status.
type AppError struct {
	Code   int
	Msg    string
	Origin error
}

func (e *AppError) Error() string {
	if e.Origin != nil {
		return fmt.Sprintf("%d %s: %v", e.Code, e.Msg, e.Origin)
	}
	return fmt.Sprintf("%d %s", e.Code, e.Msg)
}

func (e *AppError) Unwrap() error { return e.Origin }

// Status is the HTTP status taken from the leading three digits of the code.
func (e *AppError) Status() int {
	s := strconv.Itoa(e.Code)
	if len(s) < 3 {
		return 500
	}
	n, _ := strconv.Atoi(s[:3])
	return n
}

func NewError(code int, msg string, origin error) *AppError {
	return &AppError{Code: code, Msg: msg, Origin: origin}
}

const (
	CodeBadRequest   = 400001
	CodeUnauthorized = 401001
	CodeConsent      = 403001
	CodeNotFound     = 404001
	CodeTooLarge     = 413001
	CodeTooSoon      = 429001
	CodeRenderCap    = 429002
	CodeDailyCap     = 429003
	CodeInternal     = 500001
	CodeModelFailed  = 502001
	CodeRenderFailed = 502002
)

// As unwraps an error to an *AppError, or wraps it as CodeInternal.
func As(err error) *AppError {
	var a *AppError
	if errors.As(err, &a) {
		return a
	}
	return NewError(CodeInternal, "Something Went Wrong", err)
}
