package errs

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid request")
var ErrUnauthorized = errors.New("unauthorized")
