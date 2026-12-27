package syntax

import (
	"testing"

	"fortran1/internal/source"
)

func TestControlSourceFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"unknown GOTO target", "      GO TO 90\n      STOP", "undefined branch label 90", 1, 13},
		{"unknown IF target", "      IF (0) 10,20,10\n   10 STOP", "undefined branch label 20", 1, 17},
		{"FORMAT target", "      GO TO 90\n      STOP\n   90 FORMAT(I2)", "must identify an executable statement", 1, 13},
		{"IF missing branch", "      IF (0) 10,10\n   10 STOP", "expected ',' between IF labels", 1, 19},
		{"literal zero increment", "      DO 10 I=1,3,0\n   10 CONTINUE\n      STOP", "increment must be positive", 1, 19},
		{"terminal DO header", "      DO 10 I=1,3\n   10 DO 20 J=1,3\n   20 CONTINUE\n      STOP", "terminal cannot be a DO", 1, 10},
		{"assignment to bound", "      DO 10 I=1,M\n      M=M\n   10 CONTINUE\n      STOP", "assignment to active DO parameter M", 2, 7},
		{"nested index reuses active bound", "      DO 10 I=1,J\n      DO 10 J=1,3\n   10 CONTINUE\n      STOP", "DO redefines active DO parameter J", 2, 13},
		{"nested index reuses active index", "      DO 10 I=1,3\n      DO 10 I=1,3\n   10 CONTINUE\n      STOP", "DO redefines active DO index I", 2, 13},
		{"unconditional entry from outside", "      GO TO 10\n      DO 10 I=1,3\n   10 CONTINUE\n      STOP", "illegal transfer into DO range", 1, 13},
		{"entry from enclosing range", "      DO 30 I=1,3\n      GO TO 20\n      DO 20 J=1,3\n   20 CONTINUE\n   30 CONTINUE\n      STOP", "illegal transfer into DO range", 2, 13},
		{"return past inner DO and terminal", `      DO 40 I=1,3
      GO TO 50
      DO 20 J=1,3
   20 CONTINUE
   40 CONTINUE
      STOP
   50 GO TO 40
`, "illegal transfer into DO range", 7, 13},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
}

func TestDeferredControlForms(t *testing.T) {
	requireFailure(t, "      GO TO I,(10,20)", source.Unsupported, 1, 13, "assigned GO TO")
	requireFailure(t, "      ASSIGN 10 TO I", source.Unsupported, 1, 7, "ASSIGN statement")
	requireFailure(t, "      IF (SENSE SWITCH 1) 10,20", source.Unsupported, 1, 7, "console sense IF")
}
