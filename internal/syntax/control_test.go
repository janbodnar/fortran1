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

func TestSwitchSourceFailures(t *testing.T) {
	const end = "\n   10 STOP\n   90 FORMAT(I2)"
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"computed floating index", "      GO TO (10,10),X" + end, "GO TO variable X must be fixed-point", 1, 21},
		{"computed array index", "      DIMENSION I(2)\n      GO TO (10,10),I" + end, "requires subscripts", 2, 21},
		{"computed without index", "      GO TO (10,10)" + end, "expected ','", 1, 20},
		{"computed empty list", "      GO TO (),I" + end, "expected label reference", 1, 14},
		{"computed unknown label", "      GO TO (10,20),I" + end, "undefined branch label 20", 1, 17},
		{"computed FORMAT label", "      GO TO (10,90),I" + end, "must identify an executable statement", 1, 17},
		{"assigned without list", "      GO TO N" + end, "expected ',('", 1, 14},
		{"assigned floating variable", "      GO TO X,(10)" + end, "GO TO variable X must be fixed-point", 1, 13},
		{"assigned unknown label", "      GO TO N,(10,20)" + end, "undefined branch label 20", 1, 19},
		{"ASSIGN without TO", "      ASSIGN 10,N" + end, "expected TO", 1, 16},
		{"ASSIGN floating variable", "      ASSIGN 10 TO X" + end, "ASSIGN variable X must be fixed-point", 1, 20},
		{"ASSIGN unknown label", "      ASSIGN 20 TO N" + end, "undefined ASSIGN label 20", 1, 14},
		{"ASSIGN FORMAT label", "      ASSIGN 90 TO N" + end, "must identify an executable statement", 1, 14},
		{"ASSIGN to subscripted variable", "      DIMENSION N(2)\n      ASSIGN 10 TO N(1)" + end, "unexpected text after statement", 2, 21},
		{"ASSIGN to active index", "      DO 10 I=1,2\n      ASSIGN 10 TO I" + end, "ASSIGN redefines active DO index I", 2, 20},
		{"ASSIGN last", "      GO TO 10\n   10 ASSIGN 10 TO N", "last executable statement", 2, 7},
		{"computed entry into DO", "      GO TO (20),I\n      DO 20 J=1,2\n   20 CONTINUE" + end, "illegal transfer into DO range", 1, 14},
		{"addendum VI", `      DO 30 I=1,2
      ASSIGN 20 TO N
      DO 20 J=1,2
      GO TO N,(20,30)
   20 CONTINUE
   30 CONTINUE
      STOP
`, "exclusive range of a single DO", 4, 19},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
	// Labels outside the nest are not restricted by addendum VI.
	parse(t, `      DO 20 I=1,2
      DO 20 J=1,2
      GO TO N,(20,40)
   20 CONTINUE
   40 STOP
`)
}

func TestFrequency(t *testing.T) {
	const deck = `      FREQUENCY 10(0,1,32767),20(11),30(1,7),40(2),60(1,9)
      FREQUENCY 70(1,9),80(1,9),85(1,9)
   10 IF(I) 20,20,20
   20 DO 30 J=1,I
   30 GO TO (40,60),I
   40 DO 50 K=1,3
   50 CONTINUE
   60 IF(SENSE SWITCH 1) 70,70
   70 IF ACCUMULATOR OVERFLOW 80,80
   80 IF QUOTIENT OVERFLOW 85,85
   85 IF DIVIDE CHECK 88,88
   88 STOP
`
	if got := len(parse(t, deck).Instructions); got != 10 {
		t.Fatalf("instructions = %d, want 10 without FREQUENCY", got)
	}
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"missing label", "      FREQUENCY (1)\n      STOP", "expected label reference", 1, 17},
		{"missing counts", "      FREQUENCY 10\n   10 STOP", "expected '('", 1, 19},
		{"unclosed", "      FREQUENCY 10(1\n   10 STOP", "expected ')'", 1, 21},
		{"unknown label", "      FREQUENCY 10(1)\n      STOP", "undefined FREQUENCY label 10", 1, 17},
		{"FORMAT label", "      FREQUENCY 10(1)\n   10 FORMAT(I2)\n      STOP", "must identify an executable statement", 1, 17},
		{"wrong statement", "      FREQUENCY 10(1)\n   10 STOP", "takes no estimates", 1, 17},
		{"assigned GO TO", "      FREQUENCY 10(1)\n   10 GO TO N,(10)", "takes no estimates", 1, 17},
		{"IF count", "      FREQUENCY 10(1,2)\n   10 IF(0) 10,10,10", "needs 3 estimates, got 2", 1, 17},
		{"DO count", "      FREQUENCY 10(1,2)\n   10 DO 20 I=1,2\n   20 CONTINUE\n      STOP", "needs 1 estimate, got 2", 1, 17},
		{"SENSE SWITCH count", "      FREQUENCY 10(1)\n   10 IF(SENSE SWITCH 1) 10,10", "needs 2 estimates, got 1", 1, 17},
		{"DIVIDE CHECK count", "      FREQUENCY 10(1,2,3)\n   10 IF DIVIDE CHECK 10,10", "needs 2 estimates, got 3", 1, 17},
		{"SENSE LIGHT", "      FREQUENCY 10(1,1)\n   10 IF(SENSE LIGHT 1) 10,10", "takes no estimates", 1, 17},
		{"PAUSE", "      FREQUENCY 10(1,1)\n   10 PAUSE\n      STOP", "takes no estimates", 1, 17},
		{"computed count", "      FREQUENCY 10(1)\n   10 GO TO (10,10),I", "needs 2 estimates, got 1", 1, 17},
		{"first in DO range", "      DO 10 I=1,2\n      FREQUENCY 20(1)\n   10 CONTINUE\n   20 DO 30 I=1,2\n   30 CONTINUE\n      STOP", "must be executable", 2, 7},
		{"branch to FREQUENCY", "   10 FREQUENCY 20(1,1,1)\n   20 IF(0) 10,10,10", "must identify an executable statement", 2, 13},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
}

