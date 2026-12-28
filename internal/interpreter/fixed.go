package interpreter

import (
	"errors"
	"fmt"
)

const fixedModulus = 32768

var errFixedDivide = errors.New("division by zero")

func fixedBinary(operator byte, left, right int64) (int64, error) {
	var result int64
	switch operator {
	case '+':
		result = left + right
	case '-':
		result = left - right
	case '*':
		result = left * right
	case '/':
		if right == 0 {
			return 0, errFixedDivide
		}
		result = left / right
	default:
		return 0, fmt.Errorf("unrecognized operator %q", operator)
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
