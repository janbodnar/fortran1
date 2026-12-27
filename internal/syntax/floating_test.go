package syntax

import (
	"testing"

	"fortran1/internal/source"
)

func TestFloatingForms(t *testing.T) {
	program := parse(t, `      DIMENSION A(2)
      A(1)=17.
      A(2)=-.0003
      B=5.0E+3
      C=.2E-1
      D=(A(1)+B)*A(2)**(C**2)
      J=(2**3)**2
      STOP`)
	ops := program.Instructions
	first := ops[0].Op.(*Assignment)
	if first.Target.Mode() != Floating || first.Target.Array != program.Arrays[0] ||
		first.Value.(FloatLiteral).Value != 17 || ops[2].Op.(*Assignment).Value.(FloatLiteral).Value != 5000 {
		t.Fatalf("unexpected binding: %+v", ops)
	}
	product := ops[4].Op.(*Assignment).Value.(Binary)
	power := product.Right.(Power)
	if product.Mode() != Floating || power.Base.(*Variable).Name != "A" || power.Exponent.(Power).Mode() != Floating {
		t.Fatalf("unexpected expression: %+v", product)
	}
	if ops[5].Op.(*Assignment).Value.(Power).Base.(Power).Mode() != Fixed {
		t.Fatal("parenthesized fixed power lost its mode")
	}
}

func TestFloatingGrammarFailures(t *testing.T) {
	cases := []struct {
		deck, message string
		column        int
	}{
		{"      I=J+A", "mixed fixed-point and floating-point operands for +", 10},
		{"      A=3*B", "mixed fixed-point and floating-point operands for *", 10},
		{"      A=B/(2-1)", "mixed fixed-point and floating-point operands for /", 10},
		{"      IF (A-1) 10,10,10", "mixed fixed-point and floating-point operands for -", 12},
		{"      A=2**(B**C)", "a fixed-point base requires a fixed-point exponent", 10},
		{"      A=B**C**D", "chained exponentiation requires parentheses", 13},
		{"      A=B**-2", "expected an unsigned integer", 12},
		{"      A=1E3", "requires a decimal point", 9},
		{"      A=1.E+", "expected decimal exponent digits", 13},
		{"      A=1.E39", "floating-point overflow in literal", 9},
		{"      A=1.E-40", "floating-point underflow in literal", 9},
		{"      A=1.E9999999999999999999999", "floating-point overflow in literal", 9},
		{"      DO 10 A=1,2", "DO index A must be fixed-point", 13},
		{"      DO 10 I=A,2", "DO parameter A must be fixed-point", 15},
		{"      PRINT 20,A", "I FORMAT requires a fixed-point PRINT item", 16},
	}
	for _, tt := range cases {
		t.Run(tt.deck, func(t *testing.T) {
			requireFailure(t, tt.deck+"\n   10 CONTINUE\n   20 FORMAT(I4)\n      STOP",
				source.MalformedSource, 1, tt.column, tt.message)
		})
	}
}
