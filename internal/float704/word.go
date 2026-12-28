package float704

import (
	"fmt"
	"math"
)

// Word is a 36-bit storage word of the 704. The sign is the highest bit and
// the other 35 bits hold a magnitude. The manual numbers those bits 1 to 35.
type Word uint64

const (
	signBit        Word = 1 << 35
	fractionMask   Word = 1<<precision - 1
	normalized     Word = 1 << (precision - 1)
	decrementShift      = 18 // bits 3 to 17
	decrementMask  Word = (1<<15 - 1) << decrementShift
)

// FixedWord puts the magnitude of a fixed-point number, below 32768, in the
// decrement field. The rest of the word is zero.
func FixedWord(value int64) Word {
	if value < 0 {
		return signBit | Word(-value)<<decrementShift
	}
	return Word(value) << decrementShift
}

// FloatWord puts the exponent plus 128 in bits 1 to 8 and the fraction in
// bits 9 to 35. The value must lie in the 704 range.
func FloatWord(value float64) Word {
	if value == 0 {
		return 0
	}
	fraction, exponent := math.Frexp(math.Abs(value))
	word := Word(exponent-minExponent)<<precision | Word(math.Ldexp(fraction, precision))
	if value < 0 {
		word |= signBit
	}
	return word
}

// Fixed reads the word as a fixed-point number. It reports false if a bit
// outside the sign and the decrement field is set.
func (w Word) Fixed() (int64, bool) {
	value := int64(w & decrementMask >> decrementShift)
	if w&signBit != 0 {
		value = -value
	}
	return value, w&^(signBit|decrementMask) == 0
}

// Float reads the word as a floating-point number. It reports false if the
// word is neither zero nor normalized.
func (w Word) Float() (float64, bool) {
	magnitude := w &^ signBit
	if magnitude == 0 {
		return 0, true
	}
	exponent := int(magnitude>>precision) + minExponent
	value := math.Ldexp(float64(magnitude&fractionMask), exponent-precision)
	if w&signBit != 0 {
		value = -value
	}
	return value, magnitude&normalized != 0
}

// String gives the sign and the magnitude as twelve octal digits.
func (w Word) String() string {
	sign := ""
	if w&signBit != 0 {
		sign = "-"
	}
	return fmt.Sprintf("%s%012o", sign, uint64(w&^signBit))
}
