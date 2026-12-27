package syntax

import (
	"reflect"
	"testing"

	"fortran1/internal/source"
)

func TestDimensionLayout(t *testing.T) {
	program := parse(t, `      I=1
      DIMENSION IVEC(4), IMAT(2,3)
      DIMENSION ICUBE(2,3,4)
      IMAT(I,3)=IVEC(3)+ICUBE(1,2,3)
      STOP`)
	want := []*Array{
		{Name: "IVEC", Base: 0, Size: 4, Axes: []Axis{{4, 1}}},
		{Name: "IMAT", Base: 4, Size: 6, Axes: []Axis{{2, 1}, {3, 2}}},
		{Name: "ICUBE", Base: 10, Size: 24, Axes: []Axis{{2, 1}, {3, 2}, {4, 6}}},
	}
	if !reflect.DeepEqual(program.Arrays, want) || program.ArrayCells != 34 {
		t.Fatalf("array layout = %+v (%d cells), want %+v (34 cells)", program.Arrays, program.ArrayCells, want)
	}
	assign := program.Instructions[1].Op.(*Assignment)
	sum := assign.Value.(Binary)
	if len(program.Instructions) != 3 || !reflect.DeepEqual(program.Symbols, []string{"I"}) ||
		assign.Target.Array != program.Arrays[1] ||
		sum.Left.(*Variable).Array != program.Arrays[0] || sum.Right.(*Variable).Array != program.Arrays[2] {
		t.Fatalf("incorrect array binding: %+v", program)
	}

	program = parse(t, "      DIMENSION IMAT(128,256)\n      STOP")
	if program.ArrayCells != maxArrayCells {
		t.Fatalf("array layout has %d cells, want %d", program.ArrayCells, maxArrayCells)
	}
}

func TestDimensionAndSubscriptFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		kind                source.DiagnosticKind
		card, column        int
	}{
		{"late after element", "      J=IMAT(1)\n      DIMENSION IMAT(2)", "must precede its first use", source.MalformedSource, 1, 9},
		{"late after scalar", "      K=IMAT\n      DIMENSION IMAT(2)", "must precede its first use", source.MalformedSource, 2, 17},
		{"duplicate", "      DIMENSION IMAT(2),IMAT(3)", "duplicate DIMENSION", source.MalformedSource, 1, 25},
		{"empty", "      DIMENSION IMAT()", "expected DIMENSION extent", source.MalformedSource, 1, 22},
		{"zero", "      DIMENSION IMAT(0)", "extent must be positive", source.MalformedSource, 1, 22},
		{"signed dimension", "      DIMENSION IMAT(+2)", "expected DIMENSION extent", source.MalformedSource, 1, 22},
		{"nonconstant dimension", "      DIMENSION IMAT(I)", "expected DIMENSION extent", source.MalformedSource, 1, 22},
		{"four dimensions", "      DIMENSION IMAT(1,2,3,4)", "at most three dimensions", source.MalformedSource, 1, 28},
		{"huge product", "      DIMENSION IMAT(32767,32767,32767)", "array storage limit", source.MalformedSource, 1, 28},
		{"aggregate cells", "      DIMENSION IMAT(128,256),IVEC(1)", "array storage limit", source.MalformedSource, 1, 36},
		{"floating array", "      DIMENSION A(2)", "floating-point array", source.Unsupported, 1, 17},
		{"reserved suffix", "      DIMENSION IMATF(2)", "cannot end in F", source.MalformedSource, 1, 17},
		{"wrong rank", "      DIMENSION IMAT(2,3)\n      IMAT(1)=2", "requires 2 subscripts", source.MalformedSource, 2, 7},
		{"bare array", "      DIMENSION IVEC(2)\n      I=IVEC", "requires subscripts", source.MalformedSource, 2, 9},
		{"parentheses in subscript", "      DIMENSION IVEC(2)\n      I=IVEC((J))", "expected a variable name", source.MalformedSource, 2, 14},
		{"two variables", "      DIMENSION IVEC(2)\n      I=IVEC(J+K)", "expected subscript displacement", source.MalformedSource, 2, 16},
		{"variable times constant", "      DIMENSION IVEC(2)\n      I=IVEC(J*2)", "after array axis", source.MalformedSource, 2, 15},
		{"constant plus variable", "      DIMENSION IVEC(2)\n      I=IVEC(1+J)", "after array axis", source.MalformedSource, 2, 15},
		{"subscripted index", "      DIMENSION IVEC(2)\n      I=IVEC(IVEC(1))", "after array axis", source.MalformedSource, 2, 18},
		{"bare array as index", "      DIMENSION IVEC(2),JVEC(2)\n      I=IVEC(JVEC)", "requires subscripts", source.MalformedSource, 2, 14},
		{"floating index", "      DIMENSION IVEC(2)\n      I=IVEC(X)", "must be fixed-point", source.MalformedSource, 2, 14},
		{"branch to declaration", "      GO TO 10\n   10 DIMENSION IVEC(2)", "must identify an executable statement", source.MalformedSource, 1, 13},
		{"DO terminal declaration", "      DO 10 I=1,2\n   10 DIMENSION IVEC(2)", "must identify an executable statement", source.MalformedSource, 1, 10},
		{"declaration first in DO", "      DO 10 I=1,2\n      DIMENSION IVEC(2)\n   10 CONTINUE", "must be executable", source.MalformedSource, 2, 7},
		{"array as DO bound", "      DIMENSION IVEC(2)\n      DO 10 I=1,IVEC\n   10 CONTINUE", "requires subscripts", source.MalformedSource, 2, 17},
		{"whole-array PRINT", "      DIMENSION IVEC(2)\n      PRINT 20,IVEC\n   20 FORMAT(I4)", "whole-array PRINT", source.Unsupported, 2, 16},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck+"\n      STOP", tt.kind, tt.card, tt.column, tt.message)
		})
	}
}
