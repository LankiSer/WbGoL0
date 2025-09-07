package errors

import "errors"

var (
	ErrNotFound   = errors.New("not found")
	ErrBadRequest = errors.New("bad request")
	ErrEmptyID    = errors.New("empty id")
)

func Is(err, target error) bool { return errors.Is(err, target) }
