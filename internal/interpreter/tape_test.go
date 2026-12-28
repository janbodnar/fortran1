package interpreter

import (
	"errors"
	"io"
	"strings"
	"testing"

	"fortran1/internal/source"
)

const tapeFormats = `
   90 FORMAT(I3)
   91 FORMAT(3H MT)
   92 FORMAT(I120)
   93 FORMAT(I1,I120)
   94 FORMAT(I2/I3)
   95 FORMAT(I72)`

func runTape(deck string, tapes *Tapes) (printed, punched string, err error) {
	var printer, punch strings.Builder
	err = RunConfig("deck", strings.NewReader(deck+tapeFormats), Config{
		Printer: &printer,
		Punch:   func() (io.Writer, error) { return &punch, nil },
		Tapes:   tapes,
	})
	return printer.String(), punch.String(), err
}

func TestTapes(t *testing.T) {
	cases := []struct {
		name, deck, load, printed, saved string
	}{
		{"write after REWIND removes the rest", `      DO 10 I=1,3
   10 WRITE OUTPUT TAPE 3,90,I
      REWIND 3
      READ INPUT TAPE 3,90,J
      WRITE OUTPUT TAPE 3,91
      STOP`, "", "", "  1\n MT\n"},
		{"BACKSPACE stops at the start", `      I=5
      BACKSPACE 3
      WRITE OUTPUT TAPE 3,90,I
      BACKSPACE 3
      BACKSPACE 3
      READ INPUT TAPE 3,90,J
      PRINT 90,J
      STOP`, "", "  5\n", "  5\n"},
		{"END FILE cuts the saved file", `      END FILE 3
      WRITE OUTPUT TAPE 3,91
      STOP`, "", "", ""},
		{"unit from a variable", `      N=3
      WRITE OUTPUT TAPE N,91
      N=4
      WRITE OUTPUT TAPE N,90,N
      REWIND N
      READ INPUT TAPE N,90,J
      PRINT 90,J
      STOP`, "", "  4\n", " MT\n"},
		{"several records in one list", `      I=1
      J=2
      WRITE OUTPUT TAPE 3,94,I,J,I
      REWIND 3
      READ INPUT TAPE 3,94,K,L
      PRINT 90,L
      STOP`, "", "  2\n", " 1\n  2\n 1\n"},
		{"120 columns", `      I=7
      WRITE OUTPUT TAPE 3,92,I
      REWIND 3
      READ INPUT TAPE 3,92,J
      PRINT 90,J
      STOP`, "", "  7\n", strings.Repeat(" ", 119) + "7\n"},
		{"loaded records", `      DO 10 I=1,2
      READ INPUT TAPE 3,90,J
   10 PRINT 90,J
      STOP`, " 42\r\n8", " 42\n800\n", " 42\n8\n"},
		{"tape control as a DO terminal", `      DO 10 I=1,2
      WRITE OUTPUT TAPE 3,90,I
   10 BACKSPACE 3
      READ INPUT TAPE 3,90,J
      PRINT 90,J
      STOP`, "", "  2\n", "  2\n"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			tapes := new(Tapes)
			if err := tapes[2].Load("tape", strings.NewReader(tt.load)); err != nil {
				t.Fatal(err)
			}
			printed, _, err := runTape(tt.deck, tapes)
			var saved strings.Builder
			if err == nil {
				err = tapes[2].Save(&saved)
			}
			if err != nil || printed != tt.printed || saved.String() != tt.saved {
				t.Fatalf("printed %q, saved %q, error %v", printed, saved.String(), err)
			}
		})
	}
}

func TestPunch(t *testing.T) {
	printed, punched, err := runTape("      I=4\n      PUNCH 90,I\n      PRINT 91\n      PUNCH 95,I\n      STOP", nil)
	if err != nil || printed != " MT\n" || punched != "  4\n"+strings.Repeat(" ", 71)+"4\n" {
		t.Fatalf("printed %q, punched %q, error %v", printed, punched, err)
	}
}

func TestTapeRuntimeFailures(t *testing.T) {
	cases := []struct {
		name, deck, message string
		card, column        int
	}{
		{"empty tape", "      READ INPUT TAPE 3,90,I", "tape 3 has no more records", 1, 7},
		{"past the last record", "      WRITE OUTPUT TAPE 3,91\n      READ INPUT TAPE 3,90,I", "tape 3 has no more records", 2, 7},
		{"file mark", "      END FILE 3\n      REWIND 3\n      READ INPUT TAPE 3,90,I", "end of file on tape 3", 3, 7},
		{"unit below range", "      N=0\n      REWIND N", "tape unit N is 0, outside 1 through 10", 2, 14},
		{"unit above range", "      N=11\n      WRITE OUTPUT TAPE N,91", "tape unit N is 11", 2, 25},
		{"undefined unit", "      BACKSPACE N", "undefined variable N", 1, 17},
		{"long punched card", "      I=1\n      PUNCH 92,I", "punch record exceeds 72 columns", 2, 7},
		{"long tape record", "      I=1\n      WRITE OUTPUT TAPE 3,93,I,I", "tape record exceeds 120 columns", 2, 7},
		{"long input record", "      I=1\n      WRITE OUTPUT TAPE 3,90,I\n      REWIND 3\n      READ INPUT TAPE 3,93,I,J",
			"input FORMAT exceeds 120 tape columns", 4, 7},
		{"bad field", "      I=1\n      WRITE OUTPUT TAPE 3,90,I\n      END FILE 3\n      WRITE OUTPUT TAPE 3,91\n      BACKSPACE 3\n      READ INPUT TAPE 3,90,I",
			`tape 3, record 2, column 1: invalid decimal integer (I3 field " MT")`, 6, 7},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := runTape(tt.deck+"\n      STOP", nil)
			var diag *source.Diagnostic
			want := source.Position{File: "deck", Card: tt.card, Column: tt.column}
			if !errors.As(err, &diag) || diag.Position != want || !strings.Contains(diag.Message, tt.message) {
				t.Fatalf("error = %v, want %v containing %q", err, want, tt.message)
			}
		})
	}
}

func TestPunchFailures(t *testing.T) {
	deck := "      PUNCH 90\n      STOP\n   90 FORMAT(3H OK)"
	cause := errors.New("punch jammed")
	for name, punch := range map[string]func() (io.Writer, error){
		"open":  func() (io.Writer, error) { return nil, cause },
		"write": func() (io.Writer, error) { return failedPunch{cause}, nil },
	} {
		err := RunConfig("deck", strings.NewReader(deck), Config{Printer: io.Discard, Punch: punch})
		if !errors.Is(err, cause) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
	var diag *source.Diagnostic
	err := RunConfig("deck", strings.NewReader(deck), Config{Printer: io.Discard})
	if !errors.As(err, &diag) || diag.Kind != source.HostIO || diag.Position.Card != 1 {
		t.Errorf("without a punch: error = %v", err)
	}
}

type failedPunch struct{ err error }

func (p failedPunch) Write([]byte) (int, error) { return 0, p.err }
