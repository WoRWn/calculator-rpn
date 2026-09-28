package calculator

import "fmt"

func evaluateRPN(tokens []Token) (float64, error) {
	var values Stack[float64]

	for _, token := range tokens {
		switch token.Type {
		case TokenNumber:
			values.Push(token.Value)

		case TokenOperator:
			if token.Op.Unary {
				if err := evaluateUnary(&values, token.Op); err != nil {
					return 0, err
				}
			} else {
				if err := evaluateBinary(&values, token.Op); err != nil {
					return 0, err
				}
			}

		default:
			return 0, fmt.Errorf("%w: %v", ErrUnknownTokenType, token.Type)
		}
	}

	if values.Len() != 1 {
		return 0, ErrInvalidExpression
	}

	return values.Pop(), nil
}

func evaluateUnary(values *Stack[float64], op Operator) error {
	if values.Empty() {
		return fmt.Errorf("%w: unary %q", ErrMissingOperand, op.Op)
	}

	value := values.Pop()

	switch op.Op {
	case '-':
		values.Push(-value)
		return nil

	default:
		return fmt.Errorf("%w: unary %q", ErrUnknownOperator, op.Op)
	}
}

func evaluateBinary(values *Stack[float64], op Operator) error {
	if values.Len() < 2 {
		return fmt.Errorf("%w: %q", ErrNotEnoughOperands, op.Op)
	}

	right := values.Pop()
	left := values.Pop()

	var result float64

	switch op.Op {
	case '+':
		result = left + right

	case '-':
		result = left - right

	case '*':
		result = left * right

	case '/':
		if right == 0 {
			return ErrDivisionByZero
		}

		result = left / right

	default:
		return fmt.Errorf("%w: %q", ErrUnknownOperator, op.Op)
	}

	values.Push(result)

	return nil
}
