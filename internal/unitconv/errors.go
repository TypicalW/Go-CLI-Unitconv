package unitconv

import "errors"

var (
	ErrUnknownUnit       = errors.New("unsupported unit")
	ErrIncompatibleUnits = errors.New("cannot convert between incompatible unit categories")
	ErrInvalidValue      = errors.New("Invalid Numerical Value")
)
