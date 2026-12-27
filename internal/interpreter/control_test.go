package interpreter

import (
	"errors"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestControlDeck(t *testing.T) {
	deck := fixture(t, "control.deck")
	want := fixture(t, "control.stdout")
	if got := runText(t, string(deck)); got != string(want) {
		t.Fatalf("stdout = %q, want %q", got, want)
	}
}

func TestArithmeticIfAndDirectGoTo(t *testing.T) {
	deck := `      I=-1
   10 IF (I) 20,30,40
   20 J=4
      GO TO 50
   30 J=5
      GO TO 50
   40 J=6
   50 PRINT 90,J
      I=I+1
      IF (I-2) 10,60,60
   60 STOP
   90 FORMAT(I2)
`
	if got := runText(t, deck); got != " 4\n 5\n 6\n" {
		t.Fatalf("stdout = %q, want all three branches in order", got)
	}
	if got := runText(t, "      GO TO 20\n   10 STOP\n   20 IF (0) 10,10,10"); got != "" {
		t.Fatalf("final arithmetic IF stdout = %q", got)
	}
}

func TestDOParametersAndTerminals(t *testing.T) {
	cases := []struct{ name, deck, want string }{
		{"variable start, limit, increment", `      J=2
      K=8
      L=3
      DO 10 I=J,K,L
   10 PRINT 90,I
      STOP
   90 FORMAT(I2)
`, " 2\n 5\n 8\n"},
		{"constant increment and assignment terminal", `      J=0
      DO 10 I=2,9,3
   10 J=J+I
      PRINT 90,J
      STOP
   90 FORMAT(I2)
`, "15\n"},
		{"increment beyond largest fixed value", `      DO 10 I=32766,32767,32767
   10 PRINT 90,I
      STOP
   90 FORMAT(I6)
`, " 32766\n"},
		{"GO TO terminal suppresses DO sequencing", `      DO 10 I=2,4
   10 GO TO 20
   20 PRINT 90,I
      STOP
   90 FORMAT(I2)
`, " 2\n"},
		{"arithmetic IF terminal suppresses DO sequencing", `      DO 10 I=2,4
   10 IF(I) 20,20,20
   20 PRINT 90,I
      STOP
   90 FORMAT(I2)
`, " 2\n"},
		{"stop terminal", "      DO 10 I=1,3\n   10 STOP", ""},
		{"nested exit to enclosing range", `      DO 40 I=1,2
      DO 20 J=3,5
      GO TO 30
   20 CONTINUE
   30 PRINT 90,J
   40 PRINT 90,I
      STOP
   90 FORMAT(I2)
`, " 3\n 1\n 3\n 2\n"},
		{"transfer exit from two loops", `      DO 30 I=2,4
      DO 30 J=3,5
      GO TO 40
   30 CONTINUE
   40 PRINT 90,I
      PRINT 90,J
      STOP
   90 FORMAT(I2)
`, " 2\n 3\n"},
		{"branch to a DO header", `      K=0
      GO TO 10
   10 DO 20 I=1,1
   20 K=K+I
      PRINT 90,K
      STOP
   90 FORMAT(I2)
`, " 1\n"},
		{"restart a DO by branching to its header", `      K=0
   10 DO 30 I=1,2
      K=K+1
      IF(K-1) 30,10,30
   30 CONTINUE
      PRINT 90,K
      STOP
   90 FORMAT(I2)
`, " 3\n"},
		{"excursion through a separate nest", `      K=0
      DO 20 I=1,2
      GO TO 30
   20 CONTINUE
      PRINT 90,K
      STOP
   30 DO 40 J=1,2
   40 K=K+I+J
      GO TO 20
   90 FORMAT(I2)
`, "12\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := runText(t, tt.deck); got != tt.want {
				t.Fatalf("stdout = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestControlRuntimeFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"undefined start", "      DO 10 I=J,3\n   10 CONTINUE\n      STOP", "undefined variable J", 1, 15},
		{"negative start", "      J=-1\n      DO 10 I=J,3\n   10 CONTINUE\n      STOP", "DO start must be positive", 2, 15},
		{"descending variable limit", "      J=1\n      DO 10 I=2,J\n   10 CONTINUE\n      STOP", "DO limit must", 2, 17},
		{"zero increment", "      J=0\n      DO 10 I=1,3,J\n   10 CONTINUE\n      STOP", "DO increment must be positive", 2, 19},
		{"condition evaluation", "      IF (1/0) 10,10,10\n   10 STOP", "division by zero", 1, 12},
		{"inner index cleared on shared completion", `      DO 20 I=1,2
      DO 20 J=1,2
   20 CONTINUE
      PRINT 90,J
      STOP
   90 FORMAT(I2)
`, "undefined variable J", 4, 16},
		{"outside execution redefines an inactive inner index", `      DO 30 I=1,2
      DO 20 J=1,2
   20 CONTINUE
      GO TO 40
   30 CONTINUE
      STOP
   40 J=1
      GO TO 30
`, "DO control variable J redefined", 8, 13},
		{"outside execution redefines a bound with the same value", `      K=2
      DO 20 I=1,K
      GO TO 30
   20 CONTINUE
      STOP
   30 K=2
      GO TO 20
`, "DO control variable K redefined", 7, 13},
		{"entry without executing a potential exit", `      GO TO 30
      DO 20 I=1,2
      GO TO 30
   20 CONTINUE
      STOP
   30 GO TO 20
`, "illegal return into DO range", 6, 13},
		{"actual exit is in a different part", `      DO 40 I=1,2
      GO TO 50
      DO 20 J=1,2
   20 CONTINUE
      GO TO 50
   40 CONTINUE
      STOP
   50 GO TO 40
`, "illegal return into DO range", 8, 13},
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
}
