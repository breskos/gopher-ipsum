package ipsum

import (
	"errors"
	"fmt"
)

// Sentinel errors. Every [*Error] wraps exactly one of them.
var (
	// ErrSyntax reports a malformed formula.
	ErrSyntax = errors.New("syntax error")
	// ErrUnknownFunction reports a call to a function that is not registered.
	ErrUnknownFunction = errors.New("unknown function")
	// ErrUnknownVariable reports a variable that has no value.
	ErrUnknownVariable = errors.New("unknown variable")
	// ErrDivisionByZero reports a division whose divisor is zero.
	ErrDivisionByZero = errors.New("division by zero")
	// ErrMath reports a result that is not a finite number, such as
	// sqrt(-1), ln(0) or an overflow.
	ErrMath = errors.New("math error")
	// ErrInvalidArgument reports an invalid argument passed to the API,
	// such as an invalid function name or a sample step of zero.
	ErrInvalidArgument = errors.New("invalid argument")
)

// Error describes a failure while parsing or evaluating a formula.
type Error struct {
	// Kind is one of the sentinel errors of this package.
	Kind error
	// Pos is the 1-based column (in runes) in the formula the error refers
	// to, or 0 if the error is not tied to a position.
	Pos int
	// Msg is a human-readable description.
	Msg string
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.Pos > 0 {
		return fmt.Sprintf("ipsum: %v at column %d: %s", e.Kind, e.Pos, e.Msg)
	}
	return fmt.Sprintf("ipsum: %v: %s", e.Kind, e.Msg)
}

// Unwrap returns Kind so that errors.Is works with the sentinel errors.
func (e *Error) Unwrap() error { return e.Kind }

func newError(kind error, pos int, format string, args ...any) *Error {
	return &Error{Kind: kind, Pos: pos, Msg: fmt.Sprintf(format, args...)}
}
