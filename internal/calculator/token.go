package calculator

type TokenType int

const (
	TokenNumber TokenType = iota
	TokenOperator
)

type Operator struct {
	Op    rune
	Unary bool
}

type Token struct {
	Type  TokenType
	Value float64
	Op    Operator
}
