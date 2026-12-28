package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

// showTriggers prints 1 for each trigger that is on and 0 otherwise, in the
// order accumulator, quotient, divide check. The second record shows that the
// first round of tests turned the triggers off.
const showTriggers = `
      DO 60 I=1,2
      IF ACCUMULATOR OVERFLOW 11,12
   11 K1=1
      GO TO 20
   12 K1=0
   20 IF QUOTIENT OVERFLOW 21,22
   21 K2=1
      GO TO 30
   22 K2=0
   30 IF DIVIDE CHECK 31,32
   31 K3=1
      GO TO 60
   32 K3=0
   60 PRINT 90,K1,K2,K3
      STOP
   90 FORMAT(3I1)
`

func TestTriggers(t *testing.T) {
	// 2**127-2**100 is the largest word and 2**-129 the smallest.
	const largest = "      B=2.**126+(2.**126-2.**100)\n"
	cases := []struct{ name, deck, want string }{
		{"off at the start", "      A=1.", "000"},
		{"largest word", largest + "      A=B*1.", "000"},
		{"smallest word", "      A=2.**(-128)/2.", "000"},
		{"exact zero", "      A=0.*1.-0./1.", "000"},
		{"add overflow", largest + "      A=B+2.**99", "100"},
		{"subtract overflow", largest + "      A=-B-B", "100"},
		{"multiply overflow", "      A=1.E38*2.", "100"},
		{"subtract underflow", "      B=2.**(-129)\n      A=1.00000002*B-B", "110"},
		{"multiply underflow", "      A=2.**(-129)*.5", "110"},
		{"divide overflow", "      A=1.E38/.1", "010"},
		{"divide underflow", "      A=2.**(-129)/2.", "010"},
		{"divide by zero", "      A=1./0.", "001"},
		{"zero by zero", "      A=0./0.", "001"},
		{"literal power overflow", "      B=1.E20\n      A=B**2", "100"},
		{"fixed power overflow", "      A=2.**127", "100"},
		{"fixed power underflow", "      A=2.**(-130)", "110"},
		{"floating power overflow", "      A=2.**127.", "100"},
		{"floating power underflow", "      A=.5**10000.", "110"},
		{"fixed divide by zero", "      K=1/0", "001"},
		{"fixed overflow", "      K=32767+1", "000"},
		{"fixed multiply overflow", "      K=256*256", "000"},
		{"fixed power", "      K=256**2", "000"},
		{"MODF", "      A=MODF(1.,0.)", "001"},
		{"MODF underflow", "      A=MODF(1.00000002*2.**(-129),2.**(-129))", "110"},
		{"XMODF", "      K=XMODF(1,0)", "001"},
		{"both operands", "      A=1./0.+1.E38*2.", "101"},
		{"two assignments", "      A=1.E38*2.\n      A=1./0.\n      A=1.", "101"},
		{"statement function", "      HALFF(X)=X/0.\n      A=HALFF(1.)", "001"},
		{"function argument", "      A=MAX1F(1.,1./0.)", "001"},
		{"unused dummy argument", "      ONEF(X)=1.\n      A=ONEF(1./0.)\n      IF(A-1.) 70,8,70\n    8 CONTINUE", "001"},
		{"assignment to fixed", "      K=1./0.", "001"},
		{"fixed base", "      K=(1/0)**0", "001"},
		{"fixed exponent", "      A=0.**(1/0)", "001"},
		{"sign", "      A=-(1./0.)", "001"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			deck := tt.deck + showTriggers
			if strings.Contains(tt.deck, "70,8,70") {
				deck = strings.Replace(deck, "      STOP\n", "      STOP\n   70 STOP\n", 1)
			}
			if got, want := runText(t, deck), tt.want+"\n000\n"; got != want {
				t.Fatalf("triggers = %q, want %q", got, want)
			}
		})
	}
}

// Each test leaves the other triggers alone.
func TestTriggerTestIsSelective(t *testing.T) {
	const deck = `      A=2.**(-129)*.5
      IF ACCUMULATOR OVERFLOW 10,40
   10 IF ACCUMULATOR OVERFLOW 40,20
   20 IF QUOTIENT OVERFLOW 30,40
   30 PRINT 90
   40 STOP
   90 FORMAT(3H OK)`
	if got := runText(t, deck); got != " OK\n" {
		t.Fatalf("stdout = %q", got)
	}
}

func TestTriggerRuntimeFailures(t *testing.T) {
	const accumulator = "\n      IF ACCUMULATOR OVERFLOW 10,10\n   10 STOP"
	const quotient = "\n      IF QUOTIENT OVERFLOW 10,10\n   10 STOP"
	const divide = "\n      IF DIVIDE CHECK 10,10\n   10 STOP"
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"divide check tested, overflow", "      A=1.E38*2." + divide, "floating-point overflow", 1, 14},
		{"divide check tested, second event", "      A=1./0.+1.E38*2." + divide, "floating-point overflow", 1, 20},
		{"accumulator tested, division", "      A=1./0." + accumulator, "floating-point division by zero", 1, 11},
		{"accumulator tested, quotient", "      A=1.E38/.1" + accumulator, "floating-point overflow", 1, 14},
		{"quotient tested, accumulator", "      A=1.E38*2." + quotient, "floating-point overflow", 1, 14},
		{"quotient tested, fixed division", "      K=1/0" + quotient, "division by zero", 1, 10},
		{"arithmetic IF", "      IF(1./0.) 10,10,10" + divide, "floating-point division by zero", 1, 12},
		{"undefined result", "      A=1./0.\n      B=A" + divide, "undefined variable A", 2, 9},
		{"old value is lost", "      A=5.\n      A=1./0.\n      PRINT 90,A\n   90 FORMAT(F4.1)" + divide, "undefined variable A", 3, 16},
		{"array element", "      DIMENSION A(2)\n      A(1)=1./0.\n      B=A(1)" + divide, "undefined array element A", 3, 9},
		{"conversion range", "      K=32768." + accumulator, "outside the fixed-point assignment range", 1, 7},
		{"negative root", "      A=SQRTF(-1.)" + divide, "square root of a negative value", 1, 9},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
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
	// Testing either trigger of an underflow is enough to continue.
	for _, test := range []string{accumulator, quotient} {
		if got := runText(t, "      A=2.**(-129)*.5"+test); got != "" {
			t.Fatalf("stdout = %q", got)
		}
	}
}
