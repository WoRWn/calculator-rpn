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

func errUnexpectedChar(ch rune) error {
	return fmt.Errorf("%w %q", ErrUnexpectedChar, ch)
}

func errUnexpectedOperator(ch rune) error {
	return fmt.Errorf("%w %q", ErrUnexpectedOperator, ch)
}

func errInvalidNumber(s string) error {
	return fmt.Errorf("%w %q", ErrInvalidNumber, s)
}

func errInvalidNumberCause(s string, err error) error {
	return fmt.Errorf("%w %q: %v", ErrInvalidNumber, s, err)
}

func errUnknownOperator(op rune) error {
	return fmt.Errorf("%w %q", ErrUnknownOperator, op)
}

func errUnknownUnaryOperator(op rune) error {
	return fmt.Errorf("%w: unary %q", ErrUnknownOperator, op)
}

func errMissingUnaryOperand(op rune) error {
	return fmt.Errorf("%w: unary %q", ErrMissingOperand, op)
}

func errNotEnoughOperands(op rune) error {
	return fmt.Errorf("%w: %q", ErrNotEnoughOperands, op)
}

func errUnknownTokenType(t TokenType) error {
	return fmt.Errorf("%w: %v", ErrUnknownTokenType, t)
}
