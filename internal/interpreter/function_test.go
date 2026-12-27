package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestInstalledFunctionResults(t *testing.T) {
	tests := []struct {
		call, target, format, want string
	}{
		{"ABSF(-2.75)", "A", "F6.2", "  2.75\n"},
		{"XABSF(-32767)", "I", "I6", " 32767\n"},
		{"INTF(-2.75)", "A", "F6.2", " -2.00\n"},
		{"XINTF(32767.75)", "I", "I6", " 32767\n"},
		{"MODF(-5.5,-2.)", "A", "F6.2", " -1.50\n"},
		{"MODF(5.5,-2.)", "A", "F6.2", "  1.50\n"},
		{"MODF(2.**126,.75)", "A", "F6.2", "  0.25\n"},
		{"XMODF(-5,2)", "I", "I6", "    -1\n"},
		{"XMODF(5,-2)", "I", "I6", "     1\n"},
		{"MAX0F(1,-2,7,5)", "A", "F6.2", "  7.00\n"},
		{"MAX1F(-1.75,-1.25)", "A", "F6.2", " -1.25\n"},
		{"XMAX0F(2,7,5)", "I", "I6", "     7\n"},
		{"XMAX1F(7.5,2.25,8.75)", "I", "I6", "     8\n"},
		{"MIN0F(2,5,-7)", "A", "F6.2", " -7.00\n"},
		{"MIN1F(5.5,2.25)", "A", "F6.2", "  2.25\n"},
		{"XMIN0F(2,7,5)", "I", "I6", "     2\n"},
		{"XMIN1F(-2.75,2.25,3.75)", "I", "I6", "    -2\n"},
		{"FLOATF(-32767)", "A", "F9.2", "-32767.00\n"},
		{"XFIXF(-32767.75)", "I", "I6", "-32767\n"},
		{"SIGNF(-2.75,0.)", "A", "F6.2", "  2.75\n"},
		{"SIGNF(2.75,-1.)", "A", "F6.2", " -2.75\n"},
		{"XSIGNF(5,-2)", "I", "I6", "    -5\n"},
		{"XSIGNF(0,-2)", "I", "I6", "     0\n"},
		{"SQRTF(2.)", "A", "F10.7", " 1.4142136\n"},
		{"SQRTF(0.)", "A", "F6.2", "  0.00\n"},
	}
	for _, tt := range tests {
		t.Run(tt.call, func(t *testing.T) {
			// A same-mode addition also checks the call's declared result mode.
			zero := "0."
			if tt.target == "I" {
				zero = "0"
			}
			deck := "      " + tt.target + "=" + tt.call + "+" + zero + "\n      PRINT 10," + tt.target +
				"\n   10 FORMAT(" + tt.format + ")\n      STOP"
			if got := runText(t, deck); got != tt.want {
				t.Fatalf("stdout = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestStatementFunctionScope(t *testing.T) {
	deck := `      FIRSTF(X)=X+B
      SECONDF(B)=FIRSTF(B)+B
      XSIXTHF(I)=I+J
      SIXTHF(I)=I+J
      XMIXEDF(I,A)=FLOATF(I)*A
      DIMENSION V(2),X(1)
      B=10.
      V(2)=3.
      Y=SECONDF(V(2)*2.)
      B=20.
      X(1)=5.
      Z=SECONDF(X(1))
      J=4
      I=XSIXTHF(3)
      K=XMIXEDF(2,-1.75)
      W=SIXTHF(5)+.5
      PRINT 10,Y,Z,I,K,W
   10 FORMAT(2F7.2,2I4,F7.2)
      STOP`
	want := "  22.00  30.00   7  -3   9.50\n"
	if got := runText(t, deck); got != want {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestFunctionRuntimeFailures(t *testing.T) {
	tests := []struct {
		deck, message string
		card, column  int
	}{
		{"      A=MODF(1.,0.)", "MODF: floating-point division by zero", 1, 9},
		{"      I=XMODF(1,0)", "XMODF: fixed-point division by zero", 1, 9},
		{"      A=MODF(1.00000002*2.**(-129),2.**(-129))", "MODF: floating-point underflow", 1, 9},
		{"      A=SQRTF(-1.)", "SQRTF: square root of a negative value", 1, 9},
		{"      I=XINTF(32768.)", "XINTF: result is outside the fixed-point range", 1, 9},
		{"      I=XFIXF(-32768.)", "XFIXF: result is outside the fixed-point range", 1, 9},
		{"      I=XMAX1F(32768.5,0.)", "XMAX1F: result is outside the fixed-point range", 1, 9},
		{"      XWIDEF(X)=X\n      I=XWIDEF(32768.)", "XWIDEF: result is outside the fixed-point range", 2, 9},
		{"      ADDBF(X)=X+B\n      A=ADDBF(4.)", "undefined variable B", 1, 18},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			var output strings.Builder
			err := Run("deck", strings.NewReader(tt.deck+"\n      STOP"), &output)
			var diag *source.Diagnostic
			if !errors.As(err, &diag) || diag.Kind != source.RuntimeFailure ||
				diag.Position.Card != tt.card || diag.Position.Column != tt.column ||
				!strings.Contains(diag.Message, tt.message) || output.Len() != 0 {
				t.Fatalf("got %v and %q, want runtime failure at %d:%d containing %q", err, output.String(), tt.card, tt.column, tt.message)
			}
		})
	}
}
