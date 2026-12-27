package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
	"fortran1/internal/syntax"
)

func TestArrayDeck(t *testing.T) {
	deck := fixture(t, "arrays.deck")
	want := fixture(t, "arrays.stdout")
	if got := runText(t, string(deck)); got != string(want) {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestArrayStorageOrder(t *testing.T) {
	deck := `      DIMENSION ICUBE(2,3,4), IVEC(2)
      ICUBE(2,1,1)=1
      ICUBE(1,2,1)=2
      ICUBE(1,1,2)=3
      ICUBE(2,3,4)=4
      IVEC(1)=5
      STOP`
	statements, err := source.ReadDeck("deck", strings.NewReader(deck))
	if err != nil {
		t.Fatal(err)
	}
	program, err := syntax.Parse(statements)
	if err != nil {
		t.Fatal(err)
	}
	memory := storage{arrays: make([]cell, program.ArrayCells)}
	for _, instruction := range program.Instructions[:5] {
		assign := instruction.Op.(*syntax.Assignment)
		target, err := memory.locate(assign.Target)
		if err != nil {
			t.Fatal(err)
		}
		target.store(float64(assign.Value.(syntax.Literal).Value), true)
	}
	cube := memory.arrayCells(program.Arrays[0])
	vector := memory.arrayCells(program.Arrays[1])
	var wantCube [24]cell
	for offset, value := range map[int]float64{1: 1, 2: 2, 6: 3, 23: 4} {
		wantCube[offset].store(value, true)
	}
	wantVector := [2]cell{{value: 5, defined: true, version: 1}, {}}
	if len(cube) != len(wantCube) || len(vector) != len(wantVector) {
		t.Fatalf("traversal lengths = %d and %d, want 24 and 2", len(cube), len(vector))
	}
	if [24]cell(cube) != wantCube || [2]cell(vector) != wantVector {
		t.Fatalf("storage-order cube = %v, vector = %v", cube, vector)
	}
}

func TestArraySubscriptsAfterDO(t *testing.T) {
	deck := `      DIMENSION IVEC(4)
      DO 10 I=2,3
      GO TO 20
   10 CONTINUE
   20 IVEC(2*I)=7
      IVEC(1*I+2)=IVEC(I+2)+1
      IF(IVEC(4)-8) 40,30,40
   30 PRINT 90,IVEC(2*I)
   40 DO 50 I=1,1
   50 IVEC(I)=11
      I=1
      PRINT 90,IVEC(I)
   90 FORMAT(I3)
      STOP`
	if got := runText(t, deck); got != "  8\n 11\n" {
		t.Fatalf("stdout = %q, want records for transfer exit and explicit reassignment", got)
	}
}

func TestArrayRuntimeFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"zero constant", "      IVEC(0)=1", "subscript 1 of IVEC is 0, outside 1 through 3", 2, 12},
		{"negative subscript", "      I=1\n      IVEC(I-2)=1", "subscript 1 of IVEC is -1", 3, 12},
		{"upper bound on second axis", "      IMAT(1,3)=1", "subscript 2 of IMAT is 3, outside 1 through 2", 2, 14},
		{"scaled subscript does not wrap", "      I=32767\n      IVEC(32767*I)=1", "subscript 1 of IVEC is 1073676289", 3, 12},
		{"undefined element", "      IVEC(1)=7\n      I=IVEC(2)", "undefined array element IVEC", 3, 9},
		{"normal exit clears subscript", "      DO 10 I=1,2\n   10 IVEC(I)=I\n      IVEC(I)=9", "undefined variable I", 4, 12},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			deck := "      DIMENSION IVEC(3),IMAT(3,2)\n" + tt.deck + "\n      STOP"
			var out strings.Builder
			err := Run("deck", strings.NewReader(deck), &out)
			var diag *source.Diagnostic
			want := source.Position{File: "deck", Card: tt.card, Column: tt.column}
			if !errors.As(err, &diag) || diag.Kind != source.RuntimeFailure ||
				diag.Position != want || !strings.Contains(diag.Message, tt.message) || out.Len() != 0 {
				t.Fatalf("stdout = %q, error = %v, want %v containing %q", out.String(), err, want, tt.message)
			}
		})
	}
}
