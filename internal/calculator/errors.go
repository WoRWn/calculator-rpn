package calculator

import (
	"errors"
	"fmt"
)

var (
	ErrEmptyExpression    = errors.New("empty expression")
	ErrUnclosedParen      = errors.New("unclosed paren")
	ErrUnmatchedParen     = errors.New("unmatched paren")
	ErrUnexpectedChar     = errors.New("unexpected character")
	ErrUnexpectedOperator = errors.New("unexpected operator")
	ErrUnexpectedRParen   = errors.New("unexpected ')'")
	ErrMissingOperator    = errors.New("missing operator")
	ErrEndsWithOperator   = errors.New("expression ends with operator")
	ErrInvalidNumber      = errors.New("invalid number")
	ErrDivisionByZero     = errors.New("division by zero")
	ErrNotEnoughOperands  = errors.New("not enough operands")
	ErrMissingOperand     = errors.New("missing operand")
	ErrUnknownOperator    = errors.New("unknown operator")
	ErrUnknownTokenType   = errors.New("unknown token type")
	ErrInvalidExpression  = errors.New("invalid expression")
)

func wrapError(errKind error, format string, args ...any) error {
	return fmt.Errorf("%w: %s", errKind, fmt.Sprintf(format, args...))
}
