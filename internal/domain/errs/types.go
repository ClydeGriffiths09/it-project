package errs

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid request")
var ErrCategoryUsed = errors.New("category contains dishes")
var ErrCategoryName = errors.New("category name already exists")
var ErrConflict = errors.New("conflict")
var ErrUnauthorized = errors.New("unauthorized")
