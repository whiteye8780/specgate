package cli

import (
	"errors"
	"fmt"
)

// Sentinel error kinds for classifying CLI failures with errors.Is.
var (
	ErrKindConfig     = errors.New("config error")
	ErrKindValidation = errors.New("validation error")
	ErrKindIO         = errors.New("io error")
)

// KindError wraps an underlying error with a classification sentinel error.
type KindError struct {
	Kind error
	Err  error
}

func (e *KindError) Error() string {
	if e.Err == nil {
		return e.Kind.Error()
	}
	return e.Err.Error()
}

func (e *KindError) Unwrap() []error {
	return []error{e.Kind, e.Err}
}

func wrapError(kind, err error) error {
	if err == nil {
		return nil
	}
	return &KindError{Kind: kind, Err: err}
}

func validationErrorf(format string, args ...any) error {
	return wrapError(ErrKindValidation, fmt.Errorf(format, args...))
}
