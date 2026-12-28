package syntax

import (
	"reflect"
	"testing"

	"fortran1/internal/source"
)

// addresses maps every name of a program to its first cell.
func addresses(program *Program) map[string]int {
	where := make(map[string]int)
	for _, array := range program.Arrays {
		where[array.Name] = array.Base
	}
	for slot, name := range program.Symbols {
		where[name] = program.Addresses[slot]
	}
	return where
}

func TestEquivalenceLayout(t *testing.T) {
	cases := []struct {
		name, deck string
		want       map[string]int
		cells      int
	}{
		// The example of the manual: A, B and the fourth location after C
		// coincide, and so do the 16th after D and the second after E.
		{"manual example", "      EQUIVALENCE (A,B(1),C(5)),(D(17),E(3))",
			map[string]int{"A": 4, "B": 4, "C": 0, "D": 5, "E": 19}, 20},
		{"array and simple variable", "      DIMENSION A(3)\n      EQUIVALENCE (A(2),X)",
			map[string]int{"A": 0, "X": 1}, 3},
		{"array starts before the first name", "      DIMENSION A(2),B(5)\n      EQUIVALENCE (A,B(4))",
			map[string]int{"A": 3, "B": 0}, 5},
		{"matrix in storage order", "      DIMENSION A(2,3),B(2)\n      EQUIVALENCE (A(3),B)",
			map[string]int{"A": 0, "B": 2}, 6},
		{"groups that share a name", "      EQUIVALENCE (A,B),(C,D),(D,B)",
			map[string]int{"A": 0, "B": 0, "C": 0, "D": 0}, 1},
		{"joined groups with offsets", "      DIMENSION A(4),B(4),C(4)\n      EQUIVALENCE (A(3),B(1)),(C(4),B(2))",
			map[string]int{"A": 0, "B": 2, "C": 0}, 6},
		{"repeated without contradiction", "      DIMENSION A(3),B(3)\n      EQUIVALENCE (A(1),B(2)),(A(2),B(3),B(3))",
			map[string]int{"A": 1, "B": 0}, 4},
		{"before DIMENSION and after use", "      EQUIVALENCE (A(2),X)\n      X=1.\n      EQUIVALENCE (Y,X)\n      DIMENSION A(2)",
			map[string]int{"A": 0, "X": 1, "Y": 1}, 2},
		{"last location", "      DIMENSION A(32767)\n      EQUIVALENCE (A(32767),X)",
			map[string]int{"A": 0, "X": 32766}, 32767},
		{"shared cells count once", "      DIMENSION A(128,256),B(128,256)\n      EQUIVALENCE (A,B)",
			map[string]int{"A": 0, "B": 0}, maxSharedCells},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			program := parse(t, tt.deck+"\n      STOP")
			if got := addresses(program); !reflect.DeepEqual(got, tt.want) || program.Cells != tt.cells {
				t.Fatalf("addresses = %v in %d cells, want %v in %d", got, program.Cells, tt.want, tt.cells)
			}
		})
	}
}

func TestEquivalenceFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"no groups", "      EQUIVALENCE", "expected '('", 1, 18},
		{"no parentheses", "      EQUIVALENCE A,B", "expected '('", 1, 19},
		{"one name", "      EQUIVALENCE (A)", "at least two names", 1, 21},
		{"empty group", "      EQUIVALENCE ()", "expected a variable name", 1, 20},
		{"open group", "      EQUIVALENCE (A,B", "expected ',' or ')'", 1, 23},
		{"trailing comma", "      EQUIVALENCE (A,B),", "expected '('", 1, 25},
		{"constant", "      EQUIVALENCE (A,5)", "expected a variable name", 1, 22},
		{"zero location", "      EQUIVALENCE (A,B(0))", "must be positive", 1, 24},
		{"variable location", "      EQUIVALENCE (A,B(I))", "expected EQUIVALENCE location", 1, 24},
		{"two numbers", "      DIMENSION A(2,2)\n      EQUIVALENCE (A(1,2),B)", "one location number", 2, 23},
		{"open location", "      EQUIVALENCE (A,B(2", "expected ')'", 1, 25},
		{"contradiction", "      EQUIVALENCE (A(1),B(1)),(A(2),B(1))", "puts B in two different places", 1, 37},
		{"contradiction in one group", "      EQUIVALENCE (A(1),A(2))", "puts A in two different places", 1, 25},
		{"contradiction through a third name", "      EQUIVALENCE (A,B),(B,C),(C,A(2))", "puts A in two different places", 1, 34},
		{"function name", "      X=ABSF(1.)\n      EQUIVALENCE (ABS,Y)", "conflicts with function ABSF", 2, 20},
		{"too much storage", "      DIMENSION A(128,256)\n      EQUIVALENCE (X(2),A)", "storage exceeds the 32768-cell limit", 2, 20},
		{"too much storage together", "      DIMENSION A(128,255)\n      EQUIVALENCE (X,Y(128)),(Z,W)", "storage exceeds the 32768-cell limit", 2, 31},
		{"first in DO range", "      DO 10 I=1,2\n      EQUIVALENCE (A,B)\n   10 CONTINUE", "must be executable", 2, 7},
		{"branch target", "      GO TO 10\n   10 EQUIVALENCE (A,B)", "must identify an executable statement", 1, 13},
		{"assignment to index", "      EQUIVALENCE (I,J)\n      DO 10 I=1,2\n   10 J=1",
			"assignment to J, which shares storage with active DO index I", 3, 7},
		{"assignment to parameter", "      EQUIVALENCE (N,J)\n      N=2\n      DO 10 I=1,N\n   10 J=1",
			"assignment to J, which shares storage with active DO parameter N", 4, 7},
		{"ASSIGN", "      EQUIVALENCE (I,J)\n      DO 10 I=1,2\n      ASSIGN 10 TO J\n   10 CONTINUE",
			"ASSIGN redefines J, which shares storage with active DO index I", 3, 20},
		{"inner DO", "      EQUIVALENCE (I,J)\n      DO 10 I=1,2\n      DO 10 J=1,2\n   10 CONTINUE",
			"DO redefines J, which shares storage with active DO index I", 3, 13},
		{"READ", "      EQUIVALENCE (I,J)\n      DO 10 I=1,2\n   10 READ 90,J\n   90 FORMAT(I2)",
			"READ redefines J, which shares storage with active DO index I", 3, 15},
		{"implied DO", "      DIMENSION L(2)\n      EQUIVALENCE (I,J)\n      READ 90,(L(I),J,I=1,2)\n   90 FORMAT(I2)",
			"READ redefines J, which shares storage with active DO index I", 3, 21},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck+"\n      STOP", source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
}