func TestConsoleSourceFailures(t *testing.T) {
	const end = "\n   10 STOP\n   90 FORMAT(I2)"
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"light above range", "      SENSE LIGHT 5" + end, "SENSE LIGHT number must be 0 through 4", 1, 19},
		{"light from variable", "      SENSE LIGHT I" + end, "expected SENSE LIGHT number", 1, 19},
		{"light without number", "      SENSE LIGHT" + end, "expected SENSE LIGHT number", 1, 18},
		{"tested light zero", "      IF (SENSE LIGHT 0) 10,10" + end, "SENSE LIGHT number must be 1 through 4", 1, 23},
		{"tested light above range", "      IF (SENSE LIGHT 5) 10,10" + end, "SENSE LIGHT number must be 1 through 4", 1, 23},
		{"switch zero", "      IF (SENSE SWITCH 0) 10,10" + end, "SENSE SWITCH number must be 1 through 6", 1, 24},
		{"switch above range", "      IF (SENSE SWITCH 7) 10,10" + end, "SENSE SWITCH number must be 1 through 6", 1, 24},
		{"switch from variable", "      IF (SENSE SWITCH I) 10,10" + end, "expected SENSE SWITCH number", 1, 24},
		{"unclosed", "      IF (SENSE SWITCH 1 10,10" + end, "SENSE SWITCH number must be 1 through 6", 1, 24},
		{"one label", "      IF (SENSE LIGHT 1) 10" + end, "expected ',' between IF labels", 1, 28},
		{"three labels", "      IF (SENSE LIGHT 1) 10,10,10" + end, "unexpected text after statement", 1, 31},
		{"unknown label", "      IF (SENSE SWITCH 1) 10,20" + end, "undefined branch label 20", 1, 30},
		{"FORMAT label", "      IF (SENSE LIGHT 1) 90,10" + end, "must identify an executable statement", 1, 26},
		{"entry into DO", "      IF (SENSE LIGHT 1) 20,10\n      DO 20 J=1,2\n   20 CONTINUE" + end, "illegal transfer into DO range", 1, 26},
		{"PAUSE decimal digit", "      PAUSE 8" + end, "expected an octal digit in PAUSE number", 1, 13},
		{"PAUSE six digits", "      PAUSE 100000" + end, "PAUSE number exceeds five digits", 1, 18},
		{"PAUSE variable", "      PAUSE N" + end, "unrecognized statement", 1, 7},
		{"PAUSE last", "      GO TO 10\n   10 PAUSE", "last executable statement", 2, 7},
		{"SENSE LIGHT last", "      GO TO 10\n   10 SENSE LIGHT 1", "last executable statement", 2, 7},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
	// Both tests are IF-type transfers and may end the program.
	parse(t, "   10 IF (SENSE LIGHT 4) 10,10")
	parse(t, "   10 IF (SENSE SWITCH 6) 10,10")
}

func TestTriggerStatements(t *testing.T) {
	const end = "\n   10 STOP\n   90 FORMAT(I2)"
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"one label", "      IF DIVIDE CHECK 10" + end, "expected ',' between IF labels", 1, 25},
		{"three labels", "      IF DIVIDE CHECK 10,10,10" + end, "unexpected text after statement", 1, 28},
		{"no labels", "      IF QUOTIENT OVERFLOW" + end, "expected label reference", 1, 27},
		{"parentheses", "      IF (DIVIDE CHECK) 10,10" + end, "variable name exceeds six characters", 1, 18},
		{"misspelled", "      IF OVERFLOW 10,10" + end, "unrecognized statement", 1, 7},
		{"unknown label", "      IF ACCUMULATOR OVERFLOW 10,20" + end, "undefined branch label 20", 1, 34},
		{"FORMAT label", "      IF ACCUMULATOR OVERFLOW 90,10" + end, "must identify an executable statement", 1, 31},
		{"entry into DO", "      IF DIVIDE CHECK 20,10\n      DO 20 J=1,2\n   20 CONTINUE" + end, "illegal transfer into DO range", 1, 23},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			requireFailure(t, tt.deck, source.MalformedSource, tt.card, tt.column, tt.message)
		})
	}
	for _, tt := range []struct {
		deck string
		want Trigger
	}{
		{"   10 GO TO 10", 0},
		{"   10 IF ACCUMULATOR OVERFLOW 10,10", AccumulatorOverflow},
		{"   10 IF QUOTIENT OVERFLOW 10,10", QuotientOverflow},
		{"   10 IF DIVIDE CHECK 10,10", DivideCheck},
		{"   10 IF DIVIDE CHECK 20,20\n   20 IF QUOTIENT OVERFLOW 10,10", DivideCheck | QuotientOverflow},
		// An assignment may begin with the same letters.
		{"      IF1=1\n   10 GO TO 10", 0},
	} {
		if got := parse(t, tt.deck).Tested; got != tt.want {
			t.Errorf("%q tests triggers %b, want %b", tt.deck, got, tt.want)
		}
	}
}
