package errs

import "errors"

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid request")
var ErrUnauthorized = errors.New("unauthorized")
var ErrConflict = errors.New("conflict")
var ErrCategoryInUse = errors.New("category in use")
var ErrAllergenInUse = errors.New("allergen in use")
var ErrIngredientInUse = errors.New("ingredient in use")
