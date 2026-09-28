package calculator

import (
	"fmt"
	"strconv"
	"unicode"
)

func operatorPriority(op Operator) int {
	if op.Unary {
		return 3
	}

	switch op.Op {
	case '+', '-':
		return 1
	case '*', '/':
		return 2
	default:
		return 0
	}
}

func isOperator(ch rune) bool {
	switch ch {
	case '+', '-', '*', '/':
		return true
	default:
		return false
	}
}

func parseNumber(input []rune, pos int) (float64, int, error) {
	start := pos
	dotCount := 0

	for pos < len(input) {
		ch := input[pos]

		if ch >= '0' && ch <= '9' {
			pos++
			continue
		}

		if ch == '.' {
			dotCount++

			if dotCount > 1 {
				return 0, pos, fmt.Errorf("invalid number")
			}

			pos++
			continue
		}

		break
	}

	numberString := string(input[start:pos])

	if numberString == "." {
		return 0, pos, fmt.Errorf("invalid number")
	}

	value, err := strconv.ParseFloat(numberString, 64)
	if err != nil {
		return 0, pos, fmt.Errorf(
			"invalid number %q: %w",
			numberString,
			err,
		)
	}

	return value, pos, nil
}

func pushOperator(output *[]Token, operators *Stack[Operator], current Operator) {
	for !operators.Empty() {
		top := operators.Top()

		if top.Op == '(' {
			break
		}

		topPriority := operatorPriority(top)
		currentPriority := operatorPriority(current)

		if current.Unary {
			if topPriority <= currentPriority {
				break
			}
		} else {
			if topPriority < currentPriority {
				break
			}
		}

		*output = append(*output, Token{
			Type: TokenOperator,
			Op:   operators.Pop(),
		})
	}

	operators.Push(current)
}

func closeParen(output *[]Token, operators *Stack[Operator]) error {
	for !operators.Empty() {
		op := operators.Pop()

		if op.Op == '(' {
			return nil
		}

		*output = append(*output, Token{
			Type: TokenOperator,
			Op:   op,
		})
	}

	return fmt.Errorf("unmatched ')'")
}

func flushOperators(output *[]Token, operators *Stack[Operator]) error {
	for !operators.Empty() {
		op := operators.Pop()

		if op.Op == '(' {
			return fmt.Errorf("unclosed '('")
		}

		*output = append(*output, Token{
			Type: TokenOperator,
			Op:   op,
		})
	}

	return nil
}

func toRPN(expression string) ([]Token, error) {
	var output []Token
	var operators Stack[Operator]

	input := []rune(expression)

	expectOperand := true

	for pos := 0; pos < len(input); {
		ch := input[pos]

		if unicode.IsSpace(ch) {
			pos++
			continue
		}

		if unicode.IsDigit(ch) || ch == '.' {
			value, nextPos, err := parseNumber(input, pos)
			if err != nil {
				return nil, err
			}

			output = append(output, Token{
				Type:  TokenNumber,
				Value: value,
			})

			pos = nextPos
			expectOperand = false
			continue
		}

		if ch == '(' {
			if !expectOperand {
				return nil, fmt.Errorf("missing operator before '('")
			}

			operators.Push(Operator{
				Op: '(',
			})

			pos++
			expectOperand = true
			continue
		}

		if ch == ')' {
			if expectOperand {
				return nil, fmt.Errorf("unexpected ')'")
			}

			if err := closeParen(&output, &operators); err != nil {
				return nil, err
			}

			pos++
			expectOperand = false
			continue
		}

		if isOperator(ch) {
			unary := ch == '-' && expectOperand

			if expectOperand && !unary {
				return nil, fmt.Errorf("unexpected operator %q", ch)
			}

			pushOperator(&output, &operators,
				Operator{
					Op:    ch,
					Unary: unary,
				},
			)

			pos++
			expectOperand = true
			continue
		}

		return nil, fmt.Errorf(
			"unexpected character %q",
			ch,
		)
	}

	if err := flushOperators(&output, &operators); err != nil {
		return nil, err
	}

	if len(output) == 0 {
		return nil, fmt.Errorf("empty expression")
	}

	if expectOperand {
		return nil, fmt.Errorf(
			"expression ends with operator",
		)
	}

	return output, nil
}
