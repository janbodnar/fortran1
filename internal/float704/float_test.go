package float704

import (
	"math"
	"math/big"
	"testing"
)

func TestDecimalRoundsDirectly(t *testing.T) {
	ulp := math.Ldexp(1, -26)
	cases := []struct {
		text string
		want float64
	}{
		{"0.E9999999999999999999999", 0},
		{"1.000000007450580596923828125", 1},
		{"1.000000007450580596923828125000000000001", 1 + ulp},
		{"1.000000022351741790771484375", 1 + 2*ulp},
	}
	for _, tt := range cases {
		got, err := ParseDecimal(tt.text)
		if err != nil || got != tt.want || math.Signbit(got) {
			t.Errorf("%s = %.17g, %v, want %.17g", tt.text, got, err, tt.want)
		}
	}
}

func TestRangeAndPrimitiveRounding(t *testing.T) {
	// IBM's normalized interval is (fraction in [.5,1)) * 2^e
	// with -128 <= e <= 127.
	min := math.Ldexp(1, -129)
	max := math.Ldexp(1-math.Ldexp(1, -27), 127)
	minDecimal := new(big.Rat).SetFloat64(min).FloatString(129)
	if got, err := ParseDecimal(minDecimal); err != nil || got != min {
		t.Fatalf("smallest word = %.17g, %v, want %.17g", got, err, min)
	}
	halfULP := math.Ldexp(1, -27)
	cases := []struct {
		name      string
		operator  byte
		left      float64
		right     float64
		want      float64
		wantError error
	}{
		{"even tie", '+', 1, halfULP, 1, nil},
		{"odd tie", '+', 1 + 2*halfULP, halfULP, 1 + 4*halfULP, nil},
		{"exact zero", '-', -min, -min, 0, nil},
		{"rounded multiply", '*', 1 + 2*halfULP, 1 + 2*halfULP, 1 + 4*halfULP, nil},
		{"rounded divide", '/', 1, 3, math.Ldexp(89478485, -28), nil},
		{"largest word", '*', max, 1, max, nil},
		{"overflow by rounding carry", '+', max, math.Ldexp(1, 99), 0, ErrOverflow},
		{"smallest negative word", '*', -min, 1, -min, nil},
		{"underflow", '/', min, 2, 0, ErrUnderflow},
		{"zero divisor", '/', 0, 0, 0, ErrDivide},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Binary(tt.operator, tt.left, tt.right)
			if err != tt.wantError || got != tt.want || got == 0 && math.Signbit(got) {
				t.Fatalf("got %.17g, %v, want %.17g, %v", got, err, tt.want, tt.wantError)
			}
		})
	}
}

func TestPowerRoundingAndRange(t *testing.T) {
	base, err := ParseDecimal("1.1")
	if err != nil {
		t.Fatal(err)
	}
	// Derived separately using exact rational products and even ties.
	if got, err := IntegerPower(base, 4, true); err != nil || got != 49127043.0/33554432 {
		t.Fatalf("literal power = %.17g, %v", got, err)
	}
	if got, err := IntegerPower(base, 4, false); err != nil || got != 98254087.0/67108864 {
		t.Fatalf("variable power = %.17g, %v", got, err)
	}
	if got, err := IntegerPower(2, -129, false); err != nil || got != math.Ldexp(1, -129) {
		t.Fatalf("reciprocal at minimum = %.17g, %v", got, err)
	}
	if _, err := IntegerPower(2, -130, false); err != ErrUnderflow {
		t.Fatalf("reciprocal underflow = %v", err)
	}
	if got, err := RealPower(-2, .5); err != nil || math.Abs(got-math.Sqrt2) > math.Ldexp(1, -26) {
		t.Fatalf("sqrt of magnitude = %.17g, %v", got, err)
	}
	if _, err := RealPower(.5, 10000); err != ErrUnderflow {
		t.Fatalf("real power underflow = %v", err)
	}
	if _, err := RealPower(2, 10000); err != ErrOverflow {
		t.Fatalf("real power overflow = %v", err)
	}
}
