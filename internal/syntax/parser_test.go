package syntax

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestSummationProgram(t *testing.T) {
	deck, err := os.Open("../../testdata/original/sum.deck")
	if err != nil {
		t.Fatal(err)
	}
	defer deck.Close()
	stmts, err := source.ReadDeck("sum.deck", deck)
	if err != nil {
		t.Fatal(err)
	}
	program, err := Parse(stmts)
	if err != nil {
		t.Fatal(err)
	}
	wantOps := []Operation{&Assignment{}, &Loop{}, &Assignment{}, Continue{}, &Print{}, Stop{}}
	wantCards := []int{1, 2, 3, 4, 5, 7}
	if len(program.Instructions) != len(wantOps) {
		t.Fatalf("got %d instructions, want %d", len(program.Instructions), len(wantOps))
	}
	for i, op := range wantOps {
		instr := program.Instructions[i]
		if reflect.TypeOf(instr.Op) != reflect.TypeOf(op) || instr.Position.Card != wantCards[i] {
			t.Errorf("instruction %d = %+v, want %T on card %d", i, instr, op, wantCards[i])
		}
	}
	loop := program.Instructions[1].Op.(*Loop)
	terminal := program.Instructions[loop.End]
	if loop.End != 3 || loop.Terminal.Value != 10 || terminal.Label.Value != 10 ||
		loop.Index.Slot != 1 || loop.First.Value != 1 || loop.Last.Value != 5 {
		t.Fatalf("bound DO = %+v", loop)
	}
	print := program.Instructions[4].Op.(*Print)
	format := program.Formats[20]
	if print.Format.Value != 20 || print.Value.Slot != 0 || len(program.Formats) != 1 ||
		format.Width != 5 || format.WidthPosition.Card != 6 || format.WidthPosition.Column != 16 {
		t.Fatalf("bound PRINT = %+v, FORMAT = %+v", print, format)
	}
	if !reflect.DeepEqual(program.Symbols, []string{"ISUM", "I"}) {
		t.Fatalf("symbols = %v", program.Symbols)
	}
	add := program.Instructions[2].Op.(*Assignment).Value.(Binary)
	if add.Left.(*Variable).Slot != 0 || add.Right.(*Variable).Slot != loop.Index.Slot {
		t.Fatalf("bound addition = %+v", add)
	}
}

func TestStatementClassification(t *testing.T) {
	for _, deck := range []string{"      DO10I=1", "      DO10I=(1+2)"} {
		stmts := read(t, deck)
		p := parser{Statement: stmts[0]}
		stmt, err := p.parseStatement()
		if err != nil {
			t.Fatal(err)
		}
		assign, ok := stmt.Op.(*Assignment)
		if !ok || assign.Target.Name != "DO10I" {
			t.Fatalf("%s classified as %+v", deck, stmt)
		}
	}
	requireFailure(t, "      DO10I=1\n      STOP", source.Unsupported, 1, 7, "floating-point variable DO10I")
	requireFailure(t, "      DO10I=1.5\n      STOP", source.Unsupported, 1, 13, "floating-point literal")
	requireFailure(t, "      DO10I=F(1,2)\n      STOP", source.Unsupported, 1, 14, "function call or array reference")
	requireFailure(t, "      PRINTX=1\n      STOP", source.Unsupported, 1, 7, "floating-point variable PRINTX")
	requireFailure(t, "      FORMAT(I5)=1\n      STOP", source.Unsupported, 1, 13, "subscripted assignment")

	program := parse(t, "      DO10I=1,1\n   10 CONTINUE\n      STOP")
	if loop, ok := program.Instructions[0].Op.(*Loop); !ok || loop.End != 1 {
		t.Fatalf("instruction = %+v, want DO with a single CONTINUE in its range", program.Instructions[0])
	}
}

