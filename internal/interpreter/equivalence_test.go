package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestEquivalence(t *testing.T) {
	cases := []struct {
		name, deck, data, want string
	}{
		{"two names for one number", `      EQUIVALENCE (I,J)
      I=5
      J=J+1
      PRINT 90,I
      STOP
   90 FORMAT(I3)`, "", "  6\n"},
		{"matrix as a list", `      DIMENSION M(2,3),L(6)
      EQUIVALENCE (M,L)
      DO 10 I=1,6
   10 L(I)=I
      PRINT 90,M(2,1),M(1,2),M(2,3)
      STOP
   90 FORMAT(3I3)`, "", "  2  3  6\n"},
		{"READ under the other name", `      DIMENSION L(3)
      EQUIVALENCE (L(2),K)
      READ 90,(L(I),I=1,3)
      PRINT 90,K
      STOP
   90 FORMAT(3I3)`, "  7  8  9\n", "  8\n"},
		{"DO index under the other name", `      EQUIVALENCE (I,J)
      DO 10 I=1,2
   10 PRINT 90,J
      STOP
   90 FORMAT(I3)`, "", "  1\n  2\n"},
		{"statement function", `      XADDF(N)=N+K
      EQUIVALENCE (K,L)
      L=4
      M=XADDF(3)
      PRINT 90,M
      STOP
   90 FORMAT(I3)`, "", "  7\n"},
		{"assigned label", `      EQUIVALENCE (N,M)
      ASSIGN 20 TO N
      GO TO M,(10,20)
   10 STOP
   20 PRINT 90
      STOP
   90 FORMAT(4H TWO)`, "", " TWO\n"},
		{"zero in both modes", `      EQUIVALENCE (I,X)
      X=0.
      PRINT 90,I
      I=0
      PRINT 91,X
      STOP
   90 FORMAT(I3)
   91 FORMAT(F5.1)`, "", "  0\n  0.0\n"},
		{"word valid in the other mode", `      EQUIVALENCE (I,X)
      I=-256
      X=X*2.
      PRINT 90,I
      STOP
   90 FORMAT(I6)`, "", "  -768\n"},
		{"one cell for two purposes", `      EQUIVALENCE (I,X)
      I=3
      PRINT 90,I
      X=2.5
      PRINT 91,X
      STOP
   90 FORMAT(I3)
   91 FORMAT(F5.1)`, "", "  3\n  2.5\n"},
		{"element beside the DO index", `      DIMENSION L(3)
      EQUIVALENCE (L(3),I)
      DO 10 I=1,2
   10 L(I)=I
      PRINT 90,L(1),L(2)
      STOP
   90 FORMAT(2I3)`, "", "  1  2\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			if err := RunWithData("deck", strings.NewReader(tt.deck), strings.NewReader(tt.data), &out); err != nil || out.String() != tt.want {
				t.Fatalf("stdout = %q, error = %v, want %q", out.String(), err, tt.want)
			}
		})
	}
}

func TestEquivalenceRuntimeFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"floating word as fixed", "      EQUIVALENCE (I,X)\n      X=1.\n      J=I",
			"variable I holds the word 201400000000, which is not a fixed-point number", 3, 9},
		{"fixed word as floating", "      EQUIVALENCE (I,X)\n      I=-1\n      Y=X",
			"variable X holds the word -000001000000, which is not a floating-point number", 3, 9},
		{"PRINT in the other mode", "      DIMENSION L(2)\n      EQUIVALENCE (L(2),X)\n      X=1.\n      PRINT 90,L\n   90 FORMAT(I3)",
			"array element L holds the word 201400000000", 4, 16},
		{"undefined under both names", "      EQUIVALENCE (I,J)\n      K=J", "undefined variable J", 2, 9},
		{"label under the other name", "      EQUIVALENCE (N,X)\n      ASSIGN 10 TO N\n   10 Y=X", "variable X holds statement label 10", 3, 9},
		{"index undefined after the DO", "      EQUIVALENCE (I,J)\n      DO 10 I=1,2\n   10 CONTINUE\n      K=J", "undefined variable J", 4, 9},
		{"element is the DO index", "      DIMENSION L(3)\n      EQUIVALENCE (L(2),I)\n      DO 10 I=1,3\n   10 L(I)=0",
			"element of L shares storage with active DO index I", 4, 7},
		{"element is an outer parameter", "      DIMENSION L(3)\n      EQUIVALENCE (L(3),N)\n      N=2\n      DO 10 I=1,N\n      DO 10 J=1,3\n   10 L(J)=0",
			"element of L shares storage with active DO parameter N", 6, 7},
		{"READ of an element", "      DIMENSION L(2)\n      EQUIVALENCE (L(2),I)\n      DO 10 I=1,3\n   10 READ 90,L\n   90 FORMAT(I2)",
			"element of L shares storage with active DO index I", 4, 15},
		{"READ in an implied DO", "      DIMENSION L(3)\n      EQUIVALENCE (L(2),I)\n      READ 90,(L(I),I=1,3)\n   90 FORMAT(3I2)",
			"element of L shares storage with active DO index I", 3, 16},
		{"return after a change outside", `      EQUIVALENCE (I,K)
      DO 10 I=1,3
      GO TO 20
   10 CONTINUE
      STOP
   20 K=1
      GO TO 10`, "DO control variable I redefined before return", 7, 13},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			err := RunWithData("deck", strings.NewReader(tt.deck+"\n      STOP"), strings.NewReader(" 1 2 3\n"), &out)
			var diag *source.Diagnostic
			want := source.Position{File: "deck", Card: tt.card, Column: tt.column}
			if !errors.As(err, &diag) || diag.Kind != source.RuntimeFailure || diag.Position != want ||
				!strings.Contains(diag.Message, tt.message) || out.Len() != 0 {
				t.Fatalf("stdout = %q, error = %v, want %v containing %q", out.String(), err, want, tt.message)
			}
		})
	}
}
