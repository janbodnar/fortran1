package float704

import (
	"math"
	"testing"
)

func TestFixedWords(t *testing.T) {
	for value, text := range map[int64]string{
		0:      "000000000000",
		1:      "000001000000",
		-1:     "-000001000000",
		256:    "000400000000",
		32767:  "077777000000",
		-32767: "-077777000000",
	} {
		word := FixedWord(value)
		if got, ok := word.Fixed(); word.String() != text || got != value || !ok {
			t.Errorf("%d: word = %s, back = %d, %t, want word %s", value, word, got, ok, text)
		}
	}
}

func TestFloatWords(t *testing.T) {
	// 1 is 1/2 times 2 to the 1, so its characteristic is 129, octal 201.
	largest := (1 - math.Ldexp(1, -27)) * math.Ldexp(1, 127)
	for _, tt := range []struct {
		value float64
		text  string
	}{
		{0, "000000000000"},
		{1, "201400000000"},
		{-1, "-201400000000"},
		{0.5, "200400000000"},
		{5, "203500000000"},
		{30, "205740000000"},
		{math.Ldexp(1, -129), "000400000000"},
		{largest, "377777777777"},
		{-largest, "-377777777777"},
	} {
		word := FloatWord(tt.value)
		if got, ok := word.Float(); word.String() != tt.text || got != tt.value || !ok {
			t.Errorf("%g: word = %s, back = %g, %t, want word %s", tt.value, word, got, ok, tt.text)
		}
	}
}

func TestWordsInTheOtherMode(t *testing.T) {
	// The top six bits of a fixed-point magnitude fall in the characteristic
	// and the other nine at the start of the fraction.
	for value, valid := range map[int64]bool{0: true, 1: false, 255: false, 256: true, 511: true, 512: false, -256: true} {
		if _, ok := FixedWord(value).Float(); ok != valid {
			t.Errorf("fixed %d as floating: valid = %t, want %t", value, ok, valid)
		}
	}
	if got, _ := FixedWord(-256).Float(); got != -math.Ldexp(1, -129) {
		t.Errorf("fixed -256 as floating = %g, want -2^-129", got)
	}
	if got, ok := FloatWord(math.Ldexp(1, -129)).Fixed(); got != 256 || !ok {
		t.Errorf("2^-129 as fixed = %d, %t, want 256", got, ok)
	}
	// The prefix is set in 1 and the address field in the second value.
	for _, value := range []float64{1, math.Ldexp(1, -129) + math.Ldexp(1, -155)} {
		if got, ok := FloatWord(value).Fixed(); ok {
			t.Errorf("%g as fixed = %d, want an invalid word", value, got)
		}
	}
}
