package calculator

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCalculateSuccess(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected float64
	}{
		{
			name:     "addition",
			input:    "2 + 3",
			expected: 5,
		},
		{
			name:     "subtraction",
			input:    "5 - 3",
			expected: 2,
		},
		{
			name:     "multiplication",
			input:    "2 * 3",
			expected: 6,
		},
		{
			name:     "division",
			input:    "10 / 2",
			expected: 5,
		},
		{
			name:     "fractional division",
			input:    "5 / 2",
			expected: 2.5,
		},
		{
			name:     "operator precedence",
			input:    "2 + 3 * 4",
			expected: 14,
		},
		{
			name:     "operator precedence with division",
			input:    "10 - 6 / 2",
			expected: 7,
		},
		{
			name:     "parentheses",
			input:    "(2 + 3) * 4",
			expected: 20,
		},
		{
			name:     "parentheses change precedence",
			input:    "2 * (3 + 4)",
			expected: 14,
		},
		{
			name:     "nested parentheses",
			input:    "2 * (3 + (4 * 5))",
			expected: 46,
		},
		{
			name:     "unary minus",
			input:    "-5",
			expected: -5,
		},
		{
			name:     "unary minus after multiplication",
			input:    "2 * -3",
			expected: -6,
		},
		{
			name:     "unary minus after addition",
			input:    "2 + -3",
			expected: -1,
		},
		{
			name:     "unary minus before parentheses",
			input:    "-(2 + 3)",
			expected: -5,
		},
		{
			name:     "unary minus with multiplication",
			input:    "-2 * 3",
			expected: -6,
		},
		{
			name:     "unary minus with division",
			input:    "-6 / 2",
			expected: -3,
		},
		{
			name:     "multiple unary minus",
			input:    "--5",
			expected: 5,
		},
		{
			name:     "decimal numbers",
			input:    "2.5 + 1.5",
			expected: 4,
		},
		{
			name:     "decimal multiplication",
			input:    "2.5 * 2",
			expected: 5,
		},
		{
			name:     "fractional result",
			input:    "1 / 3",
			expected: 1.0 / 3.0,
		},
		{
			name:     "spaces",
			input:    "  2 + 3 * 4  ",
			expected: 14,
		},
		{
			name:     "expression without spaces",
			input:    "2+3*4",
			expected: 14,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Calculate(tc.input)

			require.NoError(t, err)
			require.InDelta(t, tc.expected, result, 1e-9)
		})
	}
}

func TestCalculateErrors(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{
			name:  "empty expression",
			input: "",
		},
		{
			name:  "only spaces",
			input: "   ",
		},
		{
			name:  "division by zero",
			input: "10 / 0",
		},
		{
			name:  "division by zero in expression",
			input: "2 + 10 / 0",
		},
		{
			name:  "unclosed parenthesis",
			input: "(2 + 3",
		},
		{
			name:  "unexpected closing parenthesis",
			input: "2 + 3)",
		},
		{
			name:  "extra closing parenthesis",
			input: "(2 + 3))",
		},
		{
			name:  "empty parentheses",
			input: "()",
		},
		{
			name:  "operator at the end",
			input: "2 +",
		},
		{
			name:  "operator at the beginning",
			input: "* 2",
		},
		{
			name:  "two binary operators",
			input: "2 + * 3",
		},
		{
			name:  "unexpected character",
			input: "2 + a",
		},
		{
			name:  "unexpected character in expression",
			input: "2 & 3",
		},
		{
			name:  "invalid number",
			input: "1.2.3",
		},
		{
			name:  "only decimal point",
			input: ".",
		},
		{
			name:  "missing operator before parenthesis",
			input: "2(3 + 4)",
		},
		{
			name:  "missing operator after parenthesis",
			input: "(2 + 3)4",
		},
		{
			name:  "operator before closing parenthesis",
			input: "(2 + 3*)",
		},
		{
			name:  "operator after opening parenthesis",
			input: "(+2)",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Calculate(tc.input)

			require.Error(t, err)
		})
	}
}
