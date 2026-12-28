package interpreter

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"fortran1/internal/float704"
	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

func (t *transfer) ensureCard() error {
	if t.inputReady {
		return nil
	}
	line, err := t.input.ReadSlice('\n')
	switch {
	case err == bufio.ErrBufferFull:
		return t.failure("data card %d exceeds 80 columns", t.card+1)
	case err == io.EOF && len(line) == 0:
		return t.failure("data EOF before card %d", t.card+1)
	case err != nil && err != io.EOF:
		return &source.Diagnostic{Position: t.at, Kind: source.HostIO, Message: "read data card", Cause: err}
	}
	t.card++
	card := string(line)
	if body, terminated := strings.CutSuffix(card, "\n"); terminated {
		card = strings.TrimSuffix(body, "\r")
	}
	if len(card) > 80 {
		return t.failure("data card %d exceeds 80 columns", t.card)
	}
	for i := 0; i < len(card); i++ {
		if card[i] < ' ' || card[i] > '~' {
			return t.failure("data card %d, column %d: expected printable ASCII", t.card, i+1)
		}
	}
	t.current = card
	t.inputReady = true
	return nil
}

func (t *transfer) inputField(width int) (string, error) {
	if t.column+width > 72 {
		return "", t.failure("input FORMAT exceeds 72 data columns")
	}
	if err := t.ensureCard(); err != nil {
		return "", err
	}
	start := min(t.column, len(t.current))
	t.column += width
	end := min(t.column, len(t.current))
	field := t.current[start:end]
	return field + strings.Repeat(" ", width-len(field)), nil
}

func (t *transfer) readNumber(field *syntax.Field, target *cell) error {
	column := t.column + 1
	raw, err := t.inputField(field.Width)
	if err != nil {
		return err
	}
	value, err := inputNumber(field, t.scale, raw)
	if err != nil {
		return t.failure("data card %d, column %d: %s (%c%d field %q)", t.card, column, err, field.Kind, field.Width, raw)
	}
	target.store(field.Mode(), value)
	return nil
}

func inputNumber(field *syntax.Field, scale int, raw string) (float64, error) {
	if field.Kind == 'E' && scale < 0 {
		return 0, fmt.Errorf("E FORMAT requires a nonnegative scale")
	}
	// Leading spaces can precede a sign. Other punched blanks are zeroes.
	text := strings.ReplaceAll(strings.TrimLeft(raw, " "), " ", "0")
	if text == "" {
		return 0, nil
	}
	sign, text := splitSign(text)
	if field.Kind == 'I' {
		var n int64
		if text == "" {
			return 0, fmt.Errorf("invalid decimal integer")
		}
		for i := range text {
			if text[i] < '0' || text[i] > '9' {
				return 0, fmt.Errorf("invalid decimal integer")
			}
			n = (n*10 + int64(text[i]-'0')) % fixedModulus
		}
		if sign == "-" {
			n = -n
		}
		return float64(n), nil
	}

	mantissa, exponent := text, -scale
	if field.Kind == 'E' {
		if i := strings.IndexAny(text, "E+-"); i >= 0 {
			mantissa, text = text[:i], text[i:]
			text = strings.TrimPrefix(text, "E")
			var err error
			exponent, err = inputExponent(text)
			if err != nil {
				return 0, err
			}
		}
	}
	digits := strings.Replace(mantissa, ".", "", 1)
	if digits == "" || strings.IndexFunc(digits, func(c rune) bool { return c < '0' || c > '9' }) >= 0 {
		return 0, fmt.Errorf("invalid decimal mantissa")
	}
	places := field.Decimals
	if dot := strings.IndexByte(mantissa, '.'); dot >= 0 {
		places = len(mantissa) - dot - 1
	}
	return float704.ParseDecimal(sign + digits + ".E" + strconv.Itoa(exponent-places))
}

func splitSign(text string) (sign, rest string) {
	if text != "" && (text[0] == '+' || text[0] == '-') {
		return text[:1], text[1:]
	}
	return "", text
}

func inputExponent(text string) (int, error) {
	sign, digits := splitSign(text)
	if digits == "" {
		return 0, fmt.Errorf("invalid decimal exponent")
	}
	// The range of an 80-column card and a 704 float makes any exponent
	// beyond this bound equivalent after mantissa adjustment.
	magnitude := 0
	for i := range digits {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, fmt.Errorf("invalid decimal exponent")
		}
		magnitude = min(1000, magnitude*10+int(digits[i]-'0'))
	}
	if sign == "-" {
		return -magnitude, nil
	}
	return magnitude, nil
}
