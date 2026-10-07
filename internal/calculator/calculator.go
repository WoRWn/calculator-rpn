package calculator

func Calculate(expression string) (float64, error) {
	rpn, err := toRPN(expression)
	if err != nil {
		return 0, err
	}

	return evaluateRPN(rpn)
}
