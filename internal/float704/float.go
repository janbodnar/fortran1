// Package float704 defines the interpreter's source-level floating-point model.
package float704

import (
	"errors"
	"math"
	"math/big"
	"strconv"
	"strings"
)

const (
	precision   = 27
	minExponent = -128
	maxExponent = 127
)

// The failures that set a trigger of the 704.
var (
	ErrOverflow  = errors.New("floating-point overflow")
	ErrUnderflow = errors.New("floating-point underflow")
	ErrDivide    = errors.New("floating-point division by zero")
)

// ParseDecimal rounds the exact decimal value directly to the target precision.
// The source parser has already validated the decimal grammar.
func ParseDecimal(text string) (float64, error) {
	mantissa, exponent, hasExponent := strings.Cut(text, "E")
	if strings.Trim(mantissa, "+-0.") == "" {
		return 0, nil
	}
	if hasExponent {
		// Avoid scaling a rational by an arbitrarily large power of ten.
		// The mantissa's length bounds the shift that its digits can offset.
		power, err := strconv.Atoi(exponent)
		limit := len(mantissa) + 50
		switch {
		case err != nil && strings.HasPrefix(exponent, "-"), power < -limit:
			return 0, ErrUnderflow
		case err != nil, power > limit:
			return 0, ErrOverflow
		}
	}
	var exact big.Rat
	if _, ok := exact.SetString(text); !ok {
		return 0, errors.New("invalid floating-point decimal")
	}
	return checked(word().SetRat(&exact))
}

func word() *big.Float {
	return new(big.Float).SetPrec(precision).SetMode(big.ToNearestEven)
}

// The checked values fit exactly in a Go float64. The big.Float operations
// round to the target precision before that exact representation is stored.
func checked(value *big.Float) (float64, error) {
	if value.Sign() == 0 {
		return 0, nil
	}
	exp := value.MantExp(nil)
	switch {
	case value.IsInf(), exp > maxExponent:
		return 0, ErrOverflow
	case exp < minExponent:
		return 0, ErrUnderflow
	}
	result, _ := value.Float64()
	return result, nil
}

func Binary(operator byte, left, right float64) (float64, error) {
	a, b := word().SetFloat64(left), word().SetFloat64(right)
	result := word()
	switch operator {
	case '+':
		result.Add(a, b)
	case '-':
		result.Sub(a, b)
	case '*':
		result.Mul(a, b)
	case '/':
		if right == 0 {
			return 0, ErrDivide
		}
		result.Quo(a, b)
	default:
		panic("invalid floating-point operator")
	}
	return checked(result)
}

func IntegerPower(base float64, exponent int64, smallLiteral bool) (float64, error) {
	if base == 0 {
		return 0, nil
	}
	factor := word().SetFloat64(base)
	if smallLiteral {
		result := word().Set(factor)
		for i := int64(1); i < exponent; i++ {
			result.Mul(result, factor)
		}
		return checked(result)
	}

	one := word().SetInt64(1)
	result := word().Set(one)
	for n := exponent; n != 0; {
		if n%2 != 0 {
			result.Mul(result, factor)
		}
		n /= 2
		if n != 0 {
			factor.Mul(factor, factor)
		}
	}
	if exponent < 0 {
		result.Quo(one, result)
	}
	return checked(result)
}

func RealPower(base, exponent float64) (float64, error) {
	if base == 0 {
		return 0, nil
	}
	// Addendum XII specifies the magnitude of the base for floating exponents.
	result := math.Pow(math.Abs(base), exponent)
	if result == 0 {
		// The host can underflow before we apply the narrower 704 range.
		return 0, ErrUnderflow
	}
	return checked(word().SetFloat64(result))
}

// Remainder evaluates a remainder with a quotient truncated toward zero.
func Remainder(dividend, divisor float64) (float64, error) {
	if divisor == 0 {
		return 0, ErrDivide
	}
	return checked(word().SetFloat64(math.Mod(dividend, divisor)))
}

func SquareRoot(value float64) (float64, error) {
	if value < 0 {
		return 0, errors.New("square root of a negative value")
	}
	return checked(word().Sqrt(word().SetFloat64(value)))
}