func TestExpressionTree(t *testing.T) {
	program := parse(t, "      J = -18 / 3 * 2 + (-I) - 4 - 5\n      STOP")
	root := program.Instructions[0].Op.(*Assignment).Value.(Binary)
	prior := root.Left.(Binary)
	sum := prior.Left.(Binary)
	sign := sum.Left.(Unary)
	product := sign.Operand.(Binary)
	division := product.Left.(Binary)
	if root.Operator != '-' || root.Right.(Literal).Value != 5 ||
		prior.Operator != '-' || prior.Right.(Literal).Value != 4 ||
		sum.Operator != '+' || sum.Right.(Unary).Operand.(*Variable).Name != "I" ||
		sign.Operator != '-' || product.Operator != '*' || product.Right.(Literal).Value != 2 ||
		division.Operator != '/' || division.Left.(Literal).Value != 18 ||
		division.Right.(Literal).Value != 3 {
		t.Fatalf("incorrect grouping: %+v", root)
	}
	if sign.Position.Column != 11 || division.Position.Column != 15 || root.Position.Column != 34 {
		t.Fatalf("operator positions: sign %v, division %v, last subtraction %v",
			sign.Position, division.Position, root.Position)
	}
}

func TestFormatsAndDisjointLoops(t *testing.T) {
	// A FORMAT is allowed later in a range, after the first executable.
	deck := "    0 FORMAT(I1)\n      DO 10 I=1,1\n      J=I\n   10 CONTINUE\n" +
		"      I=2\n      DO 20 I=32767,32767\n      K=I\n   99 FORMAT(I120)\n" +
		"   20 CONTINUE\n      PRINT 0,J\n      PRINT 99,K\n      STOP\n    1 FORMAT(I5)"
	program := parse(t, deck)
	if len(program.Instructions) != 10 || len(program.Formats) != 3 ||
		program.Instructions[0].Op.(*Loop).End != 2 || program.Instructions[4].Op.(*Loop).End != 6 ||
		program.Formats[0].Width != 1 || program.Formats[99].Width != 120 {
		t.Fatalf("program = %+v", program)
	}
}

func TestLabelAndRangeFailures(t *testing.T) {
	cases := []struct {
		name, deck string
		card, col  int
		message    string
	}{
		{"duplicate", "   10 CONTINUE\n  010 FORMAT(I3)\n      STOP", 2, 3, "duplicate label 10"},
		{"missing FORMAT", "      PRINT 10,I\n      STOP", 1, 13, "undefined FORMAT label 10"},
		{"wrong FORMAT kind", "      PRINT 10,I\n   10 CONTINUE\n      STOP", 1, 13, "not a FORMAT"},
		{"missing DO end", "      DO 10 I=1,2\n      STOP", 1, 10, "undefined DO terminal"},
		{"FORMAT as DO end", "      DO 10 I=1,2\n   10 FORMAT(I2)\n      STOP", 1, 10, "labeled CONTINUE"},
		{"assignment as DO end", "      DO 10 I=1,2\n   10 J=I\n      STOP", 1, 10, "labeled CONTINUE"},
		{"backward DO end", "   10 CONTINUE\n      DO 10 I=1,2\n      STOP", 2, 10, "must follow the DO"},
		{"FORMAT first in DO", "      DO 10 I=1,2\n   30 FORMAT(I2)\n   10 CONTINUE\n      STOP", 2, 7, "must be executable"},
		{"zero start", "      DO 10 I=0,2\n   10 CONTINUE\n      STOP", 1, 15, "must be positive"},
		{"descending range", "      DO 10 I=2,1\n   10 CONTINUE\n      STOP", 1, 17, "at least its start"},
		{"index assignment", "      DO 10 I=1,2\n      I=0\n   10 CONTINUE\n      STOP", 2, 7, "active DO index I"},
		{"crossing range", "      DO 10 I=1,2\n      DO 20 J=1,2\n   10 CONTINUE\n   20 CONTINUE\n      STOP", 2, 7, "may not cross"},
		{"last executable", "      STOP\n      I=1\n   10 FORMAT(I3)", 2, 7, "last executable statement"},
		{"format only", "   10 FORMAT(I3)", 1, 7, "requires a bare STOP"},
		{"empty deck", "C COMMENT", 0, 0, "requires a bare STOP"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.col, tt.message)
		})
	}
}

