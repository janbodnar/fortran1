package interpreter

import (
	"fmt"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

const fixedModulus = 32768

func fixedBinary(expr syntax.Binary, left, right int64) (int64, error) {
	var result int64
	switch expr.Operator {
	case '+':
		result = left + right
	case '-':
		result = left - right
	case '*':
		result = left * right
	case '/':
		if right == 0 {
			return 0, &source.Diagnostic{
				Position: expr.Position, Kind: source.RuntimeFailure, Message: "division by zero",
			}
		}
		result = left / right
	default:
		return 0, fmt.Errorf("unrecognized operator %q", expr.Operator)
	}
	// Go's remainder retains the dividend's sign and uses a single zero.
	return result % fixedModulus, nil
}

func fixedPower(base, exponent int64) int64 {
	if base == 0 {
		return 0
	}
	if exponent < 0 {
		switch {
		case base < -1 || base > 1:
			return 0
		case exponent%2 != 0:
			return base
		default:
			return 1
		}
	}
	result := int64(1)
	for exponent != 0 {
		if exponent%2 != 0 {
			result = result * base % fixedModulus
		}
		base = base * base % fixedModulus
		exponent /= 2
	}
	return result
}
