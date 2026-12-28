package interpreter

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"fortran1/internal/source"
)

func TestControlDeck(t *testing.T) {
	deck := fixture(t, "control.deck")
	want := "  25\n"
	if got := runText(t, string(deck)); got != want {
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

func TestSwitches(t *testing.T) {
	cases := []struct{ name, deck, want string }{
		{"computed first, middle and last", `      DO 40 I=1,3
      GO TO (10,20,30),I
   10 PRINT 91
      GO TO 40
   20 PRINT 92
      GO TO 40
   30 PRINT 93
   40 CONTINUE
      STOP
   91 FORMAT(2H A)
   92 FORMAT(2H B)
   93 FORMAT(2H C)
`, " A\n B\n C\n"},
		{"computed terminal suppresses DO sequencing", `      DO 10 I=2,4
   10 GO TO (20,20),I
   20 PRINT 90,I
      STOP
   90 FORMAT(I2)
`, " 2\n"},
		{"assigned variable becomes ordinary again", `      ASSIGN 10 TO N
      GO TO N,(10)
   10 N=7
      PRINT 90,N
      STOP
   90 FORMAT(I2)
`, " 7\n"},
		{"assigned return into a DO nest", `      K=0
      DO 20 I=1,2
      ASSIGN 20 TO N
      GO TO 30
   20 CONTINUE
      PRINT 90,K
      STOP
   30 K=K+I
      GO TO N,(20)
   90 FORMAT(I2)
`, " 3\n"},
		{"final statement is an assigned GO TO", `      ASSIGN 10 TO N
      GO TO 20
   10 STOP
   20 GO TO N,(10)
`, ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := runText(t, tt.deck); got != tt.want {
				t.Fatalf("stdout = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNumberedStop(t *testing.T) {
	for _, tt := range []struct{ stop, want string }{
		{"STOP", ""}, {"STOP 0", "STOP 00000\n"}, {"STOP 17", "STOP 00017\n"}, {"STOP 77777", "STOP 77777\n"},
	} {
		var printer, console strings.Builder
		err := RunConfig("deck", strings.NewReader("      "+tt.stop), Config{Printer: &printer, Console: &console})
		if err != nil || printer.Len() != 0 || console.String() != tt.want {
			t.Errorf("%s: console = %q, printer = %q, error = %v", tt.stop, console.String(), printer.String(), err)
		}
	}
	err := RunConfig("deck", strings.NewReader("      STOP 1"), Config{Console: failingWriter{}})
	var diag *source.Diagnostic
	if !errors.As(err, &diag) || diag.Kind != source.HostIO {
		t.Fatalf("console failure = %v, want a host I/O diagnostic", err)
	}
}

func TestSenseLights(t *testing.T) {
	// The program prints 1 for each light that is on and 0 otherwise.
	const show = `    1 IF (SENSE LIGHT 1) 11,12
   11 L1=1
      GO TO 2
   12 L1=0
    2 IF (SENSE LIGHT 2) 21,22
   21 L2=1
      GO TO 3
   22 L2=0
    3 IF (SENSE LIGHT 3) 31,32
   31 L3=1
      GO TO 4
   32 L3=0
    4 IF (SENSE LIGHT 4) 41,42
   41 L4=1
      GO TO 5
   42 L4=0
    5 PRINT 90,L1,L2,L3,L4
      STOP
   90 FORMAT(4I1)
`
	cases := []struct{ name, setup, want string }{
		{"off at the start", "", "0000\n"},
		{"independent", "      SENSE LIGHT 1\n      SENSE LIGHT 4\n", "1001\n"},
		{"zero clears all", "      SENSE LIGHT 1\n      SENSE LIGHT 4\n      SENSE LIGHT 0\n      SENSE LIGHT 3\n", "0010\n"},
		{"test clears its own light", "      SENSE LIGHT 2\n      SENSE LIGHT 3\n      IF (SENSE LIGHT 2) 1,1\n", "0010\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := runText(t, tt.setup+show); got != tt.want {
				t.Fatalf("lights = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSenseSwitches(t *testing.T) {
	const deck = `      N=0
      DO 20 I=1,2
      IF (SENSE SWITCH %d) 10,20
   10 N=N+1
   20 CONTINUE
      PRINT 90,N
      STOP
   90 FORMAT(I1)
`
	for number := 1; number <= 6; number++ {
		for down := 1; down <= 6; down++ {
			var printer strings.Builder
			config := Config{Printer: &printer}
			config.Switches[down-1] = true
			if err := RunConfig("deck", strings.NewReader(fmt.Sprintf(deck, number)), config); err != nil {
				t.Fatal(err)
			}
			// Testing twice shows that a test leaves the switch alone.
			want := "0\n"
			if number == down {
				want = "2\n"
			}
			if printer.String() != want {
				t.Errorf("switch %d with %d down: %q, want %q", number, down, printer.String(), want)
			}
		}
	}
}

func TestPause(t *testing.T) {
	// The first PAUSE ends a DO range, so DO sequencing follows it.
	const deck = `      DO 10 I=1,2
      PRINT 90,I
   10 PAUSE 123
      PAUSE
      PAUSE 77777
      STOP
   90 FORMAT(I1)
`
	var both strings.Builder
	err := RunConfig("deck", strings.NewReader(deck), Config{Printer: &both, Console: &both})
	const want = "1\nPAUSE 00123\n2\nPAUSE 00123\nPAUSE 00000\nPAUSE 77777\n"
	if err != nil || both.String() != want {
		t.Fatalf("output = %q, error = %v, want %q", both.String(), err, want)
	}
	err = RunConfig("deck", strings.NewReader("      PAUSE 1\n      STOP"), Config{Console: failingWriter{}})
	var diag *source.Diagnostic
	if !errors.As(err, &diag) || diag.Kind != source.HostIO || diag.Position.Card != 1 {
		t.Fatalf("console failure = %v, want a host I/O diagnostic", err)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("console disconnected") }

func TestControlRuntimeFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"computed index zero", "      I=0\n      GO TO (10,10),I\n   10 STOP", "computed GO TO variable I is 0, outside 1 through 2", 2, 21},
		{"computed index past the list", "      I=3\n      GO TO (10,10),I\n   10 STOP", "is 3, outside 1 through 2", 2, 21},
		{"computed index undefined", "      GO TO (10,10),I\n   10 STOP", "undefined variable I", 1, 21},
		{"computed index holds a label", "      ASSIGN 10 TO I\n      GO TO (10),I\n   10 STOP", "variable I holds statement label 10", 2, 18},
		{"assigned variable undefined", "      GO TO N,(10)\n   10 STOP", "GO TO variable N has no assigned label", 1, 13},
		{"assigned variable holds a number", "      N=10\n      GO TO N,(10)\n   10 STOP", "GO TO variable N has no assigned label", 2, 13},
		{"assigned label not listed", "      ASSIGN 20 TO N\n      GO TO N,(10)\n   10 STOP\n   20 STOP", "label 20 assigned to N is not in the GO TO list", 2, 13},
		{"label in arithmetic", "      ASSIGN 10 TO N\n      I=N+1\n   10 STOP", "variable N holds statement label 10", 2, 9},
		{"label in PRINT", "      ASSIGN 10 TO N\n      PRINT 90,N\n   10 STOP\n   90 FORMAT(I3)", "variable N holds statement label 10", 2, 16},
		{"ASSIGN redefines a bound before return", `      K=2
      DO 20 I=1,K
      GO TO 30
   20 CONTINUE
      STOP
   30 ASSIGN 20 TO K
      GO TO 20
`, "DO control variable K redefined", 7, 13},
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