func TestGrammarFailures(t *testing.T) {
	cases := []struct {
		deck, message string
		kind          source.DiagnosticKind
		card, col     int
	}{
		{"      ISUMTOT=1\n      STOP", "six characters", source.MalformedSource, 1, 13},
		{"      I=32768\n      STOP", "exceeds 32767", source.MalformedSource, 1, 9},
		{"      I=000001\n      STOP", "five digits", source.MalformedSource, 1, 14},
		{"      I=1+\n     1   -2\n      STOP", "expected an unsigned integer", source.MalformedSource, 2, 10},
		{"      I=(1+2\n      STOP", "expected ')'", source.MalformedSource, 1, 13},
		{"      I=J+A\n      STOP", "floating-point variable A", source.Unsupported, 1, 11},
		{"      I=2**3\n      STOP", "exponentiation", source.Unsupported, 1, 10},
		{"      FORMAT(I3)\n      STOP", "requires a statement label", source.MalformedSource, 1, 7},
		{"    1 FORMAT(I121)\n      STOP", "width must be", source.MalformedSource, 1, 15},
		{"    1 FORMAT(I0)\n      STOP", "width must be", source.MalformedSource, 1, 15},
		{"    1 FORMAT(I)\n      STOP", "expected FORMAT width", source.MalformedSource, 1, 15},
		{"    1 FORMAT(3H ,))\n      STOP", "FORMAT other than", source.Unsupported, 1, 14},
		{"    1 FORMAT(3H)=X)\n      STOP", "FORMAT other than", source.Unsupported, 1, 14},
		{"    1 FORMAT(I5,I5)\n      STOP", "multiple fields", source.Unsupported, 1, 16},
		{"      PRINT 10,\n      STOP", "expected a variable", source.MalformedSource, 1, 16},
		{"      PRINT 10 I\n      STOP", "expected ','", source.MalformedSource, 1, 16},
		{"      PRINT 10,I,J\n      STOP", "more than one variable", source.Unsupported, 1, 17},
		{"      DO 10 I=J,5\n      STOP", "variable DO bound", source.Unsupported, 1, 15},
		{"      DO 10 I=1,5,1\n      STOP", "explicit DO increment", source.Unsupported, 1, 18},
		{"      DO 10 I=1,2\n      DO 20 J=1,2\n   20 CONTINUE\n   10 CONTINUE\n      STOP", "nested DO ranges", source.Unsupported, 2, 7},
		{"      DO 10 I=1,2\n      DO 10 J=1,2\n   10 CONTINUE\n      STOP", "nested DO ranges", source.Unsupported, 2, 7},
		{"      STOP 17", "numbered STOP", source.Unsupported, 1, 12},
		{"      GO TO 10", "GOTO statement", source.Unsupported, 1, 7},
	}
	for _, tt := range cases {
		t.Run(tt.deck, func(t *testing.T) {
			requireFailure(t, tt.deck, tt.kind, tt.card, tt.col, tt.message)
		})
	}
}

func read(t *testing.T, deck string) []source.Statement {
	t.Helper()
	stmts, err := source.ReadDeck("deck", strings.NewReader(deck))
	if err != nil {
		t.Fatal(err)
	}
	return stmts
}

func parse(t *testing.T, deck string) *Program {
	t.Helper()
	program, err := Parse(read(t, deck))
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func requireFailure(t *testing.T, deck string, kind source.DiagnosticKind, card, col int, message string) {
	t.Helper()
	program, err := Parse(read(t, deck))
	var diag *source.Diagnostic
	if program != nil || !errors.As(err, &diag) || diag.Kind != kind ||
		diag.Position.Card != card || diag.Position.Column != col || !strings.Contains(diag.Message, message) {
		t.Fatalf("program = %+v, error = %v, want %s at %d:%d containing %q",
			program, err, kind, card, col, message)
	}
}
