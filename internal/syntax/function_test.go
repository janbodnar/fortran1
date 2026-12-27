package syntax

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestFunctionBinding(t *testing.T) {
	program := parse(t, "      DIMENSION V(2),AF(1)\n"+
		"    1 SEVEN0F(A,I)=A*FLOATF(I)+B\n"+
		"      XOTHERF(I,A)=SEVEN0F(A,I)\n"+
		"      AF(1)=1.\n      ABSF=AF(1)\n"+
		"      I=XOTHERF(XABSF(-2),V(1))\n      STOP")
	if len(program.Instructions) != 4 {
		t.Fatalf("got %d instructions, want 4", len(program.Instructions))
	}
	call := program.Instructions[2].Op.(*Assignment).Value.(*Call)
	if call.Mode() != Fixed || call.Definition == nil || call.Arguments[1].(*Variable).Array != program.Arrays[0] {
		t.Fatalf("incorrectly bound call: %+v", call)
	}
	body := call.Definition.Body.(*Call)
	if body.Mode() != Floating || body.Definition == nil || !body.Arguments[0].(*Variable).Dummy {
		t.Fatalf("incorrectly bound nested call: %+v", body)
	}
	for _, name := range program.Symbols {
		if name == "A" {
			t.Fatalf("dummy A allocated global storage: %v", program.Symbols)
		}
	}
}

func TestFunctionBindingFailures(t *testing.T) {
	tests := []struct {
		deck, message string
		kind          source.DiagnosticKind
	}{
		{"A=ABSF()", "ABSF requires 1 argument, got 0", source.MalformedSource},
		{"I=XMODF(1,2,3)", "XMODF requires 2 arguments, got 3", source.MalformedSource},
		{"I=XMAX0F(1)", "XMAX0F requires at least 2 arguments", source.MalformedSource},
		{"A=MAX1F(1.,2.,3)", "argument 3 of MAX1F must be floating-point", source.MalformedSource},
		{"I=XABSF(1.)", "argument 1 of XABSF must be fixed-point", source.MalformedSource},
		{"A=SQRTF(4)", "argument 1 of SQRTF must be floating-point", source.MalformedSource},
		{"A=SINF(1.)", "function SINF is unavailable", source.Unsupported},
		{"A=MAXOF(1,2)", "function MAXOF is unavailable", source.Unsupported},
		{"A=TOOLONGF(1.)", "function name exceeds seven characters", source.MalformedSource},
		{"ABCF(A)=A\nA=ABCF(1)", "argument 1 of ABCF must be floating-point", source.MalformedSource},
		{"ABCF(A)=A\nA=ABCF(1.,2.)", "ABCF requires 1 argument, got 2", source.MalformedSource},
		{"ABCF(A,A)=A", "duplicate dummy A", source.MalformedSource},
		{"ABCF(V(1))=1.", "after statement function dummy", source.MalformedSource},
		{"ABCF()=1.", "expected a variable name", source.MalformedSource},
		{"ABCF(A)=A\nABCF(A)=A", "duplicate statement function ABCF", source.MalformedSource},
		{"DIMENSION V(2)\nABCF(A)=A+V(1)", "subscripted variable V", source.MalformedSource},
		{"ABCF(A)=ABSF(V(1))", "subscripted variable V", source.MalformedSource},
		{"ABCF(A)=ABCF(A)", "ABCF must be defined before use", source.MalformedSource},
		{"ABCF(A)=DEFF(A)\nDEFF(A)=A", "DEFF must be defined before use", source.MalformedSource},
		{"ABCF(A)=MISSINGF(A)", "function name exceeds seven characters", source.MalformedSource},
		{"ABCF(A)=COSF(A)", "function COSF is unavailable", source.Unsupported},
		{"A=1.\nABCF(A)=A", "must precede the first executable", source.MalformedSource},
		{"SQRTF(A)=A", "conflicts with a system function", source.MalformedSource},
		{"ABSF(A)=A", "conflicts with a system function", source.MalformedSource},
		{"SINF(A)=A", "conflicts with a system function", source.MalformedSource},
		{"ABS=1.\nA=ABSF(ABS)", "function ABSF conflicts with variable ABS", source.MalformedSource},
		{"A=ABSF(1.)\nABS=1.", "variable ABS conflicts with function ABSF", source.MalformedSource},
		{"DIMENSION SQRT(2)\nA=SQRTF(1.)", "function SQRTF conflicts with variable SQRT", source.MalformedSource},
		{"ABCF(A)=ABC*A", "variable ABC conflicts with function ABCF", source.MalformedSource},
		{"ABCF(A)=A\nPRINT 10,ABCF(1.)", "function call ABCF is not a variable", source.MalformedSource},
	}
	for _, tt := range tests {
		t.Run(tt.deck, func(t *testing.T) {
			deck := "      " + strings.ReplaceAll(tt.deck, "\n", "\n      ") + "\n      STOP"
			_, err := Parse(read(t, deck))
			var diag *source.Diagnostic
			if !errors.As(err, &diag) || diag.Kind != tt.kind || !strings.Contains(diag.Message, tt.message) {
				t.Fatalf("got %v, want %s containing %q", err, tt.kind, tt.message)
			}
		})
	}
}

func TestStatementFunctionLabelIsNotExecutable(t *testing.T) {
	requireFailure(t, "   10 ABCF(A)=A\n      GO TO 10\n      STOP", source.MalformedSource, 2, 13,
		"must identify an executable statement")
}
