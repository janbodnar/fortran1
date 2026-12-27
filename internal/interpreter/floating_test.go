package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestFloatingDeck(t *testing.T) {
	deck := fixture(t, "floating.deck")
	want := fixture(t, "floating.stdout")
	if got := runText(t, string(deck)); got != string(want) {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestPowerClassesInSource(t *testing.T) {
	deck := `      I=4
      A=1.1**(+4)
      B=1.1**I
      IF(A-B) 10,90,90
   10 A=2.**(2**3)
      J=A
      PRINT 80,J
      J=-2**2+3*2**3
      PRINT 80,J
      J=256**2
      PRINT 80,J
      J=(-1)**(-3)
      PRINT 80,J
      J=2**(-3)
      PRINT 80,J
      J=2**0
      PRINT 80,J
      A=0.**(-1)+0.**0.+0.**(-1.)
      J=A+0.**0
      PRINT 80,J
      J=0**0
      PRINT 80,J
      A=(-2.)**(-3)
      J=8.*A
      PRINT 80,J
      STOP
   80 FORMAT(I5)
   90 J=-99
      PRINT 80,J
      STOP`
	want := "  256\n   20\n    0\n   -1\n    0\n    1\n    0\n    0\n   -1\n"
	if got := runText(t, deck); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestFloatingAssignmentLimits(t *testing.T) {
	deck := `      A=32767.5
      I=A
      PRINT 10,I
      I=-A
      PRINT 10,I
      I=-.5
      PRINT 10,I
      I=32767
      A=I+1
      IF(A) 90,20,90
   20 I=-.0
      PRINT 10,I
      STOP
   10 FORMAT(I7)
   90 I=-99
      PRINT 10,I
      STOP`
	if got, want := runText(t, deck), "  32767\n -32767\n      0\n      0\n"; got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestFloatingRuntimeFailures(t *testing.T) {
	cases := []struct {
		deck, message string
		card, column  int
	}{
		{"      A=1.E38*2.\n      STOP", "floating-point overflow", 1, 14},
		{"      A=1.E-38/8.\n      STOP", "floating-point underflow", 1, 15},
		{"      A=1./0.\n      STOP", "floating-point division by zero", 1, 11},
		{"      A=2.**127\n      STOP", "floating-point overflow", 1, 11},
		{"      A=.5**10000.\n      STOP", "floating-point underflow", 1, 11},
		{"      I=32768.\n      STOP", "outside the fixed-point assignment range", 1, 7},
		{"      I=-32768.\n      STOP", "outside the fixed-point assignment range", 1, 7},
		{"      DIMENSION A(2)\n      I=A(1)\n      STOP", "undefined array element A", 2, 9},
	}
	for _, tt := range cases {
		t.Run(tt.deck, func(t *testing.T) {
			var out strings.Builder
			err := Run("deck", strings.NewReader(tt.deck), &out)
			var diag *source.Diagnostic
			want := source.Position{File: "deck", Card: tt.card, Column: tt.column}
			if !errors.As(err, &diag) || diag.Kind != source.RuntimeFailure ||
				diag.Position != want || !strings.Contains(diag.Message, tt.message) || out.Len() != 0 {
				t.Fatalf("stdout = %q, error = %v, want %v containing %q", out.String(), err, want, tt.message)
			}
		})
	}
}
