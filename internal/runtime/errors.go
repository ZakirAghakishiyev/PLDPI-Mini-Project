package runtime

import "errors"

var (
	// ErrUndeclaredVariable indicates that a variable has no visible binding.
	ErrUndeclaredVariable = errors.New("undeclared variable")
	// ErrDuplicateDeclaration indicates a duplicate name in the current scope.
	ErrDuplicateDeclaration = errors.New("duplicate variable declaration")
	// ErrInputExhausted indicates that no unread input values remain.
	ErrInputExhausted = errors.New("input exhausted")
	// ErrIntegerOverflow indicates an arithmetic result outside the Int64 range.
	ErrIntegerOverflow = errors.New("integer overflow")
	// ErrDivisionByZero indicates an attempt to divide by zero.
	ErrDivisionByZero = errors.New("division by zero")
	// ErrNegativeExponent indicates an exponent less than zero.
	ErrNegativeExponent = errors.New("negative exponent")
	// ErrInvalidScope indicates an illegal environment-stack operation.
	ErrInvalidScope = errors.New("invalid scope operation")
)
