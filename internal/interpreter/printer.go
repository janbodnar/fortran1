package interpreter

import (
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"

	"fortran1/internal/syntax"
)

func printNumber(field *syntax.Field, scale int, value float64) (string, error) {
	var text string
	switch field.Kind {
	case 'I':
		text = strconv.FormatInt(int64(value), 10)
	case 'F':
		if value != 0 && scale > field.Width+40 {
			return "", fmt.Errorf("value %g does not fit F%d.%d", value, field.Width, field.Decimals)
		}
		number := new(big.Rat).SetFloat64(value)
		scaleDecimal(number, max(scale, -50))
		text = fixedDecimal(number, field.Decimals)
	case 'E':
		var err error
		text, err = exponentialDecimal(field, scale, value)
		if err != nil {
			return "", err
		}
	}
	if len(text) > field.Width {
		if field.Kind == 'I' {
			return "", fmt.Errorf("value %d does not fit I%d", int64(value), field.Width)
		}
		return "", fmt.Errorf("value %g does not fit %c%d.%d", value, field.Kind, field.Width, field.Decimals)
	}
	return strings.Repeat(" ", field.Width-len(text)) + text, nil
}

func exponentialDecimal(field *syntax.Field, scale int, value float64) (string, error) {
	if scale < 0 {
		return "", fmt.Errorf("E FORMAT requires a nonnegative scale")
	}
	number := new(big.Rat).SetFloat64(value)
	exponent := 0
	if value != 0 {
		exponent = int(math.Floor(math.Log10(math.Abs(value)))) + 1
		// Verify the decade exactly in case the logarithm straddled a power of ten.
		magnitude := new(big.Rat).Abs(number)
		scaleDecimal(magnitude, -exponent)
		switch {
		case magnitude.Cmp(big.NewRat(1, 1)) >= 0:
			exponent++
		case magnitude.Cmp(big.NewRat(1, 10)) < 0:
			exponent--
		}
		exponent -= scale
	}
	if exponent < -100 || exponent > 99 {
		return "", fmt.Errorf("E FORMAT exponent does not fit two digits")
	}
	scaleDecimal(number, -exponent)
	text := fixedDecimal(number, field.Decimals)
	integer := strings.TrimLeft(strings.SplitN(text, ".", 2)[0], "-0")
	// Rounding an all-nines mantissa can advance to the next decade.
	if value != 0 && scale+field.Decimals > 0 && len(integer) > scale {
		exponent++
		scaleDecimal(number, -1)
		text = fixedDecimal(number, field.Decimals)
	}
	sign := " "
	if exponent < 0 {
		sign, exponent = "-", -exponent
	}
	if exponent > 99 {
		return "", fmt.Errorf("E FORMAT exponent does not fit two digits")
	}
	return fmt.Sprintf("%sE%s%02d", text, sign, exponent), nil
}

func fixedDecimal(number *big.Rat, decimals int) string {
	text := number.FloatString(decimals)
	if decimals == 0 {
		text += "."
	}
	return text
}

func scaleDecimal(number *big.Rat, scale int) {
	if scale == 0 || number.Sign() == 0 {
		return
	}
	power := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(scale, -scale))), nil)
	factor := new(big.Rat).SetInt(power)
	if scale < 0 {
		number.Quo(number, factor)
	} else {
		number.Mul(number, factor)
	}
}

func writeRecord(printer io.Writer, record string) error {
	line := record + "\n"
	n, err := io.WriteString(printer, line)
	if err == nil && n != len(line) {
		return io.ErrShortWrite
	}
	return err
}
